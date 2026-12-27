package api

import (
	"encoding/json"
)

type CIJobState = string

type CIRerun struct {
	Command string  `json:"command"`
	URL     *string `json:"url"`
	Ready   bool    `json:"ready"`
}

type CIJob struct {
	ID           string     `json:"id"`
	Repo         string     `json:"repo"`
	RunID        string     `json:"runId,omitzero"`
	JobName      string     `json:"jobName"`
	WorkflowName *string    `json:"workflowName,omitzero"`
	HeadBranch   *string    `json:"headBranch,omitzero"`
	HeadSha      *string    `json:"headSha,omitzero"`
	HtmlURL      *string    `json:"htmlUrl,omitzero"`
	Label        string     `json:"label"`
	MachineClass string     `json:"machineClass"` // small, default, large, xlarge
	State        CIJobState `json:"state"`
	Error        *string    `json:"error,omitzero"`
	SandboxID    *string    `json:"sandboxId,omitzero"`
	SandboxState *string    `json:"sandboxState,omitzero"` // live, busy, kept, deleted
	QueuedAt     string     `json:"queuedAt"`
	RunStartedAt *string    `json:"runStartedAt,omitzero"`
	FinishedAt   *string    `json:"finishedAt,omitzero"`
	WaitSeconds  *float64   `json:"waitSeconds,omitzero"`
	RunSeconds   *float64   `json:"runSeconds,omitzero"`
	CostDollars  *float64   `json:"costDollars,omitzero"`
	Rerun        *CIRerun   `json:"rerun,omitzero"`
}

type CIRepository struct {
	FullName  string      `json:"fullName"`
	Private   bool        `json:"private"`
	HtmlURL   string      `json:"htmlUrl"`
	Status    string      `json:"status"` // ok, no-jobs, failing, public-blocked
	Jobs7D    int         `json:"jobs7d"`
	LastState *CIJobState `json:"lastState,omitzero"`
	LastAt    *string     `json:"lastAt,omitzero"`
	LastError *string     `json:"lastError,omitzero"`
}

type CIInstallation struct {
	ID               string         `json:"id"`
	AccountLogin     string         `json:"accountLogin"`
	AccountType      string         `json:"accountType"` // Organization, User
	TeamID           *string        `json:"teamId,omitzero"`
	AllowPublicRepos bool           `json:"allowPublicRepos,omitzero"`
	PublicRepoUsers  []string       `json:"publicRepoUsers,omitzero"`
	ManageURL        string         `json:"manageUrl"`
	Repositories     []CIRepository `json:"repositories"`
}

type CIOverviewResponseSetupStepsItem struct {
	ID     string `json:"id,omitzero"`
	Title  string `json:"title,omitzero"`
	Done   bool   `json:"done,omitzero"`
	Detail string `json:"detail,omitzero"`
}

type CIOverviewResponseSetupProblemsItem struct {
	JobID   string `json:"jobId,omitzero"`
	Repo    string `json:"repo,omitzero"`
	Message string `json:"message,omitzero"`
	At      string `json:"at,omitzero"`
	Count   int    `json:"count,omitzero"`
}

type CIOverviewResponseSetup struct {
	Complete bool                                  `json:"complete,omitzero"`
	Next     *string                               `json:"next,omitzero"` // install, repositories, workflow, first-pass
	Steps    []CIOverviewResponseSetupStepsItem    `json:"steps,omitzero"`
	Problems []CIOverviewResponseSetupProblemsItem `json:"problems,omitzero"`
}

type CIOverviewResponseFilter struct {
	Account *string `json:"account,omitzero"`
	Repo    *string `json:"repo,omitzero"`
	State   string  `json:"state,omitzero"` // all, active, failed, paused
}

type CIOverviewResponseCounts struct {
	All    int `json:"all,omitzero"`
	Active int `json:"active,omitzero"`
	Failed int `json:"failed,omitzero"`
}

type CIOverviewResponseStatsPerDayItem struct {
	Day     string `json:"day,omitzero"`
	Success int    `json:"success,omitzero"`
	Failure int    `json:"failure,omitzero"`
	Other   int    `json:"other,omitzero"`
}

type CIOverviewResponseStats struct {
	Jobs              int                                 `json:"jobs,omitzero"`
	Running           int                                 `json:"running,omitzero"`
	SuccessRate       *float64                            `json:"successRate,omitzero"`
	MedianWaitSeconds *float64                            `json:"medianWaitSeconds,omitzero"`
	MedianRunSeconds  *float64                            `json:"medianRunSeconds,omitzero"`
	CostDollars       float64                             `json:"costDollars,omitzero"`
	PerDay            []CIOverviewResponseStatsPerDayItem `json:"perDay,omitzero"`
}

