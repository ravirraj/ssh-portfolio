package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultHost               = "0.0.0.0"
	DefaultPort               = 2222
	DefaultMaxConnections     = 10
	DefaultMaxSessions        = 10
	DefaultIdleTimeout        = 5 * time.Minute
	DefaultMaxSessionDuration = 30 * time.Minute
	DefaultHandshakeTimeout   = 10 * time.Second

	maxAllowedConnections   = 1000
	maxAllowedSessions      = 1000
	maxAllowedHandshakeTime = 60 * time.Second
)

// Config holds runtime configuration for the SSH portfolio server.
type Config struct {
	Host               string
	Port               int
	HostKeyPEM         string
	HostKeyPath        string
	DevEphemeralKey    bool
	MaxConnections     int
	MaxSessions        int
	IdleTimeout        time.Duration
	MaxSessionDuration time.Duration
	HandshakeTimeout   time.Duration
}

// Address returns the host:port listen address.
func (c Config) Address() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// LoadFromEnv reads configuration from environment variables with safe defaults.
func LoadFromEnv() (Config, error) {
	cfg := Config{
		Host:               DefaultHost,
		Port:               DefaultPort,
		MaxConnections:     DefaultMaxConnections,
		MaxSessions:        DefaultMaxSessions,
		IdleTimeout:        DefaultIdleTimeout,
		MaxSessionDuration: DefaultMaxSessionDuration,
		HandshakeTimeout:   DefaultHandshakeTimeout,
	}

	if v := strings.TrimSpace(os.Getenv("SSH_HOST")); v != "" {
		cfg.Host = v
	}

	portStr := strings.TrimSpace(os.Getenv("SSH_PORT"))
	if portStr == "" {
		portStr = strings.TrimSpace(os.Getenv("PORT"))
	}
	if portStr != "" {
		p, err := strconv.Atoi(portStr)
		if err != nil {
			return Config{}, fmt.Errorf("invalid port %q: %w", portStr, err)
		}
		cfg.Port = p
	}

	cfg.HostKeyPEM = strings.TrimSpace(os.Getenv("SSH_HOST_KEY_PEM"))
	cfg.HostKeyPath = strings.TrimSpace(os.Getenv("SSH_HOST_KEY_PATH"))

	if v := strings.TrimSpace(os.Getenv("SSH_DEV_EPHEMERAL_HOST_KEY")); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return Config{}, fmt.Errorf("invalid SSH_DEV_EPHEMERAL_HOST_KEY %q: %w", v, err)
		}
		cfg.DevEphemeralKey = b
	}

	if v := strings.TrimSpace(os.Getenv("SSH_MAX_CONNECTIONS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("invalid SSH_MAX_CONNECTIONS %q: %w", v, err)
		}
		cfg.MaxConnections = n
	}

	if v := strings.TrimSpace(os.Getenv("SSH_MAX_SESSIONS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("invalid SSH_MAX_SESSIONS %q: %w", v, err)
		}
		cfg.MaxSessions = n
	}

	if v := strings.TrimSpace(os.Getenv("SSH_IDLE_TIMEOUT")); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("invalid SSH_IDLE_TIMEOUT %q: %w", v, err)
		}
		cfg.IdleTimeout = d
	}

	if v := strings.TrimSpace(os.Getenv("SSH_MAX_SESSION_DURATION")); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("invalid SSH_MAX_SESSION_DURATION %q: %w", v, err)
		}
		cfg.MaxSessionDuration = d
	}

	if v := strings.TrimSpace(os.Getenv("SSH_HANDSHAKE_TIMEOUT")); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return Config{}, fmt.Errorf("invalid SSH_HANDSHAKE_TIMEOUT %q: %w", v, err)
		}
		cfg.HandshakeTimeout = d
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate checks that all configuration values are consistent and safe.
func (c Config) Validate() error {
	var errs []error

	if strings.TrimSpace(c.Host) == "" {
		errs = append(errs, errors.New("host must not be empty"))
	}
	if c.Port < 1 || c.Port > 65535 {
		errs = append(errs, fmt.Errorf("port must be between 1 and 65535, got %d", c.Port))
	}
	if c.MaxConnections < 1 || c.MaxConnections > maxAllowedConnections {
		errs = append(errs, fmt.Errorf("max connections must be between 1 and %d, got %d", maxAllowedConnections, c.MaxConnections))
	}
	if c.MaxSessions < 1 || c.MaxSessions > maxAllowedSessions {
		errs = append(errs, fmt.Errorf("max sessions must be between 1 and %d, got %d", maxAllowedSessions, c.MaxSessions))
	}
	if c.IdleTimeout < 0 {
		errs = append(errs, fmt.Errorf("idle timeout must be >= 0, got %s", c.IdleTimeout))
	}
	if c.MaxSessionDuration < 0 {
		errs = append(errs, fmt.Errorf("max session duration must be >= 0, got %s", c.MaxSessionDuration))
	}
	if c.HandshakeTimeout <= 0 || c.HandshakeTimeout > maxAllowedHandshakeTime {
		errs = append(errs, fmt.Errorf("handshake timeout must be > 0 and <= %s, got %s", maxAllowedHandshakeTime, c.HandshakeTimeout))
	}

	hasPersistentKey := c.HostKeyPEM != "" || c.HostKeyPath != ""
	if !hasPersistentKey && !c.DevEphemeralKey {
		errs = append(errs, errors.New("host key configuration required: set SSH_HOST_KEY_PEM or SSH_HOST_KEY_PATH for production, or SSH_DEV_EPHEMERAL_HOST_KEY=true for local development"))
	}
	if c.HostKeyPEM != "" && c.HostKeyPath != "" {
		errs = append(errs, errors.New("specify only one of SSH_HOST_KEY_PEM or SSH_HOST_KEY_PATH"))
	}
	if hasPersistentKey && c.DevEphemeralKey {
		errs = append(errs, errors.New("SSH_DEV_EPHEMERAL_HOST_KEY cannot be combined with persistent host key configuration"))
	}

	return errors.Join(errs...)
}
