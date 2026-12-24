package boat_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	boat "github.com/caelurium/boat-sdk-go"
	"github.com/caelurium/boat-sdk-go/api"
)

func ExampleAPI_StreamCommand() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	client := &boat.Client{Tokens: boat.StaticToken("example-only")}
	stream, err := client.API().StreamCommand(ctx, "bx_23456789", api.CommandRequest{
		Command: "go version", TimeoutSeconds: new(15),
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = stream.Close() }()
	for {
		frame, err := stream.Next()
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			fmt.Println(err)
			return
		}
		switch frame.Type {
		case "stdout", "stderr":
			fmt.Print(frame.Data)
		case "exit":
			fmt.Println("success:", frame.Success)
		case "error":
			fmt.Println("command stream failed")
		}
	}
}

// A desktop app supplies its own browser launcher and secure token store.
// Pass a context with a sign-in deadline.
func signIn(ctx context.Context, clientID string, openBrowser func(string) error, save func(context.Context, boat.Tokens) error) (*boat.Session, error) {
	oauth, err := boat.Discover(ctx, clientID, boat.Transport{})
	if err != nil {
		return nil, err
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	host := fmt.Sprintf("localhost:%d", listener.Addr().(*net.TCPAddr).Port)
	attempt, err := oauth.Begin("http://"+host+"/callback", "sandbox.read")
	if err != nil {
		_ = listener.Close()
		return nil, err
	}
	type result struct {
		tokens boat.Tokens
		err    error
	}
	done := make(chan result, 2)
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Host != host || r.URL.Path != "/callback" {
			http.NotFound(w, r)
			return
		}
		pair, err := attempt.Exchange(ctx, "http://"+r.Host+r.URL.RequestURI())
		if errors.Is(err, boat.ErrCallback) {
			http.Error(w, "Invalid callback", http.StatusBadRequest)
			return
		}
		_, _ = fmt.Fprintln(w, "Return to the app.")
		done <- result{pair, err}
	})
	go func() {
		if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			done <- result{err: err}
		}
	}()
	defer func() { _ = server.Close() }()
	if err := openBrowser(attempt.URL()); err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case res := <-done:
		if res.err != nil {
			return nil, res.err
		}
		if save != nil {
			if err := save(ctx, res.tokens); err != nil {
				return nil, err
			}
		}
		return oauth.NewSession(res.tokens, save), nil
	}
}

func ExampleOAuth_Begin() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	// Example launcher for a local interactive terminal without logging.
	openBrowser := func(link string) error {
		fmt.Println("Open in your browser:", link)
		return nil
	}
	session, err := signIn(ctx, "example-client", openBrowser, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	pair, err := session.Current(ctx)
	if err == nil && pair.HasScope("sandbox.read") {
		fmt.Println("sandbox listing enabled")
	}
}

func ExampleClient_GetSandbox() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client := &boat.Client{Tokens: boat.StaticToken("example-only")}
	vm, err := client.GetSandbox(ctx, "bx_23456789")
	var response *boat.HTTPError
	switch {
	case errors.Is(err, boat.ErrSandboxNotFound):
		fmt.Println("sandbox not found in the selected account")
	case errors.As(err, &response) && response.Status == 401:
		fmt.Println("check authentication; retain lease")
	case err != nil:
		fmt.Println("lookup failed; retain lease")
	default:
		fmt.Println(vm.State)
	}
}

func ExampleClient_CreateSandbox() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	client := &boat.Client{Tokens: boat.StaticToken("example-only")}
	created, err := client.CreateSandbox(ctx, boat.CreateSandboxRequest{
		Name: "worker", Labels: map[string]string{"lease": "worker-1"},
		TTLSeconds: 600, NoEnv: true, Snapshots: new(false), Monitoring: new(false),
		Network: &boat.NetworkPolicy{Inbound: "boat-only", InboundAllow: []string{"192.0.43.7"}},
	}, "worker-1")
	if err != nil {
		fmt.Println(err)
		return
	}
	id := created.Sandbox.ID
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		op, err := client.DeleteSandbox(cleanup, id)
		if err != nil {
			fmt.Println("cleanup failed", id, err)
			return
		}
		fmt.Println("deletion operation", op.ID)
	}()
	if _, err := client.WaitReady(ctx, id); err != nil {
		fmt.Println(err)
		return
	}
	result, err := client.Exec(ctx, id, boat.Command{
		Command: "cat /etc/ssh/ssh_host_ed25519_key.pub", TimeoutSeconds: 10,
	})
	if err != nil || !result.Success || result.StdoutTruncated {
		fmt.Println("host key unavailable")
		return
	}
	fmt.Println(result.Stdout)
}

func ExampleClient_SetNetwork() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := &boat.Client{Tokens: boat.StaticToken("example-only")}
	const id = "bx_23456789"
	_, err := client.SetNetwork(ctx, id, boat.NetworkPolicy{
		Inbound: "boat-only", InboundAllow: []string{"192.0.43.8"},
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	rules, err := client.WaitNetwork(ctx, id)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(rules.Inbound, rules.InboundAllow)
}
