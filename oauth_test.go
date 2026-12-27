package boat

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type mockHTTP http.HandlerFunc

func (m mockHTTP) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Body != nil {
		defer func() { _ = r.Body.Close() }()
	}
	w := httptest.NewRecorder()
	m(w, r)
	return w.Result(), nil
}

const metadata = `{"issuer":"https://boat.dev","authorization_endpoint":"https://boat.dev/auth","token_endpoint":"https://boat.dev/token","revocation_endpoint":"https://boat.dev/revoke"}`
const grant = `{"access_token":"new-access","refresh_token":"new-refresh","expires_in":3600,"token_type":"Bearer","scope":"sandbox.read sandbox.delete"}`

func TestConfidentialClient(t *testing.T) {
	const secret = "server-only"
	var grants []string
	transport := Transport{mockHTTP(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.String(), secret) {
			t.Fatal("secret in URL")
		}
		switch r.URL.Path {
		case "/.well-known/oauth-authorization-server":
			_, _ = fmt.Fprint(w, metadata)
		case "/token":
			if r.PostFormValue("client_secret") != secret || r.PostFormValue("client_id") != "app" {
				t.Fatal("missing client authentication")
			}
			grants = append(grants, r.PostFormValue("grant_type"))
			_, _ = fmt.Fprint(w, strings.Replace(grant, "new-refresh", fmt.Sprintf("rotated-%d", len(grants)), 1))
		case "/revoke":
			if r.PostFormValue("token") != "rotated-2" || r.PostForm.Has("client_secret") {
				t.Fatal("incorrect revocation form")
			}
		default:
			t.Fatal(r.URL.Path)
		}
	})}
	ctx := t.Context()
	o, err := DiscoverConfidential(ctx, "app", secret, transport)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := o.Begin("http://localhost/callback"); err == nil {
		t.Fatal("accepted non-HTTPS callback")
	}
	a, err := o.Begin("https://example.org/callback", "sandbox.read")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(a.URL()+fmt.Sprintf("%+v %#v", o, o), secret) {
		t.Fatal("exposed client secret")
	}
	pair, err := a.Exchange(ctx, "https://example.org/callback?code=one&iss=https://boat.dev&state="+a.state)
	if err != nil {
		t.Fatal(err)
	}
	pair, err = o.Refresh(ctx, pair.RefreshToken)
	if err != nil || strings.Join(grants, ",") != "authorization_code,refresh_token" {
		t.Fatal(grants, err)
	}
	if err := o.Revoke(ctx, pair.RefreshToken); err != nil {
		t.Fatal(err)
	}
}

func discover(t *testing.T, next http.HandlerFunc) *OAuth {
	t.Helper()
	o, err := Discover(t.Context(), "public", Transport{mockHTTP(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Host != "boat.dev" || r.URL.Scheme != "https" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected OAuth origin or credentials")
		}
		if r.Method == "GET" && r.URL.Path == "/.well-known/oauth-authorization-server" {
			_, _ = fmt.Fprint(w, metadata)
			return
		}
		if r.Method != "POST" || r.URL.RawQuery != "" || r.ParseForm() != nil || r.PostForm.Has("client_secret") {
			t.Error("invalid public form")
		}
		next(w, r)
	})})
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func TestSignIn(t *testing.T) {
	const redirect = "http://localhost:54321/callback?tenant=x"
	var challenge string
	o := discover(t, func(w http.ResponseWriter, r *http.Request) {
		f := r.PostForm
		hash := sha256.Sum256([]byte(f.Get("code_verifier")))
		if r.URL.Path != "/token" || f.Get("client_id") != "public" || f.Get("grant_type") != "authorization_code" ||
			f.Get("redirect_uri") != redirect || f.Get("code") != "once" || len(f.Get("code_verifier")) < 43 || base64.RawURLEncoding.EncodeToString(hash[:]) != challenge {
			t.Error("incorrect PKCE exchange")
		}
		_, _ = fmt.Fprint(w, grant)
	})
	a, err := o.Begin(redirect, "sandbox.read", "exec", "sandbox.delete")
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(a.URL())
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	challenge = q.Get("code_challenge")
	if u.Path != "/auth" || q.Get("response_type") != "code" || q.Get("scope") != "sandbox.read exec sandbox.delete" ||
		q.Get("code_challenge_method") != "S256" || q.Has("code_verifier") || len(q.Get("state")) < 43 {
		t.Fatal("invalid authorization URL")
	}
	callback := redirect + "&state=" + q.Get("state") + "&iss=https://boat.dev&code=once"
	for _, bad := range []string{
		callback + "&state=other", callback + "&iss=https://boat.dev", callback + "&code=once", callback + "&error=access_denied", callback + "#fragment",
		strings.Replace(callback, "tenant=x", "tenant=y", 1), strings.Replace(callback, "localhost", "evil.example", 1),
		strings.Replace(callback, "54321", "80", 1), strings.Replace(callback, "/callback", "/other", 1),
		strings.Replace(callback, "boat.dev", "evil.example", 1), strings.Replace(callback, q.Get("state"), "wrong", 1),
		strings.Replace(callback, "iss=", "missing=", 1), strings.Replace(callback, "code=once", "code=", 1),
	} {
		if _, err := a.Exchange(t.Context(), bad); !errors.Is(err, ErrCallback) {
			t.Fatal("accepted invalid callback")
		}
	}
	pair, err := a.Exchange(t.Context(), callback)
	if err != nil || pair.HasScope("exec") || !pair.HasScope("sandbox.read") || !pair.HasScope("sandbox.delete-own") || time.Until(pair.Expiry) < 59*time.Minute {
		t.Fatal("invalid grant", err)
	}
	if _, err := a.Exchange(t.Context(), callback); !errors.Is(err, ErrCallback) {
		t.Fatal("replayed code")
	}
	if strings.Contains(fmt.Sprintf("%+v %#v", pair, pair), "new-") {
		t.Fatal("logged token")
	}
}

