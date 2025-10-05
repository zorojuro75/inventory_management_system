@echo off
REM Inventory Management System Setup Script for Windows
REM This script sets up the development environment

echo 🚀 Setting up Inventory Management System...

REM Check if Go is installed
go version >nul 2>&1
if %errorlevel% neq 0 (
    echo [ERROR] Go is not installed. Please install Go 1.21 or later.
    pause
    exit /b 1
)

REM Check if Node.js is installed
node --version >nul 2>&1
if %errorlevel% neq 0 (
    echo [ERROR] Node.js is not installed. Please install Node.js 18 or later.
    pause
    exit /b 1
)

echo [INFO] Requirements check completed.

REM Setup backend
echo [INFO] Setting up backend...
echo [INFO] Installing Go dependencies...
go mod tidy

REM Create config file if it doesn't exist
if not exist "config.yaml" (
    echo [INFO] Creating config.yaml...
    (
        echo server:
        echo   port: "8080"
        echo   host: "localhost"
        echo.
        echo database:
        echo   host: "localhost"
        echo   port: "3306"
        echo   user: "root"
        echo   password: ""
        echo   dbname: "inventory_management"
        echo   sslmode: "false"
        echo.
        echo auth:
        echo   jwt_secret: "your-super-secret-jwt-key-change-in-production"
        echo   jwt_expiration: 3600
        echo   refresh_secret: "your-super-secret-refresh-key-change-in-production"
        echo.
        echo s3:
        echo   endpoint: "localhost:9000"
        echo   access_key_id: "minioadmin"
        echo   secret_access_key: "minioadmin"
        echo   bucket_name: "inventory-management"
        echo   region: "us-east-1"
        echo   use_ssl: false
        echo.
        echo email:
        echo   api_key: "your-resend-api-key"
        echo   from_email: "noreply@yourcompany.com"
        echo   from_name: "Inventory Management System"
        echo   template_dir: "./templates/email"
        echo.
        echo monitoring:
        echo   sentry_dsn: "your-sentry-dsn"
        echo   datadog:
        echo     api_key: "your-datadog-api-key"
        echo     app_key: "your-datadog-app-key"
    ) > config.yaml
    echo [WARNING] Please update config.yaml with your actual configuration values.
)

echo [INFO] Backend setup completed.

REM Setup frontend
echo [INFO] Setting up frontend...
cd frontend

REM Install Node.js dependencies
echo [INFO] Installing Node.js dependencies...
npm install

REM Create environment file if it doesn't exist
if not exist ".env.local" (
    echo [INFO] Creating .env.local...
    (
        echo # API Configuration
        echo NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
        echo NEXT_PUBLIC_WS_URL=ws://localhost:8080
        echo.
        echo # NextAuth Configuration
        echo NEXTAUTH_URL=http://localhost:3000
        echo NEXTAUTH_SECRET=your-nextauth-secret-here
        echo.
        echo # Optional: Sentry Configuration
        echo NEXT_PUBLIC_SENTRY_DSN=your-sentry-dsn-here
        echo.
        echo # Optional: Analytics
        echo NEXT_PUBLIC_ANALYTICS_ID=your-analytics-id-here
    ) > .env.local
    echo [WARNING] Please update .env.local with your actual configuration values.
)

cd ..
echo [INFO] Frontend setup completed.

echo.
echo ==========================================
echo [INFO] Setup completed successfully!
echo ==========================================
echo.
echo Next steps:
echo 1. Update config.yaml with your configuration
echo 2. Update frontend/.env.local with your configuration
echo 3. Start the backend: go run main.go
echo 4. Start the frontend: cd frontend ^&^& npm run dev
echo 5. Open http://localhost:3000 in your browser
echo.
echo For Docker deployment:
echo 1. Run: docker-compose up -d
echo 2. Open http://localhost:3000 in your browser
echo.
pause
