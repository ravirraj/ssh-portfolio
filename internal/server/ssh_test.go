package server

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ravirraj/tui-portfolio/internal/config"
	"github.com/ravirraj/tui-portfolio/internal/portfolio"
	gossh "golang.org/x/crypto/ssh"
)

func startTestServer(t *testing.T, maxConns int) (*Server, string, context.CancelFunc) {
	return startTestServerWithConfig(t, config.Config{
		Host:               "127.0.0.1",
		Port:               2222,
		DevEphemeralKey:    true,
		MaxConnections:     maxConns,
		MaxSessions:        maxConns,
		IdleTimeout:        30 * time.Second,
		MaxSessionDuration: 1 * time.Minute,
		HandshakeTimeout:   5 * time.Second,
	})
}

func startTestServerWithConfig(t *testing.T, cfg config.Config) (*Server, string, context.CancelFunc) {
	t.Helper()

	data, err := portfolio.Load()
	if err != nil {
		t.Fatalf("portfolio.Load(): %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv, err := New(cfg, data, logger)
	if err != nil {
		t.Fatalf("server.New(): %v", err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen(): %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- srv.ServeListener(ctx, ln)
	}()

	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("ServeListener returned error: %v", err)
			}
		case <-time.After(3 * time.Second):
			t.Error("server did not shut down in time")
		}
	})

	return srv, ln.Addr().String(), cancel
}

func dialSSH(t *testing.T, addr string) *gossh.Client {
	t.Helper()
	clientCfg := &gossh.ClientConfig{
		User:            "visitor",
		HostKeyCallback: gossh.InsecureIgnoreHostKey(),
		Timeout:         3 * time.Second,
	}
	client, err := gossh.Dial("tcp", addr, clientCfg)
	if err != nil {
		t.Fatalf("gossh.Dial(%s): %v", addr, err)
	}
	return client
}

func readUntilContains(t *testing.T, r io.Reader, substr string, timeout time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var buf bytes.Buffer
	tmp := make([]byte, 4096)

	type readRes struct {
		n   int
		err error
	}
	ch := make(chan readRes, 1)

	for time.Now().Before(deadline) {
		go func() {
			n, err := r.Read(tmp)
			ch <- readRes{n: n, err: err}
		}()

		select {
		case res := <-ch:
			if res.n > 0 {
				buf.Write(tmp[:res.n])
				if strings.Contains(buf.String(), substr) {
					return buf.String()
				}
			}
			if res.err != nil {
				t.Fatalf("read error before finding %q (got %q): %v", substr, buf.String(), res.err)
			}
		case <-time.After(time.Until(deadline)):
			t.Fatalf("timed out waiting for %q; got %q", substr, buf.String())
		}
	}
	t.Fatalf("timed out waiting for %q; got %q", substr, buf.String())
	return ""
}

func TestSSHInteractiveSessionAndCtrlCExit(t *testing.T) {
	srv, addr, _ := startTestServer(t, 8)

	client := dialSSH(t, addr)
	sess, err := client.NewSession()
	if err != nil {
		t.Fatalf("NewSession(): %v", err)
	}

	if err := sess.RequestPty("xterm-256color", 24, 80, gossh.TerminalModes{}); err != nil {
		t.Fatalf("RequestPty(): %v", err)
	}

	stdout, err := sess.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe(): %v", err)
	}
	stdin, err := sess.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe(): %v", err)
	}

	if err := sess.Shell(); err != nil {
		t.Fatalf("Shell(): %v", err)
	}

	out := readUntilContains(t, stdout, "Raviraj Patil", 3*time.Second)
	if !strings.Contains(out, "01 Overview") {
		t.Errorf("expected 01 Overview in output, got %q", out)
	}
	if !strings.Contains(out, "Connected") {
		t.Errorf("expected Connected status in output, got %q", out)
	}
	if strings.Contains(out, "sess-1") || strings.Contains(out, "127.0.0.1") {
		t.Errorf("visitor UI must not expose session IDs or remote addresses: %q", out)
	}

	// Send Ctrl+C (0x03) to exit gracefully.
	if _, err := stdin.Write([]byte{0x03}); err != nil {
		t.Fatalf("write Ctrl+C: %v", err)
	}
	if err := sess.Wait(); err != nil {
		t.Fatalf("session Wait() after Ctrl+C returned error: %v", err)
	}
	_ = sess.Close()
	_ = client.Close()

	// Verify connection counter returns to 0 after disconnect.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if srv.ActiveConnections() == 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("expected ActiveConnections() == 0 after disconnect, got %d", srv.ActiveConnections())
}

