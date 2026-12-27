package api

import (
	"encoding/json"
)

type APIKeyScope struct {
	ExpiresAt     *string         `json:"expiresAt,omitzero"`
	Actions       []string        `json:"actions,omitzero"`
	Sandboxes     json.RawMessage `json:"sandboxes,omitzero"`
	Environments  json.RawMessage `json:"environments,omitzero"`
	Restriction   string          `json:"restriction,omitzero"` // none, limited
	Grandfathered bool            `json:"grandfathered,omitzero"`
}

type APIKey struct {
	ID             string               `json:"id"`
	Name           string               `json:"name"`
	CredentialLane string               `json:"credentialLane"` // legacy, scoped-v1
	KeyPrefix      string               `json:"keyPrefix"`
	KeyLastFour    string               `json:"keyLastFour"`
	SandboxID      *string              `json:"sandboxId"`
	CreatedAt      string               `json:"createdAt"`
	LastUsedAt     *string              `json:"lastUsedAt"`
	Usage          APIKeyRequestUsage   `json:"usage"`
	Running        int                  `json:"running,omitzero"`
	Cost           APIKeyCost           `json:"cost,omitzero"`
	Resources      APIKeyResourceTotals `json:"resources"`
	ExpiresAt      *string              `json:"expiresAt,omitzero"`
	Expired        bool                 `json:"expired,omitzero"`
	ExpiringSoon   bool                 `json:"expiringSoon,omitzero"`
	Scope          APIKeyScope          `json:"scope,omitzero"`
}

type APIKeyRequestUsage struct {
	Requests   int `json:"requests"`
	WindowDays int `json:"windowDays"`
}

type APIKeyCost struct {
	Since   string  `json:"since"`
	Seconds int     `json:"seconds"`
	Dollars float64 `json:"dollars"`
}

type APIKeyResourceTotals struct {
	Total     int `json:"total"`
	Sandboxes int `json:"sandboxes"`
	Agents    int `json:"agents"`
}

type APIKeyCreatedResource struct {
	Kind      string  `json:"kind"` // sandbox, agent
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	State     string  `json:"state"`
	CreatedAt *string `json:"createdAt"`
}

type APIKeyScopeResource struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	OrganizationID   string `json:"organizationId"`
	OrganizationName string `json:"organizationName"`
}

type APIKeyCatalogScopeResources struct {
	Sandboxes    []APIKeyScopeResource `json:"sandboxes"`
	Environments []APIKeyScopeResource `json:"environments"`
}

type APIKeyCatalog struct {
	Actions               []string                    `json:"actions"`
	Presets               map[string][]string         `json:"presets"`
	DefaultTTL            string                      `json:"defaultTtl"`
	MaxTTL                string                      `json:"maxTtl"`
	ScopedCreationEnabled bool                        `json:"scopedCreationEnabled"`
	ScopeResources        APIKeyCatalogScopeResources `json:"scopeResources,omitzero"`
}

type APIKeysResponse struct {
	OK      bool          `json:"ok"`
	Type    string        `json:"type"`
	APIKeys []APIKey      `json:"apiKeys"`
	Catalog APIKeyCatalog `json:"catalog"`
}

type APIKeySecretResponse struct {
	OK      bool     `json:"ok"`
	Type    string   `json:"type"`
	APIKey  APIKey   `json:"apiKey"`
	Secret  string   `json:"secret"`
	APIKeys []APIKey `json:"apiKeys"`
}

type APIKeyRevokeResponse struct {
	OK      bool     `json:"ok"`
	Type    string   `json:"type"`
	APIKeys []APIKey `json:"apiKeys"`
}

type APIKeyUsageResponseScope struct {
	ExpiresAt     *string         `json:"expiresAt,omitzero"`
	Actions       []string        `json:"actions,omitzero"`
	Sandboxes     json.RawMessage `json:"sandboxes,omitzero"`
	Environments  json.RawMessage `json:"environments,omitzero"`
	Restriction   string          `json:"restriction,omitzero"` // none, limited
	Grandfathered bool            `json:"grandfathered,omitzero"`
}

type APIKeyUsageResponse struct {
	OK               bool                     `json:"ok"`
	Type             string                   `json:"type"`
	ID               string                   `json:"id"`
	Name             string                   `json:"name"`
	CredentialLane   string                   `json:"credentialLane"` // legacy, scoped-v1
	KeyPrefix        string                   `json:"keyPrefix"`
	KeyLastFour      string                   `json:"keyLastFour"`
	SandboxID        *string                  `json:"sandboxId"`
	CreatedAt        string                   `json:"createdAt"`
	LastUsedAt       *string                  `json:"lastUsedAt"`
	Usage            APIKeyRequestUsage       `json:"usage"`
	Running          int                      `json:"running,omitzero"`
	Cost             APIKeyCost               `json:"cost,omitzero"`
	Resources        APIKeyResourceTotals     `json:"resources"`
	ExpiresAt        *string                  `json:"expiresAt,omitzero"`
	Expired          bool                     `json:"expired,omitzero"`
	ExpiringSoon     bool                     `json:"expiringSoon,omitzero"`
	Scope            APIKeyUsageResponseScope `json:"scope,omitzero"`
	CreatedResources []APIKeyCreatedResource  `json:"createdResources"`
}

type APIKeysParams struct {
	Include string
}

type CreateScopedAPIKeyRequest struct {
	Name           *string  `json:"name,omitzero"`
	TTL            *string  `json:"ttl,omitzero"`
	Preset         *string  `json:"preset,omitzero"` // read-only, full-sandbox, ci, evals, admin
	Actions        []string `json:"actions,omitzero"`
	SandboxIDs     []string `json:"sandboxIds,omitzero"`
	EnvironmentIDs []string `json:"environmentIds,omitzero"`
}

type APIKeyUsageParams struct {
	Include string
}

func (APIKeySecretResponse) String() string   { return "[redacted APIKeySecretResponse]" }
func (APIKeySecretResponse) GoString() string { return "[redacted APIKeySecretResponse]" }
