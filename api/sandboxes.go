package api

import (
	"encoding/json"
)

type SandboxHydration struct {
	Phase        string `json:"phase"`
	EntriesDone  int    `json:"entriesDone"`
	EntriesTotal *int   `json:"entriesTotal"`
	Percent      *int   `json:"percent"`
}

type SandboxTeam struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type SandboxCost struct {
	Since   string  `json:"since"`
	Seconds int     `json:"seconds"`
	Dollars float64 `json:"dollars"`
}

type SandboxLastReboot struct {
	At     string `json:"at,omitzero"`
	Reason string `json:"reason,omitzero"` // crash, clean, unknown
}

type SandboxCreatedByAPIKey struct {
	ID   string  `json:"id"`
	Name *string `json:"name"`
}

type Sandbox struct {
	ID                      string                  `json:"id"`
	Name                    string                  `json:"name"`
	State                   string                  `json:"state"` // init, provisioning, provisioned, cloning, ready, idle, running, archiving, archived, error, cancelled
	Error                   *string                 `json:"error,omitzero"`
	DataExpiredAt           *string                 `json:"dataExpiredAt,omitzero"`
	StoppedAt               *string                 `json:"stoppedAt,omitzero"`
	Labels                  map[string]string       `json:"labels,omitzero"`
	Health                  string                  `json:"health,omitzero"` // ok, degraded
	HealthReason            *string                 `json:"healthReason,omitzero"`
	HealthCode              *string                 `json:"healthCode,omitzero"` // host_disk_full, tunnel_blocked, agent_silent, restoring
	DegradedSince           *string                 `json:"degradedSince,omitzero"`
	Hydrated                bool                    `json:"hydrated,omitzero"`
	HydratedAt              *string                 `json:"hydratedAt,omitzero"`
	Hydration               *SandboxHydration       `json:"hydration,omitzero"`
	Type                    string                  `json:"type,omitzero"` // small, default, large, xlarge
	Vcpu                    int                     `json:"vcpu,omitzero"`
	MemoryGB                int                     `json:"memoryGB,omitzero"`
	BillingMultiplier       float64                 `json:"billingMultiplier,omitzero"`
	MachineProvider         string                  `json:"machineProvider,omitzero"` // baremetal
	URL                     *string                 `json:"url,omitzero"`
	IP                      *string                 `json:"ip,omitzero"`
	SSHEndpoint             *string                 `json:"sshEndpoint,omitzero"`
	CreatedAt               *string                 `json:"createdAt,omitzero"`
	UpdatedAt               *string                 `json:"updatedAt,omitzero"`
	ArchiveAfter            *string                 `json:"archiveAfter,omitzero"`
	TTLSeconds              *int                    `json:"ttlSeconds,omitzero"`
	DesktopAvailable        bool                    `json:"desktopAvailable"`
	DesktopURL              *string                 `json:"desktopUrl,omitzero"`
	Snapshots               bool                    `json:"snapshots,omitzero"`
	Monitoring              bool                    `json:"monitoring,omitzero"`
	Network                 SandboxNetwork          `json:"network,omitzero"`
	SnapshotAvailable       bool                    `json:"snapshotAvailable"`
	SnapshotCompletedAt     *string                 `json:"snapshotCompletedAt,omitzero"`
	SnapshotVerifiedAt      *string                 `json:"snapshotVerifiedAt,omitzero"`
	Team                    *SandboxTeam            `json:"team,omitzero"`
	CreatedBy               *string                 `json:"createdBy,omitzero"`
	CreatedByID             *string                 `json:"createdById,omitzero"`
	Access                  string                  `json:"access,omitzero"` // owner, use, view
	HoldsCreatorLogins      bool                    `json:"holdsCreatorLogins,omitzero"`
	Visibility              *string                 `json:"visibility,omitzero"` // shared, private
	KeyLocked               bool                    `json:"keyLocked,omitzero"`
	EnvironmentID           *string                 `json:"environmentId,omitzero"`
	Cost                    SandboxCost             `json:"cost,omitzero"`
	WipePendingUntilRestart bool                    `json:"wipePendingUntilRestart,omitzero"`
	Subdomain               *string                 `json:"subdomain,omitzero"`
	LastSnapshotAttemptAt   *string                 `json:"lastSnapshotAttemptAt,omitzero"`
	LastSnapshotStatus      *string                 `json:"lastSnapshotStatus,omitzero"` // queued, in_progress, completed, failed, cancelled
	LastReboot              *SandboxLastReboot      `json:"lastReboot,omitzero"`
	SetupStatus             *string                 `json:"setupStatus,omitzero"` // pending, running, done, failed
	SetupError              *string                 `json:"setupError,omitzero"`
	Environment             *string                 `json:"environment,omitzero"`
	EnvironmentVersion      *int                    `json:"environmentVersion,omitzero"`
	Stop                    *StopOperation          `json:"stop,omitzero"`
	CreatedByAPIKey         *SandboxCreatedByAPIKey `json:"createdByApiKey,omitzero"`
	AwakeSince              *string                 `json:"awakeSince,omitzero"`
	DataExpiresAt           *string                 `json:"dataExpiresAt,omitzero"`
	Variables               []string                `json:"variables,omitzero"`
	Ipv6                    *string                 `json:"ipv6,omitzero"`
	MadePrivate             bool                    `json:"madePrivate,omitzero"`
}

