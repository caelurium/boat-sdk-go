package boat

import (
	"context"
	"errors"
	"iter"

	"github.com/caelurium/boat-sdk-go/api"
)

// AllSandboxes visits every matching sandbox, fetching pages on demand.
// Collect IDs before modifying the set. Iteration stops on the first error.
func (c *Client) AllSandboxes(ctx context.Context, options ListOptions) iter.Seq2[Sandbox, error] {
	return func(yield func(Sandbox, error) bool) {
		p := options
		seen := make(map[string]bool)
		for {
			seen[p.Cursor] = true
			page, err := c.ListSandboxes(ctx, p)
			if err != nil {
				yield(Sandbox{}, err)
				return
			}
			for _, vm := range page.Sandboxes {
				if !yield(vm, nil) {
					return
				}
			}
			if !page.PageInfo.HasMore {
				return
			}
			p.Cursor = page.PageInfo.NextCursor
			if seen[p.Cursor] {
				yield(Sandbox{}, ErrInvalidResponse)
				return
			}
		}
	}
}

// ErrOperationFailed accompanies the last observed operation on terminal failure.
var ErrOperationFailed = errors.New("boat: operation did not complete")

// WaitDeletion polls a deletion ID until completed. Boat may keep blocked
// operations pending while uploads expire; use a deadline.
func (c *Client) WaitDeletion(ctx context.Context, operationID string) (DeletionOperation, error) {
	for {
		op, err := c.GetDeletion(ctx, operationID)
		if err != nil {
			return op, err
		}
		if op.ID != operationID {
			return op, ErrInvalidResponse
		}
		switch op.Status {
		case "completed":
			return op, nil
		case "pending", "processing", "blocked":
			if err := c.pause(ctx); err != nil {
				return op, err
			}
		case "cancelled", "failed":
			return op, ErrOperationFailed
		default:
			return op, ErrInvalidResponse
		}
	}
}

// WaitStop polls the operation returned by API.Stop. Boat retries "failing"
// stops; "failed" and "superseded" are terminal. Use a context deadline.
func (c *Client) WaitStop(ctx context.Context, sandboxID, stopID string) (api.StopOperation, error) {
	for {
		result, err := c.API().GetStop(ctx, sandboxID, stopID)
		if err != nil {
			return api.StopOperation{}, err
		}
		op := result.Stop
		if op.ID != stopID || result.ID != sandboxID {
			return op, ErrInvalidResponse
		}
		switch op.Status {
		case "completed":
			return op, nil
		case "pending", "failing":
			if err := c.pause(ctx); err != nil {
				return op, err
			}
		case "failed", "superseded":
			return op, ErrOperationFailed
		default:
			return op, ErrInvalidResponse
		}
	}
}
