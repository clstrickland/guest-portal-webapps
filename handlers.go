package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/sessions"
)

// TemplateData represents data passed to templates
type TemplateData struct {
	Title        string
	Error        string
	Success      string
	Warning      string
	User         *UserData
	ConnectTable []ClientData
	Vouchers     []*WiFiVoucher
	ShowNavbar   bool
	ActiveNav    string
	// Invite app specific fields
	UserEmail       string
	UserName        string
	SuccessMsg      string
	InviteLink      string
	ShowSuccess     bool
	Groups          []string
	CPRAValidGroups []string
}

// UserData represents user information for templates
type UserData struct {
	ID              int64
	Username        string
	FirstName       string
	LastName        string
	Email           string
	IsAuthenticated bool
	Permissions     []string
}

// HasPermission checks if user has a specific permission
func (u *UserData) HasPermission(permission string) bool {
	for _, p := range u.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// OIDCState struct removed - was used by old OAuth flow, not needed in new OIDC flow

// getSessionSafely gets a session and handles corrupted sessions by clearing them
func getSessionSafely(w http.ResponseWriter, r *http.Request) (*sessions.Session, error) {
	session, err := store.Get(r, "session-name")
	if err != nil {
		// If session is corrupted, clear it and create a new one
		log.Printf("Session error: %v, clearing session", err)
		session.Options.MaxAge = -1
		session.Save(r, w)

		// Create a new session
		session, err = store.New(r, "session-name")
		if err != nil {
			return nil, err
		}
	}
	return session, nil
}

// AuthMiddleware checks if user is authenticated
// func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		session, err := getSessionSafely(w, r)
// 		if err != nil {
// 			http.Error(w, "Session error", http.StatusInternalServerError)
// 			return
// 		}

// 		// Check if user is authenticated
// 		userData := getUserDataFromSession(session)
// 		if !userData.IsAuthenticated {
// 			// Redirect to login with the current URL as next parameter
// 			next := url.QueryEscape(r.URL.String())
// 			http.Redirect(w, r, "/oidc/authenticate?next="+next, http.StatusTemporaryRedirect)
// 			return
// 		}

// 		// Store user data in request context
// 		ctx := r.Context()
// 		ctx = context.WithValue(ctx, "user", userData)
// 		next.ServeHTTP(w, r.WithContext(ctx))
// 	}
// }

// AdminMiddleware checks if user is authenticated and has admin privileges
func AdminMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("=== AdminMiddleware DEBUG ===")
		log.Printf("Request URL: %s", r.URL.String())
		log.Printf("Request method: %s", r.Method)

		session, err := getSessionSafely(w, r)
		if err != nil {
			log.Printf("Session error in AdminMiddleware: %v", err)
			http.Error(w, "Session error", http.StatusInternalServerError)
			return
		}

		// Check if user is authenticated
		userData := getUserDataFromSession(session)
		log.Printf("User data from session: %+v", userData)

		if !userData.IsAuthenticated {
			log.Printf("User not authenticated, redirecting to OIDC")
			// Check if this is an AJAX request
			if isAJAXRequest(r) {
				log.Printf("AJAX request detected, returning 401")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(map[string]string{
					"error":   "AUTH_REQUIRED",
					"message": "Authentication required",
				})
				return
			}
			// Redirect to OIDC authentication
			next := url.QueryEscape(r.URL.String())
			redirectURL := "/oidc/authenticate?next=" + next
			log.Printf("Redirecting to: %s", redirectURL)
			http.Redirect(w, r, redirectURL, http.StatusTemporaryRedirect)
			return
		}

		// Check if token is expired
		if isTokenExpired(r) {
			log.Printf("Token expired for user: %s", userData.Username)

			// Check if this is an AJAX request
			if isAJAXRequest(r) {
				log.Printf("AJAX request with expired token, returning 401")
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(map[string]string{
					"error":   "AUTH_REQUIRED",
					"message": "Authentication expired",
				})
				return
			}

			// Redirect to OIDC authentication
			nextURL := r.URL.String()
			loginURL := "/oidc/authenticate?next=" + url.QueryEscape(nextURL)
			log.Printf("Token expired, redirecting to: %s", loginURL)
			http.Redirect(w, r, loginURL, http.StatusTemporaryRedirect)
			return
		}

		// Check if user has required group membership for admin access
		// All admin functionality requires "authentik Admins" group membership
		hasRequiredGroup := userData.HasPermission("authentik Admins")
		log.Printf("User has required group (authentik Admins): %v", hasRequiredGroup)

		if !hasRequiredGroup {
			log.Printf("User %s attempted to access admin endpoint without required group membership", userData.Username)
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		log.Printf("Authentication successful, proceeding to handler")
		// Store user data in request context
		ctx := r.Context()
		ctx = context.WithValue(ctx, "user", userData)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// HealthHandler handles health check requests
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// getPortalParamsFromSession extracts portal parameters from session
func getPortalParamsFromSession(session *sessions.Session) (map[string]interface{}, error) {
	log.Printf("=== getPortalParamsFromSession DEBUG ===")
	log.Printf("Session values: %+v", session.Values)

	params := make(map[string]interface{})

	// Check for required portal parameters (all except redirectUrl must be present)
	clientMac, clientMacOk := session.Values["portal_clientMac"].(string)
	apMac, apMacOk := session.Values["portal_apMac"].(string)
	ssidName, ssidNameOk := session.Values["portal_ssidName"].(string)
	radioId, radioIdOk := session.Values["portal_radioId"].(string)
	site, siteOk := session.Values["portal_site"].(string)
	redirectUrl, redirectUrlOk := session.Values["portal_redirectUrl"].(string)
	// timeVal, timeValOk := session.Values["portal_time"].(int64)

	log.Printf("Portal parameters found: clientMac=%s, apMac=%s, ssidName=%s, radioId=%s, site=%s, redirectUrl=%s",
		clientMac, apMac, ssidName, radioId, site, redirectUrl)

	// Validate all required parameters (all except redirectUrl)
	if !clientMacOk || clientMac == "" {
		log.Printf("Missing or empty portal_clientMac in session")
		return nil, fmt.Errorf("missing required portal parameter: clientMac")
	}
	if !apMacOk || apMac == "" {
		log.Printf("Missing or empty portal_apMac in session")
		return nil, fmt.Errorf("missing required portal parameter: apMac")
	}
	if !ssidNameOk || ssidName == "" {
		log.Printf("Missing or empty portal_ssidName in session")
		return nil, fmt.Errorf("missing required portal parameter: ssidName")
	}
	if !radioIdOk || radioId == "" {
		log.Printf("Missing or empty portal_radioId in session")
		return nil, fmt.Errorf("missing required portal parameter: radioId")
	}
	if !siteOk || site == "" {
		log.Printf("Missing or empty portal_site in session")
		return nil, fmt.Errorf("missing required portal parameter: site")
	}
	// if !timeValOk {
	// 	log.Printf("Missing portal_time in session")
	// 	return nil, fmt.Errorf("missing required portal parameter: time")
	// }

	// Build params map with all required values
	params["clientMac"] = clientMac
	params["apMac"] = apMac
	params["ssidName"] = ssidName
	params["radioId"] = radioId
	params["site"] = site
	// redirectUrl is optional, only add if present
	if redirectUrlOk && redirectUrl != "" {
		params["redirectUrl"] = redirectUrl
	}
	params["time"] = int64(1000 * 60 * 60 * 24) // 24 hours

	// Don't bother checking time because there is no way to determine it is authentic in the first place
	// The user can change it in the query params and Omada never uses it
	// if timeValOk {
	// 	log.Printf("Portal request has time: %d seconds", timeVal)
	// 	now := time.Now().Unix()
	// 	timeDiff := now - timeVal

	// 	// Check if request is more than 24 hours old (86400 seconds)
	// 	if timeDiff > 86400 {
	// 		log.Printf("Portal request too old: %d seconds ago (max 86400)", timeDiff)
	// 		return nil, fmt.Errorf("portal request too old: %d seconds ago (max 86400)", timeDiff)
	// 	}

	// 	// Check if request is more than 5 seconds in the future (clock skew)
	// 	if timeDiff < -5 {
	// 		log.Printf("Portal request too far in future: %d seconds ahead (max 5)", -timeDiff)
	// 		return nil, fmt.Errorf("portal request too far in future: %d seconds ahead (max 5)", -timeDiff)
	// 	}

	// 	log.Printf("Portal request time validated: %d seconds ago", timeDiff)
	// } else {
	// 	log.Printf("No time parameter found in portal request")
	// 	return nil, fmt.Errorf("no time parameter found in portal request")
	// }

	log.Printf("Retrieved portal parameters from session: %+v", params)
	return params, nil
}

// getUserDataFromSession extracts user data from session
func getUserDataFromSession(session *sessions.Session) *UserData {
	log.Printf("=== getUserDataFromSession DEBUG ===")
	log.Printf("Session values: %+v", session.Values)

	// Check for OIDC authentication data in session
	if isAuthenticated, ok := session.Values["authenticated"].(bool); ok && isAuthenticated {
		log.Printf("Found authenticated = true in session")

		// Get session ID from cookie
		sessionID, ok := session.Values["session_id"].(string)
		if !ok || sessionID == "" {
			log.Printf("No session_id found in cookie")
			return &UserData{IsAuthenticated: false}
		}

		// Get full session data from server-side storage
		sessionData, exists := globalSessionStore.GetSession(sessionID)
		if !exists {
			log.Printf("Session not found in server-side storage: %s", sessionID)
			return &UserData{IsAuthenticated: false}
		}

		userData := &UserData{
			ID:              sessionData.UserID,
			Username:        sessionData.Username,
			IsAuthenticated: true,
			Permissions:     sessionData.UserGroups,
		}

		log.Printf("Retrieved server-side session data for user: %s", sessionData.Username)
		log.Printf("User groups: %v", sessionData.UserGroups)

		// Try to get user info from database as fallback
		if userData.Username != "" {
			user, err := db.GetUserByUsername(userData.Username)
			if err == nil {
				userData.FirstName = user.FirstName
				userData.LastName = user.LastName
				userData.Email = user.Email
				log.Printf("Got user info from database: %s %s (%s)", user.FirstName, user.LastName, user.Email)
			} else {
				log.Printf("Failed to get user from database: %v", err)
			}
		}

		log.Printf("Returning authenticated user data: %+v", userData)
		return userData
	} else {
		log.Printf("No authentication found in session")
		log.Printf("Returning unauthenticated user data")
		return &UserData{IsAuthenticated: false}
	}
}

// PortalLandingHandler handles the main portal landing page
func PortalLandingHandler(w http.ResponseWriter, r *http.Request) {
	// Log the request parameters for debugging
	params := r.URL.Query()
	log.Printf("PortalLandingHandler called - Landing page accessed with params: %v", params)

	// Store portal parameters in session if they exist
	// Format: /portal?clientMac=CLIENT_MAC&apMac=AP_MAC&ssidName=SSID_NAME&t=TIME_SINCE_EPOCH&radioId=RADIO_ID&site=SITE_NAME&redirectUrl=LANDING_PAGE
	session, err := getSessionSafely(w, r)
	if err == nil {
		// Check if we have portal parameters to store
		if clientMac := params.Get("clientMac"); clientMac != "" {
			session.Values["portal_clientMac"] = clientMac
			session.Values["portal_apMac"] = params.Get("apMac")
			session.Values["portal_ssidName"] = params.Get("ssidName")
			session.Values["portal_radioId"] = params.Get("radioId")
			session.Values["portal_site"] = params.Get("site")
			session.Values["portal_redirectUrl"] = params.Get("redirectUrl")

			// Parse and store time parameter
			// if timeStr := params.Get("t"); timeStr != "" {
			// 	if timeVal, err := strconv.ParseInt(timeStr, 10, 64); err == nil {
			// 		session.Values["portal_time"] = timeVal
			// 	}
			// }

			session.Save(r, w)
			log.Printf("Stored portal parameters in session: clientMac=%s, apMac=%s, ssidName=%s",
				clientMac, params.Get("apMac"), params.Get("ssidName"))
		}
	}

	data := TemplateData{
		Title: "WiFi Portal",
		User: &UserData{
			IsAuthenticated: false,
		},
	}

	// Check if user is authenticated
	if err == nil {
		data.User = getUserDataFromSession(session)
	} else {
		// If there's a session error, ensure User is still initialized
		data.User = &UserData{IsAuthenticated: false}
	}

	log.Printf("About to render portal_landing.html template")
	renderTemplate(w, "portal_landing.html", data)
}

// PortalVoucherHandler handles voucher code submission
func PortalVoucherHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	voucherCode := r.FormValue("voucher")
	if voucherCode == "" {
		data := TemplateData{
			Title: "WiFi Portal",
			Error: "Voucher code is required",
			User:  &UserData{IsAuthenticated: false},
		}
		renderTemplate(w, "portal_landing.html", data)
		return
	}

	// Strip dashes from voucher code
	voucherCode = strings.ReplaceAll(voucherCode, "-", "")

	// Parse voucher code
	code, err := strconv.ParseInt(voucherCode, 10, 64)
	if err != nil {
		data := TemplateData{
			Title: "WiFi Portal",
			Error: "Invalid voucher code format",
			User:  &UserData{IsAuthenticated: false}, // TODO: Does this deauth a signin user who tries a voucher code?
		}
		renderTemplate(w, "portal_landing.html", data)
		return
	}

	// Get voucher from database
	voucher, err := db.GetVoucherByID(code)
	if err != nil {
		data := TemplateData{
			Title: "WiFi Portal",
			Error: "Invalid voucher code",
			User:  &UserData{IsAuthenticated: false}, // TODO: Does this deauth a signin user who tries a voucher code?
		}
		renderTemplate(w, "portal_landing.html", data)
		return
	}

	// Check if voucher is valid
	if !voucher.Valid() {
		data := TemplateData{
			Title: "WiFi Portal",
			Error: "Voucher code is no longer valid",
			User:  &UserData{IsAuthenticated: false}, // TODO: Does this deauth a signin user who tries a voucher code?
		}
		renderTemplate(w, "portal_landing.html", data)
		return
	}

	// Check if voucher has expired
	if voucher.Expiration != nil && time.Now().After(*voucher.Expiration) {
		data := TemplateData{
			Title: "WiFi Portal",
			Error: "Voucher code has expired",
			User:  &UserData{IsAuthenticated: false}, // TODO: Does this deauth a signin user who tries a voucher code?
		}
		renderTemplate(w, "portal_landing.html", data)
		return
	}

	// Get portal parameters from session
	session, err := getSessionSafely(w, r)
	if err != nil {
		log.Printf("Error getting session: %v", err)
		http.Error(w, "Session error", http.StatusInternalServerError)
		return
	}

	omadaParams, err := getPortalParamsFromSession(session)
	if err != nil {
		log.Printf("Error getting portal parameters: %v", err)
		// Get actual user state instead of assuming unauthenticated
		userData := getUserDataFromSession(session)
		data := TemplateData{
			Title: "WiFi Portal",
			Error: "Unable to retrieve connection information. Unable to authenticate.",
			User:  userData,
		}
		renderTemplate(w, "portal_landing.html", data)
		return
	}

	// Use the VoucherService to validate and activate the voucher
	voucherService := NewVoucherService()
	success, clientID, err := voucherService.ValidateAndActivateVoucher(voucher, omadaParams)
	if err != nil {
		log.Printf("Error activating voucher: %v", err)
		data := TemplateData{
			Title: "WiFi Portal",
			Error: "Failed to activate voucher. Please try again.",
			User:  getUserDataFromSession(session),
		}
		renderTemplate(w, "portal_landing.html", data)
		return
	}

	// Record authorization if successful
	if success && clientID != "" {
		auth := &ClientAuthorization{
			OmadaID:           clientID,
			AuthorizedBy:      voucher.CreatedBy,
			AuthorizationType: "voucher",
			AuthorizedAt:      time.Now(),
			VoucherID:         &voucher.ID,
		}
		if err := db.CreateClientAuthorization(auth); err != nil {
			log.Printf("Error recording voucher authorization: %v", err)
		}
	}

	if success {
		// Check if we have a redirect URL from the portal parameters
		if redirectUrl, ok := omadaParams["redirectUrl"].(string); ok && redirectUrl != "" {
			log.Printf("Redirecting to: %s", redirectUrl)
			http.Redirect(w, r, redirectUrl, http.StatusFound)
			return
		}

		data := TemplateData{
			Title:   "WiFi Portal",
			Success: "Voucher code accepted! You are now connected to WiFi.",
			User:    getUserDataFromSession(session),
		}
		renderTemplate(w, "portal_landing.html", data)
	} else {
		data := TemplateData{
			Title: "WiFi Portal",
			Error: "Failed to connect to WiFi. Please try again.",
			User:  getUserDataFromSession(session),
		}
		renderTemplate(w, "portal_landing.html", data)
	}
}

// PortalSSOHandler handles SSO authentication
func PortalSSOHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get user from session
	session, err := getSessionSafely(w, r)
	if err != nil {
		http.Error(w, "Session error", http.StatusInternalServerError)
		return
	}

	// Get user data from session (including server-side storage)
	userData := getUserDataFromSession(session)
	if !userData.IsAuthenticated {
		http.Error(w, "User not authenticated", http.StatusUnauthorized)
		return
	}

	// Check if user has guest_wifi permission
	permissions, err := db.GetUserPermissions(userData.ID)
	if err != nil {
		http.Error(w, "Error checking permissions", http.StatusInternalServerError)
		return
	}

	hasPermission := false
	for _, p := range permissions {
		if p.Codename == "guest_wifi" { // TODO: I believe the permission is called "WiFi Guest" in some places, and "guest_wifi" in others. It neesd to be uniform.
			hasPermission = true
			break
		}
	}

	if !hasPermission {
		// Get actual user state instead of assuming unauthenticated
		userData := getUserDataFromSession(session)
		data := TemplateData{
			Title: "WiFi Portal",
			Error: "You don't have permission to use Guest WiFi",
			User:  userData,
		}
		renderTemplate(w, "portal_landing.html", data)
		return
	}

	// Get portal parameters from session
	omadaParams, err := getPortalParamsFromSession(session)
	if err != nil {
		log.Printf("Error getting portal parameters: %v", err)
		// Get actual user state instead of assuming unauthenticated
		userData := getUserDataFromSession(session)
		data := TemplateData{
			Title: "WiFi Portal",
			Error: "Unable to retrieve connection information. Unable to authenticate.",
			User:  userData,
		}
		renderTemplate(w, "portal_landing.html", data)
		return
	}

	// Authorize user directly with Omada (no voucher needed for SSO)
	omadaService := NewOmadaAPIService()
	success, clientID, err := omadaService.AuthorizeUser(omadaParams)
	if err != nil {
		log.Printf("Error authorizing SSO user: %v", err)
		// Get actual user state instead of assuming unauthenticated
		userData := getUserDataFromSession(session)
		data := TemplateData{
			Title: "WiFi Portal",
			Error: "Failed to connect to WiFi. Please try again.",
			User:  userData,
		}
		renderTemplate(w, "portal_landing.html", data)
		return
	}

	// Record authorization if successful
	if success && clientID != "" {
		auth := &ClientAuthorization{
			OmadaID:           clientID,
			AuthorizedBy:      userData.Username,
			AuthorizationType: "sso",
			AuthorizedAt:      time.Now(),
			VoucherID:         nil, // No voucher for SSO
		}
		if err := db.CreateClientAuthorization(auth); err != nil {
			log.Printf("Error recording SSO authorization: %v", err)
		}
	}

	if success {
		// Check if we have a redirect URL from the portal parameters
		if redirectUrl, ok := omadaParams["redirectUrl"].(string); ok && redirectUrl != "" {
			log.Printf("Redirecting to: %s", redirectUrl)
			http.Redirect(w, r, redirectUrl, http.StatusFound)
			return
		}

		data := TemplateData{
			Title:   "WiFi Portal",
			Success: "SSO authentication successful! You are now connected to WiFi.",
			User:    getUserDataFromSession(session),
		}
		renderTemplate(w, "portal_landing.html", data)
	} else {
		data := TemplateData{
			Title: "WiFi Portal",
			Error: "Failed to connect to WiFi. Please try again.",
			User:  getUserDataFromSession(session),
		}
		renderTemplate(w, "portal_landing.html", data)
	}
}