type StopOperation struct {
	ID            string  `json:"id"`
	Status        string  `json:"status"` // pending, failing, completed, superseded, failed
	RequestedAt   *string `json:"requestedAt"`
	LastAttemptAt *string `json:"lastAttemptAt"`
	Error         *string `json:"error"`
	EndedAt       *string `json:"endedAt"`
	Forced        bool    `json:"forced,omitzero"`
}

type CreateSandboxRequestFilesItem struct {
	Path     string  `json:"path"`
	Content  string  `json:"content"`
	Encoding *string `json:"encoding,omitzero"` // utf8, base64
}

type CreateSandboxRequest struct {
	RequireDiskRetention *bool                           `json:"requireDiskRetention,omitzero"`
	Type                 *string                         `json:"type,omitzero"` // small, default, large, xlarge
	TTLSeconds           Nullable[int]                   `json:"ttlSeconds,omitzero"`
	Labels               map[string]string               `json:"labels,omitzero"`
	Env                  json.RawMessage                 `json:"env,omitzero"`
	Environment          *string                         `json:"environment,omitzero"`
	NoEnv                *bool                           `json:"noEnv,omitzero"`
	KeepFiles            *bool                           `json:"keepFiles,omitzero"`
	CI                   *bool                           `json:"ci,omitzero"`
	Snapshots            *bool                           `json:"snapshots,omitzero"`
	Monitoring           *bool                           `json:"monitoring,omitzero"`
	Network              *NetworkPolicyRequest           `json:"network,omitzero"`
	FailFast             *bool                           `json:"failFast,omitzero"`
	Count                *int                            `json:"count,omitzero"`
	SetupScript          *string                         `json:"setupScript,omitzero"`
	Name                 *string                         `json:"name,omitzero"`
	Visibility           *string                         `json:"visibility,omitzero"` // private, shared
	HostedPorts          []HostPortRequest               `json:"hostedPorts,omitzero"`
	Files                []CreateSandboxRequestFilesItem `json:"files,omitzero"`
	Org                  *string                         `json:"org,omitzero"`
	TeamID               *string                         `json:"teamId,omitzero"`
	From                 *string                         `json:"from,omitzero"`
}

type StopRequest struct {
	RequireDiskRetention *bool `json:"requireDiskRetention,omitzero"`
	Force                *bool `json:"force,omitzero"`
	Exact                *bool `json:"exact,omitzero"`
}

type ResumeRequest struct {
	FreshMachine *bool             `json:"freshMachine,omitzero"`
	FailFast     *bool             `json:"failFast,omitzero"`
	Type         *string           `json:"type,omitzero"` // small, default, large, xlarge
	Env          map[string]string `json:"env,omitzero"`
	Environment  *string           `json:"environment,omitzero"`
	NoEnv        *bool             `json:"noEnv,omitzero"`
	KeepFiles    *bool             `json:"keepFiles,omitzero"`
	TTLSeconds   Nullable[int]     `json:"ttlSeconds,omitzero"`
}

