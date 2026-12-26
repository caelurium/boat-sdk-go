package boat

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

// OAuth is a discovered public or confidential client.
type OAuth struct {
	transport                          Transport
	clientID, authorize, token, revoke string
	secret                             string
}

func (OAuth) String() string   { return "[private OAuth client]" }
func (OAuth) GoString() string { return "[private OAuth client]" }

// DiscoverConfidential sets up a server-side client. The secret is sent only
// to the token endpoint for code exchange and refresh. Use Discover on devices.
func DiscoverConfidential(ctx context.Context, clientID, secret string, transport Transport) (*OAuth, error) {
	if strings.TrimSpace(secret) == "" {
		return nil, errors.New("boat: missing client secret")
	}
	o, err := Discover(ctx, clientID, transport)
	if err != nil {
		return nil, err
	}
	o.secret = secret
	return o, nil
}

// Discover configures a public client and pins every endpoint to Boat's issuer.
func Discover(ctx context.Context, clientID string, transport Transport) (*OAuth, error) {
	if strings.TrimSpace(clientID) == "" {
		return nil, errors.New("boat: missing client ID")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, issuer+"/.well-known/oauth-authorization-server", nil)
	if err != nil {
		return nil, err
	}
	var meta struct {
		Issuer    string `json:"issuer"`
		Authorize string `json:"authorization_endpoint"`
		Token     string `json:"token_endpoint"`
		Revoke    string `json:"revocation_endpoint"`
	}
	if err := transport.send(req, &meta, 65536); err != nil {
		return nil, err
	}
	if meta.Issuer != issuer {
		return nil, ErrInvalidResponse
	}
	for _, endpoint := range []string{meta.Authorize, meta.Token, meta.Revoke} {
		u, err := url.Parse(endpoint)
		if err != nil || u.User != nil || u.Scheme+"://"+u.Host != issuer || u.Path == "" || strings.ContainsAny(endpoint, "?#") {
			return nil, ErrInvalidResponse
		}
	}
	return &OAuth{transport: transport, clientID: clientID, authorize: meta.Authorize, token: meta.Token, revoke: meta.Revoke}, nil
}

// Authorization is a single sign-in attempt. Keep it private to the initiating session.
type Authorization struct {
	oauth                                 *OAuth
	redirect, state, verifier, browserURL string
	used                                  atomic.Bool
}

func randomString() string {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

// Begin prepares S256 PKCE. Public clients may use http://localhost instead of HTTPS.
func (o *OAuth) Begin(redirect string, scopes ...string) (*Authorization, error) {
	u, err := url.Parse(redirect)
	if err != nil || u.Hostname() == "" || u.User != nil || strings.Contains(redirect, "#") ||
		u.Scheme != "https" && (o.secret != "" || u.Scheme != "http" || u.Hostname() != "localhost") {
		return nil, errors.New("boat: invalid redirect URI")
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return nil, errors.New("boat: invalid redirect query")
	}
	for _, k := range []string{"code", "state", "iss", "error", "error_description", "error_uri"} {
		if query.Has(k) {
			return nil, errors.New("boat: reserved redirect parameter")
		}
	}
	a := &Authorization{oauth: o, redirect: redirect, state: randomString(), verifier: randomString()}
	hash := sha256.Sum256([]byte(a.verifier))
	a.browserURL = o.authorize + "?" + url.Values{
		"client_id": {o.clientID}, "redirect_uri": {redirect}, "response_type": {"code"},
		"scope": {strings.Join(scopes, " ")}, "state": {a.state},
		"code_challenge_method": {"S256"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(hash[:])},
	}.Encode()
	return a, nil
}

func (a *Authorization) URL() string    { return a.browserURL }
func (*Authorization) String() string   { return "[private authorization]" }
func (*Authorization) GoString() string { return "[private authorization]" }

var ErrCallback = errors.New("boat: invalid or consumed OAuth callback")

// AuthorizationError is a validated denial or scope error from the browser.
type AuthorizationError struct{ Code string }

func (*AuthorizationError) Error() string { return "boat: authorization declined" }

// Exchange verifies the complete callback URL before redeeming the code once.
func (a *Authorization) Exchange(ctx context.Context, callback string) (Tokens, error) {
	u, err := url.Parse(callback)
	if err != nil || strings.Contains(callback, "#") || u.User != nil {
		return Tokens{}, ErrCallback
	}
	expected, _ := url.Parse(a.redirect)
	if u.Scheme != expected.Scheme || u.Host != expected.Host || u.EscapedPath() != expected.EscapedPath() {
		return Tokens{}, ErrCallback
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return Tokens{}, ErrCallback
	}
	for k, values := range expected.Query() {
		if !slices.Equal(values, q[k]) {
			return Tokens{}, ErrCallback
		}
	}
	for _, k := range []string{"state", "iss", "code", "error", "error_description", "error_uri"} {
		if len(q[k]) > 1 {
			return Tokens{}, ErrCallback
		}
	}
	if subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(a.state)) != 1 || q.Get("iss") != issuer || q.Has("code") == q.Has("error") {
		return Tokens{}, ErrCallback
	}
	if q.Has("error") {
		code := q.Get("error")
		if (code != "access_denied" && code != "invalid_scope") || a.used.Swap(true) {
			return Tokens{}, ErrCallback
		}
		return Tokens{}, &AuthorizationError{code}
	}
	if strings.TrimSpace(q.Get("code")) == "" || a.used.Swap(true) {
		return Tokens{}, ErrCallback
	}
	return a.oauth.grant(ctx, url.Values{"grant_type": {"authorization_code"}, "code": {q.Get("code")}, "redirect_uri": {a.redirect}, "code_verifier": {a.verifier}})
}

