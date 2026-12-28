package boat

import (
	"context"
	"strconv"
	"strings"

	"github.com/caelurium/boat-sdk-go/api"
)

// GetCallerAddress: Get the caller's address.
// GET /caller-address
func (a API) GetCallerAddress(ctx context.Context) (*api.CallerAddressResponse, error) {
	e := route("GET", "caller-address")
	return call[api.CallerAddressResponse](ctx, a, e, nil)
}

// Desktop: Get desktop streaming URL.
// POST /sandboxes/{sandboxId}/desktop
func (a API) Desktop(ctx context.Context, sandboxID string, p api.DesktopParams, body api.DesktopRequest) (*api.DesktopResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/desktop", sandboxID)
	e.intParam("vnc", p.VNC)
	e.stringParam("theme", p.Theme)
	return call[api.DesktopResponse](ctx, a, e, body)
}

// Browser: Get browser streaming URL.
// POST /sandboxes/{sandboxId}/browser
func (a API) Browser(ctx context.Context, sandboxID string, p api.BrowserParams, body api.BrowserRequest) (*api.BrowserResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/browser", sandboxID)
	e.stringParam("theme", p.Theme)
	return call[api.BrowserResponse](ctx, a, e, body)
}

// HostPort: Expose a sandbox port on a public HTTPS URL.
// POST /sandboxes/{sandboxId}/host
func (a API) HostPort(ctx context.Context, sandboxID string, body api.HostPortRequest) (*api.HostPortResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/host", sandboxID)
	return call[api.HostPortResponse](ctx, a, e, body)
}

// ListHostedPorts: List a sandbox's hosted ports.
// GET /sandboxes/{sandboxId}/ports
func (a API) ListHostedPorts(ctx context.Context, sandboxID string) (*api.HostedPortListResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/ports", sandboxID)
	return call[api.HostedPortListResponse](ctx, a, e, nil)
}

// UnhostPort: Stop hosting a sandbox port.
// DELETE /sandboxes/{sandboxId}/ports/{port}
func (a API) UnhostPort(ctx context.Context, sandboxID string, port int) (*api.UnhostPortResponse, error) {
	e := route("DELETE", "sandboxes/{sandboxId}/ports/{port}", sandboxID, strconv.Itoa(port))
	return call[api.UnhostPortResponse](ctx, a, e, nil)
}

// GetNetworkPolicy: Get a sandbox's network policy.
// GET /sandboxes/{sandboxId}/network
func (a API) GetNetworkPolicy(ctx context.Context, sandboxID string, p api.GetNetworkPolicyParams) (*api.NetworkPolicyResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/network", sandboxID)
	e.stringParam("include", strings.Join(p.Include, ","))
	return call[api.NetworkPolicyResponse](ctx, a, e, nil)
}

// SetNetworkPolicy: Update a sandbox's network policy.
// PUT /sandboxes/{sandboxId}/network
func (a API) SetNetworkPolicy(ctx context.Context, sandboxID string, p api.SetNetworkPolicyParams, body api.NetworkPolicyRequest) (*api.NetworkPolicyResponse, error) {
	e := route("PUT", "sandboxes/{sandboxId}/network", sandboxID)
	e.stringParam("include", strings.Join(p.Include, ","))
	return call[api.NetworkPolicyResponse](ctx, a, e, body)
}

// SSHKey: Configure sandbox SSH key.
// POST /sandboxes/{sandboxId}/sshkey
func (a API) SSHKey(ctx context.Context, sandboxID string, p api.SSHKeyParams, body api.SSHKeyRequest) (*api.SSHKeyResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/sshkey", sandboxID)
	e.stringParam("include", strings.Join(p.Include, ","))
	return call[api.SSHKeyResponse](ctx, a, e, body)
}

// OpenTerminal: Open a shell in the browser.
// POST /sandboxes/{sandboxId}/terminal
func (a API) OpenTerminal(ctx context.Context, sandboxID string, body api.TerminalRequest) (*api.TerminalResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/terminal", sandboxID)
	return call[api.TerminalResponse](ctx, a, e, body)
}
