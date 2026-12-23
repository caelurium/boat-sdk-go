package boat

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestLeaseLifecycle(t *testing.T) {
	const id = "bx_23456789"
	const path = "/api/v1/sandboxes/" + id
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	gets, policies := 0, 0
	c := Client{Tokens: StaticToken("test"), Org: "personal", PollInterval: time.Millisecond}
	c.Transport.RoundTripper = mockHTTP(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Host != "boat.dev" || r.Header.Get("Authorization") != "Bearer test" || r.Header.Get("X-Boat-Org") != "personal" {
			t.Fatal("missing API authentication or organization")
		}
		checkBody := func(expected string) {
			t.Helper()
			var body, want any
			if r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(r.Body).Decode(&body) != nil || json.Unmarshal([]byte(expected), &want) != nil || !reflect.DeepEqual(body, want) {
				t.Fatalf("unexpected body: %v", body)
			}
		}
		switch r.Method + " " + r.URL.Path {
		case "POST /api/v1/sandboxes":
			if r.Header.Get("Idempotency-Key") != "lease-1" {
				t.Fatal("missing idempotency key")
			}
			checkBody(`{"name":"lease","labels":{"nova-lease":"lease"},"ttlSeconds":120,"noEnv":true,"monitoring":false,"snapshots":false,"network":{"inbound":"boat-only","inboundAllow":["192.0.43.7"]}}`)
			w.WriteHeader(202)
			_, _ = fmt.Fprint(w, `{"ok":true,"status":"provisioning","sandbox":{"id":"bx_23456789","state":"provisioning"}}`)
		case "GET " + path:
			gets++
			if gets == 1 {
				_, _ = fmt.Fprint(w, `{"ok":true,"sandbox":{"id":"bx_23456789","state":"provisioning"}}`)
				return
			}
			_, _ = fmt.Fprint(w, `{"ok":true,"sandbox":{"id":"bx_23456789","state":"ready","ip":"2001:db8::1","sshEndpoint":"192.0.2.1:22"}}`)
		case "GET /api/v1/sandboxes":
			q := r.URL.Query()
			if !slices.Equal(q["label"], []string{"nova-lease=lease", "other=a+b"}) || q.Get("state") != "ready,running" || q.Get("cursor") != "a/b+" || q.Get("limit") != "1" {
				t.Fatal(q)
			}
			_, _ = fmt.Fprint(w, `{"ok":true,"sandboxes":[{"id":"bx_23456789","labels":{"nova-lease":"lease"}}],"pageInfo":{"hasMore":true,"nextCursor":"more"}}`)
		case "PATCH " + path:
			checkBody(`{"extendOnly":true,"ttlSeconds":600}`)
			_, _ = fmt.Fprint(w, `{"ok":true,"sandbox":{"id":"bx_23456789","state":"running","ttlSeconds":600}}`)
		case "POST " + path + "/commands":
			checkBody(`{"command":"cat","stdin":"public key","timeoutSeconds":10}`)
			_, _ = fmt.Fprint(w, `{"ok":true,"type":"command.finished","success":false,"exitCode":1,"stdout":"key","stderr":"failed","timedOut":false}`)
		case "PUT " + path + "/network":
			checkBody(`{"inbound":"boat-only","inboundAllow":["192.0.43.8"],"httpsAllow":[]}`)
			_, _ = fmt.Fprint(w, `{"ok":true,"network":{"status":"pending"}}`)
		case "GET " + path + "/network":
			if r.URL.Query().Get("include") != "inboundAllow,httpsAllow" {
				t.Fatal("missing include")
			}
			policies++
			if policies == 1 {
				_, _ = fmt.Fprint(w, `{"ok":true,"network":{"status":"pending"}}`)
				return
			}
			_, _ = fmt.Fprint(w, `{"ok":true,"network":{"status":"enforced","inbound":"boat-only","inboundAllow":["192.0.43.8"]}}`)
		case "DELETE " + path:
			if r.Header.Get("X-Ascii-Confirm-Delete") != id {
				t.Fatal("missing confirmation")
			}
			w.WriteHeader(202)
			_, _ = fmt.Fprint(w, `{"ok":true,"operation":{"id":"bdop_123","status":"pending"}}`)
		case "GET /api/v1/deletion-operations/bdop_123":
			_, _ = fmt.Fprint(w, `{"ok":true,"operation":{"id":"bdop_123","status":"completed"}}`)
		default:
			t.Fatal(r.Method, r.URL)
		}
	})
	created, err := c.CreateSandbox(ctx, CreateSandboxRequest{
		Name: "lease", Labels: map[string]string{"nova-lease": "lease"}, TTLSeconds: 120,
		NoEnv: true, Monitoring: new(false), Snapshots: new(false),
		Network: &NetworkPolicy{Inbound: "boat-only", InboundAllow: []string{"192.0.43.7"}},
	}, "lease-1")
	if err != nil || created.Sandbox.ID != id {
		t.Fatal(err)
	}
	vm, err := c.WaitReady(ctx, id)
	if err != nil || vm.SSHEndpoint != "192.0.2.1:22" || vm.IP != "2001:db8::1" {
		t.Fatal(vm, err)
	}
	page, err := c.ListSandboxes(ctx, ListOptions{Labels: []string{"nova-lease=lease", "other=a+b"}, States: []string{"ready", "running"}, Cursor: "a/b+", Limit: 1})
	if err != nil || page.PageInfo.NextCursor != "more" || page.Sandboxes[0].Labels["nova-lease"] != "lease" {
		t.Fatal(page, err)
	}
	vm, err = c.ExtendSandbox(ctx, id, 600)
	if err != nil || vm.TTLSeconds == nil || *vm.TTLSeconds != 600 {
		t.Fatal(vm, err)
	}
	result, err := c.Exec(ctx, id, Command{Command: "cat", Stdin: "public key", TimeoutSeconds: 10})
	if err != nil || result.Success || *result.ExitCode != 1 || result.Stdout != "key" || result.Stderr != "failed" {
		t.Fatal(result, err)
	}
	policy, err := c.SetNetwork(ctx, id, NetworkPolicy{Inbound: "boat-only", InboundAllow: []string{"192.0.43.8"}, HTTPSAllow: []string{}})
	if err != nil || policy.Status != "pending" {
		t.Fatal(policy, err)
	}
	policy, err = c.WaitNetwork(ctx, id)
	if err != nil || !slices.Equal(policy.InboundAllow, []string{"192.0.43.8"}) {
		t.Fatal(policy, err)
	}
	op, err := c.DeleteSandbox(ctx, id)
	if err != nil || op.Status != "pending" {
		t.Fatal(op, err)
	}
	op, err = c.GetDeletion(ctx, op.ID)
	if err != nil || op.Status != "completed" {
		t.Fatal(op, err)
	}
}

