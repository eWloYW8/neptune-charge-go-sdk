package main

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// session holds the credentials a browser tab is using. Credentials live only
// in server memory; the browser keeps an opaque cookie.
type session struct {
	ID         string
	OpenID     string
	AreaID     int64
	EmployeeID int64
	CreatedAt  time.Time
}

// sessionStore is an in-memory session table with lazy expiry.
type sessionStore struct {
	mu       sync.RWMutex
	sessions map[string]*session
	ttl      time.Duration
}

func newSessionStore(ttl time.Duration) *sessionStore {
	return &sessionStore{sessions: map[string]*session{}, ttl: ttl}
}

func newSessionID() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func (s *sessionStore) create(openID string, areaID, employeeID int64) *session {
	s.mu.Lock()
	defer s.mu.Unlock()
	sess := &session{
		ID:         newSessionID(),
		OpenID:     openID,
		AreaID:     areaID,
		EmployeeID: employeeID,
		CreatedAt:  time.Now(),
	}
	s.sessions[sess.ID] = sess
	return sess
}

func (s *sessionStore) get(id string) (*session, bool) {
	s.mu.RLock()
	sess, ok := s.sessions[id]
	s.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if time.Since(sess.CreatedAt) > s.ttl {
		s.delete(id)
		return nil, false
	}
	return sess, true
}

func (s *sessionStore) update(id string, employeeID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess, ok := s.sessions[id]; ok {
		sess.EmployeeID = employeeID
	}
}

func (s *sessionStore) delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, id)
}

func (s *sessionStore) sweep() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for id, sess := range s.sessions {
		if now.Sub(sess.CreatedAt) > s.ttl {
			delete(s.sessions, id)
		}
	}
}
