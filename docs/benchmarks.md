# Testing & Benchmarks

## Running Checks Locally

```bash
go fmt ./...
go vet ./...
go test -count=1 ./...
CGO_ENABLED=1 go test -race -count=1 ./...   # on Linux/macOS with gcc
go test -bench=. -benchmem -run=^$ ./internal/arcade
```

## Measured Linux Container Performance

Measured in a `1 vCPU`, `512 MiB` Linux container (`tui-portfolio:phase7`) prior to deployment:

| Scenario | CPU | Container Memory | Notes |
| --- | --- | --- | --- |
| Idle (0 visitors) | `0.00%` | `10.72 MiB` | `3.49 MiB` on a `256 MiB` limit |
| 10 simultaneous portfolio visitors | — | `20.98 MiB` | Isolated Bubble Tea sessions |
| 3 simultaneous active arcade games (15 FPS) | `9.10%` | `15.11 MiB` | `~28.8 KB/s` combined SSH output |
| 100 connect/disconnect cycles | — | `11.30 MiB` post-test | Completed in `3.241s`; zero leaked goroutines (`5 -> 5`) or sessions |

### Arcade Microbenchmark

- `BenchmarkEngineStepAndRender` (Linux): `56,695 ns/op`, `21,375 B/op`, `207 allocs/op`

## Known Limitations

- **Network latency**: Public SSH connections route through Railway's TCP proxy, so round-trip keystroke latency depends on geographic distance, ISP routing, and Railway TCP proxy routing.
- **Race detector on Windows**: `go test -race` requires a C compiler (`gcc`) and CGO; on Windows hosts without `gcc`, run race tests inside a Linux container.
- **Assistant integration**: Live authenticated Next.js assistant calls must be verified separately against a running backend with a valid `SSH_ASSISTANT_API_KEY`.
