#!/bin/bash

# Deployment script for combined-webapp
set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    print_error "Docker is not running. Please start Docker and try again."
    exit 1
fi

# Check if Docker Compose is available
if ! command -v docker-compose &> /dev/null; then
    print_error "Docker Compose is not installed. Please install it and try again."
    exit 1
fi

# Environment variables are configured in docker-compose.yml
print_status "Environment variables should be configured in docker-compose.yml"

# Create necessary directories
print_status "Creating necessary directories..."
mkdir -p data logs

# Set proper permissions
print_status "Setting proper permissions..."
chmod 755 data logs

# Build and start the application
print_status "Building and starting the application..."
docker-compose up -d --build

# Wait for the application to start
print_status "Waiting for application to start..."
sleep 10

# Check if the application is running
if docker-compose ps | grep -q "Up"; then
    print_status "Application is running successfully!"
    print_status "You can access it at: http://localhost:8000"
    
    # Check health endpoint
    if curl -f http://localhost:8000/health > /dev/null 2>&1; then
        print_status "Health check passed!"
    else
        print_warning "Health check failed. The application might still be starting up."
    fi
else
    print_error "Application failed to start. Check logs with: docker-compose logs"
    exit 1
fi

# Show logs
print_status "Recent logs:"
docker-compose logs --tail=20

print_status "Deployment completed successfully!"
print_status "To view logs: docker-compose logs -f"
print_status "To stop: docker-compose down"
print_status "To restart: docker-compose restart" 