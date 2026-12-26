package boat

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/caelurium/boat-sdk-go/api"
)

func TestFiles(t *testing.T) {
	data := []byte{0, 255, 4}
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/sandboxes/vm/files" {
			t.Fatal(r.URL)
		}
		if r.Method == "PUT" {
			var body api.FileWriteRequest
			if json.NewDecoder(r.Body).Decode(&body) != nil || body.Content != "AP8E" || body.Path != "dir/a+b" || *body.Encoding != "base64" {
				t.Fatal("bad upload")
			}
		} else if r.URL.Query().Get("path") != "dir/a+b" || r.URL.Query().Get("encoding") != "base64" {
			t.Fatal(r.URL)
		}
		_, _ = io.WriteString(w, `{"ok":true,"success":true,"encoding":"base64","size":3,"content":"AP8E"}`)
	})
	if err := c.WriteFile(t.Context(), "vm", "dir/a+b", data); err != nil {
		t.Fatal(err)
	}
	got, err := c.ReadFile(t.Context(), "vm", "dir/a+b")
	if err != nil || !bytes.Equal(got, data) {
		t.Fatal(got, err)
	}
}
