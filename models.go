package main

import (
	"database/sql"
	"time"

	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

// WiFiVoucher corresponds to the Django WiFiVoucher model
type WiFiVoucher struct {
	ID          int64      `json:"id" db:"id"`
	Description string     `json:"description" db:"description"`
	Expiration  *time.Time `json:"expiration" db:"expiration"`
	Activated   *time.Time `json:"activated" db:"activated"`
	Duration    *int       `json:"duration" db:"duration"`
	MacAddress  string     `json:"mac_address" db:"mac_address"`
	CreatedBy   string     `json:"created_by" db:"created_by"`
	CreatedOn   time.Time  `json:"created_on" db:"created_on"`
	Invalidated bool       `json:"invalidated" db:"invalidated"`
	OmadaID     string     `json:"omada_id" db:"omada_id"`
}

// Expired returns true if the voucher has expired
func (v *WiFiVoucher) Expired() bool {
	if v.Expiration == nil {
		return false // No expiration means it never expires
	}
	return time.Now().After(*v.Expiration)
}

// Valid returns true if the voucher is currently valid
// A voucher is valid if it's not expired AND not manually invalidated
func (v *WiFiVoucher) Valid() bool {
	return !v.Expired() && !v.Invalidated && v.Activated == nil
}

// User corresponds to Django User model
type User struct {
	ID          int64     `json:"id" db:"id"`
	Username    string    `json:"username" db:"username"`
	FirstName   string    `json:"first_name" db:"first_name"`
	LastName    string    `json:"last_name" db:"last_name"`
	Email       string    `json:"email" db:"email"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	IsStaff     bool      `json:"is_staff" db:"is_staff"`
	IsSuperuser bool      `json:"is_superuser" db:"is_superuser"`
	DateJoined  time.Time `json:"date_joined" db:"date_joined"`
}

// Permission corresponds to Django Permission model
type Permission struct {
	ID          int64  `json:"id" db:"id"`
	Name        string `json:"name" db:"name"`
	ContentType int64  `json:"content_type_id" db:"content_type_id"`
	Codename    string `json:"codename" db:"codename"`
}

// UserPermission represents the many-to-many relationship between User and Permission
type UserPermission struct {
	ID           int64 `json:"id" db:"id"`
	UserID       int64 `json:"user_id" db:"user_id"`
	PermissionID int64 `json:"permission_id" db:"permission_id"`
}

// OmadaClient represents a client connected to Omada
type OmadaClient struct {
	ID    string `json:"id"`
	MAC   string `json:"mac"`
	Name  string `json:"name"`
	IP    string `json:"ip"`
	Valid bool   `json:"valid"`
	End   int64  `json:"end"`
}

// OmadaAuthParams represents the parameters needed for Omada authorization
type OmadaAuthParams struct {
	ClientMac   string `json:"clientMac"`
	ApMac       string `json:"apMac"`
	SSIDName    string `json:"ssidName"`
	RadioID     string `json:"radioId"`
	Site        string `json:"site"`
	Time        int64  `json:"time"`
	RedirectURL string `json:"redirectUrl"`
}

// OIDCClaims represents the claims from OIDC token
type OIDCClaims struct {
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

// SessionData represents data stored in session
type SessionData struct {
	UserID          int64
	Username        string
	IsAuthenticated bool
	OmadaParams     *OmadaAuthParams
}

// VoucherForm represents the form data for creating vouchers
type VoucherForm struct {
	Description string     `json:"description"`
	Expiration  *time.Time `json:"expiration"`
	Duration    *int       `json:"duration"`
	Quantity    int        `json:"quantity"`
}

// APIResponse represents a generic API response
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Codes   []int64     `json:"codes,omitempty"`
}

// ClientData represents client information for the management interface
type ClientData struct {
	Code         interface{} `json:"code"`
	MAC          string      `json:"mac"`
	Name         string      `json:"name"`
	IP           string      `json:"ip"`
	Activated    interface{} `json:"activated"`
	Description  string      `json:"description"`
	End          interface{} `json:"end"`
	OmadaID      string      `json:"omada_id"`
	AuthorizedBy string      `json:"authorized_by"`
	Valid        bool        `json:"valid"`
}

// VoucherData represents voucher information for the management interface
type VoucherData struct {
	Code        int64      `json:"code"`
	Description string     `json:"description"`
	Duration    *int       `json:"duration"`
	Expiration  *time.Time `json:"expiration"`
	CreatedBy   string     `json:"created_by"`
	Valid       bool       `json:"valid"` // This will be computed dynamically
	Expired     bool       `json:"expired"`
	Activated   *time.Time `json:"activated"`
}

// ClientAuthorization represents client authorization information
type ClientAuthorization struct {
	ID                int64     `json:"id" db:"id"`
	OmadaID           string    `json:"omada_id" db:"omada_id"`
	AuthorizedBy      string    `json:"authorized_by" db:"authorized_by"`
	AuthorizationType string    `json:"authorization_type" db:"authorization_type"`
	AuthorizedAt      time.Time `json:"authorized_at" db:"authorized_at"`
	VoucherID         *int64    `json:"voucher_id" db:"voucher_id"`
}

// Database interface for dependency injection
type Database interface {
	createTables() error
	GetVoucherByID(id int64) (*WiFiVoucher, error)
	CreateVoucher(voucher *WiFiVoucher) error
	UpdateVoucher(voucher *WiFiVoucher) error
	GetAllVouchers() ([]*WiFiVoucher, error)
	GetValidVouchers() ([]*WiFiVoucher, error)
	InvalidateVoucher(id int64) error
	GetUserByUsername(username string) (*User, error)
	CreateUser(user *User) error
	UpdateUser(user *User) error
	GetUserPermissions(userID int64) ([]*Permission, error)
	AddUserPermission(userID, permissionID int64) error
	GetVoucherByOmadaID(omadaID string) (*WiFiVoucher, error)
	CreateClientAuthorization(auth *ClientAuthorization) error
	GetClientAuthorizationByOmadaID(omadaID string) (*ClientAuthorization, error)
	Close() error
}

// PostgreSQL implementation of Database interface
type PostgresDB struct {
	db *sql.DB
}

func NewPostgresDB(dsn string) (*PostgresDB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &PostgresDB{db: db}, nil
}

// SQLite implementation of Database interface
type SQLiteDB struct {
	db *sql.DB
}

func NewSQLiteDB(dsn string) (*SQLiteDB, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &SQLiteDB{db: db}, nil
}
