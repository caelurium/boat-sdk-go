package boat

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func testClient(t *testing.T, handle func(http.ResponseWriter, *http.Request)) *Client {
	t.Helper()
	return &Client{Org: "personal", Tokens: StaticToken("test"), PollInterval: time.Millisecond,
		Transport: Transport{mockHTTP(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer test" || r.URL.Host != "boat.dev" || !strings.HasPrefix(r.URL.Path, "/api/v1/") {
				t.Fatal("incorrect API origin or credential")
			}
			handle(w, r)
		})}}
}

// Replay the published examples through the actual methods. This catches
// discrepancies between the provider's schemas, envelopes and sample data.
func TestOpenAPIExamples(t *testing.T) {
	files, err := filepath.Glob("testdata/openapi/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("missing OpenAPI fixtures: %v", err)
	}
	examples := make(map[string][]json.RawMessage)
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &examples); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	for name, samples := range examples {
		t.Run(name, func(t *testing.T) {
			for _, sample := range samples {
				client := testClient(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(sample) })
				method := reflect.ValueOf(client.API()).MethodByName(name)
				if !method.IsValid() {
					t.Fatal("missing operation")
				}
				args := []reflect.Value{reflect.ValueOf(t.Context())}
				for i := 1; i < method.Type().NumIn(); i++ {
					typ := method.Type().In(i)
					arg := reflect.New(typ).Elem()
					if typ.Kind() == reflect.String {
						arg.SetString("test")
					}
					args = append(args, arg)
				}
				if res := method.Call(args); !res[1].IsNil() || res[0].IsNil() {
					t.Error(res[1].Interface())
				}
			}
		})
	}
}