type CIOverviewResponseReposItem struct {
	Repo        string  `json:"repo"`
	Runs        int     `json:"runs"`
	Failed      int     `json:"failed"`
	CostDollars float64 `json:"costDollars"`
}

type CIOverviewResponseSnapshotJobsItem struct {
	Snapshot     string  `json:"snapshot"`
	Repo         string  `json:"repo"`
	WorkflowName *string `json:"workflowName"`
	JobName      string  `json:"jobName"`
	Runs         int     `json:"runs"`
}

type CIOverviewResponseJobStatsItem struct {
	Repo              string   `json:"repo"`
	WorkflowName      *string  `json:"workflowName"`
	JobName           string   `json:"jobName"`
	Runs              int      `json:"runs"`
	Finished          int      `json:"finished"`
	Passed            int      `json:"passed"`
	Failed            int      `json:"failed"`
	CostDollars       float64  `json:"costDollars"`
	MedianRunSeconds  *float64 `json:"medianRunSeconds"`
	MedianWaitSeconds *float64 `json:"medianWaitSeconds"`
}

type CIOverviewResponse struct {
	OK            bool                                 `json:"ok"`
	Type          string                               `json:"type"`
	Setup         CIOverviewResponseSetup              `json:"setup"`
	Installations []CIInstallation                     `json:"installations"`
	Filter        CIOverviewResponseFilter             `json:"filter,omitzero"`
	Counts        CIOverviewResponseCounts             `json:"counts"`
	Stats         CIOverviewResponseStats              `json:"stats"`
	Jobs          []CIJob                              `json:"jobs"`
	Repos         []CIOverviewResponseReposItem        `json:"repos,omitzero"`
	SnapshotJobs  []CIOverviewResponseSnapshotJobsItem `json:"snapshotJobs,omitzero"`
	JobStats      []CIOverviewResponseJobStatsItem     `json:"jobStats,omitzero"`
	PausedRuns    []CIRerun                            `json:"pausedRuns,omitzero"`
	OrgApp        bool                                 `json:"orgApp,omitzero"`
}

type CIJobResponseRunnerSeriesItem struct {
	At        string  `json:"at"`
	CPUPct    float64 `json:"cpuPct"`
	MemPct    float64 `json:"memPct"`
	MemUsedMB *int    `json:"memUsedMB"`
}

type CIJobResponseRunner struct {
	Series       []CIJobResponseRunnerSeriesItem `json:"series"`
	CPUPctMax    float64                         `json:"cpuPctMax"`
	MemPctMax    float64                         `json:"memPctMax"`
	MemUsedMBMax *int                            `json:"memUsedMBMax"`
	MemTotalMB   *int                            `json:"memTotalMB"`
}

type CIJobResponse struct {
	OK     bool                 `json:"ok"`
	Type   string               `json:"type"`
	Job    CIJob                `json:"job"`
	Runner *CIJobResponseRunner `json:"runner,omitzero"`
}

type CIJobLogResponse struct {
	OK   bool   `json:"ok"`
	Type string `json:"type"`
	Log  string `json:"log"`
}

type CIConnectRequest struct {
	Org     *string `json:"org,omitzero"`
	Account *string `json:"account,omitzero"`
	OrgApp  *bool   `json:"orgApp,omitzero"`
}

type CIConnectResponse struct {
	OK         bool   `json:"ok"`
	Type       string `json:"type"`
	InstallURL string `json:"installUrl"`
}

type CIPublicReposRequest struct {
	Account string          `json:"account"`
	Allow   *bool           `json:"allow,omitzero"`
	Users   json.RawMessage `json:"users,omitzero"`
	DryRun  *bool           `json:"dryRun,omitzero"`
	Org     *string         `json:"org,omitzero"`
}

type CIPublicReposResponsePublicRepoUsersItem struct {
	Login     string  `json:"login,omitzero"`
	AvatarURL *string `json:"avatarUrl,omitzero"`
}

type CIPublicReposResponse struct {
	OK               bool                                       `json:"ok"`
	Type             string                                     `json:"type"`
	AllowPublicRepos bool                                       `json:"allowPublicRepos"`
	PublicRepoUsers  []CIPublicReposResponsePublicRepoUsersItem `json:"publicRepoUsers"`
}

type GetCIOverviewParams struct {
	Account string
	Repo    string
	Sandbox string
	From    string
	State   string
	Limit   *int
	Include string
}

type GetCIJobParams struct {
	Include string
}
