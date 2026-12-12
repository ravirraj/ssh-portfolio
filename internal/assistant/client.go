package assistant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	serviceMaxConcurrent = 2
	serviceMaxRPM        = 10
	sessionMaxConcurrent = 1
	sessionMaxRPM        = 3
	sessionMaxBurst      = 2
	burstWindow          = 10 * time.Second
	rpmWindow            = 60 * time.Second
)

// ClientConfig configures the authenticated SSH assistant HTTP client.
type ClientConfig struct {
	APIURL         string
	APIKey         string
	Timeout        time.Duration
	AllowLocalhost bool
}

// Client communicates with POST /api/assistant/chat over HTTPS using a shared
// connection-pooling http.Client and lightweight local admission guards.
type Client struct {
	apiURL     string
	apiKey     string
	timeout    time.Duration
	httpClient *http.Client

	mu             sync.Mutex
	serviceActive  int
	serviceWindow  []time.Time
	serviceRetryAt time.Time
	sessions       map[string]*sessionQuota
}

type sessionQuota struct {
	active     bool
	timestamps []time.Time
	retryAt    time.Time
}

// NewClient validates cfg and returns a reusable, concurrency-safe assistant Client.
func NewClient(cfg ClientConfig) (*Client, error) {
	if err := ValidateEndpointURL(cfg.APIURL, cfg.AllowLocalhost); err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.APIKey) == "" {
		return nil, errors.New("assistant API key is required")
	}
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 45 * time.Second
	}

	tr := &http.Transport{
		MaxIdleConns:        16,
		MaxIdleConnsPerHost: 8,
		IdleConnTimeout:     90 * time.Second,
	}

	return &Client{
		apiURL:  cfg.APIURL,
		apiKey:  cfg.APIKey,
		timeout: timeout,
		httpClient: &http.Client{
			Transport: tr,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		sessions: make(map[string]*sessionQuota),
	}, nil
}

// ValidateEndpointURL enforces HTTPS in production and restricts HTTP to localhost
// when explicitly permitted for local development.
func ValidateEndpointURL(raw string, allowLocalhost bool) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return errors.New("invalid assistant API URL")
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	isLocal := host == "localhost" || host == "127.0.0.1" || host == "::1"

	if scheme == "https" {
		return nil
	}
	if scheme == "http" && allowLocalhost && isLocal {
		return nil
	}
	return errors.New("assistant API URL must use HTTPS (or localhost when explicitly enabled)")
}

// ReleaseSession cleans up local quota tracking for a disconnected SSH session.
func (c *Client) ReleaseSession(sessionID string) {
	c.mu.Lock()
	delete(c.sessions, sessionID)
	c.mu.Unlock()
}

