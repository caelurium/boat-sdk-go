package boat

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/caelurium/boat-sdk-go/api"
)

func TestAccountErrors(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		_, _ = io.WriteString(w, `{"code":"unauthorized","requestId":"req1","message":"sensitive"}`)
	})
	_, err := c.API().Me(t.Context(), api.MeParams{})
	var e *HTTPError
	if !errors.As(err, &e) || e.Status != 401 || e.Code != "unauthorized" || e.RequestID != "req1" || strings.Contains(err.Error(), "sensitive") {
		t.Fatal(err)
	}
}
