package boat

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/caelurium/boat-sdk-go/api"
)

// API exposes the complete v1 HTTP surface. Use Client.API to share the
// client's credentials, organization, error handling and transport.
type API struct{ client *Client }

func (c *Client) API() API { return API{client: c} }

type endpoint struct {
	method, path string
	query        url.Values
	header       http.Header
	public, bare bool
	err          error
}

func (e endpoint) stringParam(key, value string) {
	if value != "" {
		e.query.Set(key, value)
	}
}

func (e endpoint) intParam(key string, value *int) {
	if value != nil {
		e.query.Set(key, strconv.Itoa(*value))
	}
}

func (e endpoint) boolParam(key string, value *bool) {
	if value != nil {
		e.query.Set(key, strconv.FormatBool(*value))
	}
}

func (e endpoint) optionalHeader(key, value string) {
	if value != "" {
		e.header.Set(key, value)
	}
}

// Only the template is trusted. Each caller-supplied value is a single segment.
func route(method, path string, segments ...string) endpoint {
	e := endpoint{method: method, query: url.Values{}, header: http.Header{}}
	var b strings.Builder
	for _, value := range segments {
		if value == "" || value == "." || value == ".." || strings.ContainsAny(value, "/\\\x00") {
			e.err = ErrInvalidID
			return e
		}
		before, rest, _ := strings.Cut(path, "{")
		_, path, _ = strings.Cut(rest, "}")
		b.WriteString(before)
		b.WriteString(url.PathEscape(value))
	}
	b.WriteString(path)
	e.path = b.String()
	return e
}

func (a API) open(ctx context.Context, e endpoint, body any) (*http.Response, error) {
	if e.err != nil {
		return nil, e.err
	}
	req, err := a.client.prepare(ctx, e.method, e.path, e.query, body, e.header, !e.public)
	if err != nil {
		return nil, err
	}
	return a.client.Transport.do(req)
}

func call[T any](ctx context.Context, a API, e endpoint, body any) (*T, error) {
	resp, err := a.open(ctx, e, body)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	var result *T
	// Some resources (for example, environments) don't use SuccessBase.
	target := &success{out: &result, optionalOK: e.bare}
	if err := decode(resp.Body, target, 64<<20); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	if result == nil {
		return nil, ErrInvalidResponse
	}
	switch out := any(result).(type) {
	case *api.EventsResponse:
		out.ETag = resp.Header.Get("ETag")
	case *api.CreateSandboxResponse:
		out.RateLimit, out.RateLimitPolicy = resp.Header.Get("RateLimit"), resp.Header.Get("RateLimit-Policy")
	case *api.SandboxActionResponse:
		out.RateLimit, out.RateLimitPolicy = resp.Header.Get("RateLimit"), resp.Header.Get("RateLimit-Policy")
	}
	return result, nil
}
