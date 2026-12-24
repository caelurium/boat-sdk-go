package boat

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/caelurium/boat-sdk-go/api"
)

func TestCommandModes(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/sandboxes/vm/commands":
			var body map[string]any
			if json.NewDecoder(r.Body).Decode(&body) != nil || body["command"] != "run" || len(body) != 2 {
				t.Fatal(body)
			}
			if body["detached"] == true {
				_, _ = io.WriteString(w, `{"ok":true,"processId":13,"success":true}`)
			} else if body["stream"] == true {
				_, _ = io.WriteString(w, "{\"type\":\"stdout\",\"data\":\"text\"}\n{\"type\":\"exit\",\"exitCode\":0}\n")
			} else {
				t.Fatal(body)
			}
		case "/api/v1/sandboxes/vm/commands/13":
			if r.URL.RawQuery != "stdoutOffset=0" {
				t.Fatal(r.URL)
			}
			_, _ = io.WriteString(w, `{"ok":true,"running":true,"stdoutNextOffset":44}`)
		case "/api/v1/sandboxes/vm/commands/13/stream":
			if r.URL.RawQuery != "stdoutOffset=44" {
				t.Fatal(r.URL)
			}
			_, _ = io.WriteString(w, `{"type":"reconnect","stdoutOffset":49}`)
		default:
			t.Fatal(r.URL)
		}
	})
	ctx, a := t.Context(), c.API()
	cmd := api.CommandRequest{Command: "run"}
	start, err := a.StartCommand(ctx, "vm", cmd)
	if err != nil || start.ProcessID != 13 {
		t.Fatal(start, err)
	}
	status, err := a.CommandStatus(ctx, "vm", start.ProcessID, api.CommandStatusParams{StdoutOffset: new(0)})
	if err != nil || !status.Running {
		t.Fatal(status, err)
	}
	attached, err := a.AttachCommand(ctx, "vm", 13, api.AttachCommandParams{StdoutOffset: &status.StdoutNextOffset})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = attached.Close() }()
	if f, err := attached.Next(); err != nil || f.Type != "reconnect" || f.StdoutOffset != 49 {
		t.Fatal(f, err)
	}
	stream, err := a.StreamCommand(ctx, "vm", cmd)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = stream.Close() }()
	if f, err := stream.Next(); err != nil || f.Data != "text" {
		t.Fatal(f, err)
	}
	if f, err := stream.Next(); err != nil || f.Type != "exit" || *f.ExitCode != 0 {
		t.Fatal(f, err)
	}
	if _, err := stream.Next(); err != io.EOF {
		t.Fatal(err)
	}
}
