# syntax=docker/dockerfile:1

FROM golang:1.27.5-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/portfolio ./cmd/portfolio

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /out/portfolio /portfolio

USER nonroot:nonroot
EXPOSE 2222

ENTRYPOINT ["/portfolio"]
