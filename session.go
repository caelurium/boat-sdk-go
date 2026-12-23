package boat

import (
	"context"
	"errors"
	"time"
)

// Session serializes refresh and revocation for one grant in one process.
// Share the same pointer with every client using the grant.
type Session struct {
	oauth     *OAuth
	gate      chan struct{}
	tokens    Tokens
	save      func(context.Context, Tokens) error
	dirty     bool
	stopped   error
	refreshAt time.Time
}

func (*Session) String() string   { return "[private session]" }
func (*Session) GoString() string { return "[private session]" }

// NewSession calls save under the session lock after each rotation, before
// releasing the access token. Do not reenter the session from save. A nil
// save keeps tokens in memory only. Persist the initial grant separately.
func (o *OAuth) NewSession(initial Tokens, save func(context.Context, Tokens) error) *Session {
	return &Session{oauth: o, gate: make(chan struct{}, 1), tokens: initial, save: save, refreshAt: initial.Expiry.Add(-30 * time.Second)}
}

func (s *Session) lock(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case s.gate <- struct{}{}:
		return nil
	}
}

// Current returns usable credentials, refreshing 30 seconds before expiry.
// A failed save is retried with the replacement pair. An ambiguous refresh
// failure stops this session so it cannot replay a spent refresh token.
func (s *Session) Current(ctx context.Context) (Tokens, error) {
	if err := s.lock(ctx); err != nil {
		return Tokens{}, err
	}
	defer func() { <-s.gate }()
	if s.stopped != nil {
		return Tokens{}, s.stopped
	}
	if err := ctx.Err(); err != nil {
		return Tokens{}, err
	}
	if err := s.persist(ctx); err != nil {
		return Tokens{}, err
	}
	if s.tokens.AccessToken == "" || !time.Now().Before(s.refreshAt) {
		next, err := s.oauth.Refresh(ctx, s.tokens.RefreshToken)
		if err != nil {
			s.stopped = err
			return Tokens{}, err
		}
		s.tokens = next
		s.refreshAt = next.Expiry.Add(-min(30*time.Second, time.Until(next.Expiry)/2))
		s.dirty = s.save != nil
		if err := s.persist(ctx); err != nil {
			return Tokens{}, err
		}
	}
	return s.tokens, nil
}

func (s *Session) persist(ctx context.Context) error {
	if s.dirty {
		if err := s.save(ctx, s.tokens); err != nil {
			return err
		}
		s.dirty = false
	}
	return nil
}

func (s *Session) AccessToken(ctx context.Context) (string, error) {
	t, err := s.Current(ctx)
	return t.AccessToken, err
}

var ErrRevoked = errors.New("boat: session revoked")

// Revoke submits the latest refresh token and closes the session on success.
// Remove any persistent copy after this returns nil.
func (s *Session) Revoke(ctx context.Context) error {
	if err := s.lock(ctx); err != nil {
		return err
	}
	defer func() { <-s.gate }()
	if s.stopped == ErrRevoked {
		return nil
	}
	if err := s.oauth.Revoke(ctx, s.tokens.RefreshToken); err != nil {
		return err
	}
	s.tokens = Tokens{}
	s.dirty = false
	s.stopped = ErrRevoked
	return nil
}
