package api

type CommandRequest struct {
	Command        string            `json:"command"`
	CWD            *string           `json:"cwd,omitzero"`
	Env            map[string]string `json:"env,omitzero"`
	Stdin          *string           `json:"stdin,omitzero"`
	User           *string           `json:"user,omitzero"`
	TimeoutSeconds *int              `json:"timeoutSeconds,omitzero"`
}

type CommandStreamFrame struct {
	Type      string `json:"type"` // started, stdout, stderr, heartbeat, exit, error
	CommandID string `json:"commandId,omitzero"`
	Data      string `json:"data,omitzero"`
	ExitCode  *int   `json:"exitCode,omitzero"`
	Success   bool   `json:"success,omitzero"`
	TimedOut  bool   `json:"timedOut,omitzero"`
	Error     string `json:"error,omitzero"`
	Message   string `json:"message,omitzero"`
	Retryable bool   `json:"retryable,omitzero"`
}

type CommandResponse struct {
	OK              bool    `json:"ok"`
	Type            string  `json:"type"`
	Success         bool    `json:"success"`
	CommandID       string  `json:"commandId,omitzero"`
	ExitCode        *int    `json:"exitCode"`
	Signal          *string `json:"signal,omitzero"`
	OOMKilled       bool    `json:"oomKilled,omitzero"`
	Stdout          string  `json:"stdout"`
	Stderr          string  `json:"stderr"`
	StdoutTruncated bool    `json:"stdoutTruncated,omitzero"`
	StderrTruncated bool    `json:"stderrTruncated,omitzero"`
	TimedOut        bool    `json:"timedOut"`
	CWD             string  `json:"cwd,omitzero"`
	StartedAt       string  `json:"startedAt,omitzero"`
	FinishedAt      string  `json:"finishedAt,omitzero"`
}

type CommandStartedResponse struct {
	OK         bool   `json:"ok"`
	Type       string `json:"type"`
	Success    bool   `json:"success"`
	CommandID  string `json:"commandId,omitzero"`
	ProcessID  int    `json:"processId"`
	PID        int    `json:"pid"`
	Command    string `json:"command"`
	CWD        string `json:"cwd,omitzero"`
	StartedAt  string `json:"startedAt"`
	LogPath    string `json:"logPath,omitzero"`
	ErrLogPath string `json:"errLogPath,omitzero"`
}

type CommandStatusResponse struct {
	OK               bool    `json:"ok"`
	Type             string  `json:"type"`
	Success          bool    `json:"success"`
	ProcessID        int     `json:"processId"`
	PID              int     `json:"pid,omitzero"`
	Status           string  `json:"status"` // running, exited, lost
	Known            bool    `json:"known,omitzero"`
	Running          bool    `json:"running"`
	ExitCode         *int    `json:"exitCode"`
	Signal           *string `json:"signal,omitzero"`
	OOMKilled        bool    `json:"oomKilled,omitzero"`
	Command          *string `json:"command,omitzero"`
	CWD              *string `json:"cwd,omitzero"`
	StartedAt        *string `json:"startedAt,omitzero"`
	FinishedAt       *string `json:"finishedAt,omitzero"`
	Stdout           string  `json:"stdout"`
	Stderr           string  `json:"stderr"`
	StdoutTruncated  bool    `json:"stdoutTruncated,omitzero"`
	StderrTruncated  bool    `json:"stderrTruncated,omitzero"`
	LogPath          string  `json:"logPath,omitzero"`
	ErrLogPath       string  `json:"errLogPath,omitzero"`
	StdoutOffset     int     `json:"stdoutOffset,omitzero"`
	StderrOffset     int     `json:"stderrOffset,omitzero"`
	StdoutNextOffset int     `json:"stdoutNextOffset,omitzero"`
	StderrNextOffset int     `json:"stderrNextOffset,omitzero"`
	More             bool    `json:"more,omitzero"`
}

