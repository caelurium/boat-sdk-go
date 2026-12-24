package api

type MeResponseUser struct {
	ID                         string   `json:"id,omitzero"`
	CreatedAt                  *string  `json:"createdAt,omitzero"`
	Reopenable                 bool     `json:"reopenable,omitzero"`
	Login                      string   `json:"login,omitzero"`
	Email                      *string  `json:"email,omitzero"`
	DisplayName                string   `json:"displayName,omitzero"`
	ConnectionMethod           string   `json:"connectionMethod,omitzero"` // github, google, email, agentid, service
	ConnectionMethods          []string `json:"connectionMethods,omitzero"`
	AccountPlan                string   `json:"accountPlan,omitzero"`
	ServiceAccount             bool     `json:"serviceAccount,omitzero"`
	AccountStatus              string   `json:"accountStatus,omitzero"` // active, suspended, closed
	Suspended                  bool     `json:"suspended,omitzero"`
	SuspendedAt                *string  `json:"suspendedAt,omitzero"`
	SuspendedReason            *string  `json:"suspendedReason,omitzero"`
	Closed                     bool     `json:"closed,omitzero"`
	ClosedAt                   *string  `json:"closedAt,omitzero"`
	PurgeAt                    *string  `json:"purgeAt,omitzero"`
	PurgedAt                   *string  `json:"purgedAt,omitzero"`
	ClosureContactEmail        string   `json:"closureContactEmail,omitzero"`
	ZeroDataRetention          bool     `json:"zeroDataRetention,omitzero"`
	ZeroDataRetentionEnabledAt *string  `json:"zeroDataRetentionEnabledAt,omitzero"`
}

type MeResponse struct {
	OK   bool           `json:"ok"`
	Type string         `json:"type"`
	User MeResponseUser `json:"user"`
}

type Org struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	Type               string `json:"type"` // personal, org
	Role               string `json:"role"` // owner, admin, member
	MemberCount        int    `json:"memberCount"`
	SubscriptionStatus string `json:"subscriptionStatus,omitzero"`
	Active             bool   `json:"active"`
}

type OrgListResponse struct {
	OK                 bool   `json:"ok"`
	Type               string `json:"type"`
	ActiveWalletChosen bool   `json:"activeWalletChosen"`
	Orgs               []Org  `json:"orgs"`
}

type ActiveOrgUpdateRequest struct {
	Org Nullable[string] `json:"org"`
}

type ActiveOrgResponseActive struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"` // personal, org
}

type ActiveOrgResponse struct {
	OK     bool                    `json:"ok"`
	Type   string                  `json:"type"`
	Active ActiveOrgResponseActive `json:"active"`
}

type DataRetentionPolicyResponse struct {
	OK                                     bool    `json:"ok"`
	Type                                   string  `json:"type"` // data_retention.info, data_retention.updated
	Enabled                                bool    `json:"enabled"`
	EnabledAt                              *string `json:"enabledAt"`
	QueuedSandboxes                        int     `json:"queuedSandboxes,omitzero"`
	AcceptedDeletionOperationsIrreversible bool    `json:"acceptedDeletionOperationsIrreversible,omitzero"`
	SnapshotsOff                           bool    `json:"snapshotsOff,omitzero"`
	SnapshotsOffAt                         *string `json:"snapshotsOffAt,omitzero"`
	MonitoringOff                          bool    `json:"monitoringOff,omitzero"`
	MonitoringOffAt                        *string `json:"monitoringOffAt,omitzero"`
}

type DataRetentionUpdateRequest struct {
	Enabled       *bool   `json:"enabled,omitzero"`
	SnapshotsOff  *bool   `json:"snapshotsOff,omitzero"`
	MonitoringOff *bool   `json:"monitoringOff,omitzero"`
	Confirmation  *string `json:"confirmation,omitzero"`
}

type MeParams struct {
	Include string
}

type UpdateOrganizationRequest struct {
	Name                *string `json:"name,omitzero"`
	NewSandboxesPrivate *bool   `json:"newSandboxesPrivate,omitzero"`
}

type UpdateOrganizationResponse struct {
	OK                  bool   `json:"ok,omitzero"`
	Type                string `json:"type,omitzero"`
	Success             bool   `json:"success,omitzero"`
	Name                string `json:"name,omitzero"`
	NewSandboxesPrivate bool   `json:"newSandboxesPrivate,omitzero"`
}
