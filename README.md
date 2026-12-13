<img src="docs/assets/banner.svg" alt="ravirraj. interactive SSH portfolio" width="100%">

An interactive developer portfolio you explore over SSH — no browser required. Connect from any terminal to browse projects, search my work, ask an AI assistant questions, or discover a hidden arcade game.

![Go 1.27](https://img.shields.io/badge/Go-1.27-E1DFD5?style=flat-square&labelColor=1C1C1B)
![Wish v2](https://img.shields.io/badge/Wish-v2-A6B99A?style=flat-square&labelColor=1C1C1B)
![Bubble Tea v2](https://img.shields.io/badge/Bubble_Tea-v2-E1DFD5?style=flat-square&labelColor=1C1C1B)

## Try it yourself

```bash
ssh -p 29675 ssh.ravirraj.dev
```

On your first connection, your SSH client will ask you to verify the server's public host-key fingerprint. Confirm it matches:

```text
SHA256:JxJR5gPd42X44ohBq1LHiM/2VM76q+rkdAIVmfEdaXI
```

<img src="docs/assets/demo.gif" alt="Local TUI walkthrough navigating the portfolio, searching, and demonstrating Ask AI streaming" width="100%">

<sub>Captured locally at `100×30` TrueColor; the Ask AI stream in this walkthrough uses a local mock backend.</sub>

## What you can do inside

Use `j`/`k` or arrow keys to move through sections, `Enter` to open a pane or expand a project, `/` to search across projects and pull requests, `:` for commands, and `?` for keyboard shortcuts.

| Overview & Navigation | Project Deep-Dives |
| --- | --- |
| <img src="docs/assets/screenshot-overview.png" alt="Overview screen showing bio, metrics, and section index" width="100%"> | <img src="docs/assets/screenshot-projects.png" alt="Expanded EchoID project view with metrics and problem statement" width="100%"> |
| Browse bio, interests, open-source PRs, stack, résumé, and links. | Expand projects like EchoID, InkRush, and Terminal Chat inline. |

| Instant Search (`/`) | Streaming Ask AI (`07 Ask AI`) |
| --- | --- |
| <img src="docs/assets/screenshot-search.png" alt="Live search overlay filtering projects and PRs" width="100%"> | <img src="docs/assets/screenshot-assistant.png" alt="Ask AI streaming an answer with source citations" width="100%"> |
| Filter projects, stack items, and PRs as you type. | Ask questions about my work with live SSE streaming and citations. |

There is also a hidden **Asteroid Field** arcade built into the terminal — rendered with Unicode Braille characters at 15 FPS.

<img src="docs/assets/screenshot-arcade.png" alt="Hidden Asteroid Field arcade rendered with Unicode Braille dots" width="100%">

## Why I built it

Most developer portfolios are static web pages. Since I spend much of my time in the terminal building Go backends and CLI tools, I wanted a portfolio that lives in the same environment — and doubles as a real networked systems project. Turning it into an SSH server meant solving real constraints around concurrent sessions, terminal resizing, input sanitization, and memory limits.

## How it works

<img src="docs/assets/architecture.svg" alt="Architecture from SSH client through Wish server, per-session Bubble Tea TUI, and external portfolio API" width="100%">

1. **SSH transport**: A hardened [Wish](https://charm.land/wish/v2) server accepts SSH connections, enforces connection and session limits, requires an interactive terminal (PTY), and blocks shell commands, file transfers, and port forwarding.
2. **Per-session TUI**: Each visitor gets an isolated [Bubble Tea v2](https://charm.land/bubbletea/v2) app styled with [Lip Gloss v2](https://charm.land/lipgloss/v2). Layouts adapt to terminal width, and cell-diff rendering updates only what changed on screen.
3. **Streaming AI**: No database or model runs in this container. When enabled, Ask AI streams answers over HTTPS from my [ravirraj.dev](https://ravirraj.dev) backend and strips terminal escape sequences before rendering.
4. **Braille arcade**: A deterministic 15 FPS game engine renders to Unicode Braille characters (with an ASCII fallback) and caps active games server-wide to keep resource usage predictable.

## Selected engineering highlights

- **Isolated sessions**: Connections, open channels, idle timeouts, and session lifetimes are bounded per server so one visitor cannot starve another.
- **Read-only security boundary**: Only safe terminal environment variables pass through, and terminal dimensions are clamped before rendering.
- **Lightweight container**: Ships as a single static Go binary in a non-root distroless image.
- **Measured footprint**: Tested in a `1 vCPU / 512 MiB` Linux container prior to deployment — `10.72 MiB` idle, `20.98 MiB` at 10 concurrent visitors, `15.11 MiB` (`9.10%` CPU) with 3 active arcade games, and `56,695 ns/op` per arcade step/render.
- **Network latency**: Public connections route through Railway's TCP proxy, so keystroke round-trip latency depends on geographic distance, ISP routing, and Railway TCP proxy routing.

## Local development

Requires Go `1.27.5+` and an `ssh` client.

```bash
cp .env.example .env
go run ./cmd/portfolio
```

In another terminal, connect locally:

```bash
ssh -p 2222 localhost
```

`.env.example` enables `SSH_DEV_EPHEMERAL_HOST_KEY=true` for quick local testing (the host fingerprint changes on every restart). For a persistent local key, generate an Ed25519 key outside the repository and set `SSH_HOST_KEY_PATH`.

## Further technical documentation

- [Configuration reference](docs/configuration.md) — Environment variables, host-key modes, and container resource profiles.
- [Deployment & security](docs/deployment.md) — Docker build/run commands, Railway TCP setup, and security boundaries.
- [Testing & benchmarks](docs/benchmarks.md) — Test commands, container measurements, microbenchmarks, and known limitations.
