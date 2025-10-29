package main

import (
	"fmt"
	"math/rand"

	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

var db Database

func InitDB() error {
	var err error

	if config.DBType == "sqlite" {
		db, err = NewSQLiteDB(config.GetDatabaseDSN())
	} else {
		db, err = NewPostgresDB(config.GetDatabaseDSN())
	}

	if err != nil {
		return err
	}

	// Create tables if they don't exist
	if err := db.createTables(); err != nil {
		return err
	}

	return nil
}

func (p *PostgresDB) createTables() error {
	// Create users table
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		username VARCHAR(150) UNIQUE NOT NULL,
		first_name VARCHAR(150) NOT NULL DEFAULT '',
		last_name VARCHAR(150) NOT NULL DEFAULT '',
		email VARCHAR(254) NOT NULL DEFAULT '',
		is_active BOOLEAN NOT NULL DEFAULT true,
		is_staff BOOLEAN NOT NULL DEFAULT false,
		is_superuser BOOLEAN NOT NULL DEFAULT false,
		date_joined TIMESTAMP NOT NULL DEFAULT NOW()
	);`

	// Create permissions table
	permissionsTable := `
	CREATE TABLE IF NOT EXISTS permissions (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		content_type_id INTEGER NOT NULL,
		codename VARCHAR(100) NOT NULL,
		UNIQUE(content_type_id, codename)
	);`

	// Create user_permissions table
	userPermissionsTable := `
	CREATE TABLE IF NOT EXISTS user_permissions (
		id SERIAL PRIMARY KEY,
		user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		permission_id INTEGER NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
		UNIQUE(user_id, permission_id)
	);`

	// Create wifi_vouchers table
	vouchersTable := `
	CREATE TABLE IF NOT EXISTS wifi_vouchers (
		id BIGINT PRIMARY KEY,
		description TEXT NOT NULL DEFAULT '',
		expiration TIMESTAMP,
		activated TIMESTAMP,
		duration INTEGER,
		mac_address VARCHAR(17) NOT NULL DEFAULT '',
		created_by VARCHAR(50) NOT NULL,
		created_on TIMESTAMP NOT NULL DEFAULT NOW(),
		invalidated BOOLEAN NOT NULL DEFAULT false,
		omada_id VARCHAR(50) NOT NULL DEFAULT ''
	);`

	// Create client_authorizations table
	clientAuthTable := `
	CREATE TABLE IF NOT EXISTS client_authorizations (
		id SERIAL PRIMARY KEY,
		omada_id VARCHAR(50) NOT NULL UNIQUE,
		authorized_by VARCHAR(50) NOT NULL,
		authorization_type VARCHAR(20) NOT NULL CHECK (authorization_type IN ('voucher', 'sso')),
		authorized_at TIMESTAMP NOT NULL DEFAULT NOW(),
		voucher_id BIGINT REFERENCES wifi_vouchers(id) ON DELETE SET NULL
	);`

	// Execute table creation
	tables := []string{usersTable, permissionsTable, userPermissionsTable, vouchersTable, clientAuthTable}
	for _, table := range tables {
		if _, err := p.db.Exec(table); err != nil {
			return fmt.Errorf("failed to create table: %v", err)
		}
	}

	// Insert default permissions if they don't exist
	if err := p.insertDefaultPermissions(); err != nil {
		return err
	}

	return nil
}

func (s *SQLiteDB) createTables() error {
	// Create users table
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		first_name TEXT NOT NULL DEFAULT '',
		last_name TEXT NOT NULL DEFAULT '',
		email TEXT NOT NULL DEFAULT '',
		is_active INTEGER NOT NULL DEFAULT 1,
		is_staff INTEGER NOT NULL DEFAULT 0,
		is_superuser INTEGER NOT NULL DEFAULT 0,
		date_joined DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);`

	// Create permissions table
	permissionsTable := `
	CREATE TABLE IF NOT EXISTS permissions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		content_type_id INTEGER NOT NULL,
		codename TEXT NOT NULL,
		UNIQUE(content_type_id, codename)
	);`

	// Create user_permissions table
	userPermissionsTable := `
	CREATE TABLE IF NOT EXISTS user_permissions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		permission_id INTEGER NOT NULL,
		UNIQUE(user_id, permission_id),
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE
	);`

	// Create wifi_vouchers table
	vouchersTable := `
	CREATE TABLE IF NOT EXISTS wifi_vouchers (
		id INTEGER PRIMARY KEY,
		description TEXT NOT NULL DEFAULT '',
		expiration DATETIME,
		activated DATETIME,
		duration INTEGER,
		mac_address TEXT NOT NULL DEFAULT '',
		created_by TEXT NOT NULL,
		created_on DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		invalidated INTEGER NOT NULL DEFAULT 0,
		omada_id TEXT NOT NULL DEFAULT ''
	);`

	// Create client_authorizations table
	clientAuthTable := `
	CREATE TABLE IF NOT EXISTS client_authorizations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		omada_id TEXT NOT NULL UNIQUE,
		authorized_by TEXT NOT NULL,
		authorization_type TEXT NOT NULL CHECK (authorization_type IN ('voucher', 'sso')),
		authorized_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		voucher_id INTEGER REFERENCES wifi_vouchers(id) ON DELETE SET NULL
	);`

	// Execute table creation
	tables := []string{usersTable, permissionsTable, userPermissionsTable, vouchersTable, clientAuthTable}
	for _, table := range tables {
		if _, err := s.db.Exec(table); err != nil {
			return fmt.Errorf("failed to create table: %v", err)
		}
	}

	// Insert default permissions if they don't exist
	if err := s.insertDefaultPermissions(); err != nil {
		return err
	}

	return nil
}

