package boat

import (
	"context"

	"github.com/caelurium/boat-sdk-go/api"
)

// ReadFile: Read a file from a sandbox.
// GET /sandboxes/{sandboxId}/files
func (a API) ReadFile(ctx context.Context, sandboxID string, p api.ReadFileParams) (*api.FileReadResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/files", sandboxID)
	e.query.Set("path", p.Path)
	e.stringParam("encoding", p.Encoding)
	return call[api.FileReadResponse](ctx, a, e, nil)
}

// WriteFile: Write a file in a sandbox.
// PUT /sandboxes/{sandboxId}/files
func (a API) WriteFile(ctx context.Context, sandboxID string, body api.FileWriteRequest) (*api.FileWriteResponse, error) {
	e := route("PUT", "sandboxes/{sandboxId}/files", sandboxID)
	return call[api.FileWriteResponse](ctx, a, e, body)
}

// DeleteFile: Delete a file or directory in a sandbox.
// DELETE /sandboxes/{sandboxId}/files
func (a API) DeleteFile(ctx context.Context, sandboxID string, p api.DeleteFileParams) (*api.FileDeleteResponse, error) {
	e := route("DELETE", "sandboxes/{sandboxId}/files", sandboxID)
	e.query.Set("path", p.Path)
	e.boolParam("recursive", p.Recursive)
	return call[api.FileDeleteResponse](ctx, a, e, nil)
}

// ListFiles: List a directory in a sandbox.
// GET /sandboxes/{sandboxId}/files/list
func (a API) ListFiles(ctx context.Context, sandboxID string, p api.ListFilesParams) (*api.FileListResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/files/list", sandboxID)
	e.stringParam("path", p.Path)
	return call[api.FileListResponse](ctx, a, e, nil)
}

// GetFileInfo: Get file or directory details in a sandbox.
// GET /sandboxes/{sandboxId}/files/info
func (a API) GetFileInfo(ctx context.Context, sandboxID string, p api.GetFileInfoParams) (*api.FileInfoResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/files/info", sandboxID)
	e.query.Set("path", p.Path)
	return call[api.FileInfoResponse](ctx, a, e, nil)
}

// SearchFiles: Search files by name in a sandbox.
// GET /sandboxes/{sandboxId}/files/search
func (a API) SearchFiles(ctx context.Context, sandboxID string, p api.SearchFilesParams) (*api.FileSearchResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/files/search", sandboxID)
	e.stringParam("path", p.Path)
	e.query.Set("pattern", p.Pattern)
	return call[api.FileSearchResponse](ctx, a, e, nil)
}

// FindInFiles: Find text in sandbox files.
// GET /sandboxes/{sandboxId}/files/find
func (a API) FindInFiles(ctx context.Context, sandboxID string, p api.FindInFilesParams) (*api.FileFindResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/files/find", sandboxID)
	e.stringParam("path", p.Path)
	e.query.Set("pattern", p.Pattern)
	e.boolParam("regex", p.Regex)
	return call[api.FileFindResponse](ctx, a, e, nil)
}

// ListFileChanges: List uncommitted changes in a sandbox's git checkouts.
// GET /sandboxes/{sandboxId}/files/changes
func (a API) ListFileChanges(ctx context.Context, sandboxID string) (*api.FileChangesResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/files/changes", sandboxID)
	return call[api.FileChangesResponse](ctx, a, e, nil)
}

// ReadFileBase: Read a file as of its checkout's last commit.
// GET /sandboxes/{sandboxId}/files/base
func (a API) ReadFileBase(ctx context.Context, sandboxID string, p api.ReadFileBaseParams) (*api.FileReadResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/files/base", sandboxID)
	e.query.Set("path", p.Path)
	return call[api.FileReadResponse](ctx, a, e, nil)
}

// CreateFolder: Create a directory in a sandbox.
// POST /sandboxes/{sandboxId}/files/folder
func (a API) CreateFolder(ctx context.Context, sandboxID string, body api.FileFolderRequest) (*api.FileInfoResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/files/folder", sandboxID)
	return call[api.FileInfoResponse](ctx, a, e, body)
}

// MoveFile: Move or rename a file or directory in a sandbox.
// POST /sandboxes/{sandboxId}/files/move
func (a API) MoveFile(ctx context.Context, sandboxID string, body api.FileMoveRequest) (*api.FileMoveResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/files/move", sandboxID)
	return call[api.FileMoveResponse](ctx, a, e, body)
}

// SetFilePermissions: Set file permissions in a sandbox.
// POST /sandboxes/{sandboxId}/files/permissions
func (a API) SetFilePermissions(ctx context.Context, sandboxID string, body api.FilePermissionsRequest) (*api.FileInfoResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/files/permissions", sandboxID)
	return call[api.FileInfoResponse](ctx, a, e, body)
}

// ReplaceInFiles: Replace text in sandbox files.
// POST /sandboxes/{sandboxId}/files/replace
func (a API) ReplaceInFiles(ctx context.Context, sandboxID string, body api.FileReplaceRequest) (*api.FileReplaceResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/files/replace", sandboxID)
	return call[api.FileReplaceResponse](ctx, a, e, body)
}

// CreateDownloadURL: Get a download URL for a sandbox file.
// POST /sandboxes/{sandboxId}/files/download-url
func (a API) CreateDownloadURL(ctx context.Context, sandboxID string, body api.FileURLRequest) (*api.FileURLResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/files/download-url", sandboxID)
	return call[api.FileURLResponse](ctx, a, e, body)
}

// CreateUploadURL: Get an upload URL for a sandbox file.
// POST /sandboxes/{sandboxId}/files/upload-url
func (a API) CreateUploadURL(ctx context.Context, sandboxID string, body api.FileURLRequest) (*api.FileURLResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/files/upload-url", sandboxID)
	return call[api.FileURLResponse](ctx, a, e, body)
}

// Artifact: Download a sandbox artifact. Close the response body when finished.
// GET /sandboxes/{sandboxId}/artifacts
func (a API) Artifact(ctx context.Context, sandboxID string, p api.ArtifactParams) (*Download, error) {
	e := route("GET", "sandboxes/{sandboxId}/artifacts", sandboxID)
	e.query.Set("path", p.Path)
	return download(ctx, a, e)
}
