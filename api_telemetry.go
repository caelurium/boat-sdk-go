package boat

import (
	"context"

	"github.com/caelurium/boat-sdk-go/api"
)

// GetTelemetry: Get OpenTelemetry export.
// GET /telemetry
func (a API) GetTelemetry(ctx context.Context) (*api.TelemetryResponse, error) {
	e := route("GET", "telemetry")
	return call[api.TelemetryResponse](ctx, a, e, nil)
}

// SetTelemetry: Set OpenTelemetry export.
// PUT /telemetry
func (a API) SetTelemetry(ctx context.Context, body api.TelemetrySetRequest) (*api.TelemetrySetResponse, error) {
	e := route("PUT", "telemetry")
	return call[api.TelemetrySetResponse](ctx, a, e, body)
}

// DeleteTelemetry: Remove OpenTelemetry export.
// DELETE /telemetry
func (a API) DeleteTelemetry(ctx context.Context) (*api.TelemetryResponse, error) {
	e := route("DELETE", "telemetry")
	return call[api.TelemetryResponse](ctx, a, e, nil)
}
