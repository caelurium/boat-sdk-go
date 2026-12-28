package api

type AIProxySettingsPricing struct {
	DailyDollars           float64 `json:"dailyDollars"`
	DollarsPer1000Requests float64 `json:"dollarsPer1000Requests"`
}

type AIProxySettings struct {
	OK        bool                   `json:"ok"`
	Type      string                 `json:"type"`
	Success   bool                   `json:"success"`
	AccountID string                 `json:"accountId"`
	Org       bool                   `json:"org"`
	Enabled   bool                   `json:"enabled"`
	EnabledAt *string                `json:"enabledAt"`
	Pricing   AIProxySettingsPricing `json:"pricing"`
	ProxyURL  string                 `json:"proxyUrl"`
}

type UpdateAIProxyRequest struct {
	Enabled bool `json:"enabled"`
}

type AIUsageTotals struct {
	Requests         int `json:"requests"`
	Errors           int `json:"errors"`
	InputTokens      int `json:"inputTokens"`
	OutputTokens     int `json:"outputTokens"`
	CacheReadTokens  int `json:"cacheReadTokens"`
	CacheWriteTokens int `json:"cacheWriteTokens"`
}

type AIUsageRow struct {
	Day              string `json:"day"`
	Credential       string `json:"credential"`
	Model            string `json:"model"`
	Requests         int    `json:"requests"`
	Errors           int    `json:"errors"`
	InputTokens      int    `json:"inputTokens"`
	OutputTokens     int    `json:"outputTokens"`
	CacheReadTokens  int    `json:"cacheReadTokens"`
	CacheWriteTokens int    `json:"cacheWriteTokens"`
}

type SandboxAIUsage struct {
	SandboxID *string       `json:"sandboxId"`
	Name      *string       `json:"name"`
	Blocked   bool          `json:"blocked"`
	Usage     []AIUsageRow  `json:"usage"`
	Totals    AIUsageTotals `json:"totals"`
	Dollars   float64       `json:"dollars"`
}

type AccountAIUsageResponseCharged struct {
	Seconds int     `json:"seconds"`
	Dollars float64 `json:"dollars"`
}

type AccountAIUsageResponse struct {
	OK        bool                          `json:"ok"`
	Type      string                        `json:"type"`
	AccountID *string                       `json:"accountId"`
	ProfileID *string                       `json:"profileId"`
	Since     string                        `json:"since"`
	Sandboxes []SandboxAIUsage              `json:"sandboxes"`
	Usage     []AIUsageRow                  `json:"usage"`
	Totals    AIUsageTotals                 `json:"totals"`
	Dollars   float64                       `json:"dollars"`
	Charged   AccountAIUsageResponseCharged `json:"charged,omitzero"`
}

type SandboxAIUsageResponse struct {
	OK                  bool          `json:"ok"`
	Type                string        `json:"type"`
	SandboxID           string        `json:"sandboxId"`
	Blocked             bool          `json:"blocked"`
	Proxied             bool          `json:"proxied"`
	CredentialProfileID *string       `json:"credentialProfileId"`
	Since               string        `json:"since"`
	Usage               []AIUsageRow  `json:"usage"`
	Totals              AIUsageTotals `json:"totals"`
	Dollars             float64       `json:"dollars"`
}

type SetSandboxAIAccessRequest struct {
	Blocked bool `json:"blocked"`
}

type SandboxAIAccessResponse struct {
	OK        bool   `json:"ok"`
	Type      string `json:"type"`
	Success   bool   `json:"success"`
	SandboxID string `json:"sandboxId"`
	Blocked   bool   `json:"blocked"`
}

type GetAIProxyParams struct {
	Org      string
	XBoatOrg string
}

type UpdateAIProxyParams struct {
	Org      string
	XBoatOrg string
}

type GetAIUsageParams struct {
	Days     *int
	Profile  string
	Since    string
	Include  string
	Org      string
	XBoatOrg string
}

type GetSandboxAIUsageParams struct {
	Days *int
}
