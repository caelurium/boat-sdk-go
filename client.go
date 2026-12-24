// Package boat provides a client for the Boat VM API and public-client OAuth.
package boat

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const issuer = "https://boat.dev"

// HTTPError preserves the HTTP status even for non-JSON responses. Provider
// fields are untrusted and intentionally omitted from the error string.
type HTTPError struct {
	Status                      int
	Code, RequestID, RetryAfter string
}

func (e *HTTPError) Error() string { return fmt.Sprintf("boat: HTTP %d", e.Status) }

var ErrInvalidResponse = errors.New("boat: invalid response")

// Transport configures connectivity. A nil RoundTripper uses http.DefaultTransport.
// Set deadlines on request contexts. Redirects are never followed.
type Transport struct {
	RoundTripper http.RoundTripper
}

func (t Transport) send(req *http.Request, out any, limit int64) error {
	resp, err := t.do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if out == nil {
		return nil
	}
	err = decode(resp.Body, out, limit)
	if err != nil && req.Context().Err() != nil {
		return req.Context().Err()
	}
	return err
}

// do transfers ownership of successful responses to its caller.
func (t Transport) do(req *http.Request) (*http.Response, error) {
	client := http.Client{Transport: t.RoundTripper, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Do(req)
	if err != nil {
		if req.Context().Err() != nil {
			return nil, req.Context().Err()
		}
		return nil, errors.New("boat: transport failure")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		defer func() { _ = resp.Body.Close() }()
		e := &HTTPError{Status: resp.StatusCode, RequestID: resp.Header.Get("X-Request-ID"), RetryAfter: resp.Header.Get("Retry-After")}
		var body struct {
			Code, RequestID string
			Error           json.RawMessage
		}
		if decode(resp.Body, &body, 65536) == nil {
			if body.RequestID != "" {
				e.RequestID = body.RequestID
			}
			e.Code = body.Code
			if e.Code == "" {
				var nested struct{ Code string }
				if json.Unmarshal(body.Error, &nested) == nil {
					e.Code = nested.Code
				} else {
					_ = json.Unmarshal(body.Error, &e.Code)
				}
			}
		}
		return nil, e
	}
	return resp, nil
}

func decode(r io.Reader, out any, limit int64) error {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || int64(len(data)) > limit || json.Unmarshal(data, out) != nil {
		return ErrInvalidResponse
	}
	return nil
}

// TokenSource supplies a bearer credential. A Session refreshes it as needed.
type TokenSource interface {
	AccessToken(context.Context) (string, error)
}

type StaticToken string

func (s StaticToken) AccessToken(context.Context) (string, error) { return string(s), nil }
func (StaticToken) String() string                                { return "[redacted]" }
func (StaticToken) GoString() string                              { return "[redacted]" }

// Client can be shared by goroutines. Configure it before first use.
type Client struct {
	Tokens    TokenSource
	Org       string
	Transport Transport
	// PollInterval defaults to one second.
	PollInterval time.Duration
}

func (c *Client) request(ctx context.Context, method, path string, query url.Values, body any, headers http.Header, out any) error {
	req, err := c.prepare(ctx, method, path, query, body, headers, true)
	if err != nil {
		return err
	}
	return c.Transport.send(req, &success{out: out}, 16<<20)
}

func (c *Client) prepare(ctx context.Context, method, path string, query url.Values, body any, headers http.Header, authenticated bool) (*http.Request, error) {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return nil, err
		}
	}
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, issuer+"/api/v1/"+path, &buf)
	if err != nil {
		return nil, err
	}
	if headers != nil {
		req.Header = headers
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if !authenticated {
		return req, nil
	}
	if c.Org != "" && req.Header.Get("X-Boat-Org") == "" {
		req.Header.Set("X-Boat-Org", c.Org)
	}
	if c.Tokens == nil {
		return nil, errors.New("boat: missing token source")
	}
	token, err := c.Tokens.AccessToken(ctx)
	if err != nil {
		return nil, fmt.Errorf("boat: obtaining credentials: %w", err)
	}
	if strings.TrimSpace(token) == "" {
		return nil, errors.New("boat: missing access token")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	return req, nil
}

type success struct {
	out        any
	optionalOK bool
}

func (s success) UnmarshalJSON(data []byte) error {
	var envelope struct{ OK *bool }
	if json.Unmarshal(data, &envelope) != nil {
		return ErrInvalidResponse
	}
	if (envelope.OK == nil && !s.optionalOK) || (envelope.OK != nil && !*envelope.OK) {
		return ErrInvalidResponse
	}
	return json.Unmarshal(data, s.out)
}
