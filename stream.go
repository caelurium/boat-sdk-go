package boat

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
)

// Stream reads one Boat NDJSON frame at a time. Close it when finished.
// The request context must stay live for the duration of the stream.
type Stream[T any] struct {
	ctx   context.Context
	body  io.ReadCloser
	lines *bufio.Scanner
	done  bool
}

func stream[T any](ctx context.Context, a API, e endpoint, body any) (*Stream[T], error) {
	resp, err := a.open(ctx, e, body)
	if err != nil {
		return nil, err
	}
	lines := bufio.NewScanner(resp.Body)
	lines.Buffer(nil, 16<<20)
	return &Stream[T]{ctx: ctx, body: resp.Body, lines: lines}, nil
}

func (s *Stream[T]) Close() error { return s.body.Close() }

// Next returns terminal exit, done, error and reconnect frames to the caller,
// then io.EOF. A connection lost before a terminal frame is not success.
func (s *Stream[T]) Next() (T, error) {
	var zero T
	if s.done {
		return zero, io.EOF
	}
	for s.lines.Scan() {
		data := s.lines.Bytes()
		if len(data) == 0 {
			continue
		}
		var header struct{ Type string }
		var frame T
		if json.Unmarshal(data, &header) != nil || header.Type == "" || json.Unmarshal(data, &frame) != nil {
			s.done = true
			return zero, ErrInvalidResponse
		}
		switch header.Type {
		case "exit", "done", "error", "reconnect":
			s.done = true
		}
		return frame, nil
	}
	s.done = true
	if err := s.ctx.Err(); err != nil {
		return zero, err
	}
	if err := s.lines.Err(); err != nil {
		return zero, err
	}
	return zero, io.ErrUnexpectedEOF
}
