package assistant

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

// ParseSSE reads a text/event-stream from r until completion (`done` or `error` event),
// context cancellation, or stream error. Total accumulated bytes are bounded by MaxStreamBytes.
func ParseSSE(ctx context.Context, r io.Reader, onEvent func(StreamEvent) error) error {
	lr := &limitCountingReader{r: r, rem: MaxStreamBytes}
	reader := bufio.NewReaderSize(lr, 4096)
	var dataLines []string
	dataBytes := 0
	sawDone := false

	dispatch := func() (bool, error) {
		if len(dataLines) == 0 {
			return false, nil
		}
		payload := strings.Join(dataLines, "\n")
		dataLines = dataLines[:0]
		dataBytes = 0

		trimmed := strings.TrimSpace(payload)
		if trimmed == "" {
			return false, nil
		}
		if trimmed == "[DONE]" {
			sawDone = true
			return true, nil
		}

		var ev StreamEvent
		if err := json.Unmarshal([]byte(trimmed), &ev); err != nil {
			return false, err
		}
		if err := onEvent(ev); err != nil {
			return false, err
		}
		switch ev.Type {
		case "done":
			sawDone = true
			return true, nil
		case "error":
			msg := ev.Message
			if msg == "" {
				msg = "Unable to complete the response stream."
			}
			return true, &APIError{
				StatusCode: 503,
				Code:       ev.Code,
				Message:    msg,
			}
		}
		return false, nil
	}

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		line, err := readSSELine(reader, MaxEventBytes)
		if err != nil {
			if errors.Is(err, io.EOF) {
				if line != "" {
					if strings.HasPrefix(line, "data:") {
						val := strings.TrimPrefix(line, "data:")
						val = strings.TrimPrefix(val, " ")
						dataBytes += len(val)
						if dataBytes > MaxEventBytes {
							return ErrEventTooLarge
						}
						dataLines = append(dataLines, val)
					}
				}
				if len(dataLines) > 0 {
					done, derr := dispatch()
					if derr != nil {
						return derr
					}
					if done {
						return nil
					}
				}
				if sawDone {
					return nil
				}
				return ErrStreamIncomplete
			}
			return err
		}

		if line == "" {
			done, derr := dispatch()
			if derr != nil {
				return derr
			}
			if done {
				return nil
			}
			continue
		}

		if strings.HasPrefix(line, ":") {
			continue
		}

		if strings.HasPrefix(line, "data:") {
			val := strings.TrimPrefix(line, "data:")
			val = strings.TrimPrefix(val, " ")
			dataBytes += len(val) + 1
			if dataBytes > MaxEventBytes {
				return ErrEventTooLarge
			}
			dataLines = append(dataLines, val)
		}
	}
}

type limitCountingReader struct {
	r   io.Reader
	rem int
}

func (l *limitCountingReader) Read(p []byte) (int, error) {
	if l.rem <= 0 {
		return 0, ErrStreamTooLarge
	}
	if len(p) > l.rem {
		p = p[:l.rem]
	}
	n, err := l.r.Read(p)
	l.rem -= n
	return n, err
}

func readSSELine(r *bufio.Reader, maxLen int) (string, error) {
	var b strings.Builder
	for {
		frag, isPrefix, err := r.ReadLine()
		if len(frag) > 0 {
			if b.Len()+len(frag) > maxLen {
				return "", ErrEventTooLarge
			}
			b.Write(frag)
		}
		if err != nil {
			return b.String(), err
		}
		if !isPrefix {
			return b.String(), nil
		}
	}
}