// ClientsHandler handles the clients management page
func ClientsHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("ClientsHandler called")
	data := TemplateData{
		Title:      "Connected Clients",
		ShowNavbar: true,
		ActiveNav:  "clients",
	}

	// Get user from context
	if user, ok := r.Context().Value("user").(*UserData); ok {
		data.User = user
	}

	// Get connected clients from Omada
	omadaService := NewOmadaAPIService()
	clients, err := omadaService.GetClients()
	if err != nil {
		log.Printf("Error getting clients from Omada: %v", err)
		data.Warning = "Unable to load connected clients"
	} else {
		// Convert to ClientData format
		for _, client := range clients {
			log.Printf("Processing Omada client: %+v", client)

			// Try to find voucher by Omada ID to get the voucher code
			voucher, err := db.GetVoucherByOmadaID(client.ID)
			var code interface{}
			var activated interface{}
			if err == nil && voucher != nil {
				// Found a voucher, use the voucher code and activation time
				code = voucher.ID
				if voucher.Activated != nil {
					activated = voucher.Activated.Format("2006-01-02 3:04:05 PM")
				} else {
					activated = "-"
				}
			} else {
				// No voucher found, assume SSO login
				code = "SSO"
				// For SSO users, try to get activation time from Omada data first, then authorization record
				if client.Start > 0 {
					// Convert from milliseconds to seconds
					startTime := time.Unix(client.Start/1000, 0)
					activated = startTime.Format("2006-01-02 3:04:05 PM")
				} else {
					// Fallback to authorization record
					auth, err := db.GetClientAuthorizationByOmadaID(client.ID)
					if err == nil && auth != nil {
						activated = auth.AuthorizedAt.Format("2006-01-02 3:04:05 PM")
					} else {
						activated = "-"
					}
				}
			}

			// Convert end time from Unix timestamp to readable format
			// Omada returns end time in milliseconds, not seconds
			var end interface{}
			if client.End > 0 {
				// Convert from milliseconds to seconds
				endTime := time.Unix(client.End/1000, 0)
				end = endTime.Format("2006-01-02 3:04:05 PM")
			} else {
				end = "-"
			}

			// Get authorization information
			auth, err := db.GetClientAuthorizationByOmadaID(client.ID)
			var authorizedBy string
			if err == nil && auth != nil {
				authorizedBy = auth.AuthorizedBy
			} else {
				// Fallback: for voucher users, use the voucher creator
				if voucher != nil {
					authorizedBy = voucher.CreatedBy
				} else {
					authorizedBy = "Unknown"
				}
			}

			// Handle device name
			deviceName := client.Name
			if deviceName == "" {
				deviceName = "Unknown Device"
			}

			// Handle IP address
			ipAddress := client.IP
			if ipAddress == "" {
				ipAddress = "N/A"
			}

			clientData := ClientData{
				Code:         code,
				MAC:          client.MAC,
				Name:         deviceName,
				IP:           ipAddress,
				Activated:    activated,
				End:          end,
				OmadaID:      client.ID,
				AuthorizedBy: authorizedBy,
				Valid:        client.Valid,
			}
			log.Printf("Created client data: %+v", clientData)
			data.ConnectTable = append(data.ConnectTable, clientData)
		}
	}

	renderTemplate(w, "clients.html", data)
}

