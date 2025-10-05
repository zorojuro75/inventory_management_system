#!/bin/bash

# Inventory Management System Setup Script
# This script sets up the development environment

set -e

echo "🚀 Setting up Inventory Management System..."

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

# Check if required tools are installed
check_requirements() {
    print_status "Checking requirements..."
    
    # Check Go
    if ! command -v go &> /dev/null; then
        print_error "Go is not installed. Please install Go 1.21 or later."
        exit 1
    fi
    
    # Check Node.js
    if ! command -v node &> /dev/null; then
        print_error "Node.js is not installed. Please install Node.js 18 or later."
        exit 1
    fi
    
    # Check MySQL
    if ! command -v mysql &> /dev/null; then
        print_warning "MySQL is not installed. You'll need to install MySQL 8.0 or later."
    fi
    
    print_status "Requirements check completed."
}

# Setup backend
setup_backend() {
    print_status "Setting up backend..."
    
    # Install Go dependencies
    print_status "Installing Go dependencies..."
    go mod tidy
    
    # Create config file if it doesn't exist
    if [ ! -f "config.yaml" ]; then
        print_status "Creating config.yaml..."
        cat > config.yaml << EOF
server:
  port: "8080"
  host: "localhost"

database:
  host: "localhost"
  port: "3306"
  user: "root"
  password: ""
  dbname: "inventory_management"
  sslmode: "false"

auth:
  jwt_secret: "your-super-secret-jwt-key-change-in-production"
  jwt_expiration: 3600
  refresh_secret: "your-super-secret-refresh-key-change-in-production"

s3:
  endpoint: "localhost:9000"
  access_key_id: "minioadmin"
  secret_access_key: "minioadmin"
  bucket_name: "inventory-management"
  region: "us-east-1"
  use_ssl: false

email:
  api_key: "your-resend-api-key"
  from_email: "noreply@yourcompany.com"
  from_name: "Inventory Management System"
  template_dir: "./templates/email"

monitoring:
  sentry_dsn: "your-sentry-dsn"
  datadog:
    api_key: "your-datadog-api-key"
    app_key: "your-datadog-app-key"
EOF
        print_warning "Please update config.yaml with your actual configuration values."
    fi
    
    print_status "Backend setup completed."
}

# Setup frontend
setup_frontend() {
    print_status "Setting up frontend..."
    
    cd frontend
    
    # Install Node.js dependencies
    print_status "Installing Node.js dependencies..."
    npm install
    
    # Create environment file if it doesn't exist
    if [ ! -f ".env.local" ]; then
        print_status "Creating .env.local..."
        cat > .env.local << EOF
# API Configuration
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
NEXT_PUBLIC_WS_URL=ws://localhost:8080

# NextAuth Configuration
NEXTAUTH_URL=http://localhost:3000
NEXTAUTH_SECRET=your-nextauth-secret-here

# Optional: Sentry Configuration
NEXT_PUBLIC_SENTRY_DSN=your-sentry-dsn-here

# Optional: Analytics
NEXT_PUBLIC_ANALYTICS_ID=your-analytics-id-here
EOF
        print_warning "Please update .env.local with your actual configuration values."
    fi
    
    cd ..
    print_status "Frontend setup completed."
}

# Setup database
setup_database() {
    print_status "Setting up database..."
    
    # Check if MySQL is running
    if ! pgrep -x "mysqld" > /dev/null; then
        print_warning "MySQL is not running. Please start MySQL and run this script again."
        return 1
    fi
    
    # Create database
    print_status "Creating database..."
    mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS inventory_management;"
    
    print_status "Database setup completed."
}

# Main setup function
main() {
    echo "=========================================="
    echo "  Inventory Management System Setup"
    echo "=========================================="
    echo
    
    check_requirements
    setup_backend
    setup_frontend
    
    # Ask if user wants to setup database
    read -p "Do you want to setup the database now? (y/n): " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        setup_database
    fi
    
    echo
    echo "=========================================="
    print_status "Setup completed successfully!"
    echo "=========================================="
    echo
    echo "Next steps:"
    echo "1. Update config.yaml with your configuration"
    echo "2. Update frontend/.env.local with your configuration"
    echo "3. Start the backend: go run main.go"
    echo "4. Start the frontend: cd frontend && npm run dev"
    echo "5. Open http://localhost:3000 in your browser"
    echo
    echo "For Docker deployment:"
    echo "1. Run: docker-compose up -d"
    echo "2. Open http://localhost:3000 in your browser"
    echo
}

# Run main function
main "$@"