func TestAbsenceRequiresConfirmation(t *testing.T) {
	for _, tc := range []struct {
		status  int
		body    string
		missing bool
	}{
		{401, `{"code":"sandbox_not_found","message":"secret"}`, false},
		{403, `{"code":"api_key_action_forbidden"}`, false},
		{404, `<html>proxy</html>`, false},
		{404, `{"code":"other"}`, false},
		{404, `{"ok":false,"error":{"code":"sandbox_not_found"}}`, true},
		{429, `{"code":"rate_limited"}`, false},
		{503, `unavailable`, false},
		{307, ``, false},
	} {
		calls := 0
		c := Client{Tokens: StaticToken("secret"), Transport: Transport{mockHTTP(func(w http.ResponseWriter, r *http.Request) {
			calls++
			w.Header().Set("X-Request-ID", "req")
			w.Header().Set("Retry-After", "60")
			w.Header().Set("Location", "https://elsewhere.example")
			w.WriteHeader(tc.status)
			_, _ = fmt.Fprint(w, tc.body)
		})}}
		_, err := c.GetSandbox(t.Context(), "bx_23456789")
		var e *HTTPError
		if errors.Is(err, ErrSandboxNotFound) != tc.missing || !errors.As(err, &e) || e.Status != tc.status || e.RequestID != "req" || e.RetryAfter != "60" || calls != 1 || strings.Contains(err.Error(), "secret") {
			t.Fatal(tc.status, err)
		}
	}
}

func TestWaitFailures(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	c := Client{Tokens: StaticToken("test"), Transport: Transport{mockHTTP(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/sandboxes/bx_23456789":
			_, _ = fmt.Fprint(w, `{"ok":true,"sandbox":{"id":"bx_23456789","state":"cancelled"}}`)
		case "/api/v1/sandboxes/bx_23456789/network":
			cancel()
			_, _ = fmt.Fprint(w, `{"ok":true,"network":{"status":"pending"}}`)
		case "/api/v1/sandboxes":
			_, _ = fmt.Fprint(w, `{"ok":true}`)
		default:
			t.Fatal("unexpected path")
		}
	})}}
	if _, err := c.DeleteSandbox(ctx, "../other"); !errors.Is(err, ErrInvalidID) {
		t.Fatal(err)
	}
	if _, err := c.ListSandboxes(ctx, ListOptions{}); !errors.Is(err, ErrInvalidResponse) {
		t.Fatal(err)
	}
	if _, err := c.WaitReady(ctx, "bx_23456789"); !errors.Is(err, ErrNotReady) {
		t.Fatal(err)
	}
	if _, err := c.WaitNetwork(ctx, "bx_23456789"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
