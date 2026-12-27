package boat

import (
	"context"

	"github.com/caelurium/boat-sdk-go/api"
)

// ListSnapshots: List snapshots.
// GET /snapshots
func (a API) ListSnapshots(ctx context.Context, p api.ListSnapshotsParams) (*api.SnapshotListResponse, error) {
	e := route("GET", "snapshots")
	e.intParam("limit", p.Limit)
	e.stringParam("cursor", p.Cursor)
	e.stringParam("sort", p.Sort)
	return call[api.SnapshotListResponse](ctx, a, e, nil)
}

// ListSandboxSnapshots: List boat snapshots.
// GET /sandboxes/{sandboxId}/snapshots
func (a API) ListSandboxSnapshots(ctx context.Context, sandboxID string, p api.ListSandboxSnapshotsParams) (*api.SnapshotListResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/snapshots", sandboxID)
	e.intParam("limit", p.Limit)
	e.stringParam("cursor", p.Cursor)
	e.stringParam("sort", p.Sort)
	return call[api.SnapshotListResponse](ctx, a, e, nil)
}

// DeleteSandboxSnapshots: Permanently delete all snapshots of a sandbox.
// DELETE /sandboxes/{sandboxId}/snapshots
func (a API) DeleteSandboxSnapshots(ctx context.Context, sandboxID string, p api.DeleteSandboxSnapshotsParams) (*api.DeletionOperationListResponse, error) {
	e := route("DELETE", "sandboxes/{sandboxId}/snapshots", sandboxID)
	e.header.Set("X-Ascii-Confirm-Delete", p.XASCIIConfirmDelete)
	return call[api.DeletionOperationListResponse](ctx, a, e, nil)
}

// GetLatestSandboxSnapshot: Get latest boat snapshot.
// GET /sandboxes/{sandboxId}/snapshots/latest
func (a API) GetLatestSandboxSnapshot(ctx context.Context, sandboxID string) (*api.SnapshotLatestResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/snapshots/latest", sandboxID)
	return call[api.SnapshotLatestResponse](ctx, a, e, nil)
}

// DeleteSnapshot: Permanently delete snapshot data.
// DELETE /snapshots/{snapshotId}
func (a API) DeleteSnapshot(ctx context.Context, snapshotID string, p api.DeleteSnapshotParams) (*api.DeletionOperationResponse, error) {
	e := route("DELETE", "snapshots/{snapshotId}", snapshotID)
	e.header.Set("X-Ascii-Confirm-Delete", p.XASCIIConfirmDelete)
	return call[api.DeletionOperationResponse](ctx, a, e, nil)
}

// GetSnapshotTree: Get snapshot file tree.
// GET /snapshots/{snapshotId}/tree
func (a API) GetSnapshotTree(ctx context.Context, snapshotID string) (*api.SnapshotTreeResponse, error) {
	e := route("GET", "snapshots/{snapshotId}/tree", snapshotID)
	return call[api.SnapshotTreeResponse](ctx, a, e, nil)
}

// CompareSnapshots: Compare two snapshots.
// GET /snapshots/{snapshotId}/compare
func (a API) CompareSnapshots(ctx context.Context, snapshotID string, p api.CompareSnapshotsParams) (*api.SnapshotCompareResponse, error) {
	e := route("GET", "snapshots/{snapshotId}/compare", snapshotID)
	e.stringParam("with", p.With)
	return call[api.SnapshotCompareResponse](ctx, a, e, nil)
}

// GetSnapshotFile: Download a file or folder from a snapshot. Close the response body when finished.
// GET /snapshots/{snapshotId}/files
func (a API) GetSnapshotFile(ctx context.Context, snapshotID string, p api.GetSnapshotFileParams) (*Download, error) {
	e := route("GET", "snapshots/{snapshotId}/files", snapshotID)
	e.stringParam("path", p.Path)
	return download(ctx, a, e)
}

// CreateSnapshotDownloadURL: Get a download URL for a snapshot file or folder.
// POST /snapshots/{snapshotId}/files/download-url
func (a API) CreateSnapshotDownloadURL(ctx context.Context, snapshotID string, body api.SnapshotFileURLRequest) (*api.SnapshotFileURLResponse, error) {
	e := route("POST", "snapshots/{snapshotId}/files/download-url", snapshotID)
	return call[api.SnapshotFileURLResponse](ctx, a, e, body)
}

// DownloadSnapshotFileWithTicket: Download a snapshot file or folder with a signed URL. Close the response body when finished.
// GET /snapshots/{snapshotId}/files/download
func (a API) DownloadSnapshotFileWithTicket(ctx context.Context, snapshotID string, p api.DownloadSnapshotFileWithTicketParams) (*Download, error) {
	e := route("GET", "snapshots/{snapshotId}/files/download", snapshotID)
	e.query.Set("ticket", p.Ticket)
	e.public = true
	return download(ctx, a, e)
}

// GetSnapshotDownload: Get snapshot download.
// GET /snapshots/{snapshotId}/download
func (a API) GetSnapshotDownload(ctx context.Context, snapshotID string) (*api.SnapshotDownloadResponse, error) {
	e := route("GET", "snapshots/{snapshotId}/download", snapshotID)
	return call[api.SnapshotDownloadResponse](ctx, a, e, nil)
}