func (c *Client) acquire(sessionID string, now time.Time) (*APIError, func()) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if now.Before(c.serviceRetryAt) {
		rem := max(time.Second, c.serviceRetryAt.Sub(now).Round(time.Second))
		return &APIError{
			StatusCode: http.StatusTooManyRequests,
			Code:       "RATE_LIMITED",
			Message:    fmt.Sprintf("Assistant rate limit reached. Try again in %s.", rem),
			RetryAfter: rem,
		}, nil
	}

	sq := c.sessions[sessionID]
	if sq == nil {
		sq = &sessionQuota{}
		c.sessions[sessionID] = sq
	}
	if now.Before(sq.retryAt) {
		rem := max(time.Second, sq.retryAt.Sub(now).Round(time.Second))
		return &APIError{
			StatusCode: http.StatusTooManyRequests,
			Code:       "RATE_LIMITED",
			Message:    fmt.Sprintf("Please wait %s before asking another question.", rem),
			RetryAfter: rem,
		}, nil
	}
	if sq.active {
		return &APIError{
			StatusCode: http.StatusTooManyRequests,
			Code:       "CONCURRENCY",
			Message:    "A response is already streaming for this session.",
		}, nil
	}
	if c.serviceActive >= serviceMaxConcurrent {
		return &APIError{
			StatusCode: http.StatusTooManyRequests,
			Code:       "SERVICE_BUSY",
			Message:    "Assistant is busy with other visitors. Please try again shortly.",
			RetryAfter: 2 * time.Second,
		}, nil
	}

	rpmCutoff := now.Add(-rpmWindow)
	c.serviceWindow = filterAfter(c.serviceWindow, rpmCutoff)
	if len(c.serviceWindow) >= serviceMaxRPM {
		return &APIError{
			StatusCode: http.StatusTooManyRequests,
			Code:       "SERVICE_RATE_LIMIT",
			Message:    "SSH assistant rate limit reached. Please try again shortly.",
			RetryAfter: 10 * time.Second,
		}, nil
	}

	sq.timestamps = filterAfter(sq.timestamps, rpmCutoff)
	burstCutoff := now.Add(-burstWindow)
	burstCount := 0
	for _, ts := range sq.timestamps {
		if ts.After(burstCutoff) {
			burstCount++
		}
	}
	if burstCount >= sessionMaxBurst {
		return &APIError{
			StatusCode: http.StatusTooManyRequests,
			Code:       "SESSION_BURST",
			Message:    "Slow down slightly before sending another question.",
			RetryAfter: burstWindow,
		}, nil
	}
	if len(sq.timestamps) >= sessionMaxRPM {
		return &APIError{
			StatusCode: http.StatusTooManyRequests,
			Code:       "SESSION_RATE_LIMIT",
			Message:    "Session limit reached (3 questions/min). Please wait a moment.",
			RetryAfter: 15 * time.Second,
		}, nil
	}

	sq.active = true
	sq.timestamps = append(sq.timestamps, now)
	c.serviceActive++
	c.serviceWindow = append(c.serviceWindow, now)

	var once sync.Once
	release := func() {
		once.Do(func() {
			c.mu.Lock()
			if c.serviceActive > 0 {
				c.serviceActive--
			}
			if s, ok := c.sessions[sessionID]; ok {
				s.active = false
			}
			c.mu.Unlock()
		})
	}
	return nil, release
}

func (c *Client) recordRetryAfter(sessionID string, retryAfter time.Duration, now time.Time) {
	if retryAfter <= 0 {
		return
	}
	c.mu.Lock()
	if sq, ok := c.sessions[sessionID]; ok {
		until := now.Add(retryAfter)
		if until.After(sq.retryAt) {
			sq.retryAt = until
		}
	}
	c.mu.Unlock()
}

func filterAfter(ts []time.Time, cutoff time.Time) []time.Time {
	out := ts[:0]
	for _, t := range ts {
		if t.After(cutoff) {
			out = append(out, t)
		}
	}
	return out
}

// PrepareRequest validates and bounds message and history to backend limits.
func PrepareRequest(message string, history []ChatTurn) (ChatRequest, error) {
	msg := strings.TrimSpace(message)
	if msg == "" {
		return ChatRequest{}, errors.New("question cannot be empty")
	}
	if JSLength(msg) > MaxMessageChars {
		return ChatRequest{}, fmt.Errorf("question exceeds %d characters", MaxMessageChars)
	}

	var cleanHist []ChatTurn
	start := 0
	if len(history) > MaxHistoryTurns {
		start = len(history) - MaxHistoryTurns
	}
	for _, turn := range history[start:] {
		if turn.Role != "user" && turn.Role != "assistant" {
			continue
		}
		content := strings.TrimSpace(turn.Content)
		if content == "" {
			continue
		}
		cleanHist = append(cleanHist, ChatTurn{
			Role:    turn.Role,
			Content: TruncateJSLength(content, MaxHistoryTurnChars),
		})
	}

	req := ChatRequest{
		Message: msg,
		History: cleanHist,
		Stream:  true,
	}
	if req.History == nil {
		req.History = []ChatTurn{}
	}

	// Ensure total serialized JSON never exceeds MaxRequestBodyBytes by trimming oldest turns if needed.
	for len(req.History) > 0 {
		b, err := json.Marshal(req)
		if err != nil {
			return ChatRequest{}, err
		}
		if len(b) <= MaxRequestBodyBytes {
			return req, nil
		}
		req.History = req.History[1:]
	}
	b, err := json.Marshal(req)
	if err != nil {
		return ChatRequest{}, err
	}
	if len(b) > MaxRequestBodyBytes {
		return ChatRequest{}, fmt.Errorf("request exceeds %d bytes", MaxRequestBodyBytes)
	}
	return req, nil
}

