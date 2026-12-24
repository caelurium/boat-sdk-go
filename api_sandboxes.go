package boat

import (
	"context"

	"github.com/caelurium/boat-sdk-go/api"
)

// GetDeletionOperation: Get deletion operation.
// GET /deletion-operations/{operationId}
func (a API) GetDeletionOperation(ctx context.Context, operationID string) (*api.DeletionOperationResponse, error) {
	e := route("GET", "deletion-operations/{operationId}", operationID)
	return call[api.DeletionOperationResponse](ctx, a, e, nil)
}

// Sandboxes: List sandboxes.
// GET /sandboxes
func (a API) Sandboxes(ctx context.Context, p api.SandboxesParams) (*api.SandboxListResponse, error) {
	e := route("GET", "sandboxes")
	e.stringParam("org", p.Org)
	e.optionalHeader("X-Boat-Org", p.XBoatOrg)
	e.intParam("limit", p.Limit)
	e.stringParam("cursor", p.Cursor)
	e.stringParam("sort", p.Sort)
	e.stringParam("orderBy", p.OrderBy)
	e.stringParam("state", p.State)
	e.stringParam("createdById", p.CreatedByID)
	e.stringParam("createdByApiKeyId", p.CreatedByAPIKeyID)
	e.boolParam("ci", p.CI)
	e.stringParam("type", p.Type)
	e.stringParam("environment", p.Environment)
	e.stringParam("environmentId", p.EnvironmentID)
	e.stringParam("network", p.Network)
	e.stringParam("snapshots", p.Snapshots)
	e.stringParam("q", p.Q)
	e.stringParam("name", p.Name)
	e.stringParam("namePrefix", p.NamePrefix)
	e.stringParam("stoppedBefore", p.StoppedBefore)
	e.boolParam("dataExpired", p.DataExpired)
	e.stringParam("from", p.From)
	e.stringParam("day", p.Day)
	e.stringParam("tz", p.Tz)
	e.query["label"] = p.Label
	e.stringParam("include", p.Include)
	return call[api.SandboxListResponse](ctx, a, e, nil)
}

// Create: Create sandbox.
// POST /sandboxes
func (a API) Create(ctx context.Context, p api.CreateParams, body api.CreateSandboxRequest) (*api.CreateSandboxResponse, error) {
	e := route("POST", "sandboxes")
	e.optionalHeader("Idempotency-Key", p.IdempotencyKey)
	e.stringParam("org", p.Org)
	e.optionalHeader("X-Boat-Org", p.XBoatOrg)
	return call[api.CreateSandboxResponse](ctx, a, e, body)
}

// Get: Get sandbox.
// GET /sandboxes/{sandboxId}
func (a API) Get(ctx context.Context, sandboxID string, p api.GetParams) (*api.SandboxInfoResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}", sandboxID)
	e.stringParam("include", p.Include)
	return call[api.SandboxInfoResponse](ctx, a, e, nil)
}

// Update: Update sandbox.
// PATCH /sandboxes/{sandboxId}
func (a API) Update(ctx context.Context, sandboxID string, body api.UpdateSandboxRequest) (*api.SandboxInfoResponse, error) {
	e := route("PATCH", "sandboxes/{sandboxId}", sandboxID)
	return call[api.SandboxInfoResponse](ctx, a, e, body)
}

// DeleteSandbox: Permanently delete sandbox data.
// DELETE /sandboxes/{sandboxId}
func (a API) DeleteSandbox(ctx context.Context, sandboxID string, p api.DeleteSandboxParams) (*api.DeletionOperationResponse, error) {
	e := route("DELETE", "sandboxes/{sandboxId}", sandboxID)
	e.header.Set("X-Ascii-Confirm-Delete", p.XASCIIConfirmDelete)
	return call[api.DeletionOperationResponse](ctx, a, e, nil)
}

// Stop: Stop and archive sandbox.
// POST /sandboxes/{sandboxId}/stop
func (a API) Stop(ctx context.Context, sandboxID string, body api.StopRequest) (*api.SandboxActionResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/stop", sandboxID)
	return call[api.SandboxActionResponse](ctx, a, e, body)
}

// Share: Share sandbox with the organization.
// POST /sandboxes/{sandboxId}/share
func (a API) Share(ctx context.Context, sandboxID string) (*api.ShareResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/share", sandboxID)
	e.bare = true
	return call[api.ShareResponse](ctx, a, e, nil)
}

// Unshare: Make an organization sandbox private.
// POST /sandboxes/{sandboxId}/unshare
func (a API) Unshare(ctx context.Context, sandboxID string) (*api.UnshareResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/unshare", sandboxID)
	e.bare = true
	return call[api.UnshareResponse](ctx, a, e, nil)
}

// Recover: Recover a sandbox that stopped responding.
// POST /sandboxes/{sandboxId}/recover
func (a API) Recover(ctx context.Context, sandboxID string) (*api.RecoverResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/recover", sandboxID)
	e.bare = true
	return call[api.RecoverResponse](ctx, a, e, nil)
}

// Resume: Resume sandbox.
// POST /sandboxes/{sandboxId}/resume
func (a API) Resume(ctx context.Context, sandboxID string, p api.ResumeParams, body api.ResumeRequest) (*api.SandboxActionResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/resume", sandboxID)
	e.stringParam("include", p.Include)
	return call[api.SandboxActionResponse](ctx, a, e, body)
}

// Fork: Fork sandbox.
// POST /sandboxes/{sandboxId}/fork
func (a API) Fork(ctx context.Context, sandboxID string, p api.ForkParams, body api.ForkRequest) (*api.SandboxActionResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/fork", sandboxID)
	e.optionalHeader("Idempotency-Key", p.IdempotencyKey)
	return call[api.SandboxActionResponse](ctx, a, e, body)
}

// GetStop: Get a stop by id.
// GET /sandboxes/{sandboxId}/stops/{stopId}
func (a API) GetStop(ctx context.Context, sandboxID string, stopID string) (*api.StopOperationResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/stops/{stopId}", sandboxID, stopID)
	return call[api.StopOperationResponse](ctx, a, e, nil)
}