// VoucherManageHandler handles the voucher management page
func VoucherManageHandler(w http.ResponseWriter, r *http.Request) {
	data := TemplateData{
		Title:      "Voucher Management",
		ShowNavbar: true,
		ActiveNav:  "voucher",
	}

	// Get user from context
	if user, ok := r.Context().Value("user").(*UserData); ok {
		data.User = user
	}

	// Get all vouchers from database
	vouchers, err := db.GetAllVouchers()
	if err != nil {
		log.Printf("Error getting vouchers: %v", err)
		data.Error = "Unable to load vouchers"
	} else {
		data.Vouchers = vouchers
	}

	renderTemplate(w, "voucher_manage.html", data)
}

// VoucherGenerateHandler handles the voucher generation page
func VoucherGenerateHandler(w http.ResponseWriter, r *http.Request) {
	data := TemplateData{
		Title:      "Generate Vouchers",
		ShowNavbar: true,
		ActiveNav:  "voucher",
	}

	// Get user from context
	if user, ok := r.Context().Value("user").(*UserData); ok {
		data.User = user
	}

	renderTemplate(w, "voucher_generate.html", data)
}

// GenerateCodeHandler handles voucher code generation
func GenerateCodeHandler(w http.ResponseWriter, r *http.Request) {
	// TODO:
	// Add the same reauth saving logic as is used in the invite creator
	// If the request comes in and the token has expired, signal to the browser to reauth
	// The browser saves the form data, prompts the user to reauth
	// Once done with auth and redirected back, the form data is reloaded, but not submitted automatically
	// The user can then submit the form again
	// It is crutial to follow the implementation in the invite creator, don't reinvent the wheel
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	description := r.FormValue("description")
	expirationStr := r.FormValue("expiration")
	durationStr := r.FormValue("duration")
	quantityStr := r.FormValue("quantity")

	// Parse quantity
	quantity, err := strconv.Atoi(quantityStr)
	if err != nil || quantity <= 0 {
		quantity = 1
	}

	// Parse duration
	var duration *int
	if durationStr != "" {
		if d, err := strconv.Atoi(durationStr); err == nil {
			duration = &d
		}
	}

	// Parse expiration
	var expiration *time.Time
	if expirationStr != "" {
		// Parse the time in America/Chicago timezone
		loc, err := time.LoadLocation("America/Chicago")
		if err != nil {
			log.Printf("Error loading timezone: %v", err)
			loc = time.UTC // Fallback to UTC if timezone loading fails
		}

		if t, err := time.ParseInLocation("2006-01-02T15:04", expirationStr, loc); err == nil {
			expiration = &t
		} else {
			log.Printf("Error parsing expiration time: %v", err)
		}
	}

	// Get user from context
	user, ok := r.Context().Value("user").(*UserData)
	if !ok {
		http.Error(w, "User not authenticated", http.StatusUnauthorized)
		return
	}

	// Generate vouchers
	var codes []int64
	for i := 0; i < quantity; i++ {
		voucher := &WiFiVoucher{
			Description: description,
			Expiration:  expiration,
			Duration:    duration,
			CreatedBy:   user.Username,
			CreatedOn:   time.Now(),
			Invalidated: false,
		}

		if err := db.CreateVoucher(voucher); err != nil {
			log.Printf("Error creating voucher: %v", err)
			renderJSON(w, APIResponse{
				Success: false,
				Error:   "Failed to create voucher",
			})
			return
		}

		codes = append(codes, voucher.ID)
	}

	renderJSON(w, APIResponse{
		Success: true,
		Codes:   codes,
	})
}

