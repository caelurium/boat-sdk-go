package boat

import (
	"context"

	"github.com/caelurium/boat-sdk-go/api"
)

// GetCustomerKey: Get the customer-held key status.
// GET /account/key
func (a API) GetCustomerKey(ctx context.Context, p api.GetCustomerKeyParams) (*api.CustomerKeyStatus, error) {
	e := route("GET", "account/key")
	e.optionalHeader("X-Boat-Org", p.XBoatOrg)
	e.stringParam("for", p.For)
	e.bare = true
	return call[api.CustomerKeyStatus](ctx, a, e, nil)
}

// EnableCustomerKey: Turn on a customer-held key.
// POST /account/key
func (a API) EnableCustomerKey(ctx context.Context, body api.CustomerKeyRegisterRequest) (*api.EnableCustomerKeyResponse, error) {
	e := route("POST", "account/key")
	e.bare = true
	return call[api.EnableCustomerKeyResponse](ctx, a, e, body)
}

// DisableCustomerKey: Turn the customer-held key off, or forget a lost key.
// DELETE /account/key
func (a API) DisableCustomerKey(ctx context.Context, body api.DisableCustomerKeyRequest) (*api.CustomerKeyStatus, error) {
	e := route("DELETE", "account/key")
	e.bare = true
	return call[api.CustomerKeyStatus](ctx, a, e, body)
}

// CustomerKeyChallenge: Get a proof-of-possession challenge.
// POST /account/key/challenge
func (a API) CustomerKeyChallenge(ctx context.Context, body api.CustomerKeyChallengeRequest) (*api.CustomerKeyChallengeResponse, error) {
	e := route("POST", "account/key/challenge")
	e.bare = true
	return call[api.CustomerKeyChallengeResponse](ctx, a, e, body)
}

// StartCustomerKeyRotation: Start a key rotation.
// POST /account/key/rotation
func (a API) StartCustomerKeyRotation(ctx context.Context, body api.CustomerKeyRegisterRequest) (*api.CustomerKeyStatus, error) {
	e := route("POST", "account/key/rotation")
	e.bare = true
	return call[api.CustomerKeyStatus](ctx, a, e, body)
}

// ListCustomerKeyRewraps: List data keys still under an old key.
// GET /account/key/rotation/wraps
func (a API) ListCustomerKeyRewraps(ctx context.Context, p api.ListCustomerKeyRewrapsParams) (*api.ListCustomerKeyRewrapsResponse, error) {
	e := route("GET", "account/key/rotation/wraps")
	e.intParam("limit", p.Limit)
	e.stringParam("after", p.After)
	e.bare = true
	return call[api.ListCustomerKeyRewrapsResponse](ctx, a, e, nil)
}

// StoreCustomerKeyRewraps: Store re-wrapped data keys.
// POST /account/key/rotation/wraps
func (a API) StoreCustomerKeyRewraps(ctx context.Context, body api.StoreCustomerKeyRewrapsRequest) (*api.StoreCustomerKeyRewrapsResponse, error) {
	e := route("POST", "account/key/rotation/wraps")
	e.bare = true
	return call[api.StoreCustomerKeyRewrapsResponse](ctx, a, e, body)
}
