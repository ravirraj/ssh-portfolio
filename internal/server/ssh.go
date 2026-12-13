package server

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"runtime"
	"strings"
	"sync/atomic"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	wishbt "charm.land/wish/v2/bubbletea"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/keygen"
	"github.com/ravirraj/tui-portfolio/internal/arcade"
	"github.com/ravirraj/tui-portfolio/internal/assistant"
	"github.com/ravirraj/tui-portfolio/internal/config"
	"github.com/ravirraj/tui-portfolio/internal/portfolio"
	"github.com/ravirraj/tui-portfolio/internal/tui"
	"github.com/ravirraj/tui-portfolio/internal/ui"
	gossh "golang.org/x/crypto/ssh"
)

const (
	maxTermWidth  = 400
	maxTermHeight = 120
	maxTermName   = 64
)

// Server wraps the Wish SSH server with connection/session limiting and lifecycle state.
type Server struct {
	sshServer      *ssh.Server
	cfg            config.Config
	logger         *slog.Logger
	fingerprint    string
	activeConn     atomic.Int64
	activeSessions atomic.Int64
	activeChannels atomic.Int64
	sessionSeq     atomic.Uint64
}

// New constructs a hardened, read-only Wish SSH server for the portfolio.
func New(cfg config.Config, data portfolio.Portfolio, logger *slog.Logger) (*Server, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	if err := data.Validate(); err != nil {
		return nil, fmt.Errorf("invalid portfolio data: %w", err)
	}
	if logger == nil {
		logger = slog.Default()
	}

	s := &Server{
		cfg:    cfg,
		logger: logger,
	}
	searchIdx := tui.NewSearchIndex(data)
	gameLimiter := arcade.NewLimiter(arcade.DefaultMaxActiveGames)

	var assistantClient *assistant.Client
	if cfg.AssistantEnabled {
		c, err := assistant.NewClient(assistant.ClientConfig{
			APIURL:         cfg.AssistantAPIURL,
			APIKey:         cfg.AssistantAPIKey,
			Timeout:        cfg.AssistantTimeout,
			AllowLocalhost: cfg.AssistantAllowLocalhost,
		})
		if err != nil {
			return nil, fmt.Errorf("create assistant client: %w", err)
		}
		assistantClient = c
	}

	hostKeyOpt, fingerprint, err := resolveHostKey(cfg, logger)
	if err != nil {
		return nil, err
	}
	s.fingerprint = fingerprint

	opts := []ssh.Option{
		wish.WithAddress(cfg.Address()),
		hostKeyOpt,
		wish.WithVersion("SSH-2.0-ravirraj-portfolio"),
		wish.WithMiddleware(
			wishbt.MiddlewareWithProgramHandler(s.programHandler(data, searchIdx, assistantClient, gameLimiter)),
			s.sessionLimitMiddleware(),
			requirePTYMiddleware(),
			rejectCommandsMiddleware(),
		),
	}

	if cfg.IdleTimeout > 0 {
		opts = append(opts, wish.WithIdleTimeout(cfg.IdleTimeout))
	}
	if cfg.MaxSessionDuration > 0 {
		opts = append(opts, wish.WithMaxTimeout(cfg.MaxSessionDuration))
	}

	sshSrv, err := wish.NewServer(opts...)
	if err != nil {
		return nil, fmt.Errorf("create wish server: %w", err)
	}

	// Harden SSH surface: read-only TUI only; no forwarding, no subsystems, no arbitrary channels.
	sshSrv.HandshakeTimeout = cfg.HandshakeTimeout
	sshSrv.LocalPortForwardingCallback = func(_ ssh.Context, _ string, _ uint32) bool {
		return false
	}
	sshSrv.ReversePortForwardingCallback = func(_ ssh.Context, _ string, _ uint32) bool {
		return false
	}
	sshSrv.ChannelHandlers = map[string]ssh.ChannelHandler{
		"session": s.sessionChannelHandler(),
	}
	sshSrv.RequestHandlers = map[string]ssh.RequestHandler{}
	sshSrv.SubsystemHandlers = map[string]ssh.SubsystemHandler{}

	s.sshServer = sshSrv
	return s, nil
}

// HostKeyFingerprint returns the SHA-256 fingerprint of the configured SSH host key.
func (s *Server) HostKeyFingerprint() string {
	return s.fingerprint
}

// Serve listens on cfg.Address() and serves SSH connections until ctx is cancelled or an error occurs.
func (s *Server) Serve(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.cfg.Address())
	if err != nil {
		return fmt.Errorf("listen %s: %w", s.cfg.Address(), err)
	}
	return s.ServeListener(ctx, ln)
}

