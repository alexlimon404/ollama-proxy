# ollama-proxy

> Transparent logging proxy for [Ollama](https://ollama.com/) with a web admin panel.
> Drop it in front of any Ollama instance — every request is logged, load-balanced, and inspectable.

[![Go](https://img.shields.io/badge/Go-1.24-blue?logo=go)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![SQLite](https://img.shields.io/badge/DB-SQLite%20%7C%20PostgreSQL-blue?logo=sqlite)](https://sqlite.org)

```
OpenAI SDK  ──┐
LangChain   ──┤                        ┌─► Ollama #1 (GPU server)
curl        ──┼──► ollama-proxy:8080 ──┤
Any client  ──┘     (logs + LB)        ├─► Ollama #2 (GPU server)
                                       └─► Ollama #N  (round-robin)
```

---

## Why

- You run multiple Ollama instances and want **load balancing** without a separate proxy
- You want to see **exactly what your app sends** to Ollama (full request/response bodies)
- You need **usage statistics** — which models, which clients, how fast, how many errors
- Single binary, zero dependencies, works with SQLite or PostgreSQL

---

## Features

| | |
|---|---|
| 🔀 **Transparent proxy** | All `/api/*` and `/v1/*` (OpenAI-compatible) endpoints. Streaming (SSE) works. |
| ⚖️ **Load balancing** | Round-robin across multiple Ollama instances. Enable/disable per instance. |
| 📋 **Full request logging** | Method, path, headers, body, status, duration, client IP — stored per request. |
| 🖥️ **Admin panel** | Dashboard with charts, filterable log viewer, service & user management. |
| 🗄️ **SQLite / PostgreSQL** | SQLite by default (zero setup), PostgreSQL for multi-instance deployments. |
| 📦 **Single binary** | HTML, CSS, JS embedded — copy one file, run, done. |

---

## Quick Start

```bash
git clone https://github.com/your-org/ollama-proxy
cd ollama-proxy
go build -o ollama-proxy .
./ollama-proxy
```

Open **http://localhost:8080/admin/** → login with `admin` and the password printed in the terminal on first run → add your Ollama URL on the **Services** page.

Point your app at the proxy instead of Ollama directly:

```bash
# was
OLLAMA_HOST=http://localhost:11434
OPENAI_BASE_URL=http://localhost:11434/v1

# now
OLLAMA_HOST=http://localhost:8080
OPENAI_BASE_URL=http://localhost:8080/v1
```

---

## Configuration

Copy `.env.example` to `.env` and adjust, or use CLI flags:

```bash
./ollama-proxy \
  --port 8080 \
  --db /var/lib/ollama-proxy/data.db \
  --secret "$(openssl rand -hex 32)"
```

| Flag | Env | Default | Description |
|---|---|---|---|
| `--port` | `PORT` | `8080` | Listen port |
| `--db-driver` | `DB_DRIVER` | `sqlite` | `sqlite` or `postgres` |
| `--db` | `DB_PATH` | `./ollama-proxy.db` | SQLite file path |
| `--db-dsn` | `DB_DSN` | — | PostgreSQL DSN (`postgres://user:pass@host/db`) |
| `--secret` | `SECRET` | `change-me` | Session cookie secret (change in production!) |
| `--max-body-log` | `MAX_BODY_LOG` | `65536` | Max bytes of request/response body stored per log |

### PostgreSQL

```env
DB_DRIVER=postgres
DB_DSN=postgres://user:password@localhost:5432/ollama_proxy?sslmode=disable
```

---

## Admin Panel

| Page | URL |
|---|---|
| Dashboard | `/admin/` — total requests, avg latency, RPS, hourly chart |
| Logs | `/admin/logs` — filter by path, IP, status, service, date |
| Log detail | `/admin/logs/:id` — full headers and bodies |
| Services | `/admin/services` — add/edit/delete/ping Ollama instances |
| Users | `/admin/users` — manage admin panel access |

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
CMD ["./ollama-proxy"]
```

```bash
docker build -t ollama-proxy .
docker run -d \
  -p 8080:8080 \
  -v $(pwd)/data:/data \
  -e DB_PATH=/data/ollama-proxy.db \
  -e SECRET=change-me \
  ollama-proxy
```

---

## How It Works

1. **Request arrives** → proxy creates a log entry immediately (visible in admin panel)
2. **Request forwarded** → to the next Ollama instance via round-robin
3. **Response streams** → forwarded transparently to the client (SSE/streaming supported)
4. **Log updated** → status code, response body, duration written when the request completes

---

## Project Structure

```
ollama-proxy/
├── main.go              # Entry point
├── config/              # Config (CLI flags + .env)
├── database/
│   ├── db.go            # GORM init, migrations, seed admin user
│   └── model/           # User, OllamaService, RequestLog
├── proxy/               # Round-robin load balancer
├── web/
│   ├── web.go           # Gin engine, routing, proxy handler
│   ├── controller/      # HTTP handlers (auth, logs, services, users)
│   ├── middleware/       # Auth guard, request/response capture
│   ├── service/         # Business logic + DB queries
│   ├── session/         # Cookie session helpers
│   ├── html/            # Embedded HTML templates (Bootstrap 5)
│   └── assets/          # Embedded CSS / JS
└── util/                # bcrypt helpers
```

---

## Related Projects

- [ollama](https://github.com/ollama/ollama) — run LLMs locally
- [litellm](https://github.com/BerriAI/litellm) — LLM proxy with more providers
- [openai-proxy](https://github.com/topics/openai-proxy) — similar tools for OpenAI API

---

## License

MIT — free to use, modify, and distribute.