// DisassociateClientHandler handles client disassociation
func DisassociateClientHandler(w http.ResponseWriter, r *http.Request) {
	// TODO:
	// Add the same reauth saving logic as is used in the invite creator
	// If the request comes in and the token has expired, signal to the browser to reauth
	// The browser saves the form data, prompts the user to reauth
	// Once done with auth and redirected back, the form data is reloaded, but not submitted automatically
	// The user can then submit the form again
	// It is crutial to follow the implementation in the invite creator, don't reinvent the wheel
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	clientID := r.FormValue("client_id")
	if clientID == "" {
		renderJSON(w, APIResponse{
			Success: false,
			Error:   "Client ID is required",
		})
		return
	}

	// Disassociate client from Omada
	omadaService := NewOmadaAPIService()
	success, err := omadaService.DisconnectClient(clientID)
	if err != nil || !success {
		log.Printf("Error disassociating client: %v", err)
		renderJSON(w, APIResponse{
			Success: false,
			Error:   "Failed to disassociate client",
		})
		return
	}

	renderJSON(w, APIResponse{
		Success: true,
	})
}

// InvalidateCodeHandler handles voucher invalidation
func InvalidateCodeHandler(w http.ResponseWriter, r *http.Request) {
	// TODO:
	// Add the same reauth saving logic as is used in the invite creator
	// If the request comes in and the token has expired, signal to the browser to reauth
	// The browser saves the form data, prompts the user to reauth
	// Once done with auth and redirected back, the form data is reloaded, but not submitted automatically
	// The user can then submit the form again
	// It is crutial to follow the implementation in the invite creator, don't reinvent the wheel
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	voucherID := r.FormValue("voucher_id")
	if voucherID == "" {
		renderJSON(w, APIResponse{
			Success: false,
			Error:   "Voucher ID is required",
		})
		return
	}

	// Parse voucher ID
	code, err := strconv.ParseInt(voucherID, 10, 64)
	if err != nil {
		renderJSON(w, APIResponse{
			Success: false,
			Error:   "Invalid voucher ID",
		})
		return
	}

	// Invalidate voucher in database
	err = db.InvalidateVoucher(code)
	if err != nil {
		log.Printf("Error invalidating voucher: %v", err)
		renderJSON(w, APIResponse{
			Success: false,
			Error:   "Failed to invalidate voucher",
		})
		return
	}

	renderJSON(w, APIResponse{
		Success: true,
	})
}