// ServeListener serves SSH connections on the provided listener until ctx is cancelled.
func (s *Server) ServeListener(ctx context.Context, ln net.Listener) error {
	limited := &limitedListener{
		Listener: ln,
		max:      int64(s.cfg.MaxConnections),
		active:   &s.activeConn,
		logger:   s.logger,
	}

	errCh := make(chan error, 1)
	go func() {
		err := s.sshServer.Serve(limited)
		if errors.Is(err, ssh.ErrServerClosed) {
			errCh <- nil
			return
		}
		errCh <- err
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.cfg.HandshakeTimeout)
		defer cancel()
		if err := s.sshServer.Shutdown(shutdownCtx); err != nil {
			_ = s.sshServer.Close()
			return fmt.Errorf("shutdown ssh server: %w", err)
		}
		return <-errCh
	}
}

// ActiveConnections returns the number of currently open TCP connections.
func (s *Server) ActiveConnections() int64 {
	return s.activeConn.Load()
}

// ActiveSessions returns the number of currently active interactive SSH sessions.
func (s *Server) ActiveSessions() int64 {
	return s.activeSessions.Load()
}

func (s *Server) programHandler(data portfolio.Portfolio, idx tui.SearchIndex, assistantClient *assistant.Client, gameLimiter *arcade.Limiter) wishbt.ProgramHandler {
	return func(sess ssh.Session) *tea.Program {
		if len(sess.Command()) > 0 {
			return nil
		}
		pty, _, ok := sess.Pty()
		if !ok {
			return nil
		}
		seq := s.sessionSeq.Add(1)

		var assistantSessionID string
		if assistantClient != nil {
			id, err := assistant.GenerateSessionID()
			if err == nil {
				assistantSessionID = id
				context.AfterFunc(sess.Context(), func() {
					assistantClient.ReleaseSession(id)
				})
			}
		}

		arcadeGuard := arcade.NewSessionGuard(gameLimiter)
		context.AfterFunc(sess.Context(), arcadeGuard.Release)

		w, h := clampPTYDimensions(pty.Window.Width, pty.Window.Height)
		m := tui.NewModelWithIndex(data, idx, tui.SessionInfo{
			Width:              w,
			Height:             h,
			AssistantClient:    assistantClient,
			AssistantSessionID: assistantSessionID,
			SessionCtx:         sess.Context(),
			ArcadeGuard:        arcadeGuard,
			ArcadeSeed:         int64(seq) * 7919,
		})

		opts := wishbt.MakeOptions(sess)

		envs := filterClientEnv(sess.Environ())
		if termName := sanitizeTerm(pty.Term); termName != "" {
			envs = append(envs, "TERM="+termName)
		}
		profile := colorprofile.Env(envs)
		if profile == colorprofile.NoTTY {
			profile = colorprofile.ASCII
		}
		opts = append(opts,
			tea.WithEnvironment(envs),
			tea.WithWindowSize(w, h),
			tea.WithColorProfile(profile),
		)

		// On Windows hosts, Bubble Tea's renderer sets mapNl=false while charm.land/ssh's
		// EmulatedPty writer translates bare '\n' to "\r\n" (ONLCR). Convert bare '\n'
		// (not preceded by '\r') to CSI B (cursor down 1, preserving column) so cursor
		// tracking stays in sync with the client terminal.
		if runtime.GOOS == "windows" && sess.EmulatedPty() {
			opts = append(opts, tea.WithOutput(&lfSafeWriter{w: sess}))
		}

		return tea.NewProgram(m, opts...)
	}
}

func clampPTYDimensions(w, h int) (int, int) {
	if w <= 0 {
		w = 80
	} else if w > maxTermWidth {
		w = maxTermWidth
	}
	if h <= 0 {
		h = 24
	} else if h > maxTermHeight {
		h = maxTermHeight
	}
	return w, h
}

func sanitizeTerm(term string) string {
	clean := ui.SanitizeText(strings.TrimSpace(term))
	if len(clean) > maxTermName {
		clean = clean[:maxTermName]
	}
	return clean
}

func filterClientEnv(raw []string) []string {
	allowed := map[string]bool{
		"COLORTERM":      true,
		"NO_COLOR":       true,
		"CLICOLOR":       true,
		"CLICOLOR_FORCE": true,
		"LANG":           true,
		"LC_ALL":         true,
	}
	var out []string
	for _, kv := range raw {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || !allowed[k] {
			continue
		}
		out = append(out, k+"="+ui.SanitizeText(v))
	}
	return out
}

type lfSafeWriter struct {
	w      io.Writer
	lastCR bool
}

