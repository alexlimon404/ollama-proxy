# ollama-proxy

A universal logging proxy for [Ollama](https://ollama.com/) with a built-in admin panel.

Place it between **any HTTP client** (OpenAI-compatible apps, LangChain, custom scripts, etc.) and one or more Ollama instances. Every request is logged with full details — headers, body, response time, status code — and viewable through the web UI.

```
Your App → http://proxy:8080/api/... → Ollama #1
                                     → Ollama #2
                                     → Ollama #N  (round-robin)
```

---

## Features

- **Transparent proxy** — supports all Ollama native endpoints (`/api/*`) and OpenAI-compatible endpoints (`/v1/*`). Streaming responses work out of the box.
- **Request logging** — every request stored in SQLite: method, path, headers, body, status code, response time, client IP.
- **Load balancing** — round-robin across multiple Ollama instances with per-service enable/disable toggle.
- **Admin panel** — dashboard with charts, request log viewer with filters, service management, user management.
- **Single binary** — frontend assets and templates are embedded; no external files needed at runtime.

---

## Quick Start

### From source

```bash
git clone https://github.com/your-org/ollama-proxy
cd ollama-proxy
go build -o ollama-proxy .
./ollama-proxy
```

Open **http://localhost:8080/admin/** and log in with `admin` / `admin`.

Add your Ollama instance URL on the **Services** page (e.g. `http://localhost:11434`).

Point your app at the proxy:

```bash
# before
OLLAMA_HOST=http://localhost:11434

# after
OLLAMA_HOST=http://localhost:8080
```

---

## Configuration

All options can be set via **CLI flags** or **environment variables**.

| Flag | Env | Default | Description |
|---|---|---|---|
| `--port` | `PORT` | `8080` | Listen port |
| `--db` | `DB_PATH` | `./ollama-proxy.db` | SQLite database path |
| `--secret` | `SECRET` | `change-me-in-production` | Session cookie secret |
| `--max-body-log` | `MAX_BODY_LOG` | `65536` | Max request/response body stored per log entry (bytes) |
| `--log-level` | `LOG_LEVEL` | `info` | Log level: debug, info, warn, error |

Example:

```bash
./ollama-proxy \
  --port 8080 \
  --db /var/lib/ollama-proxy/data.db \
  --secret "$(openssl rand -hex 32)"
```

---

## Docker

```dockerfile
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o ollama-proxy .

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/ollama-proxy .
EXPOSE 8080
CMD ["./ollama-proxy", "--db", "/data/ollama-proxy.db"]
```

```bash
docker build -t ollama-proxy .
docker run -p 8080:8080 -v $(pwd)/data:/data ollama-proxy
```

---

## Admin Panel

| Page | URL | Description |
|---|---|---|
| Dashboard | `/admin/` | Stats: total requests, avg latency, RPS, charts |
| Logs | `/admin/logs` | Filterable request log table |
| Log detail | `/admin/logs/:id` | Full headers and body for a single request |
| Services | `/admin/services` | Add/edit/delete/ping Ollama instances |
| Users | `/admin/users` | Manage admin panel users |

---

## Database Schema

Three tables:

- **`users`** — admin panel users (bcrypt passwords)
- **`ollama_services`** — registered Ollama instances with URL, enabled flag, weight
- **`request_logs`** — full log of every proxied request

---

## Project Structure

```
ollama-proxy/
├── main.go              # Entry point
├── config/              # Config loading (flags + env)
├── database/
│   ├── db.go            # GORM init, migrations, seed
│   └── model/           # ORM models
├── proxy/               # Round-robin balancer
├── web/
│   ├── web.go           # Gin engine, routing, proxy handler
│   ├── controller/      # HTTP handlers
│   ├── middleware/       # Auth, request capture
│   ├── service/         # Business logic
│   ├── session/         # Session helpers
│   ├── html/            # Embedded HTML templates
│   └── assets/          # Embedded CSS/JS
└── util/                # bcrypt helpers
```

---

## License

MIT
