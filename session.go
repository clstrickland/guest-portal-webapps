package main

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"sync"
	"time"
)

// ServerSessionData represents the full session data stored on the server
type ServerSessionData struct {
	UserID       int64                  `json:"user_id"`
	Username     string                 `json:"username"`
	BearerToken  string                 `json:"bearer_token"`
	TokenExpiry  int64                  `json:"token_expiry"`
	UserGroups   []string               `json:"user_groups"`
	PortalParams map[string]interface{} `json:"portal_params"`
	Created      time.Time              `json:"created"`
	LastAccess   time.Time              `json:"last_access"`
}

// SessionStore manages server-side session storage
type SessionStore struct {
	sessions map[string]*ServerSessionData
	mutex    sync.RWMutex
	// Cleanup timer for expired sessions
	cleanupTicker *time.Ticker
	done          chan bool
}

var (
	globalSessionStore *SessionStore
)

// NewSessionStore creates a new session store
func NewSessionStore() *SessionStore {
	store := &SessionStore{
		sessions:      make(map[string]*ServerSessionData),
		cleanupTicker: time.NewTicker(5 * time.Minute), // Cleanup every 5 minutes
		done:          make(chan bool),
	}

	// Start cleanup goroutine
	go store.cleanupExpiredSessions()

	return store
}

// generateSessionID creates a random session ID
func generateSessionID() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// CreateSession creates a new session and returns the session ID
func (s *SessionStore) CreateSession(userID int64, username, bearerToken string, tokenExpiry int64, userGroups []string) string {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	sessionID := generateSessionID()
	now := time.Now()

	s.sessions[sessionID] = &ServerSessionData{
		UserID:       userID,
		Username:     username,
		BearerToken:  bearerToken,
		TokenExpiry:  tokenExpiry,
		UserGroups:   userGroups,
		PortalParams: make(map[string]interface{}),
		Created:      now,
		LastAccess:   now,
	}

	log.Printf("Created server-side session: %s for user: %s", sessionID, username)
	return sessionID
}

// GetSession retrieves a session by ID and updates last access time
func (s *SessionStore) GetSession(sessionID string) (*ServerSessionData, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	session, exists := s.sessions[sessionID]
	if !exists {
		return nil, false
	}

	// Check if session is expired
	if time.Now().Unix() > session.TokenExpiry {
		delete(s.sessions, sessionID)
		log.Printf("Session expired and removed: %s", sessionID)
		return nil, false
	}

	// Update last access time
	session.LastAccess = time.Now()
	return session, true
}

// UpdateSession updates an existing session
func (s *SessionStore) UpdateSession(sessionID string, updates map[string]interface{}) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	session, exists := s.sessions[sessionID]
	if !exists {
		return false
	}

	// Update fields based on the updates map
	if userID, ok := updates["user_id"].(int64); ok {
		session.UserID = userID
	}
	if username, ok := updates["username"].(string); ok {
		session.Username = username
	}
	if bearerToken, ok := updates["bearer_token"].(string); ok {
		session.BearerToken = bearerToken
	}
	if tokenExpiry, ok := updates["token_expiry"].(int64); ok {
		session.TokenExpiry = tokenExpiry
	}
	if userGroups, ok := updates["user_groups"].([]string); ok {
		session.UserGroups = userGroups
	}
	if portalParams, ok := updates["portal_params"].(map[string]interface{}); ok {
		session.PortalParams = portalParams
	}

	session.LastAccess = time.Now()
	return true
}

// DeleteSession removes a session
func (s *SessionStore) DeleteSession(sessionID string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.sessions, sessionID)
	log.Printf("Deleted server-side session: %s", sessionID)
}

// cleanupExpiredSessions removes expired sessions
func (s *SessionStore) cleanupExpiredSessions() {
	for {
		select {
		case <-s.cleanupTicker.C:
			s.mutex.Lock()
			now := time.Now().Unix()
			count := 0
			for sessionID, session := range s.sessions {
				if now > session.TokenExpiry {
					delete(s.sessions, sessionID)
					count++
				}
			}
			s.mutex.Unlock()
			if count > 0 {
				log.Printf("Cleaned up %d expired sessions", count)
			}
		case <-s.done:
			return
		}
	}
}

// GetSessionStats returns statistics about the session store
func (s *SessionStore) GetSessionStats() map[string]interface{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	now := time.Now()
	activeCount := 0
	expiredCount := 0

	for _, session := range s.sessions {
		if now.Unix() > session.TokenExpiry {
			expiredCount++
		} else {
			activeCount++
		}
	}

	return map[string]interface{}{
		"total_sessions":   len(s.sessions),
		"active_sessions":  activeCount,
		"expired_sessions": expiredCount,
	}
}

// Shutdown gracefully shuts down the session store
func (s *SessionStore) Shutdown() {
	s.cleanupTicker.Stop()
	s.done <- true
}

// InitSessionStore initializes the global session store
func InitSessionStore() {
	globalSessionStore = NewSessionStore()
	log.Println("Server-side session store initialized")
}
