# Deployment & Security

## Production Docker

The `Dockerfile` uses a two-stage build:

- **Build stage**: `golang:1.27.5-alpine` (`CGO_ENABLED=0`, `-trimpath -ldflags="-s -w"`).
- **Runtime stage**: `gcr.io/distroless/static-debian12:nonroot` (`USER nonroot:nonroot`, no shell, includes CA certificates for HTTPS assistant calls).

### Build & Run

```bash
docker build -t tui-portfolio:latest .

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

## Railway TCP Deployment

- Expose TCP port `2222` (or match `PORT` / `SSH_PORT`) via Railway TCP Proxy.
- Configure `SSH_HOST_KEY_PEM` (or mount a persistent key via `SSH_HOST_KEY_PATH`) so the SSH host fingerprint remains stable across deploys.
- Keep `SSH_DEV_EPHEMERAL_HOST_KEY=false`.
- Optionally set `SSH_ASSISTANT_ENABLED=true` and `SSH_ASSISTANT_API_KEY` to connect to the Next.js assistant API.

## Security Boundaries

- **Read-only TUI only**: Command execution (`exec`), SCP/SFTP, subsystems, local/reverse port forwarding, and non-PTY sessions are rejected.
- **Dormant channel protection**: Open `"session"` channels are bounded by `SSH_MAX_SESSIONS` at channel-open time.
- **Environment & PTY sanitization**: Only allowlisted environment variables (`COLORTERM`, `NO_COLOR`, `CLICOLOR`, `CLICOLOR_FORCE`, `LANG`, `LC_ALL`) are forwarded; PTY dimensions are clamped (`400x120`); terminal escape sequences are stripped from streamed assistant output.
- **Assistant isolation**: HTTPS is enforced in production, HTTP redirects are blocked (`http.ErrUseLastResponse`), automatic retries are disabled, request/SSE payload sizes are bounded, and local per-session/service admission limits are enforced.
