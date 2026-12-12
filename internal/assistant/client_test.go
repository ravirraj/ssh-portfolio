package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGenerateSessionIDAndPrepareRequestBounds(t *testing.T) {
	id, err := GenerateSessionID()
	if err != nil {
		t.Fatalf("GenerateSessionID(): %v", err)
	}
	if !ValidSessionID(id) {
		t.Fatalf("generated invalid session ID: %q", id)
	}

	// History capped to 12 turns and 1200 JS chars
	var hist []ChatTurn
	for i := 0; i < 20; i++ {
		hist = append(hist, ChatTurn{Role: "user", Content: strings.Repeat("x", 1500)})
	}
	req, err := PrepareRequest("How does EchoID work?", hist)
	if err != nil {
		t.Fatalf("PrepareRequest(): %v", err)
	}
	if len(req.History) > MaxHistoryTurns {
		t.Fatalf("expected history <= %d, got %d", MaxHistoryTurns, len(req.History))
	}
	for _, turn := range req.History {
		if JSLength(turn.Content) > MaxHistoryTurnChars {
			t.Fatalf("history turn exceeded %d JS chars", MaxHistoryTurnChars)
		}
	}
}

func TestClientStreamChatHeadersHTTPErrorsAndLocalLimits(t *testing.T) {
	var gotAuth, gotClient, gotSess string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotClient = r.Header.Get("X-Assistant-Client")
		gotSess = r.Header.Get("X-SSH-Session-ID")

		var body ChatRequest
		_ = json.NewDecoder(r.Body).Decode(&body)

		switch body.Message {
		case "trigger-401":
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"secret internal trace"}`))
		case "trigger-429":
			w.Header().Set("Retry-After", "5")
			w.WriteHeader(http.StatusTooManyRequests)
		case "trigger-redirect":
			http.Redirect(w, r, "https://evil.example.com", http.StatusFound)
		default:
			w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
			_, _ = fmt.Fprint(w, "data: {\"type\":\"delta\",\"delta\":\"EchoID uses STFT.\"}\n\n")
			_, _ = fmt.Fprint(w, "data: {\"type\":\"citations\",\"sources\":[{\"id\":\"1\",\"title\":\"EchoID\",\"url\":\"https://github.com/ravirraj/echoId\"}]}\n\n")
			_, _ = fmt.Fprint(w, "data: {\"type\":\"done\",\"provider\":\"groq\",\"model\":\"test\"}\n\n")
		}
	}))
	defer srv.Close()

	client, err := NewClient(ClientConfig{
		APIURL:         srv.URL,
		APIKey:         "test-ssh-secret-1234",
		Timeout:        5 * time.Second,
		AllowLocalhost: true,
	})
	if err != nil {
		t.Fatalf("NewClient(): %v", err)
	}

	sessID, _ := GenerateSessionID()
	var gotDelta string
	var gotCitations int
	err = client.StreamChat(context.Background(), sessID, "Explain EchoID", nil, func(ev StreamEvent) error {
		gotDelta += ev.Delta
		gotCitations += len(ev.Sources)
		return nil
	})
	if err != nil {
		t.Fatalf("StreamChat(): %v", err)
	}
	if gotAuth != "Bearer test-ssh-secret-1234" || gotClient != "ssh" || gotSess != sessID {
		t.Fatalf("unexpected headers: auth=%q client=%q sess=%q", gotAuth, gotClient, gotSess)
	}
	if gotDelta != "EchoID uses STFT." || gotCitations != 1 {
		t.Fatalf("unexpected stream result: delta=%q citations=%d", gotDelta, gotCitations)
	}

	// 401 does not leak raw response body
	sess2, _ := GenerateSessionID()
	err = client.StreamChat(context.Background(), sess2, "trigger-401", nil, func(StreamEvent) error { return nil })
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 401 || strings.Contains(apiErr.Message, "secret internal trace") {
		t.Fatalf("unexpected 401 error: %v", err)
	}

	// Redirect is blocked
	sess3, _ := GenerateSessionID()
	err = client.StreamChat(context.Background(), sess3, "trigger-redirect", nil, func(StreamEvent) error { return nil })
	if !errors.As(err, &apiErr) || apiErr.Code != "REDIRECT_BLOCKED" {
		t.Fatalf("expected REDIRECT_BLOCKED, got %v", err)
	}

	// 429 records Retry-After and blocks immediate follow-up locally without hitting server
	sess4, _ := GenerateSessionID()
	err = client.StreamChat(context.Background(), sess4, "trigger-429", nil, func(StreamEvent) error { return nil })
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 429 || apiErr.RetryAfter != 5*time.Second {
		t.Fatalf("expected 429 with 5s Retry-After, got %v", err)
	}
	err = client.StreamChat(context.Background(), sess4, "follow-up", nil, func(StreamEvent) error { return nil })
	if !errors.As(err, &apiErr) || apiErr.StatusCode != 429 {
		t.Fatalf("expected local Retry-After enforcement, got %v", err)
	}
}
