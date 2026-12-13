# Configuration Reference

The server reads configuration from environment variables (and `.env` in local development via `internal/config`).

## Environment Variables

| Variable | Default | Description |
| --- | --- | --- |
| `SSH_HOST` | `0.0.0.0` | Listen address |
| `SSH_PORT` / `PORT` | `2222` | Listen port (`PORT` is used as a fallback for container platforms) |
| `SSH_HOST_KEY_PEM` | `""` | Persistent SSH private key PEM (supports literal newlines or `\n`) |
| `SSH_HOST_KEY_PATH` | `""` | Path to a persistent SSH private key file |
| `SSH_DEV_EPHEMERAL_HOST_KEY` | `false` | Dev-only ephemeral in-memory key (rejected if no key is configured) |
| `SSH_MAX_CONNECTIONS` | `10` | Maximum concurrent TCP connections (`1`–`1000`) |
| `SSH_MAX_SESSIONS` | `10` | Maximum concurrent SSH sessions/channels (`1`–`1000`) |
| `SSH_HANDSHAKE_TIMEOUT` | `10s` | SSH handshake timeout (`1s`–`60s`) |
| `SSH_IDLE_TIMEOUT` | `5m` | Session idle timeout |
| `SSH_MAX_SESSION_DURATION` | `30m` | Maximum session lifetime |
| `SSH_ASSISTANT_ENABLED` | `false` | Enable the Ask AI section (disabled by default) |
| `SSH_ASSISTANT_API_URL` | `https://ravirraj.dev/api/assistant/chat` | HTTPS assistant endpoint |
| `SSH_ASSISTANT_API_KEY` | `""` | Bearer secret matching backend `ASSISTANT_SSH_API_KEYS` |
| `SSH_ASSISTANT_TIMEOUT` | `45s` | Assistant HTTP request timeout (`1s`–`60s`) |
| `SSH_ASSISTANT_ALLOW_LOCALHOST` | `false` | Allow `http://localhost` for local development only |

## Host Keys

- **Local quick start**: Set `SSH_DEV_EPHEMERAL_HOST_KEY=true`. The server generates an in-memory key on startup; the fingerprint changes on every restart.
- **Persistent local key**: Generate an Ed25519 key outside the repository (`ssh-keygen -t ed25519 -N "" -f ~/.ssh/tui_portfolio_dev_ed25519`) and point `SSH_HOST_KEY_PATH` at it.
- **Production**: Never enable `SSH_DEV_EPHEMERAL_HOST_KEY=true`. Provide a persistent key via `SSH_HOST_KEY_PEM` or `SSH_HOST_KEY_PATH`.

## Recommended Resource Profiles

- **Standard Hosting (`512 MiB` / `1 vCPU`)**: Default settings (`SSH_MAX_CONNECTIONS=10`, `SSH_MAX_SESSIONS=10`, `GOMEMLIMIT=400MiB`).
- **Constrained Hosting (`256 MiB` / `0.5–1 vCPU`)**: `SSH_MAX_CONNECTIONS=6`, `SSH_MAX_SESSIONS=6`, `GOMEMLIMIT=200MiB`, `GOGC=100`.