// Invite app handlers
func homeHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("home").Parse(homeTemplate))
	tmpl.Execute(w, nil)
}

// loginHandler - REMOVED: This was from the old invite app OAuth flow
// Now using unified OIDC flow with OIDCAuthenticateHandler

// callbackHandler - REMOVED: This was from the old invite app OAuth flow
// Now using unified OIDC flow with OIDCCallbackHandler

// isTokenExpired checks if the current token is expired or will expire soon (within 5 seconds)
func isTokenExpired(r *http.Request) bool {
	session, err := getSessionSafely(nil, r)
	if err != nil {
		log.Printf("Error getting session in isTokenExpired: %v", err)
		return true // Consider expired if session error
	}

	log.Printf("=== isTokenExpired DEBUG ===")
	log.Printf("Session values: %+v", session.Values)

	// Get session ID from cookie
	sessionID, ok := session.Values["session_id"].(string)
	if !ok || sessionID == "" {
		log.Printf("No session_id found in cookie, considering expired")
		return true
	}

	// Get token expiry from server-side session storage
	sessionData, exists := globalSessionStore.GetSession(sessionID)
	if !exists {
		log.Printf("Session not found in server-side storage, considering expired")
		return true
	}

	expiry := time.Unix(sessionData.TokenExpiry, 0)
	now := time.Now()
	// Consider token expired if it expires within 5 seconds
	expired := now.After(expiry.Add(-5 * time.Second))

	log.Printf("Token expiry: %v", expiry)
	log.Printf("Current time: %v", now)
	log.Printf("Expiry - 5 seconds: %v", expiry.Add(-5*time.Second))
	log.Printf("Is expired: %v", expired)

	return expired
}

