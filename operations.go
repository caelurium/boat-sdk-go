package boat

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

type Command struct {
	Command        string            `json:"command"`
	CWD            string            `json:"cwd,omitempty"`
	Env            map[string]string `json:"env,omitempty"`
	Stdin          string            `json:"stdin,omitempty"`
	User           string            `json:"user,omitempty"`
	TimeoutSeconds int               `json:"timeoutSeconds,omitempty"`
}

type CommandResult struct {
	Success         bool   `json:"success"`
	ExitCode        *int   `json:"exitCode"`
	Signal          string `json:"signal"`
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	StdoutTruncated bool   `json:"stdoutTruncated"`
	StderrTruncated bool   `json:"stderrTruncated"`
	TimedOut        bool   `json:"timedOut"`
	OOMKilled       bool   `json:"oomKilled"`
}

// Exec runs a foreground shell command once. Check Success even on nil error.
// Use Stdin or Env for untrusted data instead of interpolating shell text.
func (c *Client) Exec(ctx context.Context, id string, input Command) (CommandResult, error) {
	if !validID.MatchString(id) {
		return CommandResult{}, ErrInvalidID
	}
	var result struct {
		CommandResult
		Success *bool `json:"success"`
	}
	err := c.request(ctx, http.MethodPost, "sandboxes/"+id+"/commands", nil, input, nil, &result)
	if err != nil {
		return CommandResult{}, err
	}
	if result.Success == nil {
		return CommandResult{}, ErrInvalidResponse
	}
	result.CommandResult.Success = *result.Success
	return result.CommandResult, nil
}

// NetworkPolicy changes only the supplied settings. Nil slices omit a
// setting; non-nil empty slices explicitly clear the corresponding list.
type NetworkPolicy struct {
	Mode         string   `json:"mode,omitempty"`
	Allow        []string `json:"allow,omitzero"`
	Inbound      string   `json:"inbound,omitempty"`
	InboundAllow []string `json:"inboundAllow,omitzero"`
	HTTPSAllow   []string `json:"httpsAllow,omitzero"`
}

type Network struct {
	NetworkPolicy
	Status string `json:"status"`
}

func (c *Client) GetNetwork(ctx context.Context, id string) (Network, error) {
	return c.network(ctx, http.MethodGet, id, nil)
}

// SetNetwork replaces supplied settings. For restricted SSH set Inbound to
// "boat-only" and provide the entire new InboundAllow list.
func (c *Client) SetNetwork(ctx context.Context, id string, policy NetworkPolicy) (Network, error) {
	return c.network(ctx, http.MethodPut, id, policy)
}

func (c *Client) network(ctx context.Context, method, id string, body any) (Network, error) {
	if !validID.MatchString(id) {
		return Network{}, ErrInvalidID
	}
	var result struct{ Network Network }
	q := url.Values{"include": {"inboundAllow,httpsAllow"}}
	err := c.request(ctx, method, "sandboxes/"+id+"/network", q, body, nil, &result)
	if err == nil && result.Network.Status == "" {
		err = ErrInvalidResponse
	}
	return result.Network, err
}

// WaitNetwork waits for enforced status. Verify the returned rules if other
// writers can change the policy while waiting. Use a context deadline.
func (c *Client) WaitNetwork(ctx context.Context, id string) (Network, error) {
	for {
		n, err := c.GetNetwork(ctx, id)
		if err != nil {
			return n, err
		}
		switch n.Status {
		case "enforced":
			return n, nil
		case "pending":
			if err := c.pause(ctx); err != nil {
				return n, err
			}
		default:
			return n, errors.New("boat: network policy not enforced")
		}
	}
}