func (p *PostgresDB) insertDefaultPermissions() error {
	// Insert guest_wifi permission if it doesn't exist
	_, err := p.db.Exec(`
		INSERT INTO permissions (name, content_type_id, codename) 
		VALUES ('Can access guest wifi', 1, 'guest_wifi') 
		ON CONFLICT (content_type_id, codename) DO NOTHING
	`)
	return err
}

func (s *SQLiteDB) insertDefaultPermissions() error {
	// Insert guest_wifi permission if it doesn't exist (SQLite doesn't have ON CONFLICT)
	_, err := s.db.Exec(`
		INSERT OR IGNORE INTO permissions (name, content_type_id, codename) 
		VALUES ('Can access guest wifi', 1, 'guest_wifi')
	`)
	return err
}

// Database implementation methods
func (p *PostgresDB) GetVoucherByID(id int64) (*WiFiVoucher, error) {
	voucher := &WiFiVoucher{}
	query := `
		SELECT id, description, expiration, activated, duration, mac_address, 
		       created_by, created_on, invalidated, omada_id 
		FROM wifi_vouchers WHERE id = $1
	`
	err := p.db.QueryRow(query, id).Scan(
		&voucher.ID, &voucher.Description, &voucher.Expiration, &voucher.Activated,
		&voucher.Duration, &voucher.MacAddress, &voucher.CreatedBy, &voucher.CreatedOn,
		&voucher.Invalidated, &voucher.OmadaID,
	)
	if err != nil {
		return nil, err
	}
	return voucher, nil
}

func (p *PostgresDB) CreateVoucher(voucher *WiFiVoucher) error {
	// Generate unique ID
	for {
		voucher.ID = rand.Int63n(9000000000) + 1000000000 // 10-digit number

		// Check if ID already exists
		exists, err := p.voucherIDExists(voucher.ID)
		if err != nil {
			return err
		}
		if !exists {
			break
		}
	}

	query := `
		INSERT INTO wifi_vouchers (id, description, expiration, duration, created_by, created_on, invalidated)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := p.db.Exec(query, voucher.ID, voucher.Description, voucher.Expiration,
		voucher.Duration, voucher.CreatedBy, voucher.CreatedOn, voucher.Invalidated)
	return err
}

func (p *PostgresDB) voucherIDExists(id int64) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM wifi_vouchers WHERE id = $1)`
	err := p.db.QueryRow(query, id).Scan(&exists)
	return exists, err
}

