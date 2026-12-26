package boat

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/caelurium/boat-sdk-go/api"
)

func TestEventPollingAndStreamFailures(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/stream") {
			_, _ = io.WriteString(w, "{\"type\":\"text_delta\",\"text\":\"start\"}\n")
			if r.URL.Query().Get("cursor") == "invalid" {
				_, _ = io.WriteString(w, "{broken")
			}
			return
		}
		if r.Header.Get("If-None-Match") == `"x"` {
			w.WriteHeader(304)
			return
		}
		w.Header().Set("ETag", `"x"`)
		_, _ = io.WriteString(w, `{"ok":true,"events":[]}`)
	})
	a := c.API()
	page, err := a.Events(t.Context(), "vm", api.EventsParams{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.Events(t.Context(), "vm", api.EventsParams{IfNoneMatch: page.ETag})
	var e *HTTPError
	if !errors.As(err, &e) || e.Status != 304 {
		t.Fatal(err)
	}
	for cursor, want := range map[string]error{"invalid": ErrInvalidResponse, "cut": io.ErrUnexpectedEOF} {
		stream, err := a.EventsStream(t.Context(), "vm", api.EventsStreamParams{Cursor: cursor})
		if err != nil {
			t.Fatal(err)
		}
		if frame, err := stream.Next(); err != nil || frame.Text != "start" {
			t.Fatal(frame, err)
		}
		if _, err := stream.Next(); !errors.Is(err, want) {
			t.Fatal(err)
		}
		if err := stream.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
