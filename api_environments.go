package boat

import (
	"context"
	"strings"

	"github.com/caelurium/boat-sdk-go/api"
)

// Secrets: Get Boat secrets setup.
// GET /secrets
func (a API) Secrets(ctx context.Context) (*api.SecretsResponse, error) {
	e := route("GET", "secrets")
	return call[api.SecretsResponse](ctx, a, e, nil)
}

// UpdateSecrets: Update Boat secrets setup.
// POST /secrets
func (a API) UpdateSecrets(ctx context.Context, body api.SecretsUpdateRequest) (*api.SecretsResponse, error) {
	e := route("POST", "secrets")
	return call[api.SecretsResponse](ctx, a, e, body)
}

// Environment routes select the organization by query, ignoring X-Boat-Org.
func (a API) environment(method, path, org string, segments ...string) endpoint {
	e := route(method, path, segments...)
	if org == "" {
		org = a.client.Org
	}
	e.stringParam("org", org)
	e.bare = true
	return e
}

// Environments: List Sandbox environments.
// GET /environments
func (a API) Environments(ctx context.Context, p api.EnvironmentsParams) (*api.SandboxEnvironmentListResponse, error) {
	e := a.environment("GET", "environments", p.Org)
	e.stringParam("include", strings.Join(p.Include, ","))
	return call[api.SandboxEnvironmentListResponse](ctx, a, e, nil)
}

// CreateEnvironment: Create a sandbox environment.
// POST /environments
func (a API) CreateEnvironment(ctx context.Context, p api.CreateEnvironmentParams, body api.CreateSandboxEnvironmentRequest) (*api.SandboxEnvironmentListResponse, error) {
	e := a.environment("POST", "environments", p.Org)
	return call[api.SandboxEnvironmentListResponse](ctx, a, e, body)
}

// UpdateEnvironment: Update a sandbox environment.
// PUT /environments/{environmentId}
func (a API) UpdateEnvironment(ctx context.Context, environmentID string, p api.UpdateEnvironmentParams, body api.UpdateSandboxEnvironmentRequest) (*api.SandboxEnvironmentResponse, error) {
	e := a.environment("PUT", "environments/{environmentId}", p.Org, environmentID)
	e.stringParam("include", strings.Join(p.Include, ","))
	return call[api.SandboxEnvironmentResponse](ctx, a, e, body)
}

// DeleteEnvironment: Delete a sandbox environment.
// DELETE /environments/{environmentId}
func (a API) DeleteEnvironment(ctx context.Context, environmentID string, p api.DeleteEnvironmentParams) (*api.SandboxEnvironmentResponse, error) {
	e := a.environment("DELETE", "environments/{environmentId}", p.Org, environmentID)
	return call[api.SandboxEnvironmentResponse](ctx, a, e, nil)
}

// UpgradeEnvironment: Upgrade sandboxes to an environment's latest version.
// POST /environments/{environmentId}/upgrade
func (a API) UpgradeEnvironment(ctx context.Context, environmentID string, p api.UpgradeEnvironmentParams, body api.UpgradeSandboxEnvironmentRequest) (*api.UpgradeSandboxEnvironmentResponse, error) {
	e := a.environment("POST", "environments/{environmentId}/upgrade", p.Org, environmentID)
	return call[api.UpgradeSandboxEnvironmentResponse](ctx, a, e, body)
}

// SetEnvironmentVar: Set one environment variable.
// PUT /environments/{environmentId}/vars/{key}
func (a API) SetEnvironmentVar(ctx context.Context, environmentID string, key string, p api.SetEnvironmentVarParams, body api.SetEnvironmentVarRequest) (*api.EnvironmentItemChangeResponse, error) {
	e := a.environment("PUT", "environments/{environmentId}/vars/{key}", p.Org, environmentID, key)
	return call[api.EnvironmentItemChangeResponse](ctx, a, e, body)
}

// DeleteEnvironmentVar: Remove one environment variable.
// DELETE /environments/{environmentId}/vars/{key}
func (a API) DeleteEnvironmentVar(ctx context.Context, environmentID string, key string, p api.DeleteEnvironmentVarParams) (*api.EnvironmentItemChangeResponse, error) {
	e := a.environment("DELETE", "environments/{environmentId}/vars/{key}", p.Org, environmentID, key)
	return call[api.EnvironmentItemChangeResponse](ctx, a, e, nil)
}

// SetEnvironmentSecretFile: Write one secret file.
// PUT /environments/{environmentId}/secret-files
func (a API) SetEnvironmentSecretFile(ctx context.Context, environmentID string, p api.SetEnvironmentSecretFileParams, body api.SetEnvironmentSecretFileRequest) (*api.EnvironmentItemChangeResponse, error) {
	e := a.environment("PUT", "environments/{environmentId}/secret-files", p.Org, environmentID)
	return call[api.EnvironmentItemChangeResponse](ctx, a, e, body)
}

// DeleteEnvironmentSecretFile: Remove one secret file.
// DELETE /environments/{environmentId}/secret-files
func (a API) DeleteEnvironmentSecretFile(ctx context.Context, environmentID string, p api.DeleteEnvironmentSecretFileParams) (*api.EnvironmentItemChangeResponse, error) {
	e := a.environment("DELETE", "environments/{environmentId}/secret-files", p.Org, environmentID)
	e.query.Set("path", p.Path)
	return call[api.EnvironmentItemChangeResponse](ctx, a, e, nil)
}

// AddEnvironmentRepo: Add a repository to an environment.
// POST /environments/{environmentId}/repos
func (a API) AddEnvironmentRepo(ctx context.Context, environmentID string, p api.AddEnvironmentRepoParams, body api.AddEnvironmentRepoRequest) (*api.EnvironmentItemChangeResponse, error) {
	e := a.environment("POST", "environments/{environmentId}/repos", p.Org, environmentID)
	return call[api.EnvironmentItemChangeResponse](ctx, a, e, body)
}

// DeleteEnvironmentRepo: Remove a repository from an environment.
// DELETE /environments/{environmentId}/repos/{repositoryId}
func (a API) DeleteEnvironmentRepo(ctx context.Context, environmentID string, repositoryID string, p api.DeleteEnvironmentRepoParams) (*api.EnvironmentItemChangeResponse, error) {
	e := a.environment("DELETE", "environments/{environmentId}/repos/{repositoryId}", p.Org, environmentID, repositoryID)
	return call[api.EnvironmentItemChangeResponse](ctx, a, e, nil)
}
