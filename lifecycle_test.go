package boat

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"testing"
	"time"
)

func TestAllSandboxes(t *testing.T) {
	pages := 0
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		pages++
		if r.URL.Query().Get("label") != "lease=x" {
			t.Fatal("lost filter")
		}
		switch r.URL.Query().Get("cursor") {
		case "":
			_, _ = io.WriteString(w, `{"ok":true,"sandboxes":[{"id":"one"}],"pageInfo":{"hasMore":true,"nextCursor":"second"}}`)
		case "second":
			_, _ = io.WriteString(w, `{"ok":true,"sandboxes":[{"id":"two"}],"pageInfo":{"hasMore":true,"nextCursor":"second"}}`)
		default:
			t.Fatal(r.URL)
		}
	})
	seq := c.AllSandboxes(t.Context(), ListOptions{Labels: []string{"lease=x"}})
	for vm, err := range seq {
		if err != nil || vm.ID != "one" {
			t.Fatal(vm, err)
		}
		break
	}
	if pages != 1 {
		t.Fatal("fetched extra pages")
	}
	var ids []string
	var last error
	for vm, err := range seq {
		if err != nil {
			last = err
			break
		}
		ids = append(ids, vm.ID)
	}
	if !errors.Is(last, ErrInvalidResponse) || !slices.Equal(ids, []string{"one", "two"}) || pages != 3 {
		t.Fatal(ids, pages, last)
	}
}

func TestOperationWaits(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	stops, deletions := 0, 0
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/sandboxes/vm/stops/s":
			stops++
			status := []string{"failing", "completed", "superseded"}[stops-1]
			_, _ = fmt.Fprintf(w, `{"ok":true,"id":"vm","stop":{"id":"s","status":%q}}`, status)
		case "/api/v1/deletion-operations/d":
			deletions++
			status := []string{"processing", "blocked", "completed", "failed"}[deletions-1]
			_, _ = fmt.Fprintf(w, `{"ok":true,"operation":{"id":"d","status":%q}}`, status)
		default:
			t.Fatal(r.URL)
		}
	})
	if op, err := c.WaitStop(ctx, "vm", "s"); err != nil || op.Status != "completed" {
		t.Fatal(op, err)
	}
	if op, err := c.WaitStop(ctx, "vm", "s"); !errors.Is(err, ErrOperationFailed) || op.Status != "superseded" {
		t.Fatal(op, err)
	}
	if op, err := c.WaitDeletion(ctx, "d"); err != nil || op.Status != "completed" {
		t.Fatal(op, err)
	}
	if op, err := c.WaitDeletion(ctx, "d"); !errors.Is(err, ErrOperationFailed) || op.Status != "failed" {
		t.Fatal(op, err)
	}
}
