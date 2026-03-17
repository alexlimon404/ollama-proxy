package web

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"ollama-proxy/config"
	"ollama-proxy/proxy"
	"ollama-proxy/web/controller"
	"ollama-proxy/web/middleware"
	"ollama-proxy/web/service"

	"github.com/gin-contrib/gzip"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/render"
)

//go:embed html/* assets/*
var staticFS embed.FS

type Server struct {
	cfg      *config.Config
	engine   *gin.Engine
	balancer *proxy.Balancer
	reloadCh chan struct{}
}

func NewServer(cfg *config.Config) *Server {
	return &Server{cfg: cfg, reloadCh: make(chan struct{}, 1)}
}

func (s *Server) Run() error {
	if err := s.buildBalancer(); err != nil {
		return fmt.Errorf("balancer init: %w", err)
	}
	s.buildEngine()
	return s.engine.Run(fmt.Sprintf(":%d", s.cfg.Port))
}

func (s *Server) buildBalancer() error {
	ollamaSvc := &service.OllamaServiceSvc{}
	services, err := ollamaSvc.GetEnabled()
	if err != nil {
		return err
	}
	s.balancer = proxy.NewBalancer(services)
	return nil
}

func (s *Server) buildEngine() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(gzip.Gzip(gzip.DefaultCompression))

	// sessions
	store := cookie.NewStore([]byte(s.cfg.Secret))
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	r.Use(sessions.Sessions("ollama-proxy-session", store))

	// template renderer — builds a separate template.Template per page
	// so that {{define "content"}} blocks don't overwrite each other
	r.HTMLRender = newTemplateRenderer(staticFS)

	// static assets
	assetsFS, _ := fs.Sub(staticFS, "assets")
	r.StaticFS("/assets", http.FS(assetsFS))

	// services
	userSvc := &service.UserService{}
	ollamaSvc := &service.OllamaServiceSvc{}
	reqSvc := &service.RequestService{}

	// controllers
	authCtrl := controller.NewAuthController(userSvc)
	dashCtrl := controller.NewDashboardController(reqSvc, ollamaSvc)
	logsCtrl := controller.NewLogsController(reqSvc, ollamaSvc)
	servicesCtrl := controller.NewServicesController(ollamaSvc, s.ReloadBalancer)
	usersCtrl := controller.NewUsersController(userSvc)

	// auth routes
	r.GET("/login", authCtrl.LoginPage)
	r.POST("/login", authCtrl.Login)
	r.GET("/logout", authCtrl.Logout)
	r.GET("/", func(c *gin.Context) { c.Redirect(http.StatusFound, "/admin/") })

	// admin routes (protected)
	admin := r.Group("/admin", middleware.RequireLogin())
	{
		admin.GET("/", dashCtrl.Index)

		admin.GET("/logs", logsCtrl.List)
		admin.GET("/logs/:id", logsCtrl.Detail)

		admin.GET("/services", servicesCtrl.List)
		admin.POST("/services", servicesCtrl.Create)
		admin.POST("/services/:id", servicesCtrl.Update)
		admin.POST("/services/:id/delete", servicesCtrl.Delete)
		admin.GET("/services/ping", servicesCtrl.Ping)

		admin.GET("/users", usersCtrl.List)
		admin.POST("/users", usersCtrl.Create)
		admin.POST("/users/:id/password", usersCtrl.ChangePassword)
		admin.POST("/users/:id/delete", usersCtrl.Delete)
	}

	// proxy — everything else
	r.NoRoute(s.proxyHandler(reqSvc))

	s.engine = r
}

// proxyHandler returns a gin handler that proxies requests to a selected Ollama service.
func (s *Server) proxyHandler(reqSvc *service.RequestService) gin.HandlerFunc {
	return func(c *gin.Context) {
		select {
		case <-s.reloadCh:
			_ = s.buildBalancer()
		default:
		}

		svc := s.balancer.Pick()
		if svc == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error": "no ollama services configured or all are disabled",
			})
			return
		}

		target, err := url.Parse(svc.URL)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "invalid upstream URL"})
			return
		}

		svcID := svc.ID
		bw := middleware.NewBodyWriter(c.Writer, s.cfg.MaxBodyLogSize)
		c.Writer = bw

		reqBody, reqHeaders := middleware.CaptureRequest(c, s.cfg.MaxBodyLogSize)
		start := time.Now()

		// Create the log entry immediately so it's visible in the admin panel
		// even while the upstream is still streaming the response.
		entry := middleware.BuildRequestEntry(c, svcID, reqBody, reqHeaders)
		reqSvc.Create(entry)

		rp := httputil.NewSingleHostReverseProxy(target)
		rp.Director = func(req *http.Request) {
			req.URL.Scheme = target.Scheme
			req.URL.Host = target.Host
			req.Host = target.Host
		}
		rp.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			// context.Canceled means the client disconnected — not an upstream fault
			if err.Error() != "context canceled" {
				log.Printf("[proxy] upstream error: %v", err)
			}
			w.WriteHeader(http.StatusBadGateway)
		}
		rp.ServeHTTP(c.Writer, c.Request)

		// Fill in response fields and update the row asynchronously.
		middleware.FillResponse(entry, c, bw, start)
		go reqSvc.UpdateResponse(entry)
	}
}

// ReloadBalancer signals the proxy handler to reload Ollama services on the next request.
func (s *Server) ReloadBalancer() {
	select {
	case s.reloadCh <- struct{}{}:
	default:
	}
}

// ── Template renderer ────────────────────────────────────────────────────────

var tmplFuncMap = template.FuncMap{
	"iterate": func(n int) []int {
		s := make([]int, n)
		for i := range s {
			s[i] = i
		}
		return s
	},
	"add": func(a, b int) int { return a + b },
}

// templateRenderer implements gin's render.HTMLRender.
// Each page is compiled together with layout.html into its own template.Template,
// so {{define "content"}} in one page cannot overwrite another.
type templateRenderer struct {
	cache map[string]*template.Template
}

func newTemplateRenderer(efs embed.FS) *templateRenderer {
	layoutData, err := efs.ReadFile("html/layout.html")
	if err != nil {
		panic("missing html/layout.html: " + err.Error())
	}

	entries, err := efs.ReadDir("html")
	if err != nil {
		panic("cannot read html dir: " + err.Error())
	}

	cache := make(map[string]*template.Template, len(entries))

	for _, e := range entries {
		if e.IsDir() || e.Name() == "layout.html" {
			continue
		}
		pageData, err := efs.ReadFile("html/" + e.Name())
		if err != nil {
			panic("cannot read template " + e.Name() + ": " + err.Error())
		}

		// Parse layout and page into a single template set so that
		// {{define "content"}} in the page is visible to {{template "content" .}} in the layout.
		t := template.New(e.Name()).Funcs(tmplFuncMap)
		template.Must(t.Parse(string(layoutData) + string(pageData)))

		cache[e.Name()] = t
	}

	return &templateRenderer{cache: cache}
}

func (tr *templateRenderer) Instance(name string, data any) render.Render {
	tmpl, ok := tr.cache[name]
	if !ok {
		panic("template not found: " + name)
	}
	return &templateInstance{tmpl: tmpl, name: name, data: data}
}

type templateInstance struct {
	tmpl *template.Template
	name string
	data any
}

func (ti *templateInstance) Render(w http.ResponseWriter) error {
	ti.WriteContentType(w)
	return ti.tmpl.Execute(w, ti.data)
}

func (ti *templateInstance) WriteContentType(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
}
