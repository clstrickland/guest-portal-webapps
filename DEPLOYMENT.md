# Deployment Guide

This guide explains how to deploy the combined-webapp using Docker Compose.

## Prerequisites

- Docker Desktop (Windows/Mac) or Docker Engine (Linux)
- Docker Compose
- Git

## Quick Start

### 1. Clone and Setup

```bash
git clone <your-repo-url>
cd combined-webapp
```

### 2. Configure Environment

Edit the `docker-compose.yml` file and add your environment variables in the `environment` section:

```yaml
environment:
  - TZ=America/Chicago
  - DB_TYPE=sqlite
  - DB_PATH=./data/combined_portal.db
  - PORT=8000
  - SESSION_SECRET=your-session-secret
  - OIDC_CLIENT_ID=your-client-id
  - OIDC_CLIENT_SECRET=your-client-secret
  - OIDC_ISSUER_URL=https://your-authentik-instance.com
  - OMADA_URL=https://your-omada-controller.com
  - OMADA_USERNAME=your-username
  - OMADA_PASSWORD=your-password
  - OMADA_SITE=your-site-name
```

### 3. Deploy

#### Windows
```cmd
deploy.bat
```

#### Linux/Mac
```bash
chmod +x deploy.sh
./deploy.sh
```

#### Manual Deployment
```bash
docker-compose up -d --build
```

## Configuration

### Environment Variables

Key environment variables to configure in `.env`:

```env
# Database
DB_TYPE=sqlite
DB_PATH=./data/combined_portal.db

# Server
PORT=8000
SESSION_SECRET=your-session-secret

# OAuth/OIDC
OIDC_CLIENT_ID=your-client-id
OIDC_CLIENT_SECRET=your-client-secret
OIDC_ISSUER_URL=https://your-authentik-instance.com

# Omada API
OMADA_URL=https://your-omada-controller.com
OMADA_USERNAME=your-username
OMADA_PASSWORD=your-password
OMADA_SITE=your-site-name
```

### SSL/TLS Configuration

For production deployment with SSL:

1. **Traefik with Let's Encrypt (Recommended)**
   - The docker-compose.yml includes Traefik labels
   - Update the domain in the labels
   - Traefik will automatically obtain and renew SSL certificates
   - No additional configuration needed

2. **External Load Balancer**
   - Use your existing load balancer
   - Point to port 8000
   - Handle SSL termination at the load balancer level

## Directory Structure

```
combined-webapp/
├── data/                 # Database files (persistent)
├── logs/                 # Application logs
├── templates/            # HTML templates (copied to container)
├── docker-compose.yml   # Docker Compose configuration
├── Dockerfile          # Multi-stage Docker build
└── deploy.sh           # Deployment script
```

## Docker Compose Services

### combined-webapp
- Main application container
- Built from multi-stage Dockerfile
- Runs on port 8000
- Includes health checks
- Non-root user for security

### Traefik Integration
- Automatic SSL certificate management with Let's Encrypt
- Reverse proxy with security headers
- Automatic service discovery
- Built-in monitoring and metrics

## Management Commands

### View Logs
```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f combined-webapp
```

### Stop Services
```bash
docker-compose down
```

### Restart Services
```bash
docker-compose restart
```

### Update Application
```bash
docker-compose down
docker-compose up -d --build
```

### Backup Database
```bash
# Stop the application
docker-compose down

# Backup the database
cp data/combined_portal.db backup_$(date +%Y%m%d_%H%M%S).db

# Restart the application
docker-compose up -d
```

## Security Considerations

### Production Checklist

- [ ] Use strong session secrets
- [ ] Enable HTTPS/TLS
- [ ] Configure proper firewall rules
- [ ] Use non-root user (already configured)
- [ ] Regular security updates
- [ ] Database backups
- [ ] Rate limiting (configured in nginx)
- [ ] Security headers (configured in nginx)

### Network Security

The application exposes:
- Port 8000: HTTP (internal)
- Port 80: HTTP (nginx, optional)
- Port 443: HTTPS (nginx, optional)

### Data Persistence

- Database: `./data/` (SQLite file)
- Logs: `./logs/` (application and nginx logs)

## Troubleshooting

### Common Issues

1. **Port Already in Use**
   ```bash
   # Check what's using the port
   netstat -tulpn | grep :8000
   
   # Change port in docker-compose.yml
   ports:
     - "8001:8000"  # Use different external port
   ```

2. **Permission Issues**
   ```bash
   # Fix directory permissions
   sudo chown -R $USER:$USER data logs nginx
   ```

3. **Database Issues**
   ```bash
   # Check database file
   ls -la data/
   
   # Reset database (WARNING: loses data)
   rm data/combined_portal.db
   docker-compose restart
   ```

4. **SSL Certificate Issues**
   ```bash
   # Check certificate validity
   openssl x509 -in nginx/ssl/cert.pem -text -noout
   
   # Test nginx configuration
   docker-compose exec nginx nginx -t
   ```

### Health Checks

The application includes health checks:
- Endpoint: `http://localhost:8000/health`
- Interval: 30 seconds
- Timeout: 10 seconds
- Retries: 3

### Monitoring

```bash
# Check container status
docker-compose ps

# Check resource usage
docker stats

# Check logs for errors
docker-compose logs --tail=100 | grep ERROR
```

## Scaling

For high availability:

1. **Load Balancer**: Use external load balancer
2. **Database**: Consider PostgreSQL for multiple instances
3. **Sessions**: Use Redis for session storage
4. **Caching**: Add Redis for caching

## Support

For issues:
1. Check logs: `docker-compose logs -f`
2. Check health endpoint: `curl http://localhost:8000/health`
3. Verify configuration in `.env`
4. Check Docker and Docker Compose versions 