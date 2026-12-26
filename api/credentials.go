package api

type CredentialID = string

type CredentialProfileOwner struct {
	ID             string `json:"id"`
	Kind           string `json:"kind"` // personal, org
	Name           string `json:"name"`
	AIProxyEnabled bool   `json:"aiProxyEnabled"`
}

type CredentialProfile struct {
	ID         string                         `json:"id"`
	Name       string                         `json:"name"`
	IsDefault  bool                           `json:"isDefault"`
	Owner      CredentialProfileOwner         `json:"owner"`
	CanManage  bool                           `json:"canManage"`
	Connected  []CredentialID                 `json:"connected"`
	Accounts   map[string][]CredentialAccount `json:"accounts,omitzero"`
	CustomAPIs []string                       `json:"customApis"`
	CreatedAt  string                         `json:"createdAt"`
	UpdatedAt  string                         `json:"updatedAt"`
	Access     ResourceAccess                 `json:"access,omitzero"`
}

type CredentialProfileListResponse struct {
	OK       bool                `json:"ok"`
	Type     string              `json:"type"`
	Profiles []CredentialProfile `json:"profiles"`
}

type CredentialProfileResponse struct {
	OK      bool              `json:"ok"`
	Type    string            `json:"type"`
	Success bool              `json:"success"`
	Profile CredentialProfile `json:"profile"`
}

type CredentialProfileDeletedResponse struct {
	OK      bool   `json:"ok"`
	Type    string `json:"type"`
	Success bool   `json:"success"`
}

type CreateCredentialProfileRequest struct {
	Name     string  `json:"name"`
	Org      *string `json:"org,omitzero"`
	CopyFrom *string `json:"copyFrom,omitzero"`
}

type UpdateCredentialProfileRequestAccess struct {
	Restricted bool     `json:"restricted"`
	Members    []string `json:"members,omitzero"`
}

type UpdateCredentialProfileRequest struct {
	Name      *string                               `json:"name,omitzero"`
	IsDefault *bool                                 `json:"isDefault,omitzero"`
	Access    *UpdateCredentialProfileRequestAccess `json:"access,omitzero"`
}

type ResourceAccess struct {
	Restricted bool     `json:"restricted"`
	Members    []string `json:"members"`
}

type ResourceAccessUpdate struct {
	Restricted bool     `json:"restricted"`
	Members    []string `json:"members,omitzero"`
}

type SetCredentialKeyRequest struct {
	Value       string `json:"value"`
	KeepCurrent *bool  `json:"keepCurrent,omitzero"`
}

type CredentialAccount struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Active  bool   `json:"active"`
	AddedAt string `json:"addedAt,omitzero"`
}

type CredentialAccountsResponse struct {
	OK         bool                `json:"ok"`
	Type       string              `json:"type"`
	Success    bool                `json:"success"`
	ProfileID  string              `json:"profileId"`
	Credential CredentialID        `json:"credential"`
	Accounts   []CredentialAccount `json:"accounts"`
}

type SetCustomAPIRequest struct {
	Value   string `json:"value"`
	BaseURL string `json:"baseUrl"`
}

func (SetCredentialKeyRequest) String() string   { return "[redacted SetCredentialKeyRequest]" }
func (SetCredentialKeyRequest) GoString() string { return "[redacted SetCredentialKeyRequest]" }
