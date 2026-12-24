package boat

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"testing"

	"github.com/caelurium/boat-sdk-go/api"
)

func TestSandboxRequestEncoding(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		var body map[string]any
		if r.Method != "GET" {
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
		}
		switch r.Method + " " + r.URL.EscapedPath() {
		case "GET /api/v1/sandboxes":
			if !slices.Equal(q["label"], []string{"a=1", "b=a+b"}) || q.Get("ci") != "false" || q.Get("cursor") != "a/b+" || r.Header.Get("X-Boat-Org") != "team_test" {
				t.Fatal(q)
			}
			_, _ = io.WriteString(w, `{"ok":true,"sandboxes":[]}`)
		case "PATCH /api/v1/sandboxes/bx_23456789":
			ttl, present := body["ttlSeconds"]
			if !present || ttl != nil || body["extendOnly"] != false || len(body) != 2 {
				t.Fatal(body)
			}
			_, _ = io.WriteString(w, `{"ok":true,"sandbox":{"id":"bx_23456789"}}`)
		case "POST /api/v1/sandboxes/bx_23456789/fork":
			if body["ttlSeconds"] != float64(120) || r.Header.Get("Idempotency-Key") != "same" {
				t.Fatal(body)
			}
			w.Header().Set("RateLimit", "remaining=1")
			w.WriteHeader(202)
			_, _ = io.WriteString(w, `{"ok":true,"status":"provisioning","id":"bx_fork"}`)
		default:
			t.Fatal(r.Method, r.URL)
		}
	})
	ctx := t.Context()
	a := c.API()
	const id = "bx_23456789"
	if _, err := a.Sandboxes(ctx, api.SandboxesParams{Label: []string{"a=1", "b=a+b"}, CI: new(false), Cursor: "a/b+", XBoatOrg: "team_test"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Update(ctx, id, api.UpdateSandboxRequest{ExtendOnly: new(false), TTLSeconds: api.Null[int]()}); err != nil {
		t.Fatal(err)
	}
	fork, err := a.Fork(ctx, id, api.ForkParams{IdempotencyKey: "same"}, api.ForkRequest{TTLSeconds: api.Value(120)})
	if err != nil || fork.ID != "bx_fork" || fork.RateLimit != "remaining=1" {
		t.Fatal(fork, err)
	}
	if _, err := a.Get(ctx, "../other", api.GetParams{}); !errors.Is(err, ErrInvalidID) {
		t.Fatal(err)
	}
}
