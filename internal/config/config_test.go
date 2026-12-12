package config

import (
	"testing"
	"time"
)

func TestLoadFromEnvDefaultsAndValidation(t *testing.T) {
	t.Setenv("SSH_HOST", "")
	t.Setenv("SSH_PORT", "")
	t.Setenv("PORT", "")
	t.Setenv("SSH_HOST_KEY_PEM", "")
	t.Setenv("SSH_HOST_KEY_PATH", "")
	t.Setenv("SSH_DEV_EPHEMERAL_HOST_KEY", "")
	t.Setenv("SSH_MAX_CONNECTIONS", "")
	t.Setenv("SSH_MAX_SESSIONS", "")
	t.Setenv("SSH_IDLE_TIMEOUT", "")
	t.Setenv("SSH_MAX_SESSION_DURATION", "")
	t.Setenv("SSH_HANDSHAKE_TIMEOUT", "")

	// Without host key or explicit dev ephemeral flag, validation must fail.
	if _, err := LoadFromEnv(); err == nil {
		t.Fatal("expected error when no host key configuration is provided")
	}

	t.Setenv("SSH_DEV_EPHEMERAL_HOST_KEY", "true")
	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("unexpected error with dev ephemeral key: %v", err)
	}
	if cfg.Host != DefaultHost {
		t.Errorf("got host %q, want %q", cfg.Host, DefaultHost)
	}
	if cfg.Port != DefaultPort {
		t.Errorf("got port %d, want %d", cfg.Port, DefaultPort)
	}
	if cfg.MaxConnections != DefaultMaxConnections {
		t.Errorf("got max connections %d, want %d", cfg.MaxConnections, DefaultMaxConnections)
	}
	if cfg.MaxSessions != DefaultMaxSessions {
		t.Errorf("got max sessions %d, want %d", cfg.MaxSessions, DefaultMaxSessions)
	}
	if cfg.IdleTimeout != DefaultIdleTimeout {
		t.Errorf("got idle timeout %s, want %s", cfg.IdleTimeout, DefaultIdleTimeout)
	}
	if cfg.MaxSessionDuration != DefaultMaxSessionDuration {
		t.Errorf("got max session duration %s, want %s", cfg.MaxSessionDuration, DefaultMaxSessionDuration)
	}
}

func TestLoadFromEnvOverrides(t *testing.T) {
	t.Setenv("SSH_HOST", "127.0.0.1")
	t.Setenv("SSH_PORT", "2323")
	t.Setenv("SSH_HOST_KEY_PATH", "/tmp/host_key")
	t.Setenv("SSH_DEV_EPHEMERAL_HOST_KEY", "")
	t.Setenv("SSH_MAX_CONNECTIONS", "12")
	t.Setenv("SSH_MAX_SESSIONS", "8")
	t.Setenv("SSH_IDLE_TIMEOUT", "2m")
	t.Setenv("SSH_MAX_SESSION_DURATION", "10m")
	t.Setenv("SSH_HANDSHAKE_TIMEOUT", "5s")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Address() != "127.0.0.1:2323" {
		t.Errorf("got address %q, want 127.0.0.1:2323", cfg.Address())
	}
	if cfg.MaxConnections != 12 {
		t.Errorf("got max connections %d, want 12", cfg.MaxConnections)
	}
	if cfg.MaxSessions != 8 {
		t.Errorf("got max sessions %d, want 8", cfg.MaxSessions)
	}
	if cfg.IdleTimeout != 2*time.Minute {
		t.Errorf("got idle timeout %s, want 2m", cfg.IdleTimeout)
	}
	if cfg.MaxSessionDuration != 10*time.Minute {
		t.Errorf("got max session duration %s, want 10m", cfg.MaxSessionDuration)
	}
	if cfg.HandshakeTimeout != 5*time.Second {
		t.Errorf("got handshake timeout %s, want 5s", cfg.HandshakeTimeout)
	}
}

func TestConfigValidateRejectsInvalidValues(t *testing.T) {
	cases := []struct {
		name string
		cfg  Config
	}{
		{
			name: "invalid port 0",
			cfg:  Config{Host: "127.0.0.1", Port: 0, DevEphemeralKey: true, MaxConnections: 1, MaxSessions: 1, HandshakeTimeout: time.Second},
		},
		{
			name: "invalid port > 65535",
			cfg:  Config{Host: "127.0.0.1", Port: 70000, DevEphemeralKey: true, MaxConnections: 1, MaxSessions: 1, HandshakeTimeout: time.Second},
		},
		{
			name: "empty host",
			cfg:  Config{Host: "", Port: 2222, DevEphemeralKey: true, MaxConnections: 1, MaxSessions: 1, HandshakeTimeout: time.Second},
		},
		{
			name: "max connections < 1",
			cfg:  Config{Host: "127.0.0.1", Port: 2222, DevEphemeralKey: true, MaxConnections: 0, MaxSessions: 1, HandshakeTimeout: time.Second},
		},
		{
			name: "max connections > 1000",
			cfg:  Config{Host: "127.0.0.1", Port: 2222, DevEphemeralKey: true, MaxConnections: 1001, MaxSessions: 1, HandshakeTimeout: time.Second},
		},
		{
			name: "max sessions < 1",
			cfg:  Config{Host: "127.0.0.1", Port: 2222, DevEphemeralKey: true, MaxConnections: 1, MaxSessions: 0, HandshakeTimeout: time.Second},
		},
		{
			name: "max sessions > 1000",
			cfg:  Config{Host: "127.0.0.1", Port: 2222, DevEphemeralKey: true, MaxConnections: 1, MaxSessions: 1001, HandshakeTimeout: time.Second},
		},
		{
			name: "negative idle timeout",
			cfg:  Config{Host: "127.0.0.1", Port: 2222, DevEphemeralKey: true, MaxConnections: 1, MaxSessions: 1, IdleTimeout: -time.Second, HandshakeTimeout: time.Second},
		},
		{
			name: "handshake timeout > 60s",
			cfg:  Config{Host: "127.0.0.1", Port: 2222, DevEphemeralKey: true, MaxConnections: 1, MaxSessions: 1, HandshakeTimeout: 61 * time.Second},
		},
		{
			name: "both pem and path",
			cfg:  Config{Host: "127.0.0.1", Port: 2222, HostKeyPEM: "pem", HostKeyPath: "/path", MaxConnections: 1, MaxSessions: 1, HandshakeTimeout: time.Second},
		},
		{
			name: "persistent and ephemeral together",
			cfg:  Config{Host: "127.0.0.1", Port: 2222, HostKeyPath: "/path", DevEphemeralKey: true, MaxConnections: 1, MaxSessions: 1, HandshakeTimeout: time.Second},
		},
		{
			name: "assistant enabled without api key",
			cfg:  Config{Host: "127.0.0.1", Port: 2222, DevEphemeralKey: true, MaxConnections: 1, MaxSessions: 1, HandshakeTimeout: time.Second, AssistantEnabled: true, AssistantAPIURL: DefaultAssistantAPIURL, AssistantTimeout: 45 * time.Second},
		},
		{
			name: "assistant enabled with http non-localhost",
			cfg:  Config{Host: "127.0.0.1", Port: 2222, DevEphemeralKey: true, MaxConnections: 1, MaxSessions: 1, HandshakeTimeout: time.Second, AssistantEnabled: true, AssistantAPIURL: "http://ravirraj.dev/api/assistant/chat", AssistantAPIKey: "secret-key-123456", AssistantTimeout: 45 * time.Second},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.cfg.Validate(); err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
		})
	}
}
