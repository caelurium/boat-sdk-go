package boat

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Sandbox struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	State        string            `json:"state"`
	Error        string            `json:"error"`
	IP           string            `json:"ip"`
	SSHEndpoint  string            `json:"sshEndpoint"`
	Labels       map[string]string `json:"labels"`
	TTLSeconds   *int              `json:"ttlSeconds"`
	ArchiveAfter *time.Time        `json:"archiveAfter"`
}

type CreateSandboxRequest struct {
	Name        string            `json:"name,omitempty"`
	Type        string            `json:"type,omitempty"`
	Environment string            `json:"environment,omitempty"`
	Labels      map[string]string `json:"labels,omitempty"`
	TTLSeconds  int               `json:"ttlSeconds,omitempty"`
	NoEnv       bool              `json:"noEnv,omitempty"`
	Snapshots   *bool             `json:"snapshots,omitempty"`
	Monitoring  *bool             `json:"monitoring,omitempty"`
	Network     *NetworkPolicy    `json:"network,omitempty"`
}

type CreatedSandbox struct {
	Status     string  `json:"status"`
	TTLSeconds *int    `json:"ttlSeconds"`
	Sandbox    Sandbox `json:"sandbox"`
}

// CreateSandbox starts provisioning. For a retry use the same nonempty key
// and identical body. Zero TTLSeconds omits the field (Boat's default TTL).
func (c *Client) CreateSandbox(ctx context.Context, input CreateSandboxRequest, key string) (CreatedSandbox, error) {
	headers := http.Header{}
	if key != "" {
		headers.Set("Idempotency-Key", key)
	}
	var result CreatedSandbox
	err := c.request(ctx, http.MethodPost, "sandboxes", nil, input, headers, &result)
	if err == nil && result.Sandbox.ID == "" {
		err = ErrInvalidResponse
	}
	return result, err
}

type ListOptions struct {
	Labels []string // repeated key=value filters
	States []string
	Cursor string
	Limit  int
}

type SandboxPage struct {
	Sandboxes []Sandbox `json:"sandboxes"`
	PageInfo  struct {
		HasMore    bool   `json:"hasMore"`
		NextCursor string `json:"nextCursor"`
		Limit      int    `json:"limit"`
	} `json:"pageInfo"`
}

// ListSandboxes returns one page. A filtered list is not proof of deletion.
func (c *Client) ListSandboxes(ctx context.Context, options ListOptions) (SandboxPage, error) {
	q := url.Values{"label": options.Labels}
	if options.Cursor != "" {
		q.Set("cursor", options.Cursor)
	}
	if options.Limit != 0 {
		q.Set("limit", strconv.Itoa(options.Limit))
	}
	if len(options.States) > 0 {
		q.Set("state", strings.Join(options.States, ","))
	}
	var page SandboxPage
	err := c.request(ctx, http.MethodGet, "sandboxes", q, nil, nil, &page)
	if err == nil && (page.Sandboxes == nil || page.PageInfo.HasMore && page.PageInfo.NextCursor == "") {
		err = ErrInvalidResponse
	}
	return page, err
}

var validID = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
var ErrInvalidID = errors.New("boat: invalid resource ID")

// ErrSandboxNotFound is only returned for a Boat not-found response to
// GetSandbox. It describes visibility in the current grant and organization.
var ErrSandboxNotFound = errors.New("boat: sandbox not found")

func (c *Client) GetSandbox(ctx context.Context, id string) (Sandbox, error) {
	vm, err := c.sandbox(ctx, http.MethodGet, id, nil)
	// Only a direct API response counts. A token source can also return a 404.
	if e, ok := err.(*HTTPError); ok && e.Status == 404 && (e.Code == "sandbox_not_found" || e.Code == "not_found") {
		return Sandbox{}, errors.Join(ErrSandboxNotFound, err)
	}
	return vm, err
}

// ExtendSandbox moves the deadline to at least now + seconds.
func (c *Client) ExtendSandbox(ctx context.Context, id string, seconds int) (Sandbox, error) {
	if seconds < 1 || seconds > 2592000 {
		return Sandbox{}, errors.New("boat: invalid TTL")
	}
	return c.sandbox(ctx, http.MethodPatch, id, map[string]any{"ttlSeconds": seconds, "extendOnly": true})
}

func (c *Client) sandbox(ctx context.Context, method, id string, body any) (Sandbox, error) {
	if !validID.MatchString(id) {
		return Sandbox{}, ErrInvalidID
	}
	var result struct{ Sandbox Sandbox }
	err := c.request(ctx, method, "sandboxes/"+id, nil, body, nil, &result)
	if err == nil && (result.Sandbox.ID != id || result.Sandbox.State == "") {
		err = ErrInvalidResponse
	}
	return result.Sandbox, err
}

func (c *Client) pause(ctx context.Context) error {
	d := c.PollInterval
	if d <= 0 {
		d = time.Second
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

var ErrNotReady = errors.New("boat: sandbox did not become ready")

// WaitReady polls through provisioning. Use a context with a deadline.
// The returned sandbox includes the last observed terminal state on failure.
func (c *Client) WaitReady(ctx context.Context, id string) (Sandbox, error) {
	for {
		vm, err := c.GetSandbox(ctx, id)
		if err != nil {
			return vm, err
		}
		switch vm.State {
		case "ready", "running", "idle":
			return vm, nil
		case "init", "provisioning", "provisioned", "cloning":
			if err := c.pause(ctx); err != nil {
				return vm, err
			}
		default:
			return vm, ErrNotReady
		}
	}
}

type DeletionOperation struct {
	ID       string `json:"id"`
	TargetID string `json:"targetId"`
	Status   string `json:"status"`
	Stage    string `json:"stage"`
}

// DeleteSandbox confirms permanent, asynchronous deletion of the given ID.
func (c *Client) DeleteSandbox(ctx context.Context, id string) (DeletionOperation, error) {
	if !validID.MatchString(id) {
		return DeletionOperation{}, ErrInvalidID
	}
	return c.deletion(ctx, http.MethodDelete, "sandboxes/"+id, http.Header{"X-Ascii-Confirm-Delete": {id}})
}

func (c *Client) GetDeletion(ctx context.Context, operationID string) (DeletionOperation, error) {
	if !validID.MatchString(operationID) {
		return DeletionOperation{}, ErrInvalidID
	}
	return c.deletion(ctx, http.MethodGet, "deletion-operations/"+operationID, nil)
}

func (c *Client) deletion(ctx context.Context, method, path string, h http.Header) (DeletionOperation, error) {
	var result struct{ Operation DeletionOperation }
	err := c.request(ctx, method, path, nil, nil, h, &result)
	if err == nil && (result.Operation.ID == "" || result.Operation.Status == "") {
		err = ErrInvalidResponse
	}
	return result.Operation, err
}