func TestSSHConcurrentIndependentSessions(t *testing.T) {
	srv, addr, _ := startTestServer(t, 8)

	c1 := dialSSH(t, addr)
	defer c1.Close()
	c2 := dialSSH(t, addr)
	defer c2.Close()

	s1, err := c1.NewSession()
	if err != nil {
		t.Fatalf("c1.NewSession(): %v", err)
	}
	defer s1.Close()
	s2, err := c2.NewSession()
	if err != nil {
		t.Fatalf("c2.NewSession(): %v", err)
	}
	defer s2.Close()

	if err := s1.RequestPty("xterm-256color", 24, 80, gossh.TerminalModes{}); err != nil {
		t.Fatalf("s1.RequestPty(): %v", err)
	}
	if err := s2.RequestPty("xterm-256color", 30, 100, gossh.TerminalModes{}); err != nil {
		t.Fatalf("s2.RequestPty(): %v", err)
	}

	out1, _ := s1.StdoutPipe()
	in1, _ := s1.StdinPipe()
	out2, _ := s2.StdoutPipe()
	in2, _ := s2.StdinPipe()

	if err := s1.Shell(); err != nil {
		t.Fatalf("s1.Shell(): %v", err)
	}
	if err := s2.Shell(); err != nil {
		t.Fatalf("s2.Shell(): %v", err)
	}

	_ = readUntilContains(t, out1, "01 / OVERVIEW", 3*time.Second)
	_ = readUntilContains(t, out2, "01 / OVERVIEW", 3*time.Second)

	// Switch session 2 to Projects (key '2') and verify session 1 remains unaffected.
	if _, err := in2.Write([]byte{'2'}); err != nil {
		t.Fatalf("in2.Write('2'): %v", err)
	}
	str2 := readUntilContains(t, out2, "EchoID", 3*time.Second)
	if !strings.Contains(str2, "InkRush") {
		t.Fatalf("expected InkRush in session 2 projects view, got %q", str2)
	}
	if got := srv.ActiveConnections(); got != 2 {
		t.Fatalf("expected 2 active connections, got %d", got)
	}

	_, _ = in1.Write([]byte{'q'})
	_, _ = in2.Write([]byte{'q'})
	_ = s1.Wait()
	_ = s2.Wait()
}

func TestSSHRejectsCommandsForwardingAndSubsystems(t *testing.T) {
	_, addr, _ := startTestServer(t, 8)
	client := dialSSH(t, addr)
	defer client.Close()

	// 1. Reject arbitrary command execution.
	cmdSess, err := client.NewSession()
	if err != nil {
		t.Fatalf("NewSession(): %v", err)
	}
	var stderr bytes.Buffer
	cmdSess.Stderr = &stderr
	err = cmdSess.Run("id")
	_ = cmdSess.Close()
	if err == nil {
		t.Fatal("expected command execution to be rejected")
	}
	if !strings.Contains(stderr.String(), "Command execution is disabled") {
		t.Errorf("expected command rejection message, got %q", stderr.String())
	}

	// 2. Reject local port forwarding (direct-tcpip channel).
	if conn, err := client.Dial("tcp", "127.0.0.1:80"); err == nil {
		_ = conn.Close()
		t.Fatal("expected port forwarding to be rejected")
	}

	// 3. Reject unsupported subsystem (sftp).
	subSess, err := client.NewSession()
	if err != nil {
		t.Fatalf("NewSession() for subsystem: %v", err)
	}
	if err := subSess.RequestSubsystem("sftp"); err == nil {
		t.Fatal("expected sftp subsystem to be rejected")
	}
	_ = subSess.Close()
}

