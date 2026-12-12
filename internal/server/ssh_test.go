package server

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/ravirraj/tui-portfolio/internal/config"
	"github.com/ravirraj/tui-portfolio/internal/portfolio"
	gossh "golang.org/x/crypto/ssh"
)

func startTestServer(t *testing.T, maxConns int) (*Server, string, context.CancelFunc) {
	t.Helper()

	cfg := config.Config{
		Host:               "127.0.0.1",
		Port:               2222,
		DevEphemeralKey:    true,
		MaxConnections:     maxConns,
		IdleTimeout:        30 * time.Second,
		MaxSessionDuration: 1 * time.Minute,
		HandshakeTimeout:   5 * time.Second,
	}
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
