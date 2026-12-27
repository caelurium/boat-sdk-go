package boat

import (
	"context"
	"strconv"

	"github.com/caelurium/boat-sdk-go/api"
)

// Command: Execute a command in a sandbox.
// POST /sandboxes/{sandboxId}/commands
func (a API) Command(ctx context.Context, sandboxID string, body api.CommandRequest) (*api.CommandResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/commands", sandboxID)
	return call[api.CommandResponse](ctx, a, e, body)
}

// StartCommand: Execute a command in a sandbox (detached).
// POST /sandboxes/{sandboxId}/commands
func (a API) StartCommand(ctx context.Context, sandboxID string, body api.CommandRequest) (*api.CommandStartedResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/commands", sandboxID)
	return call[api.CommandStartedResponse](ctx, a, e, struct {
		api.CommandRequest
		Detached bool `json:"detached"`
	}{body, true})
}

// StreamCommand: Execute a command in a sandbox (stream). Close the stream when finished.
// POST /sandboxes/{sandboxId}/commands
func (a API) StreamCommand(ctx context.Context, sandboxID string, body api.CommandRequest) (*Stream[api.CommandStreamFrame], error) {
	e := route("POST", "sandboxes/{sandboxId}/commands", sandboxID)
	return stream[api.CommandStreamFrame](ctx, a, e, struct {
		api.CommandRequest
		Stream bool `json:"stream"`
	}{body, true})
}

// CommandStatus: Get detached command status and logs.
// GET /sandboxes/{sandboxId}/commands/{processId}
func (a API) CommandStatus(ctx context.Context, sandboxID string, processID int, p api.CommandStatusParams) (*api.CommandStatusResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/commands/{processId}", sandboxID, strconv.Itoa(processID))
	e.intParam("tailBytes", p.TailBytes)
	e.intParam("stdoutOffset", p.StdoutOffset)
	e.intParam("stderrOffset", p.StderrOffset)
	return call[api.CommandStatusResponse](ctx, a, e, nil)
}

// StopCommand: Stop a detached command.
// DELETE /sandboxes/{sandboxId}/commands/{processId}
func (a API) StopCommand(ctx context.Context, sandboxID string, processID int) (*api.CommandStopResponse, error) {
	e := route("DELETE", "sandboxes/{sandboxId}/commands/{processId}", sandboxID, strconv.Itoa(processID))
	return call[api.CommandStopResponse](ctx, a, e, nil)
}

// AttachCommand: Attach to a detached command. Close the stream when finished.
// GET /sandboxes/{sandboxId}/commands/{processId}/stream
func (a API) AttachCommand(ctx context.Context, sandboxID string, processID int, p api.AttachCommandParams) (*Stream[api.CommandAttachFrame], error) {
	e := route("GET", "sandboxes/{sandboxId}/commands/{processId}/stream", sandboxID, strconv.Itoa(processID))
	e.intParam("stdoutOffset", p.StdoutOffset)
	e.intParam("stderrOffset", p.StderrOffset)
	return stream[api.CommandAttachFrame](ctx, a, e, nil)
}

// CommandHistory: List the command and process history.
// GET /sandboxes/{sandboxId}/command-history
func (a API) CommandHistory(ctx context.Context, sandboxID string, p api.CommandHistoryParams) (*api.CommandListResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/command-history", sandboxID)
	e.stringParam("mode", p.Mode)
	e.stringParam("q", p.Q)
	e.stringParam("include", p.Include)
	e.intParam("limit", p.Limit)
	e.stringParam("cursor", p.Cursor)
	e.stringParam("startedAfter", p.StartedAfter)
	return call[api.CommandListResponse](ctx, a, e, nil)
}

// GetCommand: Get one command from the history.
// GET /sandboxes/{sandboxId}/command-history/{commandId}
func (a API) GetCommand(ctx context.Context, sandboxID string, commandID string) (*api.CommandInfoResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/command-history/{commandId}", sandboxID, commandID)
	return call[api.CommandInfoResponse](ctx, a, e, nil)
}

// CommandLogs: Read a command's stored output.
// GET /sandboxes/{sandboxId}/command-history/{commandId}/logs
func (a API) CommandLogs(ctx context.Context, sandboxID string, commandID string, p api.CommandLogsParams) (*api.CommandLogsResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/command-history/{commandId}/logs", sandboxID, commandID)
	e.stringParam("stream", p.Stream)
	e.intParam("offset", p.Offset)
	e.intParam("limit", p.Limit)
	e.stringParam("encoding", p.Encoding)
	e.stringParam("include", p.Include)
	return call[api.CommandLogsResponse](ctx, a, e, nil)
}

// Processes: List the processes in a sandbox.
// GET /sandboxes/{sandboxId}/processes
func (a API) Processes(ctx context.Context, sandboxID string, p api.ProcessesParams) (*api.ProcessListResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/processes", sandboxID)
	e.stringParam("at", p.At)
	return call[api.ProcessListResponse](ctx, a, e, nil)
}
