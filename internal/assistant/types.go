package assistant

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf16"
)

const (
	MaxRequestBodyBytes = 24_000
	MaxMessageChars     = 1000
	MaxHistoryTurns     = 12
	MaxHistoryTurnChars = 1200
	MaxEventBytes       = 64 * 1024
	MaxStreamBytes      = 512 * 1024
	MaxAnswerChars      = 16_000
	MaxTranscriptTurns  = 24
	MaxCitations        = 8
	MaxFollowUps        = 5
)

var (
	ErrStreamIncomplete = errors.New("assistant stream ended before completion")
	ErrEventTooLarge    = errors.New("assistant stream event exceeded size limit")
	ErrStreamTooLarge   = errors.New("assistant stream exceeded total response limit")
	sessionIDRe         = regexp.MustCompile(`^[A-Za-z0-9_-]{16,128}$`)
)

// ChatTurn represents a single completed turn sent in the request history.
type ChatTurn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest matches POST /api/assistant/chat JSON payload.
type ChatRequest struct {
	Message string     `json:"message"`
	History []ChatTurn `json:"history"`
	Stream  bool       `json:"stream"`
}

// Citation represents a validated source reference returned by the assistant.
type Citation struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	URL     string `json:"url"`
	Section string `json:"section"`
}

// StreamEvent represents a parsed SSE JSON event from POST /api/assistant/chat.
type StreamEvent struct {
	Type               string     `json:"type"`
	RetrievalStrategy  string     `json:"retrievalStrategy,omitempty"`
	Intent             string     `json:"intent,omitempty"`
	Delta              string     `json:"delta,omitempty"`
	Sources            []Citation `json:"sources,omitempty"`
	Status             string     `json:"status,omitempty"`
	RelatedProjects    []string   `json:"relatedProjects,omitempty"`
	SuggestedFollowUps []string   `json:"suggestedFollowUps,omitempty"`
	Code               string     `json:"code,omitempty"`
	Message            string     `json:"message,omitempty"`
}

// APIError represents a non-2xx or structured error from the assistant API.
type APIError struct {
	StatusCode int
	Code       string
	Message    string
	RetryAfter time.Duration
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("assistant API error (HTTP %d)", e.StatusCode)
}

// GenerateSessionID creates a cryptographically random, opaque 32-character
// identifier matching ^[A-Za-z0-9_-]{16,128}$.
func GenerateSessionID() (string, error) {
	var raw [14]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("generate assistant session id: %w", err)
	}
	return "ssh_" + hex.EncodeToString(raw[:]), nil
}

// ValidSessionID checks that id conforms to the backend X-SSH-Session-ID contract.
func ValidSessionID(id string) bool {
	return sessionIDRe.MatchString(id)
}

// JSLength returns the UTF-16 code-unit length matching JavaScript's String.length.
func JSLength(s string) int {
	n := 0
	for _, r := range s {
		r1, _ := utf16.EncodeRune(r)
		if r1 == 0xfffd {
			n++
		} else {
			n += 2
		}
	}
	return n
}

// TruncateJSLength truncates s so its UTF-16 code-unit length is <= limit.
func TruncateJSLength(s string, limit int) string {
	if limit <= 0 {
		return ""
	}
	var b strings.Builder
	count := 0
	for _, r := range s {
		r1, _ := utf16.EncodeRune(r)
		w := 1
		if r1 != 0xfffd {
			w = 2
		}
		if count+w > limit {
			break
		}
		b.WriteRune(r)
		count += w
	}
	return b.String()
}
