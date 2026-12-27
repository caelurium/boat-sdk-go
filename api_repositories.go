package boat

import (
	"context"

	"github.com/caelurium/boat-sdk-go/api"
)

// Repos: List GitHub repositories available to Boat.
// GET /repos
func (a API) Repos(ctx context.Context, p api.ReposParams) (*api.ReposResponse, error) {
	e := route("GET", "repos")
	e.boolParam("sync", p.Sync)
	e.intParam("limit", p.Limit)
	e.stringParam("cursor", p.Cursor)
	e.stringParam("sort", p.Sort)
	e.stringParam("q", p.Q)
	e.boolParam("selected", p.Selected)
	return call[api.ReposResponse](ctx, a, e, nil)
}

// SelectRepo: Select repository for sandboxes.
// POST /repos
func (a API) SelectRepo(ctx context.Context, body api.RepoSelectionRequest) (*api.RepoSelectionResponse, error) {
	e := route("POST", "repos")
	return call[api.RepoSelectionResponse](ctx, a, e, body)
}

// RepoBranches: List a repository's branches.
// GET /repos/{repositoryId}/branches
func (a API) RepoBranches(ctx context.Context, repositoryID string) (*api.RepoBranchesResponse, error) {
	e := route("GET", "repos/{repositoryId}/branches", repositoryID)
	return call[api.RepoBranchesResponse](ctx, a, e, nil)
}
