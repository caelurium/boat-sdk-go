package boat

import (
	"context"

	"github.com/caelurium/boat-sdk-go/api"
)

// GetAIProxy: Get AI credentials proxy.
// GET /ai-proxy
func (a API) GetAIProxy(ctx context.Context, p api.GetAIProxyParams) (*api.AIProxySettings, error) {
	e := route("GET", "ai-proxy")
	e.stringParam("org", p.Org)
	e.optionalHeader("X-Boat-Org", p.XBoatOrg)
	return call[api.AIProxySettings](ctx, a, e, nil)
}

// UpdateAIProxy: Turn the AI credentials proxy on or off.
// PUT /ai-proxy
func (a API) UpdateAIProxy(ctx context.Context, p api.UpdateAIProxyParams, body api.UpdateAIProxyRequest) (*api.AIProxySettings, error) {
	e := route("PUT", "ai-proxy")
	e.stringParam("org", p.Org)
	e.optionalHeader("X-Boat-Org", p.XBoatOrg)
	return call[api.AIProxySettings](ctx, a, e, body)
}

// GetAIUsage: Get AI usage.
// GET /ai-usage
func (a API) GetAIUsage(ctx context.Context, p api.GetAIUsageParams) (*api.AccountAIUsageResponse, error) {
	e := route("GET", "ai-usage")
	e.intParam("days", p.Days)
	e.stringParam("profile", p.Profile)
	e.stringParam("since", p.Since)
	e.stringParam("include", p.Include)
	e.stringParam("org", p.Org)
	e.optionalHeader("X-Boat-Org", p.XBoatOrg)
	return call[api.AccountAIUsageResponse](ctx, a, e, nil)
}

// GetSandboxAIUsage: Get sandbox AI usage.
// GET /sandboxes/{sandboxId}/ai-usage
func (a API) GetSandboxAIUsage(ctx context.Context, sandboxID string, p api.GetSandboxAIUsageParams) (*api.SandboxAIUsageResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/ai-usage", sandboxID)
	e.intParam("days", p.Days)
	return call[api.SandboxAIUsageResponse](ctx, a, e, nil)
}

// SetSandboxAIAccess: Block or unblock sandbox AI access.
// PUT /sandboxes/{sandboxId}/ai-access
func (a API) SetSandboxAIAccess(ctx context.Context, sandboxID string, body api.SetSandboxAIAccessRequest) (*api.SandboxAIAccessResponse, error) {
	e := route("PUT", "sandboxes/{sandboxId}/ai-access", sandboxID)
	return call[api.SandboxAIAccessResponse](ctx, a, e, body)
}