// Tokens contains secrets. Persist the whole value together; never log its JSON.
type Tokens struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	Expiry       time.Time `json:"expiry"`
	Scope        string    `json:"scope"`
}

func (Tokens) String() string   { return "[redacted]" }
func (Tokens) GoString() string { return "[redacted]" }

// HasScope checks actual grants, including Boat's delete-own implication.
func (t Tokens) HasScope(scope string) bool {
	granted := strings.Fields(t.Scope)
	return slices.Contains(granted, scope) || scope == "sandbox.delete-own" && slices.Contains(granted, "sandbox.delete")
}

func (o *OAuth) post(ctx context.Context, endpoint string, form url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return o.transport.send(req, out, 65536)
}

func (o *OAuth) grant(ctx context.Context, form url.Values) (Tokens, error) {
	form.Set("client_id", o.clientID)
	if o.secret != "" {
		form.Set("client_secret", o.secret)
	}
	var wire struct {
		Access  string  `json:"access_token"`
		Refresh string  `json:"refresh_token"`
		Type    string  `json:"token_type"`
		Scope   *string `json:"scope"`
		Seconds int64   `json:"expires_in"`
	}
	start := time.Now()
	if err := o.post(ctx, o.token, form, &wire); err != nil {
		return Tokens{}, err
	}
	if !strings.EqualFold(wire.Type, "Bearer") || wire.Scope == nil ||
		strings.TrimSpace(wire.Access) == "" || strings.TrimSpace(wire.Refresh) == "" ||
		wire.Refresh == form.Get("refresh_token") ||
		wire.Seconds <= 0 || wire.Seconds > int64((1<<63-1)/time.Second) {
		return Tokens{}, ErrInvalidResponse
	}
	expiry := start.Add(time.Duration(wire.Seconds) * time.Second)
	if !time.Now().Before(expiry) {
		return Tokens{}, ErrInvalidResponse
	}
	return Tokens{AccessToken: wire.Access, RefreshToken: wire.Refresh, Expiry: expiry, Scope: *wire.Scope}, nil
}

// Refresh rotates both tokens. For manual or cross-process use only: hold an
// exclusive grant lock from reload through atomic persistence of the new pair.
func (o *OAuth) Refresh(ctx context.Context, refreshToken string) (Tokens, error) {
	if refreshToken == "" {
		return Tokens{}, errors.New("boat: missing refresh token")
	}
	return o.grant(ctx, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {refreshToken}})
}

// Revoke disconnects a grant. Coordinate with refresh before removing storage.
func (o *OAuth) Revoke(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return errors.New("boat: missing refresh token")
	}
	return o.post(ctx, o.revoke, url.Values{"token": {refreshToken}}, nil)
}
