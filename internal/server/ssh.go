package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync/atomic"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/activeterm"
	wishbt "charm.land/wish/v2/bubbletea"
	"charm.land/wish/v2/logging"
	"github.com/charmbracelet/keygen"
	"github.com/ravirraj/tui-portfolio/internal/config"
	"github.com/ravirraj/tui-portfolio/internal/portfolio"
	"github.com/ravirraj/tui-portfolio/internal/tui"
)

// Server wraps the Wish SSH server with connection limiting and lifecycle state.
type Server struct {
	sshServer  *ssh.Server
	cfg        config.Config
	logger     *slog.Logger
	activeConn atomic.Int64
	sessionSeq atomic.Uint64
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

	hostKeyOpt, err := hostKeyOption(cfg, logger)
	if err != nil {
		return nil, err
	}

	opts := []ssh.Option{
		wish.WithAddress(cfg.Address()),
		hostKeyOpt,
		wish.WithVersion("SSH-2.0-ravirraj-portfolio"),
		wish.WithMiddleware(
			wishbt.Middleware(s.teaHandler(data)),
			activeterm.Middleware(),
			rejectCommandsMiddleware(),
			logging.Middleware(),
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
		"session": ssh.DefaultSessionHandler,
	}
	sshSrv.RequestHandlers = map[string]ssh.RequestHandler{}
	sshSrv.SubsystemHandlers = map[string]ssh.SubsystemHandler{}

	s.sshServer = sshSrv
	return s, nil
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

func (s *Server) teaHandler(data portfolio.Portfolio) wishbt.Handler {
	return func(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
		pty, _, _ := sess.Pty()
		id := fmt.Sprintf("sess-%d", s.sessionSeq.Add(1))
		remote := ""
		if sess.RemoteAddr() != nil {
			remote = sess.RemoteAddr().String()
		}

		m := tui.NewModel(data, tui.SessionInfo{
			SessionID:  id,
			RemoteAddr: remote,
			Width:      pty.Window.Width,
			Height:     pty.Window.Height,
		})
		return m, nil
	}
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

func hostKeyOption(cfg config.Config, logger *slog.Logger) (ssh.Option, error) {
	if cfg.HostKeyPEM != "" {
		return wish.WithHostKeyPEM([]byte(cfg.HostKeyPEM)), nil
	}
	if cfg.HostKeyPath != "" {
		return wish.WithHostKeyPath(cfg.HostKeyPath), nil
	}
	if cfg.DevEphemeralKey {
		kp, err := keygen.New("", keygen.WithKeyType(keygen.Ed25519))
		if err != nil {
			return nil, fmt.Errorf("generate ephemeral dev host key: %w", err)
		}
		logger.Warn("using ephemeral in-memory SSH host key (development mode only)")
		return wish.WithHostKeyPEM(kp.RawPrivateKey()), nil
	}
	return nil, errors.New("no SSH host key configured")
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
			l.logger.Warn("connection limit reached, rejecting client", "remote", conn.RemoteAddr(), "limit", l.max)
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
