package api

type SandboxPeriodsResponsePeriodsItemStop struct {
	ID          string `json:"id"`
	RequestedAt string `json:"requestedAt"`
}

type SandboxPeriodsResponsePeriodsItem struct {
	Start string                                 `json:"start"`
	End   *string                                `json:"end"`
	First bool                                   `json:"first"`
	Stop  *SandboxPeriodsResponsePeriodsItemStop `json:"stop"`
}

type SandboxPeriodsResponse struct {
	OK        bool                                `json:"ok"`
	Type      string                              `json:"type"`
	SandboxID string                              `json:"sandboxId"`
	Since     string                              `json:"since"`
	Until     string                              `json:"until"`
	Periods   []SandboxPeriodsResponsePeriodsItem `json:"periods"`
	HasMore   bool                                `json:"hasMore"`
}

type SandboxCostsResponse struct {
	OK        bool            `json:"ok"`
	Type      string          `json:"type"`
	Since     string          `json:"since"`
	Until     string          `json:"until"`
	Seconds   int             `json:"seconds"`
	Dollars   float64         `json:"dollars"`
	Sandboxes []Sandbox       `json:"sandboxes"`
	Others    SandboxCostPart `json:"others"`
	Deleted   SandboxCostPart `json:"deleted"`
}

type SandboxCostPart struct {
	Count   int     `json:"count"`
	Seconds int     `json:"seconds"`
	Dollars float64 `json:"dollars"`
}

type AgentActivityResponseHarnessesItem struct {
	Harness    string `json:"harness"`
	Working    int    `json:"working"`
	Sandboxes  int    `json:"sandboxes"`
	Prompts    int    `json:"prompts"`
	LastUsedAt string `json:"lastUsedAt"`
}

type AgentActivityResponseWorkingItem struct {
	SandboxID   string `json:"sandboxId"`
	SandboxName string `json:"sandboxName"`
	Harness     string `json:"harness"`
	PromptID    string `json:"promptId"`
	Prompt      string `json:"prompt"`
	StartedAt   string `json:"startedAt"`
}

type AgentActivityResponse struct {
	OK        bool                                 `json:"ok"`
	Type      string                               `json:"type"`
	Since     string                               `json:"since"`
	Harnesses []AgentActivityResponseHarnessesItem `json:"harnesses"`
	Working   []AgentActivityResponseWorkingItem   `json:"working"`
}

type SpendResponseCreatorsItem struct {
	Kind      string  `json:"kind"` // member, api_key, ci
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Sandboxes int     `json:"sandboxes"`
	Seconds   int     `json:"seconds"`
	Dollars   float64 `json:"dollars"`
}

type SpendResponse struct {
	OK       bool                        `json:"ok"`
	Type     string                      `json:"type"`
	Since    string                      `json:"since"`
	Until    string                      `json:"until"`
	Seconds  int                         `json:"seconds"`
	Dollars  float64                     `json:"dollars"`
	Creators []SpendResponseCreatorsItem `json:"creators"`
}

type SandboxActivityResponseHoursItem struct {
	At      string `json:"at"`
	Running int    `json:"running"`
}

type SandboxActivityResponseDaysItem struct {
	Date    string `json:"date"`
	At      string `json:"at"`
	Ran     int    `json:"ran"`
	Running int    `json:"running"`
}

type SandboxActivityResponseDay struct {
	Date       string   `json:"date"`
	SandboxIDs []string `json:"sandboxIds"`
	HasMore    bool     `json:"hasMore"`
}

type SandboxActivityResponse struct {
	OK         bool                               `json:"ok"`
	Type       string                             `json:"type"`
	TimeZone   string                             `json:"timeZone"`
	Since      string                             `json:"since"`
	Until      string                             `json:"until"`
	Ran        int                                `json:"ran"`
	RunSeconds int                                `json:"runSeconds"`
	Hours      []SandboxActivityResponseHoursItem `json:"hours"`
	Days       []SandboxActivityResponseDaysItem  `json:"days"`
	Day        SandboxActivityResponseDay         `json:"day,omitzero"`
}

