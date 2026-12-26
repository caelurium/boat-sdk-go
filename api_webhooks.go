package boat

import (
	"context"

	"github.com/caelurium/boat-sdk-go/api"
)

// ListWebhooks: List webhooks.
// GET /webhooks
func (a API) ListWebhooks(ctx context.Context) (*api.WebhookListResponse, error) {
	e := route("GET", "webhooks")
	return call[api.WebhookListResponse](ctx, a, e, nil)
}

// CreateWebhook: Create webhook.
// POST /webhooks
func (a API) CreateWebhook(ctx context.Context, body api.WebhookCreateRequest) (*api.WebhookSecretResponse, error) {
	e := route("POST", "webhooks")
	return call[api.WebhookSecretResponse](ctx, a, e, body)
}

// GetWebhook: Get webhook.
// GET /webhooks/{webhookId}
func (a API) GetWebhook(ctx context.Context, webhookID string) (*api.WebhookResponse, error) {
	e := route("GET", "webhooks/{webhookId}", webhookID)
	return call[api.WebhookResponse](ctx, a, e, nil)
}

// UpdateWebhook: Update webhook.
// PATCH /webhooks/{webhookId}
func (a API) UpdateWebhook(ctx context.Context, webhookID string, body api.WebhookUpdateRequest) (*api.WebhookResponse, error) {
	e := route("PATCH", "webhooks/{webhookId}", webhookID)
	return call[api.WebhookResponse](ctx, a, e, body)
}

// DeleteWebhook: Delete webhook.
// DELETE /webhooks/{webhookId}
func (a API) DeleteWebhook(ctx context.Context, webhookID string) (*api.WebhookDeleteResponse, error) {
	e := route("DELETE", "webhooks/{webhookId}", webhookID)
	return call[api.WebhookDeleteResponse](ctx, a, e, nil)
}

// RotateWebhookSigningSecret: Rotate webhook signing secret.
// POST /webhooks/{webhookId}/rotate
func (a API) RotateWebhookSigningSecret(ctx context.Context, webhookID string) (*api.WebhookSecretResponse, error) {
	e := route("POST", "webhooks/{webhookId}/rotate", webhookID)
	return call[api.WebhookSecretResponse](ctx, a, e, nil)
}
