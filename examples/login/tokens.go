package loginrecipe

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sync"
)

// >>> region:tokens
// tokenStore maps each sign-in's random token to a username. A real app
// keeps it in its database, so that a restart does not sign everyone out.
type tokenStore struct {
	mu      sync.Mutex
	byToken map[string]string
}

func newTokenStore() *tokenStore {
	return &tokenStore{byToken: map[string]string{}}
}

func (s *tokenStore) issue(username string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)
	s.mu.Lock()
	s.byToken[token] = username
	s.mu.Unlock()
	return token, nil
}

// lookup is the NewCookieAuthenticator lookup: a token it does not know
// makes the request signed out.
func (s *tokenStore) lookup(_ context.Context, token string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	username, ok := s.byToken[token]
	if !ok {
		return "", errors.New("unknown session token")
	}
	return username, nil
}

func (s *tokenStore) revoke(token string) {
	s.mu.Lock()
	delete(s.byToken, token)
	s.mu.Unlock()
}

// revokeUser deletes every token of username, on every browser.
func (s *tokenStore) revokeUser(username string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for token, u := range s.byToken {
		if u == username {
			delete(s.byToken, token)
		}
	}
}

// <<< region:tokens