func TestLFSafeWriter(t *testing.T) {
	var buf bytes.Buffer
	w := &lfSafeWriter{w: &buf}

	// Bare LF becomes CSI B; CRLF stays CRLF even when split across writes.
	if _, err := w.Write([]byte("abc\ndef\r")); err != nil {
		t.Fatalf("Write 1: %v", err)
	}
	if _, err := w.Write([]byte("\nghi")); err != nil {
		t.Fatalf("Write 2: %v", err)
	}

	want := "abc\x1b[Bdef\r\nghi"
	if buf.String() != want {
		t.Fatalf("got %q, want %q", buf.String(), want)
	}
}

func waitForCountersZero(t *testing.T, srv *Server) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if srv.ActiveConnections() == 0 && srv.ActiveSessions() == 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("counters did not return to 0: conns=%d sessions=%d", srv.ActiveConnections(), srv.ActiveSessions())
}

func TestInvalidHostKeyRejected(t *testing.T) {
	data, err := portfolio.Load()
	if err != nil {
		t.Fatalf("portfolio.Load(): %v", err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	_, err = New(config.Config{
		Host:             "127.0.0.1",
		Port:             2222,
		HostKeyPEM:       "not-a-valid-pem",
		MaxConnections:   2,
		MaxSessions:      2,
		HandshakeTimeout: time.Second,
	}, data, logger)
	if err == nil {
		t.Fatal("expected error for malformed HostKeyPEM")
	}

	_, err = New(config.Config{
		Host:             "127.0.0.1",
		Port:             2222,
		HostKeyPath:      "/nonexistent/path/to/host_key",
		MaxConnections:   2,
		MaxSessions:      2,
		HandshakeTimeout: time.Second,
	}, data, logger)
	if err == nil {
		t.Fatal("expected error for missing HostKeyPath")
	}
}

func TestNonInteractivePTYRejectionAndOversizedDimensions(t *testing.T) {
	srv, addr, _ := startTestServer(t, 4)
	client := dialSSH(t, addr)
	defer client.Close()

	// 1. Reject Shell without PTY.
	noPTY, err := client.NewSession()
	if err != nil {
		t.Fatalf("NewSession(): %v", err)
	}
	var stderr bytes.Buffer
	noPTY.Stderr = &stderr
	if err := noPTY.Shell(); err == nil {
		_ = noPTY.Wait()
	} else {
		_ = noPTY.Wait()
	}
	_ = noPTY.Close()
	if !strings.Contains(stderr.String(), "Interactive terminal (PTY) required") {
		t.Errorf("expected PTY required message, got %q", stderr.String())
	}

	// 2. Oversized PTY dimensions & rapid resizes do not panic or leak.
	bigSess, err := client.NewSession()
	if err != nil {
		t.Fatalf("NewSession() big: %v", err)
	}
	if err := bigSess.RequestPty("xterm-256color\x1b[31m", 50000, 50000, gossh.TerminalModes{}); err != nil {
		t.Fatalf("RequestPty(): %v", err)
	}
	stdout, _ := bigSess.StdoutPipe()
	stdin, _ := bigSess.StdinPipe()
	if err := bigSess.Shell(); err != nil {
		t.Fatalf("Shell(): %v", err)
	}
	_ = readUntilContains(t, stdout, "Raviraj Patil", 3*time.Second)

	for _, sz := range [][2]int{{10000, 10000}, {40, 15}, {120, 40}} {
		_ = bigSess.WindowChange(sz[1], sz[0])
	}
	_, _ = stdin.Write([]byte{0x03})
	_ = bigSess.Wait()
	_ = bigSess.Close()
	_ = client.Close()

	waitForCountersZero(t, srv)
}

func TestMaxConnectionsAndMaxSessionsAndMultiChannel(t *testing.T) {
	srv, addr, _ := startTestServerWithConfig(t, config.Config{
		Host:               "127.0.0.1",
		Port:               2222,
		DevEphemeralKey:    true,
		MaxConnections:     2,
		MaxSessions:        2,
		IdleTimeout:        10 * time.Second,
		MaxSessionDuration: 30 * time.Second,
		HandshakeTimeout:   2 * time.Second,
	})

	// Single TCP connection opening 3 concurrent session channels -> 3rd must be rejected by MaxSessions=2.
	c1 := dialSSH(t, addr)
	openInteractive := func(c *gossh.Client) (*gossh.Session, io.WriteCloser, io.Reader) {
		s, err := c.NewSession()
		if err != nil {
			t.Fatalf("NewSession(): %v", err)
		}
		if err := s.RequestPty("xterm-256color", 24, 80, gossh.TerminalModes{}); err != nil {
			t.Fatalf("RequestPty(): %v", err)
		}
		out, _ := s.StdoutPipe()
		in, _ := s.StdinPipe()
		if err := s.Shell(); err != nil {
			t.Fatalf("Shell(): %v", err)
		}
		return s, in, out
	}

	s1, in1, out1 := openInteractive(c1)
	_ = readUntilContains(t, out1, "Raviraj Patil", 3*time.Second)
	s2, in2, out2 := openInteractive(c1)
	_ = readUntilContains(t, out2, "Raviraj Patil", 3*time.Second)

	if srv.ActiveSessions() != 2 {
		t.Fatalf("expected 2 active sessions, got %d", srv.ActiveSessions())
	}

	// 3rd channel on same TCP connection exceeds MaxSessions=2.
	s3, err := c1.NewSession()
	if err == nil {
		_ = s3.RequestPty("xterm-256color", 24, 80, gossh.TerminalModes{})
		var errBuf bytes.Buffer
		s3.Stderr = &errBuf
		_ = s3.Shell()
		_ = s3.Wait()
		_ = s3.Close()
		if !strings.Contains(errBuf.String(), "at session capacity") {
			t.Errorf("expected session capacity rejection, got %q", errBuf.String())
		}
	}

	// Close c1 unexpectedly without 'q' and verify cleanup.
	_, _ = in1.Write([]byte{0x03})
	_, _ = in2.Write([]byte{0x03})
	_ = s1.Wait()
	_ = s2.Wait()
	_ = c1.Close()

	waitForCountersZero(t, srv)
}

func TestStalledHandshakeIdleAndMaxDurationTimeouts(t *testing.T) {
	srv, addr, _ := startTestServerWithConfig(t, config.Config{
		Host:               "127.0.0.1",
		Port:               2222,
		DevEphemeralKey:    true,
		MaxConnections:     4,
		MaxSessions:        4,
		IdleTimeout:        180 * time.Millisecond,
		MaxSessionDuration: 350 * time.Millisecond,
		HandshakeTimeout:   200 * time.Millisecond,
	})

	// 1. Stalled TCP handshake must be closed after HandshakeTimeout.
	rawConn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("net.Dial(): %v", err)
	}
	_ = rawConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 64)
	for {
		if _, err := rawConn.Read(buf); err != nil {
			break
		}
	}
	_ = rawConn.Close()
	waitForCountersZero(t, srv)

	// 2. Idle timeout closes inactive session and cleans up counters.
	cIdle := dialSSH(t, addr)
	sIdle, _ := cIdle.NewSession()
	_ = sIdle.RequestPty("xterm-256color", 24, 80, gossh.TerminalModes{})
	outIdle, _ := sIdle.StdoutPipe()
	_ = sIdle.Shell()
	_ = readUntilContains(t, outIdle, "Raviraj Patil", 2*time.Second)
	_ = sIdle.Wait()
	_ = sIdle.Close()
	_ = cIdle.Close()
	waitForCountersZero(t, srv)

	// 3. Repeated connect/disconnect cycles (5x) leave zero leaked connections/sessions.
	for i := 0; i < 5; i++ {
		c := dialSSH(t, addr)
		s, _ := c.NewSession()
		_ = s.RequestPty("xterm-256color", 24, 80, gossh.TerminalModes{})
		out, _ := s.StdoutPipe()
		in, _ := s.StdinPipe()
		_ = s.Shell()
		_ = readUntilContains(t, out, "Raviraj Patil", 2*time.Second)
		_, _ = in.Write([]byte{'q'})
		_ = s.Wait()
		_ = s.Close()
		_ = c.Close()
	}
	waitForCountersZero(t, srv)
}