type UpdateSandboxRequest struct {
	Name       *string                     `json:"name,omitzero"`
	Labels     Nullable[map[string]string] `json:"labels,omitzero"`
	TTLSeconds Nullable[int]               `json:"ttlSeconds,omitzero"`
	ExtendOnly *bool                       `json:"extendOnly,omitzero"`
	Subdomain  *string                     `json:"subdomain,omitzero"`
}

type HostPortRequest struct {
	Port      int     `json:"port"`
	Public    *bool   `json:"public,omitzero"`
	Localhost *bool   `json:"localhost,omitzero"`
	Title     *string `json:"title,omitzero"`
}

type NetworkPolicyRequest struct {
	Mode            *string  `json:"mode,omitzero"` // open, deny, allow, environment
	Allow           []string `json:"allow,omitzero"`
	Inbound         *string  `json:"inbound,omitzero"` // open, boat-only
	InboundAllow    []string `json:"inboundAllow,omitzero"`
	InboundAllowAdd []string `json:"inboundAllowAdd,omitzero"`
	HTTPSAllow      []string `json:"httpsAllow,omitzero"`
	HTTPSAllowAdd   []string `json:"httpsAllowAdd,omitzero"`
}

type SandboxNetwork struct {
	Mode          string   `json:"mode"` // open, deny, allow
	Allow         []string `json:"allow"`
	Status        string   `json:"status"`           // enforced, pending, none
	Inbound       string   `json:"inbound,omitzero"` // open, boat-only
	InboundAllow  []string `json:"inboundAllow,omitzero"`
	HTTPSAllow    []string `json:"httpsAllow,omitzero"`
	PendingReason string   `json:"pendingReason,omitzero"` // host, transfer
	APIBound      *bool    `json:"apiBound,omitzero"`
	Source        string   `json:"source,omitzero"` // environment, sandbox, default
	UpdatedAt     *string  `json:"updatedAt"`
}

type SandboxListResponseDeletedCost struct {
	Since   string  `json:"since"`
	Seconds int     `json:"seconds"`
	Dollars float64 `json:"dollars"`
}

type SandboxListResponseCounts struct {
	Total  int            `json:"total"`
	States map[string]int `json:"states"`
}

type SandboxListResponse struct {
	OK          bool                           `json:"ok"`
	Type        string                         `json:"type"`
	Sandboxes   []Sandbox                      `json:"sandboxes"`
	PageInfo    PageInfo                       `json:"pageInfo,omitzero"`
	DeletedCost SandboxListResponseDeletedCost `json:"deletedCost,omitzero"`
	Counts      SandboxListResponseCounts      `json:"counts,omitzero"`
}

type SandboxInfoResponse struct {
	OK              bool    `json:"ok"`
	Type            string  `json:"type"`
	Sandbox         Sandbox `json:"sandbox"`
	GiftLimitNotice string  `json:"giftLimitNotice,omitzero"`
}

type CreateSandboxResponseHostedPortsItem struct {
	Port        int    `json:"port"`
	URL         string `json:"url,omitzero"`
	IsProtected bool   `json:"isProtected,omitzero"`
	Access      string `json:"access,omitzero"` // private, public
	Localhost   bool   `json:"localhost,omitzero"`
	Error       string `json:"error,omitzero"`
	Message     string `json:"message,omitzero"`
}

type CreateSandboxResponse struct {
	RateLimit, RateLimitPolicy string                                 `json:"-"`
	OK                         bool                                   `json:"ok"`
	Type                       string                                 `json:"type"`
	Status                     string                                 `json:"status"` // provisioning, ready
	TTLSeconds                 *int                                   `json:"ttlSeconds"`
	Sandbox                    Sandbox                                `json:"sandbox"`
	Sandboxes                  []Sandbox                              `json:"sandboxes,omitzero"`
	HostedPorts                []CreateSandboxResponseHostedPortsItem `json:"hostedPorts,omitzero"`
	GiftLimitNotice            string                                 `json:"giftLimitNotice,omitzero"`
}

