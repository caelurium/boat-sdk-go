package api

type WebhookEventType = string

type Webhook struct {
	ID        string             `json:"id"`
	Name      *string            `json:"name"`
	URL       string             `json:"url"`
	Events    []WebhookEventType `json:"events"`
	CreatedAt string             `json:"createdAt"`
	UpdatedAt string             `json:"updatedAt"`
}

type WebhookCreateRequest struct {
	Name   Nullable[string]   `json:"name,omitzero"`
	URL    string             `json:"url"`
	Events []WebhookEventType `json:"events"`
}

type WebhookUpdateRequest struct {
	Name   Nullable[string]   `json:"name,omitzero"`
	URL    *string            `json:"url,omitzero"`
	Events []WebhookEventType `json:"events,omitzero"`
}

type WebhookEventDataSandbox struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type WebhookEventData struct {
	Sandbox       WebhookEventDataSandbox `json:"sandbox"`
	PreviousState string                  `json:"previousState,omitzero"`
	State         string                  `json:"state,omitzero"`
	Reason        *string                 `json:"reason,omitzero"`
	HealthCode    *string                 `json:"healthCode,omitzero"` // host_disk_full, tunnel_blocked, agent_silent, restoring
}

type WebhookEvent struct {
	ID        string           `json:"id"`
	Type      WebhookEventType `json:"type"`
	CreatedAt string           `json:"createdAt"`
	Data      WebhookEventData `json:"data"`
}

type WebhookListResponse struct {
	OK       bool      `json:"ok"`
	Type     string    `json:"type"`
	Webhooks []Webhook `json:"webhooks"`
}

type WebhookResponse struct {
	OK      bool    `json:"ok"`
	Type    string  `json:"type"`
	Webhook Webhook `json:"webhook"`
}

type WebhookSecretResponse struct {
	OK      bool    `json:"ok"`
	Type    string  `json:"type"`
	Webhook Webhook `json:"webhook"`
	Secret  string  `json:"secret"`
}

type WebhookDeleteResponse struct {
	OK   bool   `json:"ok"`
	Type string `json:"type"`
	ID   string `json:"id"`
}

func (WebhookSecretResponse) String() string   { return "[redacted WebhookSecretResponse]" }
func (WebhookSecretResponse) GoString() string { return "[redacted WebhookSecretResponse]" }
