package boat

import (
	"context"

	"github.com/caelurium/boat-sdk-go/api"
)

// ListNamedSnapshots: List named snapshots.
// GET /named-snapshots
func (a API) ListNamedSnapshots(ctx context.Context) (*api.NamedSnapshotListResponse, error) {
	e := route("GET", "named-snapshots")
	return call[api.NamedSnapshotListResponse](ctx, a, e, nil)
}

// SaveNamedSnapshot: Save a named snapshot.
// POST /named-snapshots
func (a API) SaveNamedSnapshot(ctx context.Context, body api.NamedSnapshotSaveRequest) (*api.NamedSnapshotSavingResponse, error) {
	e := route("POST", "named-snapshots")
	return call[api.NamedSnapshotSavingResponse](ctx, a, e, body)
}

// GetNamedSnapshot: Get a named snapshot.
// GET /named-snapshots/{name}
func (a API) GetNamedSnapshot(ctx context.Context, name string) (*api.NamedSnapshotInfoResponse, error) {
	e := route("GET", "named-snapshots/{name}", name)
	return call[api.NamedSnapshotInfoResponse](ctx, a, e, nil)
}

// DeleteNamedSnapshot: Remove a named snapshot.
// DELETE /named-snapshots/{name}
func (a API) DeleteNamedSnapshot(ctx context.Context, name string) (*api.NamedSnapshotDeletedResponse, error) {
	e := route("DELETE", "named-snapshots/{name}", name)
	return call[api.NamedSnapshotDeletedResponse](ctx, a, e, nil)
}

// ListSavedSnapshots: List saved snapshots.
// GET /saved-snapshots
func (a API) ListSavedSnapshots(ctx context.Context, p api.ListSavedSnapshotsParams) (*api.SavedSnapshotListResponse, error) {
	e := route("GET", "saved-snapshots")
	e.stringParam("org", p.Org)
	e.optionalHeader("X-Boat-Org", p.XBoatOrg)
	e.stringParam("name", p.Name)
	e.stringParam("namePrefix", p.NamePrefix)
	e.stringParam("include", p.Include)
	return call[api.SavedSnapshotListResponse](ctx, a, e, nil)
}

// SaveSavedSnapshot: Save a saved snapshot.
// POST /saved-snapshots
func (a API) SaveSavedSnapshot(ctx context.Context, body api.SavedSnapshotSaveRequest) (*api.SavedSnapshotSavingResponse, error) {
	e := route("POST", "saved-snapshots")
	return call[api.SavedSnapshotSavingResponse](ctx, a, e, body)
}

// GetSavedSnapshot: Get a saved snapshot.
// GET /saved-snapshots/{name}
func (a API) GetSavedSnapshot(ctx context.Context, name string, p api.GetSavedSnapshotParams) (*api.SavedSnapshotInfoResponse, error) {
	e := route("GET", "saved-snapshots/{name}", name)
	e.stringParam("include", p.Include)
	return call[api.SavedSnapshotInfoResponse](ctx, a, e, nil)
}

// DeleteSavedSnapshot: Remove a saved snapshot.
// DELETE /saved-snapshots/{name}
func (a API) DeleteSavedSnapshot(ctx context.Context, name string) (*api.SavedSnapshotDeletedResponse, error) {
	e := route("DELETE", "saved-snapshots/{name}", name)
	return call[api.SavedSnapshotDeletedResponse](ctx, a, e, nil)
}

// ListSnapshotShares: List share codes of a saved snapshot.
// GET /saved-snapshots/{name}/shares
func (a API) ListSnapshotShares(ctx context.Context, name string) (*api.NamedSnapshotShareListResponse, error) {
	e := route("GET", "saved-snapshots/{name}/shares", name)
	return call[api.NamedSnapshotShareListResponse](ctx, a, e, nil)
}

// CreateSnapshotShare: Share a saved snapshot.
// POST /saved-snapshots/{name}/shares
func (a API) CreateSnapshotShare(ctx context.Context, name string) (*api.NamedSnapshotShareCreatedResponse, error) {
	e := route("POST", "saved-snapshots/{name}/shares", name)
	return call[api.NamedSnapshotShareCreatedResponse](ctx, a, e, nil)
}

// RevokeSnapshotShare: Revoke a share code.
// DELETE /saved-snapshots/{name}/shares/{shareId}
func (a API) RevokeSnapshotShare(ctx context.Context, name string, shareID string) (*api.NamedSnapshotShareRevokedResponse, error) {
	e := route("DELETE", "saved-snapshots/{name}/shares/{shareId}", name, shareID)
	return call[api.NamedSnapshotShareRevokedResponse](ctx, a, e, nil)
}