func (p *PostgresDB) UpdateVoucher(voucher *WiFiVoucher) error {
	query := `
		UPDATE wifi_vouchers 
		SET description = $2, expiration = $3, activated = $4, duration = $5,
		    mac_address = $6, created_by = $7, created_on = $8, invalidated = $9, omada_id = $10
		WHERE id = $1
	`
	_, err := p.db.Exec(query, voucher.ID, voucher.Description, voucher.Expiration,
		voucher.Activated, voucher.Duration, voucher.MacAddress, voucher.CreatedBy,
		voucher.CreatedOn, voucher.Invalidated, voucher.OmadaID)
	return err
}

func (p *PostgresDB) GetAllVouchers() ([]*WiFiVoucher, error) {
	query := `
		SELECT id, description, expiration, activated, duration, mac_address,
		       created_by, created_on, invalidated, omada_id
		FROM wifi_vouchers ORDER BY created_on DESC
	`
	rows, err := p.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vouchers []*WiFiVoucher
	for rows.Next() {
		voucher := &WiFiVoucher{}
		err := rows.Scan(&voucher.ID, &voucher.Description, &voucher.Expiration,
			&voucher.Activated, &voucher.Duration, &voucher.MacAddress, &voucher.CreatedBy,
			&voucher.CreatedOn, &voucher.Invalidated, &voucher.OmadaID)
		if err != nil {
			return nil, err
		}
		vouchers = append(vouchers, voucher)
	}
	return vouchers, nil
}

func (p *PostgresDB) GetValidVouchers() ([]*WiFiVoucher, error) {
	query := `
		SELECT id, description, expiration, activated, duration, mac_address,
		       created_by, created_on, invalidated, omada_id
		FROM wifi_vouchers WHERE invalidated = false ORDER BY created_on DESC
	`
	rows, err := p.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vouchers []*WiFiVoucher
	for rows.Next() {
		voucher := &WiFiVoucher{}
		err := rows.Scan(&voucher.ID, &voucher.Description, &voucher.Expiration,
			&voucher.Activated, &voucher.Duration, &voucher.MacAddress, &voucher.CreatedBy,
			&voucher.CreatedOn, &voucher.Invalidated, &voucher.OmadaID)
		if err != nil {
			return nil, err
		}
		vouchers = append(vouchers, voucher)
	}
	return vouchers, nil
}

func (p *PostgresDB) InvalidateVoucher(id int64) error {
	query := `UPDATE wifi_vouchers SET invalidated = true WHERE id = $1`
	_, err := p.db.Exec(query, id)
	return err
}

