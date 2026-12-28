package api

import (
	"encoding/json"
)

type PromptRequest struct {
	Provider        *string          `json:"provider,omitzero"` // codex, claude-code, claude, pi, opencode, prime-agent, prime, kimi, kimi-code, mistral, antigravity, agy
	Model           Nullable[string] `json:"model,omitzero"`
	ReasoningEffort Nullable[string] `json:"reasoningEffort,omitzero"`
	Fast            Nullable[bool]   `json:"fast,omitzero"`
	Speed           Nullable[string] `json:"speed,omitzero"` // standard, fast, ultrafast
	New             *bool            `json:"new,omitzero"`
	ConversationID  Nullable[string] `json:"conversationId,omitzero"`
	Prompt          string           `json:"prompt"`
}

type SteerRequest struct {
	Message      string           `json:"message"`
	Conversation Nullable[string] `json:"conversation,omitzero"`
}

type SteerResponse struct {
	OK             bool   `json:"ok"`
	Type           string `json:"type"`
	ID             string `json:"id"`
	ConversationID string `json:"conversationId"`
	PromptID       string `json:"promptId"`
	Native         bool   `json:"native"`
	Mode           string `json:"mode,omitzero"` // native, fallback, late
	Status         string `json:"status"`        // steered
}

type PromptRun struct {
	ID              string  `json:"id"`
	PromptID        string  `json:"promptId"`
	SandboxID       string  `json:"sandboxId"`
	Status          string  `json:"status"` // sending, queued, running, finished, failed, interrupted
	Done            bool    `json:"done"`
	CreatedAt       *string `json:"createdAt,omitzero"`
	Model           *string `json:"model,omitzero"`
	ReasoningEffort *string `json:"reasoningEffort,omitzero"`
	Fast            *bool   `json:"fast,omitzero"`
	Speed           *string `json:"speed,omitzero"` // standard, fast, ultrafast
	ConversationID  *string `json:"conversationId,omitzero"`
}

type PromptRunResponse struct {
	OK        bool      `json:"ok"`
	Type      string    `json:"type"`
	ID        string    `json:"id"`
	PromptRun PromptRun `json:"promptRun"`
}

type SandboxEvent struct {
	ID             string                     `json:"id,omitzero"`
	Type           string                     `json:"type"`
	Timestamp      int                        `json:"timestamp,omitzero"`
	TaskID         *string                    `json:"taskId,omitzero"`
	ConversationID *string                    `json:"conversationId,omitzero"`
	Data           map[string]json.RawMessage `json:"data,omitzero"`
}

type UnknownEvent struct {
	Type string `json:"type"`
}

type PromptEventDataAttachmentsItem struct {
	Filename   string `json:"filename,omitzero"`
	MimeType   string `json:"mimeType,omitzero"`
	Base64Data string `json:"base64Data,omitzero"`
}

type PromptEventDataCitationsItem struct {
	EventID string `json:"eventId,omitzero"`
	Type    string `json:"type,omitzero"`
	Author  string `json:"author,omitzero"`
	Text    string `json:"text,omitzero"`
}

type PromptEventData struct {
	Prompt      string                           `json:"prompt"`
	Status      string                           `json:"status"` // sending, queued, running, finished, failed, interrupted
	IsReverted  bool                             `json:"is_reverted,omitzero"`
	Error       string                           `json:"error,omitzero"`
	Attachments []PromptEventDataAttachmentsItem `json:"attachments,omitzero"`
	Citations   []PromptEventDataCitationsItem   `json:"citations,omitzero"`
}

type PromptEvent struct {
	ID             string          `json:"id"`
	Type           string          `json:"type"`
	Timestamp      int             `json:"timestamp"`
	TaskID         *string         `json:"taskId,omitzero"`
	ConversationID *string         `json:"conversationId,omitzero"`
	Data           PromptEventData `json:"data"`
}

type SteerEventData struct {
	Message string `json:"message"`
	Native  bool   `json:"native"`
	Mode    string `json:"mode"` // native, native-continued, fallback, late
}

type SteerEvent struct {
	ID             string         `json:"id"`
	Type           string         `json:"type"`
	Timestamp      int            `json:"timestamp"`
	TaskID         *string        `json:"taskId,omitzero"`
	ConversationID *string        `json:"conversationId,omitzero"`
	Data           SteerEventData `json:"data"`
}

type ResponseEventData struct {
	Content     string                       `json:"content"`
	Model       *string                      `json:"model,omitzero"`
	Tools       []map[string]json.RawMessage `json:"tools,omitzero"`
	IsStreaming bool                         `json:"is_streaming,omitzero"`
	IsReverted  bool                         `json:"is_reverted,omitzero"`
}

