package boat

import (
	"io"
	"net/http"
	"testing"

	"github.com/caelurium/boat-sdk-go/api"
)

func TestNetworkInclude(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/api/v1/sandboxes/bx_23456789/network" ||
			r.URL.Query().Get("include") != "inboundAllow,httpsAllow" {
			t.Fatal(r.Method, r.URL)
		}
		_, _ = io.WriteString(w, `{"ok":true,"network":{"status":"enforced"}}`)
	})
	p := api.GetNetworkPolicyParams{Include: []string{"inboundAllow", "httpsAllow"}}
	result, err := c.API().GetNetworkPolicy(t.Context(), "bx_23456789", p)
	if err != nil || result.Network.Status != "enforced" {
		t.Fatal(result, err)
	}
}