func (p *PostgresDB) GetUserByUsername(username string) (*User, error) {
	user := &User{}
	query := `
		SELECT id, username, first_name, last_name, email, is_active, is_staff, is_superuser, date_joined
		FROM users WHERE username = $1
	`
	err := p.db.QueryRow(query, username).Scan(
		&user.ID, &user.Username, &user.FirstName, &user.LastName, &user.Email,
		&user.IsActive, &user.IsStaff, &user.IsSuperuser, &user.DateJoined,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (p *PostgresDB) CreateUser(user *User) error {
	query := `
		INSERT INTO users (username, first_name, last_name, email, is_active, is_staff, is_superuser, date_joined)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id
	`
	return p.db.QueryRow(query, user.Username, user.FirstName, user.LastName, user.Email,
		user.IsActive, user.IsStaff, user.IsSuperuser, user.DateJoined).Scan(&user.ID)
}

func (p *PostgresDB) UpdateUser(user *User) error {
	query := `
		UPDATE users 
		SET first_name = $2, last_name = $3, email = $4, is_active = $5, is_staff = $6, is_superuser = $7
		WHERE id = $1
	`
	_, err := p.db.Exec(query, user.ID, user.FirstName, user.LastName, user.Email,
		user.IsActive, user.IsStaff, user.IsSuperuser)
	return err
}

func (p *PostgresDB) GetUserPermissions(userID int64) ([]*Permission, error) {
	query := `
		SELECT p.id, p.name, p.content_type_id, p.codename
		FROM permissions p
		JOIN user_permissions up ON p.id = up.permission_id
		WHERE up.user_id = $1
	`
	rows, err := p.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissions []*Permission
	for rows.Next() {
		permission := &Permission{}
		err := rows.Scan(&permission.ID, &permission.Name, &permission.ContentType, &permission.Codename)
		if err != nil {
			return nil, err
		}
		permissions = append(permissions, permission)
	}
	return permissions, nil
}

func (p *PostgresDB) AddUserPermission(userID, permissionID int64) error {
	query := `INSERT INTO user_permissions (user_id, permission_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
	_, err := p.db.Exec(query, userID, permissionID)
	return err
}

func (p *PostgresDB) GetVoucherByOmadaID(omadaID string) (*WiFiVoucher, error) {
	voucher := &WiFiVoucher{}
	query := `
		SELECT id, description, expiration, activated, duration, mac_address,
		       created_by, created_on, invalidated, omada_id
		FROM wifi_vouchers WHERE omada_id = $1 ORDER BY created_on DESC LIMIT 1
	`
	err := p.db.QueryRow(query, omadaID).Scan(
		&voucher.ID, &voucher.Description, &voucher.Expiration, &voucher.Activated,
		&voucher.Duration, &voucher.MacAddress, &voucher.CreatedBy, &voucher.CreatedOn,
		&voucher.Invalidated, &voucher.OmadaID,
	)
	if err != nil {
		return nil, err
	}
	return voucher, nil
}

func (p *PostgresDB) CreateClientAuthorization(auth *ClientAuthorization) error {
	query := `
		INSERT INTO client_authorizations (omada_id, authorized_by, authorization_type, authorized_at, voucher_id)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (omada_id) DO UPDATE SET
			authorized_by = EXCLUDED.authorized_by,
			authorization_type = EXCLUDED.authorization_type,
			authorized_at = EXCLUDED.authorized_at,
			voucher_id = EXCLUDED.voucher_id
	`
	_, err := p.db.Exec(query, auth.OmadaID, auth.AuthorizedBy, auth.AuthorizationType, auth.AuthorizedAt, auth.VoucherID)
	return err
}

func (p *PostgresDB) GetClientAuthorizationByOmadaID(omadaID string) (*ClientAuthorization, error) {
	auth := &ClientAuthorization{}
	query := `
		SELECT id, omada_id, authorized_by, authorization_type, authorized_at, voucher_id
		FROM client_authorizations
		WHERE omada_id = $1
	`
	err := p.db.QueryRow(query, omadaID).Scan(
		&auth.ID, &auth.OmadaID, &auth.AuthorizedBy, &auth.AuthorizationType, &auth.AuthorizedAt, &auth.VoucherID,
	)
	if err != nil {
		return nil, err
	}
	return auth, nil
}

func (p *PostgresDB) Close() error {
	return p.db.Close()
}

// SQLite Database implementation methods
func (s *SQLiteDB) GetVoucherByID(id int64) (*WiFiVoucher, error) {
	voucher := &WiFiVoucher{}
	query := `
		SELECT id, description, expiration, activated, duration, mac_address, 
		       created_by, created_on, invalidated, omada_id 
		FROM wifi_vouchers WHERE id = ?
	`
	err := s.db.QueryRow(query, id).Scan(
		&voucher.ID, &voucher.Description, &voucher.Expiration, &voucher.Activated,
		&voucher.Duration, &voucher.MacAddress, &voucher.CreatedBy, &voucher.CreatedOn,
		&voucher.Invalidated, &voucher.OmadaID,
	)
	if err != nil {
		return nil, err
	}
	return voucher, nil
}

func (s *SQLiteDB) CreateVoucher(voucher *WiFiVoucher) error {
	// Generate unique ID
	for {
		voucher.ID = rand.Int63n(9000000000) + 1000000000 // 10-digit number

		// Check if ID already exists
		exists, err := s.voucherIDExists(voucher.ID)
		if err != nil {
			return err
		}
		if !exists {
			break
		}
	}

	query := `
		INSERT INTO wifi_vouchers (id, description, expiration, duration, created_by, created_on, invalidated)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	_, err := s.db.Exec(query, voucher.ID, voucher.Description, voucher.Expiration,
		voucher.Duration, voucher.CreatedBy, voucher.CreatedOn, voucher.Invalidated)
	return err
}

func (s *SQLiteDB) voucherIDExists(id int64) (bool, error) {
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM wifi_vouchers WHERE id = ?)`
	err := s.db.QueryRow(query, id).Scan(&exists)
	return exists, err
}

func (s *SQLiteDB) UpdateVoucher(voucher *WiFiVoucher) error {
	query := `
		UPDATE wifi_vouchers 
		SET description = ?, expiration = ?, activated = ?, duration = ?,
		    mac_address = ?, created_by = ?, created_on = ?, invalidated = ?, omada_id = ?
		WHERE id = ?
	`
	_, err := s.db.Exec(query, voucher.Description, voucher.Expiration,
		voucher.Activated, voucher.Duration, voucher.MacAddress, voucher.CreatedBy,
		voucher.CreatedOn, voucher.Invalidated, voucher.OmadaID, voucher.ID)
	return err
}

func (s *SQLiteDB) GetAllVouchers() ([]*WiFiVoucher, error) {
	query := `
		SELECT id, description, expiration, activated, duration, mac_address,
		       created_by, created_on, invalidated, omada_id
		FROM wifi_vouchers ORDER BY created_on DESC
	`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vouchers []*WiFiVoucher
	for rows.Next() {
		voucher := &WiFiVoucher{}
		err := rows.Scan(&voucher.ID, &voucher.Description, &voucher.Expiration,
			&voucher.Activated, &voucher.Duration, &voucher.MacAddress, &voucher.CreatedBy,
			&voucher.CreatedOn, &voucher.Invalidated, &voucher.OmadaID)
		if err != nil {
			return nil, err
		}
		vouchers = append(vouchers, voucher)
	}
	return vouchers, nil
}

func (s *SQLiteDB) GetValidVouchers() ([]*WiFiVoucher, error) {
	query := `
		SELECT id, description, expiration, activated, duration, mac_address,
		       created_by, created_on, invalidated, omada_id
		FROM wifi_vouchers WHERE invalidated = 0 ORDER BY created_on DESC
	`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vouchers []*WiFiVoucher
	for rows.Next() {
		voucher := &WiFiVoucher{}
		err := rows.Scan(&voucher.ID, &voucher.Description, &voucher.Expiration,
			&voucher.Activated, &voucher.Duration, &voucher.MacAddress, &voucher.CreatedBy,
			&voucher.CreatedOn, &voucher.Invalidated, &voucher.OmadaID)
		if err != nil {
			return nil, err
		}
		vouchers = append(vouchers, voucher)
	}
	return vouchers, nil
}

func (s *SQLiteDB) InvalidateVoucher(id int64) error {
	query := `UPDATE wifi_vouchers SET invalidated = 1 WHERE id = ?`
	_, err := s.db.Exec(query, id)
	return err
}

func (s *SQLiteDB) GetUserByUsername(username string) (*User, error) {
	user := &User{}
	query := `
		SELECT id, username, first_name, last_name, email, is_active, is_staff, is_superuser, date_joined
		FROM users WHERE username = ?
	`
	err := s.db.QueryRow(query, username).Scan(
		&user.ID, &user.Username, &user.FirstName, &user.LastName, &user.Email,
		&user.IsActive, &user.IsStaff, &user.IsSuperuser, &user.DateJoined,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *SQLiteDB) CreateUser(user *User) error {
	query := `
		INSERT INTO users (username, first_name, last_name, email, is_active, is_staff, is_superuser, date_joined)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	result, err := s.db.Exec(query, user.Username, user.FirstName, user.LastName, user.Email,
		user.IsActive, user.IsStaff, user.IsSuperuser, user.DateJoined)
	if err != nil {
		return err
	}

	// Get the last inserted ID
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	user.ID = id
	return nil
}

func (s *SQLiteDB) UpdateUser(user *User) error {
	query := `
		UPDATE users 
		SET first_name = ?, last_name = ?, email = ?, is_active = ?, is_staff = ?, is_superuser = ?
		WHERE id = ?
	`
	_, err := s.db.Exec(query, user.FirstName, user.LastName, user.Email,
		user.IsActive, user.IsStaff, user.IsSuperuser, user.ID)
	return err
}

func (s *SQLiteDB) GetUserPermissions(userID int64) ([]*Permission, error) {
	query := `
		SELECT p.id, p.name, p.content_type_id, p.codename
		FROM permissions p
		JOIN user_permissions up ON p.id = up.permission_id
		WHERE up.user_id = ?
	`
	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissions []*Permission
	for rows.Next() {
		permission := &Permission{}
		err := rows.Scan(&permission.ID, &permission.Name, &permission.ContentType, &permission.Codename)
		if err != nil {
			return nil, err
		}
		permissions = append(permissions, permission)
	}
	return permissions, nil
}

func (s *SQLiteDB) AddUserPermission(userID, permissionID int64) error {
	query := `INSERT OR IGNORE INTO user_permissions (user_id, permission_id) VALUES (?, ?)`
	_, err := s.db.Exec(query, userID, permissionID)
	return err
}

func (s *SQLiteDB) GetVoucherByOmadaID(omadaID string) (*WiFiVoucher, error) {
	voucher := &WiFiVoucher{}
	query := `
		SELECT id, description, expiration, activated, duration, mac_address,
		       created_by, created_on, invalidated, omada_id
		FROM wifi_vouchers WHERE omada_id = ? ORDER BY created_on DESC LIMIT 1
	`
	err := s.db.QueryRow(query, omadaID).Scan(
		&voucher.ID, &voucher.Description, &voucher.Expiration, &voucher.Activated,
		&voucher.Duration, &voucher.MacAddress, &voucher.CreatedBy, &voucher.CreatedOn,
		&voucher.Invalidated, &voucher.OmadaID,
	)
	if err != nil {
		return nil, err
	}
	return voucher, nil
}

func (s *SQLiteDB) CreateClientAuthorization(auth *ClientAuthorization) error {
	query := `
		INSERT OR REPLACE INTO client_authorizations (omada_id, authorized_by, authorization_type, authorized_at, voucher_id)
		VALUES (?, ?, ?, ?, ?)
	`
	_, err := s.db.Exec(query, auth.OmadaID, auth.AuthorizedBy, auth.AuthorizationType, auth.AuthorizedAt, auth.VoucherID)
	return err
}

func (s *SQLiteDB) GetClientAuthorizationByOmadaID(omadaID string) (*ClientAuthorization, error) {
	auth := &ClientAuthorization{}
	query := `
		SELECT id, omada_id, authorized_by, authorization_type, authorized_at, voucher_id
		FROM client_authorizations
		WHERE omada_id = ?
	`
	err := s.db.QueryRow(query, omadaID).Scan(
		&auth.ID, &auth.OmadaID, &auth.AuthorizedBy, &auth.AuthorizationType, &auth.AuthorizedAt, &auth.VoucherID,
	)
	if err != nil {
		return nil, err
	}
	return auth, nil
}

func (s *SQLiteDB) Close() error {
	return s.db.Close()
}
