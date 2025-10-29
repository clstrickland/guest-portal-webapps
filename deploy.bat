@echo off
setlocal enabledelayedexpansion

REM Deployment script for combined-webapp (Windows)
echo [INFO] Starting deployment...

REM Check if Docker is running
docker info >nul 2>&1
if errorlevel 1 (
    echo [ERROR] Docker is not running. Please start Docker Desktop and try again.
    pause
    exit /b 1
)

REM Check if Docker Compose is available
docker-compose --version >nul 2>&1
if errorlevel 1 (
    echo [ERROR] Docker Compose is not available. Please install Docker Compose and try again.
    pause
    exit /b 1
)

REM Environment variables are configured in docker-compose.yml
echo [INFO] Environment variables should be configured in docker-compose.yml

REM Create necessary directories
echo [INFO] Creating necessary directories...
if not exist data mkdir data
if not exist logs mkdir logs

REM Build and start the application
echo [INFO] Building and starting the application...
docker-compose up -d --build

REM Wait for the application to start
echo [INFO] Waiting for application to start...
timeout /t 10 /nobreak >nul

REM Check if the application is running
docker-compose ps | findstr "Up" >nul
if errorlevel 1 (
    echo [ERROR] Application failed to start. Check logs with: docker-compose logs
    pause
    exit /b 1
) else (
    echo [INFO] Application is running successfully!
    echo [INFO] You can access it at: http://localhost:8000
)

REM Show logs
echo [INFO] Recent logs:
docker-compose logs --tail=20

echo [INFO] Deployment completed successfully!
echo [INFO] To view logs: docker-compose logs -f
echo [INFO] To stop: docker-compose down
echo [INFO] To restart: docker-compose restart
pause 