package api

type SavedSnapshotNetwork struct {
	Mode              string   `json:"mode"` // open, deny, allow
	Allow             []string `json:"allow"`
	Inbound           string   `json:"inbound"` // open, boat-only
	InboundAllowCount int      `json:"inboundAllowCount"`
	FromEnvironment   bool     `json:"fromEnvironment"`
}

type SavedSnapshot struct {
	Name               string                `json:"name"`
	Status             string                `json:"status"` // saving, ready, failed
	Error              string                `json:"error,omitzero"`
	SourceSandboxID    string                `json:"sourceSandboxId"`
	SnapshotID         string                `json:"snapshotId,omitzero"`
	Type               string                `json:"type,omitzero"`
	SizeBytes          int                   `json:"sizeBytes,omitzero"`
	CreatedAt          string                `json:"createdAt"`
	Starts             int                   `json:"starts,omitzero"`
	SavedAt            *string               `json:"savedAt,omitzero"`
	SavedBy            *string               `json:"savedBy,omitzero"`
	SavedByID          *string               `json:"savedById,omitzero"`
	Environment        *string               `json:"environment,omitzero"`
	EnvironmentID      *string               `json:"environmentId,omitzero"`
	EnvironmentVersion *int                  `json:"environmentVersion,omitzero"`
	NoEnv              bool                  `json:"noEnv,omitzero"`
	Network            *SavedSnapshotNetwork `json:"network,omitzero"`
}

type SavedSnapshotListResponse struct {
	OK        bool                   `json:"ok"`
	Type      string                 `json:"type"`
	Snapshots []SavedSnapshot        `json:"snapshots"`
	Allowance SavedSnapshotAllowance `json:"allowance,omitzero"`
}

type SavedSnapshotAllowance struct {
	Org                         *string `json:"org,omitzero"`
	OrgName                     *string `json:"orgName,omitzero"`
	Included                    int     `json:"included,omitzero"`
	Free                        int     `json:"free,omitzero"`
	Used                        int     `json:"used,omitzero"`
	Extra                       int     `json:"extra,omitzero"`
	ExtraMonthlyDollars         float64 `json:"extraMonthlyDollars,omitzero"`
	ExtraDailyDollars           float64 `json:"extraDailyDollars,omitzero"`
	PricePerExtraMonthlyDollars float64 `json:"pricePerExtraMonthlyDollars,omitzero"`
	PricePerExtraDailyDollars   float64 `json:"pricePerExtraDailyDollars,omitzero"`
}

type SavedSnapshotInfoResponse struct {
	OK       bool          `json:"ok"`
	Type     string        `json:"type"`
	Snapshot SavedSnapshot `json:"snapshot"`
}

type SavedSnapshotSaveRequest struct {
	SandboxID string `json:"sandboxId"`
	Name      string `json:"name"`
	Exact     *bool  `json:"exact,omitzero"`
}

type SavedSnapshotSavingResponse struct {
	OK       bool          `json:"ok"`
	Type     string        `json:"type"`
	Status   string        `json:"status"`
	Snapshot SavedSnapshot `json:"snapshot"`
}

type SavedSnapshotDeletedResponse struct {
	OK     bool   `json:"ok"`
	Type   string `json:"type"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type NamedSnapshot struct {
	Name            string `json:"name"`
	Status          string `json:"status"` // saving, ready, failed
	Error           string `json:"error,omitzero"`
	SourceSandboxID string `json:"sourceSandboxId"`
	SnapshotID      string `json:"snapshotId,omitzero"`
	Type            string `json:"type,omitzero"`
	SizeBytes       int    `json:"sizeBytes,omitzero"`
	CreatedAt       string `json:"createdAt"`
}

type NamedSnapshotListResponse struct {
	OK        bool                   `json:"ok"`
	Type      string                 `json:"type"`
	Snapshots []NamedSnapshot        `json:"snapshots"`
	Allowance NamedSnapshotAllowance `json:"allowance,omitzero"`
}

type NamedSnapshotAllowance struct {
	Org                         *string `json:"org,omitzero"`
	OrgName                     *string `json:"orgName,omitzero"`
	Free                        int     `json:"free,omitzero"`
	Used                        int     `json:"used,omitzero"`
	Extra                       int     `json:"extra,omitzero"`
	ExtraMonthlyDollars         float64 `json:"extraMonthlyDollars,omitzero"`
	ExtraDailyDollars           float64 `json:"extraDailyDollars,omitzero"`
	PricePerExtraMonthlyDollars float64 `json:"pricePerExtraMonthlyDollars,omitzero"`
	PricePerExtraDailyDollars   float64 `json:"pricePerExtraDailyDollars,omitzero"`
}

type NamedSnapshotInfoResponse struct {
	OK       bool          `json:"ok"`
	Type     string        `json:"type"`
	Snapshot NamedSnapshot `json:"snapshot"`
}

type NamedSnapshotSaveRequest struct {
	SandboxID string `json:"sandboxId"`
	Name      string `json:"name"`
	Exact     *bool  `json:"exact,omitzero"`
}

type NamedSnapshotSavingResponse struct {
	OK       bool          `json:"ok"`
	Type     string        `json:"type"`
	Status   string        `json:"status"`
	Snapshot NamedSnapshot `json:"snapshot"`
}

type NamedSnapshotDeletedResponse struct {
	OK     bool   `json:"ok"`
	Type   string `json:"type"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type NamedSnapshotShare struct {
	ID         string  `json:"id"`
	CodePrefix string  `json:"codePrefix"`
	Status     string  `json:"status"` // active, revoked
	UseCount   int     `json:"useCount"`
	LastUsedAt *string `json:"lastUsedAt"`
	RevokedAt  *string `json:"revokedAt"`
	CreatedAt  string  `json:"createdAt"`
}

type NamedSnapshotShareCreatedResponse struct {
	OK        bool               `json:"ok"`
	Type      string             `json:"type"`
	Name      string             `json:"name"`
	ShareCode string             `json:"shareCode"`
	Share     NamedSnapshotShare `json:"share"`
}

type NamedSnapshotShareListResponse struct {
	OK     bool                 `json:"ok"`
	Type   string               `json:"type"`
	Name   string               `json:"name"`
	Shares []NamedSnapshotShare `json:"shares"`
}

type NamedSnapshotShareRevokedResponse struct {
	OK    bool               `json:"ok"`
	Type  string             `json:"type"`
	Name  string             `json:"name"`
	Share NamedSnapshotShare `json:"share"`
}

type ListSavedSnapshotsParams struct {
	Org        string
	XBoatOrg   string
	Name       string
	NamePrefix string
	Include    string
}

type GetSavedSnapshotParams struct {
	Include string
}