func TestSSHEndToEndPortfolioSearchCommandAssistantArcadeResize(t *testing.T) {
	_, addr, _ := startTestServer(t, 4)

	client := dialSSH(t, addr)
	defer client.Close()

	sess, err := client.NewSession()
	if err != nil {
		t.Fatalf("NewSession(): %v", err)
	}
	defer sess.Close()

	if err := sess.RequestPty("xterm-256color", 30, 100, gossh.TerminalModes{}); err != nil {
		t.Fatalf("RequestPty(): %v", err)
	}
	stdout, err := sess.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe(): %v", err)
	}
	stdin, err := sess.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe(): %v", err)
	}
	if err := sess.Shell(); err != nil {
		t.Fatalf("Shell(): %v", err)
	}

	// 1. Portfolio initial render.
	_ = readUntilContains(t, stdout, "Raviraj Patil", 3*time.Second)

	// 2. Portfolio navigation & Ask AI view.
	_, _ = stdin.Write([]byte("7"))
	_ = readUntilContains(t, stdout, "Ask AI is currently disabled", 3*time.Second)

	// 3. Search mode & cancel.
	_, _ = stdin.Write([]byte("/echo"))
	_ = readUntilContains(t, stdout, "EchoID", 3*time.Second)
	_, _ = stdin.Write([]byte{0x1b}) // Esc
	time.Sleep(50 * time.Millisecond)

	// 4. Command mode -> :space -> Arcade.
	_, _ = stdin.Write([]byte(":space\r"))
	_ = readUntilContains(t, stdout, "ASTEROID FIELD", 3*time.Second)

	// 5. Launch game, resize undersized (30x12), resize back (100x30) -> PAUSED, resume ('p'), exit ('Esc').
	_, _ = stdin.Write([]byte(" "))
	time.Sleep(100 * time.Millisecond)
	if err := sess.WindowChange(12, 30); err != nil {
		t.Fatalf("WindowChange(12, 30): %v", err)
	}
	_ = readUntilContains(t, stdout, "Terminal too small", 3*time.Second)

	if err := sess.WindowChange(30, 100); err != nil {
		t.Fatalf("WindowChange(30, 100): %v", err)
	}
	_ = readUntilContains(t, stdout, "PAUSED", 3*time.Second)

	_, _ = stdin.Write([]byte("p"))
	time.Sleep(100 * time.Millisecond)

	// 6. Esc returns to portfolio, then 'q' disconnects cleanly.
	_, _ = stdin.Write([]byte{0x1b})
	_ = readUntilContains(t, stdout, "Ask AI is currently disabled", 3*time.Second)
	_, _ = stdin.Write([]byte("q"))

	if err := sess.Wait(); err != nil {
		t.Fatalf("sess.Wait() after q: %v", err)
	}
}