// func logoutHandler(w http.ResponseWriter, r *http.Request) {
// 	session, err := getSessionSafely(w, r)
// 	if err != nil {
// 		log.Printf("Failed to get session for logout: %v", err)
// 		// Continue with logout even if session is corrupted
// 	}

// 	// Delete server-side session if session ID exists
// 	if sessionID, ok := session.Values["session_id"].(string); ok && sessionID != "" {
// 		globalSessionStore.DeleteSession(sessionID)
// 		log.Printf("Deleted server-side session: %s", sessionID)
// 	}

// 	// Clear all session data
// 	session.Values["authenticated"] = false
// 	session.Values["session_id"] = ""
// 	session.Values["user_email"] = ""
// 	session.Values["user_name"] = ""
// 	session.Values["bearer_token"] = ""
// 	session.Values["token_expiry"] = 0
// 	delete(session.Values, "oidc_state")
// 	session.Options.MaxAge = -1
// 	session.Save(r, w)
// 	http.Redirect(w, r, "/", http.StatusSeeOther)
// }

func inviteFormHandler(w http.ResponseWriter, r *http.Request) {
	data := TemplateData{
		Groups:          config.AvailableGroups,
		CPRAValidGroups: config.CPRAValidGroups,
	}

	tmpl := template.Must(template.New("invite").Parse(inviteTemplate))
	tmpl.Execute(w, data)
}

