# Combined Portal

A unified web application that combines WiFi portal management and user invitation functionality into a single platform.

## Features

### WiFi Portal Management
- Guest WiFi access control
- Voucher generation and management
- SSO authentication integration
- Client connection monitoring
- Omada controller integration

### User Invitation System
- Create user invitations with pre-filled data
- Group assignment during invitation
- QR code and link generation
- Captive portal redirection support
- Authentik integration

## Prerequisites

- Go 1.21 or later
- Access to an OIDC/OAuth2 provider (for WiFi portal authentication)
- Access to an Authentik instance (for user invitations)
- Access to an Omada controller (for WiFi management)

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd combined-webapp
```

2. Install dependencies:
```bash
go mod download
```

3. Copy the environment file and configure it:
```bash
cp env.example .env
# Edit .env with your configuration
```

4. Build the application:
```bash
go build -o combined-portal
```

5. Run the application:
```bash
./combined-portal
```

## Configuration

The application uses environment variables for configuration. See `env.example` for all available options.

### Key Configuration Sections:

#### Database
- `DB_TYPE`: Choose between `sqlite` (default) or `postgres`
- `DB_PATH`: Path to SQLite database file (for SQLite)
- Database connection settings (for PostgreSQL)

#### OIDC Settings (WiFi Portal)
- OIDC provider endpoints and credentials
- SSL verification settings

#### Omada Settings
- Controller URL and credentials
- Site configuration

#### Authentik Settings (Invite System)
- Authentik instance URL
- OAuth client credentials
- Flow configuration

#### Groups Configuration
- `AVAILABLE_GROUPS`: Comma-separated list of groups available for invitations
- `CPRA_VALID_GROUPS`: Groups that support captive portal redirection

## Usage

### WiFi Portal
1. Access the portal at `/portal/`
2. Users can authenticate via SSO or use voucher codes
3. Admin users can manage vouchers and clients at `/management/`

### User Invitations
1. Admin users can create invitations at `/management/invite`
2. Invitations can be delivered via QR code/link or email
3. Invitations support group assignment and captive portal redirection

### Management Interface
- **Clients**: View and manage connected WiFi clients
- **Vouchers**: Generate and manage WiFi vouchers
- **Invite Users**: Create user invitations for Authentik

## API Endpoints

### WiFi Portal
- `GET /portal/` - Portal landing page
- `POST /portal/voucher` - Submit voucher code
- `POST /portal/sso` - SSO authentication

### Management
- `GET /management/` - Management dashboard
- `GET /management/clients` - View connected clients
- `GET /management/voucher/generate` - Generate vouchers
- `GET /management/voucher/manage` - Manage vouchers
- `GET /management/invite` - Create user invitations
- `POST /management/invite` - Submit invitation form

### Authentication
- `GET /oidc/authenticate` - Start OIDC authentication
- `GET /oidc/callback/` - OIDC callback handler
- `GET /oidc/logout` - Logout

## Development

### Project Structure
```
combined-webapp/
├── main.go              # Application entry point
├── config.go            # Configuration management
├── models.go            # Database models
├── database.go          # Database operations
├── oauth.go             # OIDC/OAuth2 implementation
├── authentic.go         # Authentik client
├── handlers.go          # HTTP handlers
├── services.go          # Business logic services
├── templates.go         # HTML templates
├── templates/           # HTML template files
├── go.mod               # Go module file
├── go.sum               # Go module checksums
├── env.example          # Environment configuration example
└── README.md           # This file
```

### Adding New Features
1. Add new handlers to `handlers.go`
2. Update routes in `main.go`
3. Add database models if needed in `models.go`
4. Create templates in `templates/` directory
5. Update configuration in `config.go` if needed

## Security Considerations

- Change default secret keys in production
- Use HTTPS in production
- Configure proper OIDC/OAuth2 settings
- Set up proper database security
- Configure SSL verification for external services

## Troubleshooting

### Common Issues

1. **Database Connection Errors**
   - Check database configuration in `.env`
   - Ensure database server is running (for PostgreSQL)
   - Verify file permissions (for SQLite)

2. **OIDC Authentication Issues**
   - Verify OIDC provider endpoints
   - Check client ID and secret
   - Ensure redirect URLs are configured correctly

3. **Omada Integration Issues**
   - Verify Omada controller URL and credentials
   - Check site configuration
   - Ensure SSL settings are correct

4. **Authentik Integration Issues**
   - Verify Authentik instance URL
   - Check OAuth client configuration
   - Ensure flow slug is correct

## License

[Add your license information here] 