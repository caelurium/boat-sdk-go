package boat

import (
	"context"

	"github.com/caelurium/boat-sdk-go/api"
)

// Prompt: Prompt Sandbox.
// POST /sandboxes/{sandboxId}/prompt
func (a API) Prompt(ctx context.Context, sandboxID string, body api.PromptRequest) (*api.PromptResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/prompt", sandboxID)
	return call[api.PromptResponse](ctx, a, e, body)
}

// Events: List boat events.
// GET /sandboxes/{sandboxId}/events
func (a API) Events(ctx context.Context, sandboxID string, p api.EventsParams) (*api.EventsResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/events", sandboxID)
	e.intParam("limit", p.Limit)
	e.stringParam("cursor", p.Cursor)
	e.stringParam("sort", p.Sort)
	e.stringParam("type", p.Type)
	e.stringParam("conversation", p.Conversation)
	e.stringParam("tools", p.Tools)
	e.optionalHeader("If-None-Match", p.IfNoneMatch)
	return call[api.EventsResponse](ctx, a, e, nil)
}

// AntigravitySignInStatus: Read the Google sign-in state of a sandbox.
// GET /sandboxes/{sandboxId}/ai-sign-in/antigravity
func (a API) AntigravitySignInStatus(ctx context.Context, sandboxID string) (*api.AntigravitySignInStatusResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/ai-sign-in/antigravity", sandboxID)
	e.bare = true
	return call[api.AntigravitySignInStatusResponse](ctx, a, e, nil)
}

// AntigravitySignInStart: Start a Google sign-in on a sandbox.
// POST /sandboxes/{sandboxId}/ai-sign-in/antigravity
func (a API) AntigravitySignInStart(ctx context.Context, sandboxID string) (*api.AntigravitySignInStartResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/ai-sign-in/antigravity", sandboxID)
	e.bare = true
	return call[api.AntigravitySignInStartResponse](ctx, a, e, nil)
}

// AntigravitySignInComplete: Finish a Google sign-in on a sandbox.
// POST /sandboxes/{sandboxId}/ai-sign-in/antigravity/complete
func (a API) AntigravitySignInComplete(ctx context.Context, sandboxID string, body api.AntigravitySignInCompleteRequest) (*api.AntigravitySignInCompleteResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/ai-sign-in/antigravity/complete", sandboxID)
	e.bare = true
	return call[api.AntigravitySignInCompleteResponse](ctx, a, e, body)
}

// EventsStream: Stream sandbox events. Close the stream when finished.
// GET /sandboxes/{sandboxId}/events/stream
func (a API) EventsStream(ctx context.Context, sandboxID string, p api.EventsStreamParams) (*Stream[api.EventStreamFrame], error) {
	e := route("GET", "sandboxes/{sandboxId}/events/stream", sandboxID)
	e.stringParam("cursor", p.Cursor)
	e.stringParam("type", p.Type)
	e.stringParam("conversation", p.Conversation)
	e.stringParam("tools", p.Tools)
	e.stringParam("promptId", p.PromptID)
	return stream[api.EventStreamFrame](ctx, a, e, nil)
}

// Conversations: List boat conversations.
// GET /sandboxes/{sandboxId}/conversations
func (a API) Conversations(ctx context.Context, sandboxID string) (*api.ConversationsResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/conversations", sandboxID)
	return call[api.ConversationsResponse](ctx, a, e, nil)
}

// PromptRunStatus: Get prompt run status.
// GET /sandboxes/{sandboxId}/prompts/{promptId}
func (a API) PromptRunStatus(ctx context.Context, sandboxID string, promptID string) (*api.PromptRunResponse, error) {
	e := route("GET", "sandboxes/{sandboxId}/prompts/{promptId}", sandboxID, promptID)
	return call[api.PromptRunResponse](ctx, a, e, nil)
}

// Steer: Steer a running turn.
// POST /sandboxes/{sandboxId}/steer
func (a API) Steer(ctx context.Context, sandboxID string, p api.SteerParams, body api.SteerRequest) (*api.SteerResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/steer", sandboxID)
	e.stringParam("conversation", p.Conversation)
	return call[api.SteerResponse](ctx, a, e, body)
}

// Interrupt: Interrupt running work.
// POST /sandboxes/{sandboxId}/interrupt
func (a API) Interrupt(ctx context.Context, sandboxID string, p api.InterruptParams) (*api.SandboxActionResponse, error) {
	e := route("POST", "sandboxes/{sandboxId}/interrupt", sandboxID)
	e.stringParam("conversation", p.Conversation)
	return call[api.SandboxActionResponse](ctx, a, e, nil)
}
