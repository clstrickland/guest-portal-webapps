package main

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	// Django Settings
	SecretKey    string
	Debug        bool
	AllowedHosts []string

	// Database Settings
	DBType     string // "sqlite" or "postgres"
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	DBPath     string // For SQLite file path

	// OIDC Settings
	OIDCClientID              string
	OIDCClientSecret          string
	OIDCAuthorizationEndpoint string
	OIDCTokenEndpoint         string
	OIDCUserEndpoint          string
	OIDCJWKSEndpoint          string
	LogoutRedirectURL         string
	OIDCVerifySSL             bool

	// Omada Settings
	OmadaHostname     string
	OmadaSite         string
	OmadaControllerID string
	OmadaUsername     string
	OmadaPassword     string
	VerifySSL         bool

	// Static Files
	StaticRoot string
	MediaRoot  string

	// Invite App Settings
	ServerPort        string
	SessionSecret     string
	OAuthClientID     string
	OAuthClientSecret string
	OAuthRedirectURL  string
	AuthentikURL      string
	AvailableGroups   []string
	FlowSlug          string
	CPRAValidGroups   []string
}

func NewConfig() *Config {
	groups := strings.Split(getEnv("AVAILABLE_GROUPS", "admin,user,guest"), ",")
	for i, group := range groups {
		groups[i] = strings.TrimSpace(group)
	}

	cpraGroups := strings.Split(getEnv("CPRA_VALID_GROUPS", ""), ",")
	for i, group := range cpraGroups {
		cpraGroups[i] = strings.TrimSpace(group)
	}
	// Remove empty strings
	var validCpraGroups []string
	for _, group := range cpraGroups {
		if group != "" {
			validCpraGroups = append(validCpraGroups, group)
		}
	}

	config := &Config{
		// Django Settings
		SecretKey:    getEnv("SECRET_KEY", "django-insecure-fq-7*x_g=wt59_jg40@5sdrcb!3us!mt@q&99oz%_uys!$)=*t"),
		Debug:        getEnvBool("DEBUG", true),
		AllowedHosts: strings.Split(getEnv("ALLOWED_HOSTS", "*"), ","),

		// Database Settings
		DBType:     getEnv("DB_TYPE", "sqlite"),
		DBHost:     getEnv("SQL_HOST", "localhost"),
		DBPort:     getEnv("SQL_PORT", "5432"),
		DBUser:     getEnv("SQL_USER", "user"),
		DBPassword: getEnv("SQL_PASSWORD", "password"),
		DBName:     getEnv("SQL_DATABASE", "combined_portal"),
		DBSSLMode:  getEnv("DB_SSL_MODE", "disable"),
		DBPath:     getEnv("DB_PATH", "./combined_portal.db"), // SQLite file path

		// OIDC Settings
		OIDCClientID:              getEnv("OIDC_RP_CLIENT_ID", "JsBBPPyPh1q4Sz946LfgNZvG1UZr3bUG5JtxYxUE"),
		OIDCClientSecret:          getEnv("OIDC_RP_CLIENT_SECRET", "5iWyzEwThYLhjKIPXxiCs93heezh1n6LlIsPRVvgbEURLaN9DbjpYanvHiS8BQIcyLDPS9lyxhSLVLMo0v6YNuD4Tpzq6hUHOtDyWj63VhTD27PiNxFLhFxzARvjOdX7"),
		OIDCAuthorizationEndpoint: getEnv("OIDC_OP_AUTHORIZATION_ENDPOINT", "https://sso.domain.tld/application/o/authorize/"),
		OIDCTokenEndpoint:         getEnv("OIDC_OP_TOKEN_ENDPOINT", "https://sso.domain.tld/application/o/token/"),
		OIDCUserEndpoint:          getEnv("OIDC_OP_USER_ENDPOINT", "https://sso.domain.tld/application/o/userinfo/"),
		OIDCJWKSEndpoint:          getEnv("OIDC_OP_JWKS_ENDPOINT", "https://sso.domain.tld/application/o/guest-wifi-portal/jwks/"),
		LogoutRedirectURL:         getEnv("LOGOUT_REDIRECT_URL", "https://sso.domain.tld/application/o/guest-wifi-portal/end-session/"),
		OIDCVerifySSL:             getEnvBool("OIDC_VERIFY_SSL", false),

		// Omada Settings
		OmadaHostname:     getEnv("OMADA_HOSTNAME", "https://localhost"),
		OmadaSite:         getEnv("OMADA_SITE", "default"),
		OmadaControllerID: getEnv("OMADA_CONTROLLER_ID", "default"),
		OmadaUsername:     getEnv("OMADA_USERNAME", "admin"),
		OmadaPassword:     getEnv("OMADA_PASSWORD", "password"),
		VerifySSL:         getEnvBool("VERIFY_SSL", false),

		// Static Files
		StaticRoot: getEnv("STATIC_ROOT", "/home/app/web/staticfiles"),
		MediaRoot:  getEnv("MEDIA_ROOT", "/home/app/web/mediafiles"),

		// Invite App Settings
		ServerPort:        getEnv("SERVER_PORT", "8000"),
		SessionSecret:     getEnv("SESSION_SECRET", "your-secret-key-change-this"),
		OAuthClientID:     getEnv("OAUTH_CLIENT_ID", ""),
		OAuthClientSecret: getEnv("OAUTH_CLIENT_SECRET", ""),
		OAuthRedirectURL:  getEnv("OAUTH_REDIRECT_URL", "http://localhost:8000/callback"),
		AuthentikURL:      getEnv("AUTHENTIK_URL", "http://localhost:9000"),
		AvailableGroups:   groups,
		FlowSlug:          getEnv("FLOW_SLUG", ""),
		CPRAValidGroups:   validCpraGroups,
	}

	return config
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if b, err := strconv.ParseBool(value); err == nil {
			return b
		}
	}
	return defaultValue
}

func (c *Config) GetDatabaseDSN() string {
	if c.DBType == "sqlite" {
		return "file:" + c.DBPath
	}
	return "host=" + c.DBHost + " port=" + c.DBPort + " user=" + c.DBUser + " password=" + c.DBPassword + " dbname=" + c.DBName + " sslmode=" + c.DBSSLMode
}

func (c *Config) GetOmadaBaseURL() string {
	// Extract scheme and host from OmadaHostname
	hostname := c.OmadaHostname
	if strings.HasPrefix(hostname, "https://") {
		hostname = strings.TrimPrefix(hostname, "https://")
	} else if strings.HasPrefix(hostname, "http://") {
		hostname = strings.TrimPrefix(hostname, "http://")
	}
	return "https://" + hostname + "/" + c.OmadaControllerID + "/api/v2"
}
