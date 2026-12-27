package boat

import (
	"context"

	"github.com/caelurium/boat-sdk-go/api"
)

// Me: Get current Boat user.
// GET /me
func (a API) Me(ctx context.Context, p api.MeParams) (*api.MeResponse, error) {
	e := route("GET", "me")
	e.stringParam("include", p.Include)
	return call[api.MeResponse](ctx, a, e, nil)
}

// ListOrganizations: List organizations.
// GET /orgs
func (a API) ListOrganizations(ctx context.Context) (*api.OrgListResponse, error) {
	e := route("GET", "orgs")
	return call[api.OrgListResponse](ctx, a, e, nil)
}

// UpdateOrganization: Update organization settings.
// PATCH /orgs/{org}
func (a API) UpdateOrganization(ctx context.Context, org string, body api.UpdateOrganizationRequest) (*api.UpdateOrganizationResponse, error) {
	e := route("PATCH", "orgs/{org}", org)
	e.bare = true
	return call[api.UpdateOrganizationResponse](ctx, a, e, body)
}

// SetActiveOrganization: Set the active organization.
// PATCH /orgs/active
func (a API) SetActiveOrganization(ctx context.Context, body api.ActiveOrgUpdateRequest) (*api.ActiveOrgResponse, error) {
	e := route("PATCH", "orgs/active")
	return call[api.ActiveOrgResponse](ctx, a, e, body)
}

// GetDataRetention: Get account data-retention policy.
// GET /account/data-retention
func (a API) GetDataRetention(ctx context.Context) (*api.DataRetentionPolicyResponse, error) {
	e := route("GET", "account/data-retention")
	return call[api.DataRetentionPolicyResponse](ctx, a, e, nil)
}

// UpdateDataRetention: Update account data-retention policy.
// PATCH /account/data-retention
func (a API) UpdateDataRetention(ctx context.Context, body api.DataRetentionUpdateRequest) (*api.DataRetentionPolicyResponse, error) {
	e := route("PATCH", "account/data-retention")
	return call[api.DataRetentionPolicyResponse](ctx, a, e, body)
}
