package boat

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/caelurium/boat-sdk-go/api"
)

func TestEnvironmentOrganization(t *testing.T) {
	for _, org := range []string{"", "team_other"} {
		c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			want := org
			if want == "" {
				want = "personal"
			}
			if r.Method != "PUT" || r.URL.EscapedPath() != "/api/v1/environments/demo%20%23one/vars/KEY" || r.URL.Query().Get("org") != want {
				t.Fatal(r.Method, r.URL)
			}
			var body api.SetEnvironmentVarRequest
			if json.NewDecoder(r.Body).Decode(&body) != nil || body.Value != "hello" {
				t.Fatal("incorrect environment variable")
			}
			_, _ = io.WriteString(w, `{"success":true,"versionNumber":7}`)
		})
		v, err := c.API().SetEnvironmentVar(t.Context(), "demo #one", "KEY",
			api.SetEnvironmentVarParams{Org: org}, api.SetEnvironmentVarRequest{Value: "hello"})
		if err != nil || v.VersionNumber != 7 {
			t.Fatal(v, err)
		}
	}
}