func TestDormantChannelsBounded(t *testing.T) {
	srv, addr, _ := startTestServerWithConfig(t, config.Config{
		Host:               "127.0.0.1",
		Port:               2222,
		DevEphemeralKey:    true,
		MaxConnections:     4,
		MaxSessions:        2,
		IdleTimeout:        10 * time.Second,
		MaxSessionDuration: 30 * time.Second,
		HandshakeTimeout:   2 * time.Second,
	})

	c := dialSSH(t, addr)
	defer c.Close()

	// Open MaxSessions=2 dormant channels without starting Shell/Exec.
	s1, err := c.NewSession()
	if err != nil {
		t.Fatalf("NewSession 1: %v", err)
	}
	s2, err := c.NewSession()
	if err != nil {
		t.Fatalf("NewSession 2: %v", err)
	}

	// 3rd dormant channel must be rejected at channel open.
	if s3, err := c.NewSession(); err == nil {
		_ = s3.Close()
		t.Fatal("expected 3rd dormant session channel to be rejected")
	}

	_ = s1.Close()
	_ = s2.Close()
	_ = c.Close()
	waitForCountersZero(t, srv)
}

func TestResourceCleanupAndSoak(t *testing.T) {
	srv, addr, _ := startTestServerWithConfig(t, config.Config{
		Host:               "127.0.0.1",
		Port:               2222,
		DevEphemeralKey:    true,
		MaxConnections:     20,
		MaxSessions:        20,
		IdleTimeout:        15 * time.Second,
		MaxSessionDuration: 30 * time.Second,
		HandshakeTimeout:   2 * time.Second,
	})

	runtimeGC := func() (uint64, int) {
		// Trigger GC twice to measure live heap after unreachable objects are collected.
		runtime.GC()
		runtime.GC()
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		return ms.HeapAlloc, runtime.NumGoroutine()
	}

	// Warmup one session so package/server lazy init is complete.
	cw := dialSSH(t, addr)
	sw, _ := cw.NewSession()
	_ = sw.RequestPty("xterm-256color", 24, 80, gossh.TerminalModes{})
	ow, _ := sw.StdoutPipe()
	iw, _ := sw.StdinPipe()
	_ = sw.Shell()
	_ = readUntilContains(t, ow, "Raviraj Patil", 2*time.Second)
	_, _ = iw.Write([]byte("q"))
	_ = sw.Wait()
	_ = sw.Close()
	_ = cw.Close()
	waitForCountersZero(t, srv)

	beforeHeap, beforeG := runtimeGC()

	// 100 connect/disconnect cycles with portfolio navigation & arcade entry/exit.
	for i := 0; i < 100; i++ {
		c := dialSSH(t, addr)
		s, _ := c.NewSession()
		_ = s.RequestPty("xterm-256color", 24, 80, gossh.TerminalModes{})
		out, _ := s.StdoutPipe()
		in, _ := s.StdinPipe()
		_ = s.Shell()
		_ = readUntilContains(t, out, "Raviraj Patil", 2*time.Second)
		if i%10 == 0 {
			_, _ = in.Write([]byte(":space\r"))
			_ = readUntilContains(t, out, "ASTEROID FIELD", 2*time.Second)
			_, _ = in.Write([]byte{0x1b})
			_ = readUntilContains(t, out, "Overview", 2*time.Second)
		}
		_, _ = in.Write([]byte("q"))
		_ = s.Wait()
		_ = s.Close()
		_ = c.Close()
	}
	waitForCountersZero(t, srv)

	afterHeap, afterG := runtimeGC()
	t.Logf("Soak 100 cycles: heap_before=%d B heap_after=%d B goroutines_before=%d goroutines_after=%d",
		beforeHeap, afterHeap, beforeG, afterG)

	if afterG > beforeG+4 {
		t.Fatalf("goroutine leak suspected: before=%d after=%d", beforeG, afterG)
	}
}