func (l *lfSafeWriter) Write(p []byte) (int, error) {
	if !bytes.ContainsRune(p, '\n') {
		if len(p) > 0 {
			l.lastCR = p[len(p)-1] == '\r'
		}
		return l.w.Write(p)
	}

	out := make([]byte, 0, len(p)+16)
	for _, b := range p {
		if b == '\n' && !l.lastCR {
			out = append(out, '\x1b', '[', 'B')
		} else {
			out = append(out, b)
		}
		l.lastCR = b == '\r'
	}
	if _, err := l.w.Write(out); err != nil {
		return 0, err
	}
	return len(p), nil
}

func rejectCommandsMiddleware() wish.Middleware {
	return func(next ssh.Handler) ssh.Handler {
		return func(sess ssh.Session) {
			if len(sess.Command()) > 0 {
				_, _ = fmt.Fprintln(sess.Stderr(), "Command execution is disabled. Connect without a command to open the interactive portfolio.")
				_ = sess.Exit(1)
				return
			}
			next(sess)
		}
	}
}

func requirePTYMiddleware() wish.Middleware {
	return func(next ssh.Handler) ssh.Handler {
		return func(sess ssh.Session) {
			if _, _, ok := sess.Pty(); !ok {
				_, _ = fmt.Fprintln(sess.Stderr(), "Interactive terminal (PTY) required. Reconnect with ssh -t to open the portfolio.")
				_ = sess.Exit(1)
				return
			}
			next(sess)
		}
	}
}

func (s *Server) sessionChannelHandler() ssh.ChannelHandler {
	return func(srv *ssh.Server, conn *gossh.ServerConn, newChan gossh.NewChannel, ctx ssh.Context) {
		cur := s.activeChannels.Add(1)
		if cur > int64(s.cfg.MaxSessions) {
			s.activeChannels.Add(-1)
			s.logger.Warn("session channel limit reached, rejecting channel", "limit", s.cfg.MaxSessions)
			_ = newChan.Reject(gossh.ResourceShortage, "server is at session capacity")
			return
		}
		defer s.activeChannels.Add(-1)
		ssh.DefaultSessionHandler(srv, conn, newChan, ctx)
	}
}

func (s *Server) sessionLimitMiddleware() wish.Middleware {
	return func(next ssh.Handler) ssh.Handler {
		return func(sess ssh.Session) {
			cur := s.activeSessions.Add(1)
			if cur > int64(s.cfg.MaxSessions) {
				s.activeSessions.Add(-1)
				s.logger.Warn("session limit reached, rejecting session", "limit", s.cfg.MaxSessions)
				_, _ = fmt.Fprintln(sess.Stderr(), "Server is at session capacity. Please try again shortly.")
				_ = sess.Exit(1)
				return
			}
			defer s.activeSessions.Add(-1)
			next(sess)
		}
	}
}

func resolveHostKey(cfg config.Config, logger *slog.Logger) (ssh.Option, string, error) {
	var pemBytes []byte

	switch {
	case cfg.HostKeyPEM != "":
		normalized := strings.ReplaceAll(cfg.HostKeyPEM, `\n`, "\n")
		pemBytes = []byte(normalized)
	case cfg.HostKeyPath != "":
		b, err := os.ReadFile(cfg.HostKeyPath)
		if err != nil {
			return nil, "", fmt.Errorf("read SSH host key file: %w", err)
		}
		pemBytes = b
	case cfg.DevEphemeralKey:
		kp, err := keygen.New("", keygen.WithKeyType(keygen.Ed25519))
		if err != nil {
			return nil, "", fmt.Errorf("generate ephemeral dev host key: %w", err)
		}
		logger.Warn("using ephemeral in-memory SSH host key (development mode only)")
		pemBytes = kp.RawPrivateKey()
	default:
		return nil, "", errors.New("no SSH host key configured")
	}

	signer, err := gossh.ParsePrivateKey(pemBytes)
	if err != nil {
		return nil, "", errors.New("invalid SSH host private key")
	}

	return wish.WithHostKeyPEM(pemBytes), gossh.FingerprintSHA256(signer.PublicKey()), nil
}

type limitedListener struct {
	net.Listener
	max    int64
	active *atomic.Int64
	logger *slog.Logger
}

func (l *limitedListener) Accept() (net.Conn, error) {
	for {
		conn, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		cur := l.active.Add(1)
		if cur > l.max {
			l.active.Add(-1)
			l.logger.Warn("connection limit reached, rejecting client", "limit", l.max)
			_ = conn.Close()
			continue
		}
		return &trackedConn{Conn: conn, active: l.active}, nil
	}
}

type trackedConn struct {
	net.Conn
	active *atomic.Int64
	closed atomic.Bool
}

func (c *trackedConn) Close() error {
	err := c.Conn.Close()
	if c.closed.CompareAndSwap(false, true) {
		c.active.Add(-1)
	}
	return err
}
