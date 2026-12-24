package api_test

import (
	"encoding/json"
	"testing"

	"github.com/caelurium/boat-sdk-go/api"
)

func TestUpdateRoundTrip(t *testing.T) {
	// Editing a different setting must not silently disable auto-stop.
	for _, input := range []string{
		`{}`, `{"ttlSeconds":null}`, `{"ttlSeconds":600}`,
		`{"labels":{}}`, `{"labels":null}`, `{"extendOnly":false}`,
	} {
		var update api.UpdateSandboxRequest
		if err := json.Unmarshal([]byte(input), &update); err != nil {
			t.Fatal(err)
		}
		got, err := json.Marshal(update)
		if err != nil || string(got) != input {
			t.Fatalf("%s became %s: %v", input, got, err)
		}
	}
}