func TestDiscoveryAndDenial(t *testing.T) {
	for _, bad := range []string{strings.Replace(metadata, "boat.dev", "other.example", 1), strings.Replace(metadata, "boat.dev/token", "evil.example/token", 1)} {
		_, err := Discover(t.Context(), "app", Transport{mockHTTP(func(w http.ResponseWriter, _ *http.Request) { _, _ = fmt.Fprint(w, bad) })})
		if !errors.Is(err, ErrInvalidResponse) {
			t.Fatal("trusted foreign metadata")
		}
	}
	o := discover(t, func(http.ResponseWriter, *http.Request) { t.Fatal("unexpected exchange") })
	for _, bad := range []string{"http://public.example", "https://user@host/cb", "https://host/?state=x", "https://host/#fragment"} {
		if _, err := o.Begin(bad); err == nil {
			t.Fatal("accepted", bad)
		}
	}
	a, err := o.Begin("https://example.org/cb", "exec")
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.Exchange(t.Context(), "https://example.org/cb?error=access_denied&iss=https://boat.dev&state="+a.state)
	var denial *AuthorizationError
	if !errors.As(err, &denial) || denial.Code != "access_denied" {
		t.Fatal(err)
	}
}

func TestConcurrentRotation(t *testing.T) {
	var rotations, saves, revokes atomic.Int32
	o := discover(t, func(w http.ResponseWriter, r *http.Request) {
		f := r.PostForm
		switch r.URL.Path {
		case "/token":
			if f.Get("grant_type") != "refresh_token" || f.Get("client_id") != "public" || f.Get("refresh_token") != "old" {
				t.Error("wrong refresh form")
			}
			rotations.Add(1)
			_, _ = fmt.Fprint(w, grant)
		case "/revoke":
			if f.Get("token") != "new-refresh" {
				t.Error("revoked stale credential")
			}
			revokes.Add(1)
			w.WriteHeader(204)
		default:
			t.Error("unexpected endpoint")
		}
	})
	s := o.NewSession(Tokens{RefreshToken: "old"}, func(_ context.Context, v Tokens) error {
		if v.RefreshToken != "new-refresh" || v.AccessToken != "new-access" || !v.HasScope("sandbox.read") {
			t.Error("incomplete rotation")
		}
		saves.Add(1)
		return nil
	})
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			got, err := s.AccessToken(t.Context())
			if err != nil || got != "new-access" || saves.Load() != 1 {
				t.Error("access before persistence", err)
			}
		})
	}
	wg.Wait()
	if err := s.Revoke(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Current(t.Context()); !errors.Is(err, ErrRevoked) || rotations.Load() != 1 || revokes.Load() != 1 {
		t.Fatal("unexpected refresh or revoke count")
	}
}

func TestRotationFailures(t *testing.T) {
	requests := 0
	o := discover(t, func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.PostForm.Get("refresh_token") == "invalid" {
			w.WriteHeader(400)
			_, _ = fmt.Fprint(w, `{"error":"invalid_grant","error_description":"secret"}`)
			return
		}
		_, _ = fmt.Fprint(w, grant)
	})
	s := o.NewSession(Tokens{RefreshToken: "invalid"}, nil)
	for range 2 {
		_, err := s.Current(t.Context())
		var e *HTTPError
		if !errors.As(err, &e) || e.Code != "invalid_grant" || e.Status != 400 || strings.Contains(err.Error(), "secret") {
			t.Fatal(err)
		}
	}
	saveErr := errors.New("full")
	s = o.NewSession(Tokens{RefreshToken: "old"}, func(context.Context, Tokens) error { return saveErr })
	if pair, err := s.Current(t.Context()); !errors.Is(err, saveErr) || pair.AccessToken != "" {
		t.Fatal("released unsaved credentials")
	}
	saveErr = nil
	if pair, err := s.Current(t.Context()); err != nil || pair.RefreshToken != "new-refresh" || requests != 2 {
		t.Fatal("reused refresh token", err)
	}
}

func TestRejectBrokenRotation(t *testing.T) {
	for _, body := range []string{
		strings.Replace(grant, "new-refresh", "old", 1),
		strings.Replace(grant, "new-refresh", "", 1),
		strings.Replace(grant, "scope", "requested_scope", 1),
		strings.Replace(grant, "Bearer", "unknown", 1),
		strings.Replace(grant, "3600", "0", 1),
	} {
		o := discover(t, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = fmt.Fprint(w, body)
		})
		if _, err := o.Refresh(t.Context(), "old"); !errors.Is(err, ErrInvalidResponse) {
			t.Fatal("accepted malformed token response", err)
		}
	}
}

func TestRevocationDuringRefresh(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	o := discover(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			close(started)
			<-release
			_, _ = fmt.Fprint(w, grant)
		case "/revoke":
			if r.PostForm.Get("token") != "new-refresh" {
				t.Error("revoked old token")
			}
			w.WriteHeader(200)
		}
	})
	s := o.NewSession(Tokens{RefreshToken: "old"}, nil)
	var wg sync.WaitGroup
	wg.Go(func() {
		if _, err := s.Current(t.Context()); err != nil {
			t.Error(err)
		}
	})
	<-started
	waiter, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := s.Current(waiter); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	wg.Go(func() {
		if err := s.Revoke(t.Context()); err != nil {
			t.Error(err)
		}
	})
	close(release)
	wg.Wait()
	if _, err := s.AccessToken(t.Context()); !errors.Is(err, ErrRevoked) {
		t.Fatal(err)
	}
}
