# Interactive SSH Terminal Portfolio (`tui-portfolio`)

A hardened, read-only SSH terminal portfolio built with Go, [Wish](https://charm.land/wish/v2), [Bubble Tea v2](https://charm.land/bubbletea/v2), and [Lip Gloss v2](https://charm.land/lipgloss/v2).

## Architecture

```text
SSH Client ──▶ Wish SSH Server (internal/server)
                  ├── TCP Connection Limiter (SSH_MAX_CONNECTIONS)
                  ├── Session & Channel Limiter (SSH_MAX_SESSIONS)
                  ├── PTY-only & No-Exec/No-Forwarding/No-Subsystem Guards
                  └── Per-Session Bubble Tea Model (internal/tui)
                         ├── Portfolio Sections (01–07) & Search / Command Modes
                         ├── Asteroid Field Arcade (internal/arcade, max 3 active)
                         └── Optional Ask AI Client (internal/assistant)
                                └── HTTPS SSE ──▶ External Portfolio Next.js API
```

- **No local database, Redis instance, AI provider SDK, or local AI model is required.** The optional AI assistant is a lightweight authenticated HTTPS client calling the separate Next.js portfolio backend (`POST /api/assistant/chat`), which enforces backend rate limits and Redis quotas.
- **Hidden Arcade**: Includes a custom deterministic 15 FPS simulation and Unicode Braille renderer (`internal/arcade`), bounded server-wide to 3 concurrent active games.

## Local Development

### Prerequisites

- Go 1.27.5+ (patched standard library)
- An SSH client (`ssh`)

### Setup

```bash
cp .env.example .env
go run ./cmd/portfolio
```

Connect locally:

```bash
ssh -p 2222 localhost
```

> Use `SSH_DEV_EPHEMERAL_HOST_KEY=true` only for local development. For persistent local host keys without `known_hosts` warnings, generate an Ed25519 key outside the repository and set `SSH_HOST_KEY_PATH`.

## Production Docker

### Build

```bash
docker build -t tui-portfolio:latest .
```

- **Build stage**: `golang:1.27.5-alpine` (`CGO_ENABLED=0`, `-trimpath -ldflags="-s -w"`).
- **Runtime stage**: `gcr.io/distroless/static-debian12:nonroot` (UID `nonroot:nonroot`, no shell, includes CA certificates for HTTPS assistant calls).

### Run

```bash
docker run -d \
  --name tui-portfolio \
  --read-only \
  --cpus=1 \
  --memory=512m \
  -p 2222:2222 \
  -v /path/to/ssh_host_ed25519_key:/run/secrets/ssh_host_ed25519_key:ro \
  -e SSH_HOST_KEY_PATH=/run/secrets/ssh_host_ed25519_key \
  tui-portfolio:latest
```

Alternatively, pass the private key via `SSH_HOST_KEY_PEM` (with `\n` or literal newlines). Never enable `SSH_DEV_EPHEMERAL_HOST_KEY=true` in production.

## Configuration Reference

| Variable | Default | Description |
|---|---|---|
| `SSH_HOST` | `0.0.0.0` | Listen address |
| `SSH_PORT` / `PORT` | `2222` | Listen port (`PORT` used as fallback) |
| `SSH_HOST_KEY_PEM` | `""` | Persistent SSH private key PEM |
| `SSH_HOST_KEY_PATH` | `""` | Path to persistent SSH private key file |
| `SSH_DEV_EPHEMERAL_HOST_KEY` | `false` | Dev-only ephemeral key (rejected if no key configured) |
| `SSH_MAX_CONNECTIONS` | `10` | Maximum concurrent TCP connections (1–1000) |
| `SSH_MAX_SESSIONS` | `10` | Maximum concurrent SSH sessions/channels (1–1000) |
| `SSH_HANDSHAKE_TIMEOUT` | `10s` | SSH handshake timeout (1s–60s) |
| `SSH_IDLE_TIMEOUT` | `5m` | Session idle timeout |
| `SSH_MAX_SESSION_DURATION` | `30m` | Maximum session lifetime |
| `SSH_ASSISTANT_ENABLED` | `false` | Enable Ask AI (disabled by default) |
| `SSH_ASSISTANT_API_URL` | `https://ravirraj.dev/api/assistant/chat` | HTTPS assistant endpoint |
| `SSH_ASSISTANT_API_KEY` | `""` | Bearer secret matching backend `ASSISTANT_SSH_API_KEYS` |
| `SSH_ASSISTANT_TIMEOUT` | `45s` | Assistant HTTP request timeout (1s–60s) |
| `SSH_ASSISTANT_ALLOW_LOCALHOST` | `false` | Allow `http://localhost` for local dev only |

### Recommended Resource Profiles

- **Standard Hosting (512 MiB / 1 vCPU)**: Default settings (`SSH_MAX_CONNECTIONS=10`, `SSH_MAX_SESSIONS=10`, `GOMEMLIMIT=400MiB`).
- **Constrained Hosting (256 MiB / 0.5–1 vCPU)**: `SSH_MAX_CONNECTIONS=6`, `SSH_MAX_SESSIONS=6`, `GOMEMLIMIT=200MiB`, `GOGC=100`.

## Security Boundaries

- **Read-only TUI only**: Command execution (`exec`), SCP/SFTP, subsystems, local/reverse port forwarding, and non-PTY sessions are rejected.
- **Dormant channel protection**: Open `"session"` channels are bounded by `SSH_MAX_SESSIONS` at channel-open time.
- **Environment & PTY sanitization**: Only allowlisted env vars (`COLORTERM`, `NO_COLOR`, `CLICOLOR`, `CLICOLOR_FORCE`, `LANG`, `LC_ALL`) are forwarded; PTY dimensions are clamped (`400x120`); terminal escape sequences are stripped from streamed assistant output.
- **Assistant isolation**: HTTPS enforced in production, redirects blocked (`http.ErrUseLastResponse`), no automatic retries, bounded request/SSE sizes, and local per-session/service admission limits.

## Testing & Benchmarks

```bash
go fmt ./...
go vet ./...
go test -count=1 ./...
CGO_ENABLED=1 go test -race -count=1 ./...   # on Linux/macOS with gcc
go test -bench=. -benchmem -run=^$ ./internal/arcade
```

### Measured Linux Container Performance (`1 vCPU`, `512 MiB`, `tui-portfolio:phase7`)

- **Idle (0 visitors)**: `0.00%` CPU, `10.72 MiB` container memory (`3.49 MiB` on `256 MiB` limit).
- **10 simultaneous portfolio visitors**: `20.98 MiB` container memory.
- **3 simultaneous active arcade games (15 FPS)**: `9.10%` CPU, `15.11 MiB` container memory, `~28.8 KB/s` combined SSH output.
- **100 connect/disconnect cycles**: completed in `3.241s`, `11.30 MiB` post-test container memory, zero leaked goroutines (`5 -> 5`) or sessions.
- **Arcade render benchmark (`BenchmarkEngineStepAndRender`, Linux)**: `56,695 ns/op`, `21,375 B/op`, `207 allocs/op`.

## Deployment Prerequisites (Railway TCP)

- Expose TCP port `2222` (or match `PORT` / `SSH_PORT`) via Railway TCP Proxy.
- Configure `SSH_HOST_KEY_PEM` (or mount a persistent key via `SSH_HOST_KEY_PATH`) so the SSH host fingerprint remains stable across deploys.
- Keep `SSH_DEV_EPHEMERAL_HOST_KEY=false`.
- Optionally set `SSH_ASSISTANT_ENABLED=true` and `SSH_ASSISTANT_API_KEY` if integrating with the Next.js assistant API.

## Known Limitations

- `go test -race` requires a C compiler (`gcc`) and CGO; on Windows hosts without `gcc`, run race tests in a Linux container.
- Live authenticated Next.js assistant integration must be verified separately against the deployed backend with a valid `SSH_ASSISTANT_API_KEY`.
