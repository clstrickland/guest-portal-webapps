package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

var (
	oidcProvider *OIDCProvider
)

type OIDCProvider struct {
	config *oauth2.Config
}

type OIDCTokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
}

type OIDCUserInfo struct {
	Sub               string   `json:"sub"`
	Iss               string   `json:"iss"`
	Aud               string   `json:"aud"`
	Exp               int64    `json:"exp"`
	Iat               int64    `json:"iat"`
	PreferredUsername string   `json:"preferred_username"`
	GivenName         string   `json:"given_name"`
	FamilyName        string   `json:"family_name"`
	Email             string   `json:"email"`
	Groups            []string `json:"groups"`
}

func InitOAuth2() {
	// Get the base URL from environment or use default
	baseURL := getEnv("BASE_URL", "http://localhost:8000")

	oidcOAuth2Config := &oauth2.Config{
		ClientID:     config.OIDCClientID,
		ClientSecret: config.OIDCClientSecret,
		RedirectURL:  baseURL + "/oidc/callback/",
		Scopes:       []string{"openid", "email", "profile", "goauthentik.io/api"},
		Endpoint: oauth2.Endpoint{
			AuthURL:  config.OIDCAuthorizationEndpoint,
			TokenURL: config.OIDCTokenEndpoint,
		},
	}

	oidcProvider = &OIDCProvider{
		config: oidcOAuth2Config,
	}
}

func (p *OIDCProvider) GetAuthURL(state string) string {
	return p.config.AuthCodeURL(state, oauth2.AccessTypeOnline)
}

func (p *OIDCProvider) ExchangeCodeForToken(ctx context.Context, code string) (*oauth2.Token, error) {
	log.Printf("Exchanging authorization code for token")
	token, err := p.config.Exchange(ctx, code)
	if err != nil {
		log.Printf("Token exchange failed: %v", err)
		return nil, err
	}

	log.Printf("Token exchange successful")
	log.Printf("Token type: %s", token.TokenType)
	log.Printf("Token expires at: %v", token.Expiry)
	log.Printf("Token extras: %+v", token.Extra("id_token"))

	return token, nil
}

// There is nothing the user info endpoint is returns that the JWT doesn't have
// func (p *OIDCProvider) GetUserInfo(ctx context.Context, token *oauth2.Token) (*OIDCUserInfo, error) {
// 	client := p.config.Client(ctx, token)

// 	// Create custom HTTP client that skips SSL verification if needed
// 	if !config.OIDCVerifySSL {
// 		client.Transport = &http.Transport{
// 			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
// 		}
// 	}

// 	// Add debugging
// 	log.Printf("Making request to user info endpoint: %s", config.OIDCUserEndpoint)
// 	log.Printf("Access token type: %s", token.TokenType)
// 	log.Printf("Access token expires at: %v", token.Expiry)

// 	resp, err := client.Get(config.OIDCUserEndpoint)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to get user info: %v", err)
// 	}
// 	defer resp.Body.Close()

// 	// Read response body for debugging
// 	body, err := io.ReadAll(resp.Body)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to read response body: %v", err)
// 	}

// 	log.Printf("User info endpoint response status: %d", resp.StatusCode)
// 	log.Printf("User info endpoint response body: %s", string(body))

// 	if resp.StatusCode != http.StatusOK {
// 		// Try to parse error response
// 		var errorResp map[string]interface{}
// 		if json.Unmarshal(body, &errorResp) == nil {
// 			if errorMsg, ok := errorResp["error"].(string); ok {
// 				return nil, fmt.Errorf("user info endpoint error: %s (status: %d)", errorMsg, resp.StatusCode)
// 			}
// 		}
// 		return nil, fmt.Errorf("user info endpoint returned status: %d, body: %s", resp.StatusCode, string(body))
// 	}

// 	var userInfo OIDCUserInfo
// 	if err := json.Unmarshal(body, &userInfo); err != nil {
// 		return nil, fmt.Errorf("failed to decode user info: %v", err)
// 	}

// 	return &userInfo, nil
// }