type SandboxUsageResponse struct {
	OK                bool              `json:"ok"`
	Type              string            `json:"type"`
	SandboxID         string            `json:"sandboxId"`
	SandboxType       string            `json:"sandboxType"` // small, default, large, xlarge
	BillingMultiplier float64           `json:"billingMultiplier"`
	Since             string            `json:"since"`
	Until             string            `json:"until"`
	Seconds           int               `json:"seconds"`
	Dollars           float64           `json:"dollars"`
	SecondsPerDollar  int               `json:"secondsPerDollar"`
	Running           bool              `json:"running"`
	Labels            map[string]string `json:"labels,omitzero"`
	DeletedAt         *string           `json:"deletedAt,omitzero"`
	PeakMemoryBytes   *int              `json:"peakMemoryBytes,omitzero"`
	PeakCPU           *float64          `json:"peakCpu,omitzero"`
	OOMKills          int               `json:"oomKills,omitzero"`
}

type UsageFigures struct {
	Sandboxes int     `json:"sandboxes"`
	Seconds   int     `json:"seconds"`
	Dollars   float64 `json:"dollars"`
	Hours     float64 `json:"hours"`
}

type UsageByLabelGroup struct {
	Sandboxes int     `json:"sandboxes"`
	Seconds   int     `json:"seconds"`
	Dollars   float64 `json:"dollars"`
	Hours     float64 `json:"hours"`
	Value     *string `json:"value"`
}

type UsageByLabelResponse struct {
	OK               bool                `json:"ok"`
	Type             string              `json:"type"`
	GroupBy          string              `json:"groupBy"`
	Since            string              `json:"since"`
	Until            string              `json:"until"`
	SecondsPerDollar int                 `json:"secondsPerDollar"`
	Groups           []UsageByLabelGroup `json:"groups"`
	Total            UsageFigures        `json:"total"`
	HasMore          bool                `json:"hasMore"`
}

type SandboxMetricPoint struct {
	Ts          int     `json:"ts"`
	CPUPct      float64 `json:"cpuPct"`
	MemPct      float64 `json:"memPct"`
	DiskPct     float64 `json:"diskPct,omitzero"`
	IoPct       float64 `json:"ioPct"`
	MemUsedMB   int     `json:"memUsedMB,omitzero"`
	MemTotalMB  int     `json:"memTotalMB,omitzero"`
	DiskUsedGB  float64 `json:"diskUsedGB,omitzero"`
	DiskTotalGB float64 `json:"diskTotalGB,omitzero"`
}

type SandboxMetricsResponseProcessesItem struct {
	PID        int     `json:"pid"`
	Name       string  `json:"name"`
	CPUPercent float64 `json:"cpuPercent"`
	MemoryMB   float64 `json:"memoryMB"`
}

type SandboxMetricsResponse struct {
	OK        bool                                  `json:"ok"`
	Type      string                                `json:"type"`
	Range     string                                `json:"range"` // 1h, 24h, 1w
	Series    []SandboxMetricPoint                  `json:"series"`
	Current   *SandboxMetricPoint                   `json:"current"`
	Processes []SandboxMetricsResponseProcessesItem `json:"processes"`
	DeletedAt *string                               `json:"deletedAt,omitzero"`
}

type UsageByLabelParams struct {
	GroupBy  string
	Since    string
	Until    string
	Org      string
	XBoatOrg string
}

type SandboxActivityParams struct {
	Org      string
	XBoatOrg string
	Tz       string
	Day      string
}

type SandboxCostsParams struct {
	Org      string
	XBoatOrg string
	Include  string
}

type AgentActivityParams struct {
	Org      string
	XBoatOrg string
}

type SpendParams struct {
	Org      string
	XBoatOrg string
}

type UsageParams struct {
	Since   string
	Until   string
	Include string
}

type SandboxPeriodsParams struct {
	Since string
	Until string
	Limit *int
}

type MetricsParams struct {
	Range string
}
