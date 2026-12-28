package boat

import (
	"context"

	"github.com/caelurium/boat-sdk-go/api"
)

// APIKeys: List API keys.
// GET /api-keys
func (a API) APIKeys(ctx context.Context, p api.APIKeysParams) (*api.APIKeysResponse, error) {
	e := route("GET", "api-keys")
	e.stringParam("include", p.Include)
	return call[api.APIKeysResponse](ctx, a, e, nil)
}

// CreateScopedAPIKey: Create a scoped API key.
// POST /api-keys/scoped
func (a API) CreateScopedAPIKey(ctx context.Context, body api.CreateScopedAPIKeyRequest) (*api.APIKeySecretResponse, error) {
	e := route("POST", "api-keys/scoped")
	return call[api.APIKeySecretResponse](ctx, a, e, body)
}

// RevokeAPIKey: Revoke an API key.
// DELETE /api-keys/{apiKeyId}
func (a API) RevokeAPIKey(ctx context.Context, apiKeyID string) (*api.APIKeyRevokeResponse, error) {
	e := route("DELETE", "api-keys/{apiKeyId}", apiKeyID)
	return call[api.APIKeyRevokeResponse](ctx, a, e, nil)
}

// RotateAPIKey: Rotate an API key.
// POST /api-keys/{apiKeyId}/rotate
func (a API) RotateAPIKey(ctx context.Context, apiKeyID string) (*api.APIKeySecretResponse, error) {
	e := route("POST", "api-keys/{apiKeyId}/rotate", apiKeyID)
	return call[api.APIKeySecretResponse](ctx, a, e, nil)
}

// APIKeyUsage: Get API key usage.
// GET /api-keys/{apiKeyId}/usage
func (a API) APIKeyUsage(ctx context.Context, apiKeyID string, p api.APIKeyUsageParams) (*api.APIKeyUsageResponse, error) {
	e := route("GET", "api-keys/{apiKeyId}/usage", apiKeyID)
	e.stringParam("include", p.Include)
	return call[api.APIKeyUsageResponse](ctx, a, e, nil)
}