func (p *OIDCProvider) ValidateIDToken(idToken string) (*OIDCClaims, error) {
	// For simplicity, we'll just decode the JWT without verification
	// In production, you should verify the signature using the JWKS endpoint

	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid JWT format")
	}

	// Decode the payload (second part)
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("failed to decode JWT payload: %v", err)
	}

	var claims OIDCClaims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, fmt.Errorf("failed to unmarshal claims: %v", err)
	}

	return &claims, nil
}

func OIDCAuthenticateHandler(w http.ResponseWriter, r *http.Request) {
	// Get the next parameter for redirect after authentication
	next := r.URL.Query().Get("next")
	if next == "" {
		next = "/portal/"
	}

	// Generate a random state for CSRF protection
	state := generateRandomString(32)

	// Store state in session
	session, err := getSessionSafely(w, r)
	if err != nil {
		log.Printf("Error getting session for OIDC authenticate: %v", err)
		http.Error(w, "Session error", http.StatusInternalServerError)
		return
	}
	session.Values["oauth_state"] = state
	session.Values["oauth_next"] = next
	session.Save(r, w)

	// Redirect to OIDC provider
	authURL := oidcProvider.GetAuthURL(state)
	http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

func OIDCCallbackHandler(w http.ResponseWriter, r *http.Request) {
	// Get the authorization code and state from the callback
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	// Get session
	session, err := getSessionSafely(w, r)
	if err != nil {
		log.Printf("Session error in callback: %v", err)
		http.Redirect(w, r, "/portal/", http.StatusTemporaryRedirect)
		return
	}

	// Verify state to prevent CSRF
	storedState, ok := session.Values["oauth_state"].(string)
	if !ok {
		log.Printf("CSRF validation failed: no stored state found")
		http.Redirect(w, r, "/portal/", http.StatusTemporaryRedirect)
		return
	}
	if state != storedState {
		log.Printf("CSRF validation failed: stored=%s, received=%s", storedState, state)
		http.Redirect(w, r, "/portal/", http.StatusTemporaryRedirect)
		return
	}

	// Clear the state immediately after validation to prevent replay attacks
	session.Values["oauth_state"] = ""

	// Get the next URL
	next, _ := session.Values["oauth_next"].(string)
	if next == "" {
		next = "/portal/"
	}

	// Exchange code for token
	ctx := context.Background()
	token, err := oidcProvider.ExchangeCodeForToken(ctx, code)
	if err != nil {
		log.Printf("Failed to exchange code for token: %v", err)
		http.Error(w, "Authentication failed", http.StatusInternalServerError)
		return
	}

	// Get user info from ID token
	var userInfo *OIDCUserInfo
	if token.Extra("id_token") != nil {
		idToken, ok := token.Extra("id_token").(string)
		if ok {
			log.Printf("Attempting to extract user info from ID token")
			claims, err := oidcProvider.ValidateIDToken(idToken)
			if err != nil {
				log.Printf("Failed to validate ID token: %v", err)
				http.Error(w, "Failed to get user info", http.StatusInternalServerError)
				return
			}

			// Convert claims to user info format
			userInfo = &OIDCUserInfo{
				Sub:               claims.Sub,
				Iss:               claims.Iss,
				Aud:               claims.Aud,
				Exp:               claims.Exp,
				Iat:               claims.Iat,
				PreferredUsername: claims.PreferredUsername,
				GivenName:         claims.GivenName,
				FamilyName:        claims.FamilyName,
				Email:             claims.Email,
				Groups:            claims.Groups,
			}
			log.Printf("Successfully extracted user info from ID token")
		} else {
			log.Printf("ID token not found in token extras")
			http.Error(w, "Failed to get user info", http.StatusInternalServerError)
			return
		}
	} else {
		log.Printf("No ID token available")
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}

	// Process user info and create/update user in database
	user, err := processOIDCUser(userInfo)
	if err != nil {
		log.Printf("Failed to process OIDC user: %v", err)
		http.Error(w, "Failed to process user", http.StatusInternalServerError)
		return
	}

	// Create server-side session with all the data
	sessionID := globalSessionStore.CreateSession(
		user.ID,
		user.Username,
		token.AccessToken,
		userInfo.Exp,
		userInfo.Groups,
	)

	// Store only the session ID in the cookie (much smaller)
	session.Values["session_id"] = sessionID
	session.Values["authenticated"] = true
	session.Values["oauth_next"] = ""

	log.Printf("=== OIDC Callback Session Save DEBUG ===")
	log.Printf("Created server-side session ID: %s", sessionID)
	log.Printf("Cookie session values: %+v", session.Values)

	err = session.Save(r, w)
	if err != nil {
		log.Printf("Error saving session: %v", err)
	} else {
		log.Printf("Session saved successfully")
	}
	// session, err = getSessionSafely(w, r)

	if err != nil {
		log.Printf("Error getting session after save: %v", err)
	}

	// Redirect to the next URL
	http.Redirect(w, r, next, http.StatusTemporaryRedirect)
}

func OIDCLogoutHandler(w http.ResponseWriter, r *http.Request) {
	// Clear session
	session, err := getSessionSafely(w, r)
	if err != nil {
		log.Printf("Error getting session for logout: %v", err)
		// Continue with logout even if session is corrupted
	}

	// Delete server-side session if session ID exists
	if sessionID, ok := session.Values["session_id"].(string); ok && sessionID != "" {
		globalSessionStore.DeleteSession(sessionID)
		log.Printf("Deleted server-side session: %s", sessionID)
	}

	session.Values = make(map[interface{}]interface{})
	session.Options.MaxAge = -1
	session.Save(r, w)

	// For POST requests (from portal page), redirect to GET to avoid CSRF issues
	if r.Method == "POST" {
		http.Redirect(w, r, "/oidc/logout", http.StatusFound)
		return
	}

	// For GET requests, redirect to OIDC provider logout
	http.Redirect(w, r, config.LogoutRedirectURL, http.StatusFound)
}

func processOIDCUser(userInfo *OIDCUserInfo) (*User, error) {
	// Try to get existing user
	user, err := db.GetUserByUsername(userInfo.PreferredUsername)
	if err != nil {
		// User doesn't exist, create new user
		user = &User{
			Username:    userInfo.PreferredUsername,
			FirstName:   userInfo.GivenName,
			LastName:    userInfo.FamilyName,
			Email:       userInfo.Email,
			IsActive:    true,
			IsStaff:     false,
			IsSuperuser: false,
			DateJoined:  time.Now(),
		}

		if err := db.CreateUser(user); err != nil {
			return nil, fmt.Errorf("failed to create user: %v", err)
		}
	} else {
		// Update existing user
		user.FirstName = userInfo.GivenName
		user.LastName = userInfo.FamilyName
		user.Email = userInfo.Email

		if err := db.UpdateUser(user); err != nil {
			return nil, fmt.Errorf("failed to update user: %v", err)
		}
	}

	// Process permissions based on groups
	if err := processUserPermissions(user, userInfo.Groups); err != nil {
		return nil, fmt.Errorf("failed to process user permissions: %v", err)
	}

	return user, nil
}

func processUserPermissions(user *User, groups []string) error {
	// Check for WiFi Guest group
	for _, group := range groups {
		if group == "WiFi Guest" {
			// Add guest_wifi permission
			permission, err := getPermissionByCodename("guest_wifi")
			if err != nil {
				return err
			}
			if err := db.AddUserPermission(user.ID, permission.ID); err != nil {
				return err
			}
		}

		if group == "authentik Admins" {
			// Set admin privileges
			user.IsStaff = true
			user.IsSuperuser = true
			if err := db.UpdateUser(user); err != nil {
				return err
			}
		}
	}

	return nil
}

func getPermissionByCodename(codename string) (*Permission, error) {
	// This is a simplified version - in a real implementation,
	// you'd have a proper method in the database interface
	// For now, we'll return a default permission
	return &Permission{
		ID:          1,
		Name:        "Can access guest wifi",
		ContentType: 1,
		Codename:    codename,
	}, nil
}

func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