type SandboxActionResponse struct {
	RateLimit, RateLimitPolicy string         `json:"-"`
	OK                         bool           `json:"ok"`
	Type                       string         `json:"type"`
	ID                         string         `json:"id"`
	Status                     string         `json:"status"`
	FreshMachine               bool           `json:"freshMachine,omitzero"`
	Sandbox                    *Sandbox       `json:"sandbox,omitzero"`
	Forced                     bool           `json:"forced,omitzero"`
	Operation                  *StopOperation `json:"operation,omitzero"`
	StatusURL                  *string        `json:"statusUrl,omitzero"`
	GiftLimitNotice            string         `json:"giftLimitNotice,omitzero"`
	ConversationID             string         `json:"conversationId,omitzero"`
}

type StopOperationResponse struct {
	OK   bool          `json:"ok"`
	Type string        `json:"type"`
	ID   string        `json:"id"`
	Stop StopOperation `json:"stop"`
}

type DeletionOperation struct {
	ID           string  `json:"id"`
	Kind         string  `json:"kind"` // sandbox, snapshot
	TargetID     string  `json:"targetId"`
	Reason       string  `json:"reason"`         // explicit, zdr, account
	Status       string  `json:"status"`         // pending, processing, blocked, completed
	Stage        string  `json:"stage,omitzero"` // removing, waiting_for_uploads, retrying, completed
	ExpectedBy   *string `json:"expectedBy,omitzero"`
	AttemptCount int     `json:"attemptCount"`
	RequestedAt  string  `json:"requestedAt"`
	CompletedAt  *string `json:"completedAt"`
}

type DeletionOperationResponse struct {
	OK        bool              `json:"ok"`
	Type      string            `json:"type"` // deletion.operation, sandbox.deleting, snapshot.deleting
	Operation DeletionOperation `json:"operation"`
}

type SandboxesParams struct {
	Org               string
	XBoatOrg          string
	Limit             *int
	Cursor            string
	Sort              string
	OrderBy           string
	State             string
	CreatedByID       string
	CreatedByAPIKeyID string
	CI                *bool
	Type              string
	Environment       string
	EnvironmentID     string
	Network           string
	Snapshots         string
	Q                 string
	Name              string
	NamePrefix        string
	StoppedBefore     string
	DataExpired       *bool
	From              string
	Day               string
	Tz                string
	Label             []string
	Include           string
}

type CreateParams struct {
	IdempotencyKey string
	Org            string
	XBoatOrg       string
}

type GetParams struct {
	Include string
}

type DeleteSandboxParams struct {
	XASCIIConfirmDelete string
}

type ShareResponse struct {
	Sandbox         Sandbox `json:"sandbox,omitzero"`
	RestartRequired bool    `json:"restartRequired,omitzero"`
	Message         string  `json:"message,omitzero"`
}

type UnshareResponse struct {
	Sandbox Sandbox `json:"sandbox,omitzero"`
	Message string  `json:"message,omitzero"`
}

type RecoverResponse struct {
	OK      bool   `json:"ok,omitzero"`
	Type    string `json:"type,omitzero"`
	Status  string `json:"status,omitzero"` // recovering
	Message string `json:"message,omitzero"`
}

type ResumeParams struct {
	Include string
}

type ForkParams struct {
	IdempotencyKey string
}

type ForkRequest struct {
	RequireDiskRetention *bool                 `json:"requireDiskRetention,omitzero"`
	Labels               map[string]string     `json:"labels,omitzero"`
	FailFast             *bool                 `json:"failFast,omitzero"`
	Monitoring           *bool                 `json:"monitoring,omitzero"`
	Network              *NetworkPolicyRequest `json:"network,omitzero"`
	Env                  map[string]string     `json:"env,omitzero"`
	Environment          *string               `json:"environment,omitzero"`
	NoEnv                *bool                 `json:"noEnv,omitzero"`
	KeepFiles            *bool                 `json:"keepFiles,omitzero"`
	Type                 *string               `json:"type,omitzero"` // small, default, large, xlarge
	TTLSeconds           Nullable[int]         `json:"ttlSeconds,omitzero"`
}
