package boat

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/caelurium/boat-sdk-go/api"
)

func TestSnapshotTicket(t *testing.T) {
	c := Client{Org: "private", Transport: Transport{mockHTTP(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || r.Header.Get("X-Boat-Org") != "" || r.URL.Query().Get("ticket") != "x+&=" || r.URL.Path != "/api/v1/snapshots/s1/files/download" {
			t.Fatal("ticket request leaked credentials or changed ticket")
		}
		w.Header().Set("Content-Type", "application/x-tar")
		_, _ = w.Write([]byte{0, 255, 4})
	})}}
	d, err := c.API().DownloadSnapshotFileWithTicket(t.Context(), "s1", api.DownloadSnapshotFileWithTicketParams{Ticket: "x+&="})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Body.Close() }()
	body, err := io.ReadAll(d.Body)
	if err != nil || d.Header.Get("Content-Type") != "application/x-tar" || !bytes.Equal(body, []byte{0, 255, 4}) {
		t.Fatal(err)
	}
}