// StreamChat sends an authenticated streaming chat request and invokes onEvent for each SSE event.
func (c *Client) StreamChat(ctx context.Context, sessionID string, message string, history []ChatTurn, onEvent func(StreamEvent) error) error {
	if !ValidSessionID(sessionID) {
		return errors.New("invalid SSH session identifier")
	}
	reqPayload, err := PrepareRequest(message, history)
	if err != nil {
		return &APIError{StatusCode: http.StatusBadRequest, Code: "INVALID_REQUEST", Message: err.Error()}
	}

	if apiErr, release := c.acquire(sessionID, time.Now()); apiErr != nil {
		return apiErr
	} else {
		defer release()
	}

	bodyBytes, err := json.Marshal(reqPayload)
	if err != nil {
		return err
	}

	reqCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, c.apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	httpReq.Header.Set("X-Assistant-Client", "ssh")
	httpReq.Header.Set("X-SSH-Session-ID", sessionID)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
			return &APIError{StatusCode: 499, Code: "CANCELLED", Message: "Request cancelled."}
		}
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(reqCtx.Err(), context.DeadlineExceeded) {
			return &APIError{StatusCode: http.StatusGatewayTimeout, Code: "TIMEOUT", Message: "Assistant timed out. Please try again."}
		}
		return &APIError{StatusCode: http.StatusServiceUnavailable, Code: "UNAVAILABLE", Message: "Assistant service is currently unreachable."}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		return &APIError{StatusCode: http.StatusServiceUnavailable, Code: "REDIRECT_BLOCKED", Message: "Assistant endpoint returned an unexpected redirect."}
	}

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		retryAfter := parseRetryAfter(resp.Header.Get("Retry-After"))
		if resp.StatusCode == http.StatusTooManyRequests {
			c.recordRetryAfter(sessionID, retryAfter, time.Now())
		}
		return mapHTTPError(resp.StatusCode, retryAfter)
	}

	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if !strings.Contains(ct, "text/event-stream") {
		return &APIError{StatusCode: http.StatusBadGateway, Code: "INVALID_RESPONSE", Message: "Assistant returned an unexpected response format."}
	}

	return ParseSSE(reqCtx, resp.Body, onEvent)
}

func parseRetryAfter(val string) time.Duration {
	s := strings.TrimSpace(val)
	if s == "" {
		return 0
	}
	if secs, err := strconv.Atoi(s); err == nil && secs > 0 {
		if secs > 300 {
			secs = 300
		}
		return time.Duration(secs) * time.Second
	}
	return 0
}

func mapHTTPError(status int, retryAfter time.Duration) *APIError {
	switch status {
	case http.StatusBadRequest:
		return &APIError{StatusCode: status, Code: "BAD_REQUEST", Message: "Question could not be validated. Try rephrasing."}
	case http.StatusUnauthorized, http.StatusForbidden:
		return &APIError{StatusCode: status, Code: "AUTH_ERROR", Message: "Assistant service authentication failed."}
	case http.StatusRequestEntityTooLarge:
		return &APIError{StatusCode: status, Code: "TOO_LARGE", Message: "Conversation or question is too large."}
	case http.StatusUnsupportedMediaType:
		return &APIError{StatusCode: status, Code: "UNSUPPORTED_MEDIA", Message: "Unsupported request format."}
	case http.StatusTooManyRequests:
		msg := "Assistant rate limit reached. Please try again shortly."
		if retryAfter > 0 {
			msg = fmt.Sprintf("Assistant rate limit reached. Try again in %s.", retryAfter)
		}
		return &APIError{StatusCode: status, Code: "RATE_LIMITED", Message: msg, RetryAfter: retryAfter}
	case 499:
		return &APIError{StatusCode: 499, Code: "CANCELLED", Message: "Request cancelled."}
	case http.StatusServiceUnavailable:
		return &APIError{StatusCode: status, Code: "UNAVAILABLE", Message: "Assistant is temporarily unavailable."}
	default:
		return &APIError{StatusCode: status, Code: "API_ERROR", Message: "Assistant could not complete the request."}
	}
}
