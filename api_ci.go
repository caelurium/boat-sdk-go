package boat

import (
	"context"

	"github.com/caelurium/boat-sdk-go/api"
)

// GetCIOverview: Get CI overview.
// GET /ci
func (a API) GetCIOverview(ctx context.Context, p api.GetCIOverviewParams) (*api.CIOverviewResponse, error) {
	e := route("GET", "ci")
	e.stringParam("account", p.Account)
	e.stringParam("repo", p.Repo)
	e.stringParam("sandbox", p.Sandbox)
	e.stringParam("from", p.From)
	e.stringParam("state", p.State)
	e.intParam("limit", p.Limit)
	e.stringParam("include", p.Include)
	return call[api.CIOverviewResponse](ctx, a, e, nil)
}

// ConnectCIGitHub: Connect GitHub for CI.
// POST /ci/connect
func (a API) ConnectCIGitHub(ctx context.Context, body api.CIConnectRequest) (*api.CIConnectResponse, error) {
	e := route("POST", "ci/connect")
	return call[api.CIConnectResponse](ctx, a, e, body)
}

// SetCIPublicRepos: Set CI public repositories.
// POST /ci/public
func (a API) SetCIPublicRepos(ctx context.Context, body api.CIPublicReposRequest) (*api.CIPublicReposResponse, error) {
	e := route("POST", "ci/public")
	return call[api.CIPublicReposResponse](ctx, a, e, body)
}

// GetCIJob: Get CI job.
// GET /ci/jobs/{jobId}
func (a API) GetCIJob(ctx context.Context, jobID string, p api.GetCIJobParams) (*api.CIJobResponse, error) {
	e := route("GET", "ci/jobs/{jobId}", jobID)
	e.stringParam("include", p.Include)
	return call[api.CIJobResponse](ctx, a, e, nil)
}

// GetCIJobLog: Get CI job log.
// GET /ci/jobs/{jobId}/logs
func (a API) GetCIJobLog(ctx context.Context, jobID string) (*api.CIJobLogResponse, error) {
	e := route("GET", "ci/jobs/{jobId}/logs", jobID)
	return call[api.CIJobLogResponse](ctx, a, e, nil)
}
