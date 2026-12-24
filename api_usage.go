package boat

import (
	"context"

	"github.com/caelurium/boat-sdk-go/api"
)

// UsageByLabel: Get usage by label.
// GET /usage
func (a API) UsageByLabel(ctx context.Context, p api.UsageByLabelParams) (*api.UsageByLabelResponse, error) {
	e := route("GET", "usage")
	e.query.Set("groupBy", p.GroupBy)
	e.stringParam("since", p.Since)
	e.stringParam("until", p.Until)
	e.stringParam("org", p.Org)
	e.optionalHeader("X-Boat-Org", p.XBoatOrg)
	return call[api.UsageByLabelResponse](ctx, a, e, nil)
}

// SandboxActivity: Get sandbox activity.
// GET /sandboxes/activity
func (a API) SandboxActivity(ctx context.Context, p api.SandboxActivityParams) (*api.SandboxActivityResponse, error) {
	e := route("GET", "sandboxes/activity")
	e.stringParam("org", p.Org)
	e.optionalHeader("X-Boat-Org", p.XBoatOrg)
	e.stringParam("tz", p.Tz)
	e.stringParam("day", p.Day)
	return call[api.SandboxActivityResponse](ctx, a, e, nil)
}

// SandboxCosts: Get sandbox costs this month.
// GET /sandboxes/costs
func (a API) SandboxCosts(ctx context.Context, p api.SandboxCostsParams) (*api.SandboxCostsResponse, error) {
	e := route("GET", "sandboxes/costs")
	e.stringParam("org", p.Org)
	e.optionalHeader("X-Boat-Org", p.XBoatOrg)
	e.stringParam("include", p.Include)
	return call[api.SandboxCostsResponse](ctx, a, e, nil)
}

// AgentActivity: Get agent activity.
// GET /agents/activity
func (a API) AgentActivity(ctx context.Context, p api.AgentActivityParams) (*api.AgentActivityResponse, error) {
	e := route("GET", "agents/activity")
	e.stringParam("org", p.Org)
	e.optionalHeader("X-Boat-Org", p.XBoatOrg)
	return call[api.AgentActivityResponse](ctx, a, e, nil)
}

// Spend: Get spend by creator.
// GET /spend
func (a API) Spend(ctx context.Context, p api.SpendParams) (*api.SpendResponse, error) {
	e := route("GET", "spend")
	e.stringParam("org", p.Org)
	e.optionalHeader("X-Boat-Org", p.XBoatOrg)
	return call[api.SpendResponse](ctx, a, e, nil)
}

// Usage: Get boat usage.
// GET /sandboxes/{sandboxId}/usage
func (a API) Usage(ctx context.Context, sandboxID string, p api.UsageParams) (*api.SandboxUsageResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/usage", sandboxID)
	e.stringParam("since", p.Since)
	e.stringParam("until", p.Until)
	e.stringParam("include", p.Include)
	return call[api.SandboxUsageResponse](ctx, a, e, nil)
}

// SandboxPeriods: List sandbox wake periods.
// GET /sandboxes/{sandboxId}/periods
func (a API) SandboxPeriods(ctx context.Context, sandboxID string, p api.SandboxPeriodsParams) (*api.SandboxPeriodsResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/periods", sandboxID)
	e.stringParam("since", p.Since)
	e.stringParam("until", p.Until)
	e.intParam("limit", p.Limit)
	return call[api.SandboxPeriodsResponse](ctx, a, e, nil)
}

// Metrics: Get boat metrics.
// GET /sandboxes/{sandboxId}/metrics
func (a API) Metrics(ctx context.Context, sandboxID string, p api.MetricsParams) (*api.SandboxMetricsResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/metrics", sandboxID)
	e.stringParam("range", p.Range)
	return call[api.SandboxMetricsResponse](ctx, a, e, nil)
}
