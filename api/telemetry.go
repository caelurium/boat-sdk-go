package api

type TelemetryConfigLastError struct {
	Message string `json:"message"`
	Status  *int   `json:"status"`
	At      string `json:"at"`
}

type TelemetryConfig struct {
	Endpoint     string                    `json:"endpoint"`
	Headers      []string                  `json:"headers"`
	LastExportAt *string                   `json:"lastExportAt"`
	LastError    *TelemetryConfigLastError `json:"lastError"`
	CreatedAt    string                    `json:"createdAt"`
}

type TelemetrySetRequest struct {
	Endpoint string            `json:"endpoint"`
	Headers  map[string]string `json:"headers,omitzero"`
}

type TelemetryTestResult struct {
	OK      bool    `json:"ok"`
	Status  *int    `json:"status"`
	Message *string `json:"message"`
}

type TelemetryResponse struct {
	OK        bool             `json:"ok"`
	Type      string           `json:"type"`
	Telemetry *TelemetryConfig `json:"telemetry"`
}

type TelemetrySetResponse struct {
	OK        bool                `json:"ok"`
	Type      string              `json:"type"`
	Telemetry *TelemetryConfig    `json:"telemetry"`
	Test      TelemetryTestResult `json:"test"`
}