type CommandAttachFrame struct {
	Type         string  `json:"type"` // attached, stdout, stderr, heartbeat, exit, reconnect, error
	ProcessID    int     `json:"processId,omitzero"`
	Data         string  `json:"data,omitzero"`
	NextOffset   int     `json:"nextOffset,omitzero"`
	StdoutOffset int     `json:"stdoutOffset,omitzero"`
	StderrOffset int     `json:"stderrOffset,omitzero"`
	Status       string  `json:"status,omitzero"` // running, exited, lost
	ExitCode     *int    `json:"exitCode,omitzero"`
	Signal       *string `json:"signal,omitzero"`
	Error        string  `json:"error,omitzero"`
	Message      string  `json:"message,omitzero"`
}

type CommandRecord struct {
	CommandID       string  `json:"commandId"`
	SandboxID       string  `json:"sandboxId"`
	Command         string  `json:"command"`
	CWD             *string `json:"cwd,omitzero"`
	Mode            string  `json:"mode"` // sync, stream, detached, process
	ProcessID       *int    `json:"processId,omitzero"`
	Status          string  `json:"status"` // running, exited, timed_out, failed, killed, lost
	ExitCode        *int    `json:"exitCode,omitzero"`
	Signal          *string `json:"signal,omitzero"`
	StdoutBytes     int     `json:"stdoutBytes"`
	StderrBytes     int     `json:"stderrBytes"`
	OutputTruncated bool    `json:"outputTruncated"`
	RepeatCount     int     `json:"repeatCount,omitzero"`
	StartedAt       string  `json:"startedAt"`
	FinishedAt      *string `json:"finishedAt,omitzero"`
}

type CommandListResponse struct {
	OK         bool            `json:"ok"`
	Type       string          `json:"type"`
	Commands   []CommandRecord `json:"commands"`
	NextCursor *string         `json:"nextCursor"`
}

type CommandInfoResponse struct {
	OK      bool          `json:"ok"`
	Type    string        `json:"type"`
	Command CommandRecord `json:"command"`
}

type CommandLogsResponseChunksItem struct {
	Offset   int    `json:"offset"`
	RawBytes int    `json:"rawBytes"`
	Data     string `json:"data"`
}

type CommandLogsResponse struct {
	OK         bool                            `json:"ok"`
	Type       string                          `json:"type"`
	CommandID  string                          `json:"commandId"`
	Stream     string                          `json:"stream"` // stdout, stderr
	Offset     int                             `json:"offset"`
	NextOffset int                             `json:"nextOffset"`
	Size       int                             `json:"size"`
	Encoding   string                          `json:"encoding"` // utf8, base64
	Data       string                          `json:"data"`
	Done       bool                            `json:"done"`
	Chunks     []CommandLogsResponseChunksItem `json:"chunks,omitzero"`
}

type CommandStopResponse struct {
	OK        bool           `json:"ok"`
	Type      string         `json:"type"`
	ProcessID int            `json:"processId"`
	Running   bool           `json:"running"`
	Signaled  bool           `json:"signaled"`
	Command   *CommandRecord `json:"command"`
}

type SandboxProcess struct {
	PID        int     `json:"pid"`
	ParentPID  int     `json:"parentPid,omitzero"`
	User       string  `json:"user,omitzero"`
	CPUPercent float64 `json:"cpuPercent,omitzero"`
	MemoryMB   float64 `json:"memoryMB,omitzero"`
	StartedAt  string  `json:"startedAt,omitzero"`
	Command    string  `json:"command"`
	CommandID  *string `json:"commandId,omitzero"`
}

type ProcessListResponse struct {
	OK        bool             `json:"ok"`
	Type      string           `json:"type"`
	Live      bool             `json:"live"`
	SampledAt *string          `json:"sampledAt"`
	Total     int              `json:"total"`
	Processes []SandboxProcess `json:"processes"`
}

type CommandStatusParams struct {
	TailBytes    *int
	StdoutOffset *int
	StderrOffset *int
}

type AttachCommandParams struct {
	StdoutOffset *int
	StderrOffset *int
}

type CommandHistoryParams struct {
	Mode         string
	Q            string
	Include      string
	Limit        *int
	Cursor       string
	StartedAfter string
}

type CommandLogsParams struct {
	Stream   string
	Offset   *int
	Limit    *int
	Encoding string
	Include  string
}

type ProcessesParams struct {
	At string
}
