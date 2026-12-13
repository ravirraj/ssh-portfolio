package assistant

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

type chunkedReader struct {
	chunks []string
	idx    int
}

func (c *chunkedReader) Read(p []byte) (int, error) {
	if c.idx >= len(c.chunks) {
		return 0, io.EOF
	}
	n := copy(p, c.chunks[c.idx])
	c.chunks[c.idx] = c.chunks[c.idx][n:]
	if len(c.chunks[c.idx]) == 0 {
		c.idx++
	}
	return n, nil
}

func TestParseSSEFragmentedMultiEventAndCRLF(t *testing.T) {
	r := &chunkedReader{
		chunks: []string{
			": keepalive\r\n\r\ndata: {\"type\":\"meta\",\"retrieval",
			"Strategy\":\"hybrid\"}\r\n\r\ndata: {\ndata: \"type\":\"delta\",\ndata: \"delta\":\"Hello world\"\ndata: }\n\n",
			"data: {\"type\":\"unknown\",\"foo\":1}\n\ndata: {\"type\":\"citations\",\"sources\":[{\"id\":\"c1\",\"title\":\"EchoID\",\"url\":\"https://github.com/ravirraj/echoId\"}]}\r\n\r\n",
			"data: {\"type\":\"done\",\"provider\":\"groq\",\"model\":\"llama\"}\r\n\r\n",
		},
	}

	var events []StreamEvent
	err := ParseSSE(context.Background(), r, func(ev StreamEvent) error {
		events = append(events, ev)
		return nil
	})
	if err != nil {
		t.Fatalf("ParseSSE failed: %v", err)
	}
	if len(events) < 4 {
		t.Fatalf("expected >= 4 events, got %d", len(events))
	}
	if events[len(events)-1].Type != "done" {
		t.Fatalf("expected final event done, got %q", events[len(events)-1].Type)
	}
}

func TestParseSSEErrorsAndIncompleteStream(t *testing.T) {
	// Missing done event -> ErrStreamIncomplete
	err := ParseSSE(context.Background(), strings.NewReader("data: {\"type\":\"delta\",\"delta\":\"partial\"}\n\n"), func(StreamEvent) error {
		return nil
	})
	if !errors.Is(err, ErrStreamIncomplete) {
		t.Fatalf("expected ErrStreamIncomplete, got %v", err)
	}

	// Malformed JSON
	err = ParseSSE(context.Background(), strings.NewReader("data: {not-json\n\n"), func(StreamEvent) error {
		return nil
	})
	if err == nil {
		t.Fatal("expected error for malformed JSON")
	}

	// Oversized event
	big := "data: " + strings.Repeat("a", MaxEventBytes+10) + "\n\n"
	err = ParseSSE(context.Background(), strings.NewReader(big), func(StreamEvent) error {
		return nil
	})
	if !errors.Is(err, ErrEventTooLarge) {
		t.Fatalf("expected ErrEventTooLarge, got %v", err)
	}

	// Context cancellation
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = ParseSSE(ctx, strings.NewReader("data: {\"type\":\"done\"}\n\n"), func(StreamEvent) error {
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestParseSSETotalStreamBound(t *testing.T) {
	chunk := "data: {\"type\":\"delta\",\"delta\":\"hello\"}\n\n"
	repeats := (MaxStreamBytes / len(chunk)) + 10
	stream := strings.Repeat(chunk, repeats)

	err := ParseSSE(context.Background(), strings.NewReader(stream), func(StreamEvent) error {
		return nil
	})
	if !errors.Is(err, ErrStreamTooLarge) {
		t.Fatalf("expected ErrStreamTooLarge, got %v", err)
	}
}