func createInviteHandler(w http.ResponseWriter, r *http.Request) {
	// Debug request info
	log.Printf("Request Content-Type: %s", r.Header.Get("Content-Type"))

	// Parse multipart form data (up to 32MB)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		log.Printf("Multipart form parsing failed: %v", err)
		// If multipart parsing fails, try regular form parsing
		if err := r.ParseForm(); err != nil {
			log.Printf("Regular form parsing also failed: %v", err)
			http.Error(w, "Failed to parse form", http.StatusBadRequest)
			return
		}
		log.Printf("Fell back to regular form parsing")
	} else {
		log.Printf("Multipart form parsed successfully")
	}

	// Get form data - try multipart first, then fall back to regular form
	var email, name, username, deliveryMethod string
	var groups []string
	var captiveRedirect bool

	// Try to get values from multipart form first
	if r.MultipartForm != nil {
		if values := r.MultipartForm.Value["email"]; len(values) > 0 {
			email = values[0]
		}
		if values := r.MultipartForm.Value["name"]; len(values) > 0 {
			name = values[0]
		}
		if values := r.MultipartForm.Value["username"]; len(values) > 0 {
			username = values[0]
		}
		if values := r.MultipartForm.Value["delivery_method"]; len(values) > 0 {
			deliveryMethod = values[0]
		}
		if values := r.MultipartForm.Value["groups"]; len(values) > 0 {
			groups = values
		}
		if values := r.MultipartForm.Value["captive_redirect"]; len(values) > 0 {
			captiveRedirect = values[0] == "true"
		}
	}

	// If multipart form is nil or values are empty, try regular form
	if email == "" {
		email = r.FormValue("email")
	}
	if name == "" {
		name = r.FormValue("name")
	}
	if username == "" {
		username = r.FormValue("username")
	}
	if deliveryMethod == "" {
		deliveryMethod = r.FormValue("delivery_method")
	}
	if len(groups) == 0 {
		groups = r.Form["groups"]
	}
	if !captiveRedirect {
		captiveRedirect = r.FormValue("captive_redirect") == "true"
	}

	// Debug logging
	log.Printf("Form data received - Email: '%s', Name: '%s', Username: '%s', Delivery: '%s', Groups: %v",
		email, name, username, deliveryMethod, groups)

	// Validate delivery method
	if deliveryMethod == "" {
		log.Printf("Validation failed - Delivery method is required")
		http.Error(w, "Delivery method is required", http.StatusBadRequest)
		return
	}

	// Validate email requirement for email delivery
	if deliveryMethod == "email" && email == "" {
		log.Printf("Validation failed - Email is required for email delivery")
		http.Error(w, "Email is required when using email delivery", http.StatusBadRequest)
		return
	}

	// Create invitation request
	inviteRequest := &InviteRequest{
		Email:           email,
		Name:            name,
		Username:        username,
		Groups:          groups,
		CaptiveRedirect: captiveRedirect,
	}

	// Get current user for created_by
	session, err := getSessionSafely(w, r)
	if err != nil {
		log.Printf("Failed to get session: %v", err)
		http.Error(w, "Session error", http.StatusInternalServerError)
		return
	}

	// Debug: Log all session values
	log.Printf("Session values: %+v", session.Values)

	// Get bearer token from server-side session storage
	var accessToken string
	if sessionID, ok := session.Values["session_id"].(string); ok && sessionID != "" {
		if sessionData, exists := globalSessionStore.GetSession(sessionID); exists {
			accessToken = sessionData.BearerToken
			log.Printf("Found bearer token in server-side session: %s...", accessToken[:20])
		} else {
			log.Printf("Session not found in server-side storage: %s", sessionID)
		}
	} else {
		log.Printf("No session_id found in cookie")
	}

	// If no bearer token, return an error
	if accessToken == "" {
		log.Printf("No bearer token found in session")
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return
	}

	// Create Authentik client with access token
	authClient, err := NewAuthentikClient(config, accessToken)
	if err != nil {
		log.Printf("Failed to create Authentik client: %v", err)
		http.Error(w, "Failed to create Authentik client", http.StatusInternalServerError)
		return
	}
	ctx := context.Background()

	// Create invitation
	invitation, err := authClient.CreateInvitation(ctx, inviteRequest)
	if err != nil {
		log.Printf("Failed to create invitation: %v", err)
		http.Error(w, "Failed to create invitation", http.StatusInternalServerError)
		return
	}

	// Generate invite link
	inviteLink := authClient.GenerateInviteLink(invitation)

	// Prepare response data
	responseData := struct {
		Success    bool   `json:"success"`
		InviteLink string `json:"invite_link,omitempty"`
		Message    string `json:"message,omitempty"`
	}{
		Success: true,
		Message: "Invitation created successfully",
	}

	// Handle delivery method
	switch deliveryMethod {
	case "display":
		responseData.InviteLink = inviteLink
		responseData.Message = "Invitation created successfully. QR code and link are displayed below."
	case "email":
		// TODO: Implement email sending functionality
		responseData.Message = "Invitation created and sent via email"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responseData)
}

// Helper functions
// generateCSRFToken - REMOVED: This was from the old invite app OAuth flow
// Now using unified OIDC flow which handles CSRF protection differently

func isAJAXRequest(r *http.Request) bool {
	// Check for X-Requested-With header (common in AJAX requests)
	if r.Header.Get("X-Requested-With") == "XMLHttpRequest" {
		return true
	}

	// Check for Content-Type that indicates AJAX (JSON, FormData, etc.)
	contentType := r.Header.Get("Content-Type")
	if strings.Contains(contentType, "application/json") ||
		strings.Contains(contentType, "multipart/form-data") ||
		strings.Contains(contentType, "application/x-www-form-urlencoded") {
		return true
	}

	// Check if Accept header indicates JSON response is expected
	if strings.Contains(r.Header.Get("Accept"), "application/json") {
		return true
	}

	return false
}
