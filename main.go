package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/gorilla/securecookie"
	"github.com/gorilla/sessions"
)

var (
	store  *sessions.CookieStore
	config *Config
)

func main() {
	// Environment variables are loaded from Docker Compose
	log.Println("Using environment variables from Docker Compose")

	// Initialize configuration
	config = NewConfig()

	// Initialize server-side session store
	InitSessionStore()

	// Initialize session store - use consistent session name and secret
	store = sessions.NewCookieStore([]byte(config.SessionSecret))

	// Configure session store to allow larger values (default is 4096 bytes)
	// Increase to 16KB to accommodate JWT bearer tokens
	store.Options.MaxAge = 3600 * 24 // 1 day
	store.Options.HttpOnly = true
	store.Options.Secure = false // Set to true in production with HTTPS

	// Configure the underlying securecookie to allow larger values
	store.Codecs[0].(*securecookie.SecureCookie).MaxLength(4 * 1024)

	// Initialize OAuth2 for WiFi portal
	InitOAuth2()

	// Initialize database
	if err := InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize templates
	if err := InitTemplates(); err != nil {
		log.Fatalf("Failed to initialize templates: %v", err)
	}

	// Create router
	r := mux.NewRouter()

	// Setup routes
	setupRoutes(r)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func setupRoutes(r *mux.Router) {
	// Static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Portal routes
	r.HandleFunc("/portal/", PortalLandingHandler).Methods("GET")
	r.HandleFunc("/portal/voucher", PortalVoucherHandler).Methods("POST")
	r.HandleFunc("/portal/sso", PortalSSOHandler).Methods("GET", "POST")

	// Management routes (admin only)
	r.HandleFunc("/management/", AdminMiddleware(ClientsHandler)).Methods("GET")
	r.HandleFunc("/management/clients", AdminMiddleware(ClientsHandler)).Methods("GET")
	r.HandleFunc("/management/voucher", AdminMiddleware(VoucherManageHandler)).Methods("GET")
	r.HandleFunc("/management/voucher/generate", AdminMiddleware(VoucherGenerateHandler)).Methods("GET")
	r.HandleFunc("/management/voucher/manage", AdminMiddleware(VoucherManageHandler)).Methods("GET")
	r.HandleFunc("/management/generateCode", AdminMiddleware(GenerateCodeHandler)).Methods("GET", "POST")
	r.HandleFunc("/management/disassociateClient", AdminMiddleware(DisassociateClientHandler)).Methods("POST")
	r.HandleFunc("/management/invalidateCode", AdminMiddleware(InvalidateCodeHandler)).Methods("POST")

	// Invite routes (using OIDC authentication)
	r.HandleFunc("/", homeHandler).Methods("GET")
	r.HandleFunc("/management/invite", AdminMiddleware(inviteFormHandler)).Methods("GET")
	r.HandleFunc("/management/invite", AdminMiddleware(createInviteHandler)).Methods("POST")

	// OAuth routes
	r.HandleFunc("/oidc/authenticate", OIDCAuthenticateHandler).Methods("GET")
	r.HandleFunc("/oidc/authenticate/", OIDCAuthenticateHandler).Methods("GET")
	r.HandleFunc("/oidc/callback/", OIDCCallbackHandler).Methods("GET")
	r.HandleFunc("/oidc/logout", OIDCLogoutHandler).Methods("GET", "POST")
	r.HandleFunc("/oidc/logout/", OIDCLogoutHandler).Methods("GET", "POST")

	// Health check
	r.HandleFunc("/health", HealthHandler).Methods("GET")
}