type ResponseEvent struct {
	ID             string            `json:"id"`
	Type           string            `json:"type"`
	Timestamp      int               `json:"timestamp"`
	TaskID         *string           `json:"taskId,omitzero"`
	ConversationID *string           `json:"conversationId,omitzero"`
	Data           ResponseEventData `json:"data"`
}

type ErrorEvent struct {
	ID        string                     `json:"id"`
	Type      string                     `json:"type"`
	Timestamp int                        `json:"timestamp"`
	TaskID    *string                    `json:"taskId,omitzero"`
	Data      map[string]json.RawMessage `json:"data"`
}

type CompletionEvent struct {
	ID        string                     `json:"id"`
	Type      string                     `json:"type"`
	Timestamp int                        `json:"timestamp"`
	TaskID    *string                    `json:"taskId,omitzero"`
	Data      map[string]json.RawMessage `json:"data"`
}

type EventStreamFrame struct {
	Type               string       `json:"type"` // text_delta, event, heartbeat, done, reconnect, error
	ConversationID     string       `json:"conversationId,omitzero"`
	PromptID           *string      `json:"promptId,omitzero"`
	MessageID          string       `json:"messageId,omitzero"`
	Offset             int          `json:"offset,omitzero"`
	Text               string       `json:"text,omitzero"`
	Event              SandboxEvent `json:"event,omitzero"`
	Cursor             *string      `json:"cursor,omitzero"`
	StreamedMessageIDs []string     `json:"streamedMessageIds,omitzero"`
	PromptRun          PromptRun    `json:"promptRun,omitzero"`
	Error              string       `json:"error,omitzero"`
	Message            string       `json:"message,omitzero"`
}

type PromptResponse struct {
	OK              bool      `json:"ok"`
	Type            string    `json:"type"`
	ID              string    `json:"id"`
	PromptID        string    `json:"promptId"`
	ConversationID  *string   `json:"conversationId,omitzero"`
	PromptRun       PromptRun `json:"promptRun"`
	Status          string    `json:"status"` // queued
	Provider        string    `json:"provider"`
	Model           *string   `json:"model,omitzero"`
	ReasoningEffort *string   `json:"reasoningEffort,omitzero"`
	Fast            bool      `json:"fast,omitzero"`
	Speed           string    `json:"speed,omitzero"` // standard, fast, ultrafast
}

type EventsResponse struct {
	ETag     string         `json:"-"`
	OK       bool           `json:"ok"`
	Type     string         `json:"type"`
	ID       string         `json:"id"`
	Events   []SandboxEvent `json:"events"`
	PageInfo PageInfo       `json:"pageInfo,omitzero"`
}

type Conversation struct {
	ID                string  `json:"id"`
	CreatedAt         *string `json:"createdAt"`
	LastPromptAt      *string `json:"lastPromptAt"`
	Prompts           int     `json:"prompts"`
	Running           bool    `json:"running"`
	LastHarness       *string `json:"lastHarness"`
	LastModel         *string `json:"lastModel"`
	LastPromptPreview *string `json:"lastPromptPreview"`
	Current           bool    `json:"current"`
}

type ConversationsResponse struct {
	OK            bool           `json:"ok"`
	Type          string         `json:"type"`
	ID            string         `json:"id"`
	Conversations []Conversation `json:"conversations"`
}

type EventsParams struct {
	Limit        *int
	Cursor       string
	Sort         string
	Type         string
	Conversation string
	Tools        string
	IfNoneMatch  string
}

type AntigravitySignInStatusResponse struct {
	ID        string `json:"id,omitzero"`
	Provider  string `json:"provider,omitzero"` // antigravity
	Installed bool   `json:"installed,omitzero"`
	SignedIn  bool   `json:"signedIn,omitzero"`
}

type AntigravitySignInStartResponse struct {
	ID       string `json:"id,omitzero"`
	Provider string `json:"provider,omitzero"` // antigravity
	URL      string `json:"url,omitzero"`
}

type AntigravitySignInCompleteRequest struct {
	Code string `json:"code"`
}

type AntigravitySignInCompleteResponse struct {
	ID       string `json:"id,omitzero"`
	Provider string `json:"provider,omitzero"` // antigravity
	SignedIn bool   `json:"signedIn,omitzero"`
	Message  string `json:"message,omitzero"`
}

type EventsStreamParams struct {
	Cursor       string
	Type         string
	Conversation string
	Tools        string
	PromptID     string
}

type SteerParams struct {
	Conversation string
}

type InterruptParams struct {
	Conversation string
}
