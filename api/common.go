package api

import (
	"encoding/json"
)

type SuccessBase struct {
	OK   bool   `json:"ok"`
	Type string `json:"type"`
}

type ErrorEnvelopeError struct {
	Code    string                     `json:"code"`
	Message string                     `json:"message"`
	Status  int                        `json:"status"`
	Details map[string]json.RawMessage `json:"details,omitzero"`
}

type ErrorEnvelope struct {
	OK        bool               `json:"ok"`
	Type      string             `json:"type"`
	Status    int                `json:"status"`
	Code      string             `json:"code"`
	Message   string             `json:"message"`
	RequestID string             `json:"requestId"`
	Error     ErrorEnvelopeError `json:"error"`
}

type PageInfo struct {
	NextCursor *string `json:"nextCursor"`
	HasMore    bool    `json:"hasMore"`
	Limit      int     `json:"limit"`
}
