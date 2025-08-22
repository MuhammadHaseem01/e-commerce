#!/bin/bash

# E-Commerce Go Platform Setup Script
# This script automates the entire setup process

set -e

echo "🚀 E-Commerce Go Platform Setup Script"
echo "========================================"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Function to check prerequisites
check_prerequisites() {
    print_status "Checking prerequisites..."
    
    local missing_commands=()
    
    # Check Go
    if ! command_exists go; then
        missing_commands+=("Go (https://golang.org/dl/)")
    else
        local go_version=$(go version | awk '{print $3}')
        print_success "Go found: $go_version"
    fi
    
    # Check Node.js
    if ! command_exists node; then
        missing_commands+=("Node.js (https://nodejs.org/)")
    else
        local node_version=$(node --version)
        print_success "Node.js found: $node_version"
    fi
    
    # Check Docker
    if ! command_exists docker; then
        missing_commands+=("Docker (https://docs.docker.com/get-docker/)")
    else
        local docker_version=$(docker --version)
        print_success "Docker found: $docker_version"
    fi
    
    # Check Docker Compose
    if ! command_exists docker-compose; then
        missing_commands+=("Docker Compose (https://docs.docker.com/compose/install/)")
    else
        local compose_version=$(docker-compose --version)
        print_success "Docker Compose found: $compose_version"
    fi
    
    # Check PostgreSQL client
    if ! command_exists psql; then
        print_warning "PostgreSQL client not found. Install postgresql-client package."
    else
        print_success "PostgreSQL client found"
    fi
    
    if [ ${#missing_commands[@]} -ne 0 ]; then
        print_error "Missing required commands:"
        for cmd in "${missing_commands[@]}"; do
            echo "  - $cmd"
        done
        echo ""
        echo "Please install the missing commands and run this script again."
        exit 1
    fi
    
    print_success "All prerequisites are satisfied!"
}

# Function to setup environment
setup_environment() {
    print_status "Setting up environment..."
    
    # Copy environment file
    if [ ! -f .env ]; then
        if [ -f env.development ]; then
            cp env.development .env
            print_success "Environment file created from env.development"
        else
            print_error "No environment template found. Please create .env file manually."
            exit 1
        fi
    else
        print_warning "Environment file .env already exists"
    fi
    
    # Make setup script executable
    chmod +x infrastructure/database/init-databases.sh
    print_success "Database initialization script made executable"
}

# Function to install Go dependencies
install_go_deps() {
    print_status "Installing Go dependencies..."
    
    cd backend
    go mod tidy
    go mod download
    cd ..
    
    print_success "Go dependencies installed!"
}

# Function to install frontend dependencies
install_frontend_deps() {
    print_status "Installing frontend dependencies..."
    
    cd frontend
    npm install
    cd ..
    
    print_success "Frontend dependencies installed!"
}

# Function to start infrastructure services
start_infrastructure() {
    print_status "Starting infrastructure services..."
    
    # Start only infrastructure services
    docker-compose up -d consul redis user-db product-db order-db payment-db prometheus grafana elasticsearch kibana rabbitmq jaeger
    
    print_status "Waiting for services to be ready..."
    sleep 30
    
    print_success "Infrastructure services started!"
}

# Function to setup databases
setup_databases() {
    print_status "Setting up databases..."
    
    # Wait for PostgreSQL to be ready
    print_status "Waiting for PostgreSQL to be ready..."
    until docker-compose exec -T user-db pg_isready -U postgres >/dev/null 2>&1; do
        print_status "PostgreSQL is unavailable - sleeping for 5 seconds..."
        sleep 5
    done
    
    # Run database initialization
    cd infrastructure/database
    ./init-databases.sh
    cd ../..
    
    print_success "Databases setup completed!"
}

# Function to build services
build_services() {
    print_status "Building Go services..."
    
    make build
    
    print_success "Services built successfully!"
}

# Function to start all services
start_services() {
    print_status "Starting all services..."
    
    docker-compose up -d
    
    print_success "All services started!"
}

# Function to show status
show_status() {
    print_status "Checking service status..."
    
    docker-compose ps
    
    echo ""
    print_success "🎉 Setup completed successfully!"
    echo ""
    echo "📊 Service URLs:"
    echo "  - Frontend: http://localhost:80"
    echo "  - API Gateway: http://localhost:3000"
    echo "  - Grafana: http://localhost:3001 (admin/admin)"
    echo "  - Prometheus: http://localhost:9090"
    echo "  - Consul: http://localhost:8500"
    echo "  - Kibana: http://localhost:5601"
    echo "  - RabbitMQ: http://localhost:15672 (admin/admin)"
    echo "  - Jaeger: http://localhost:16686"
    echo ""
    echo "👤 Default Users:"
    echo "  - Admin: admin@ecommerce.com / admin123"
    echo "  - Customer: customer@ecommerce.com / customer123"
    echo ""
    echo "🔧 Useful Commands:"
    echo "  - View logs: make docker-logs"
    echo "  - Stop services: make docker-down"
    echo "  - Restart services: make docker-up"
    echo "  - Health check: make health-check"
    echo "  - Monitor: make monitor"
    echo ""
    echo "🚀 You can now start developing!"
}

# Function to run tests
run_tests() {
    print_status "Running tests..."
    
    make test
    
    print_success "Tests completed!"
}

# Main execution
main() {
    echo ""
    
    # Check prerequisites
    check_prerequisites
    
    # Setup environment
    setup_environment
    
    # Install dependencies
    install_go_deps
    install_frontend_deps
    
    # Start infrastructure
    start_infrastructure
    
    # Setup databases
    setup_databases
    
    # Build services
    build_services
    
    # Start all services
    start_services
    
    # Show status
    show_status
    
    # Ask if user wants to run tests
    echo ""
    read -p "Do you want to run tests? (y/n): " -n 1 -r
    echo ""
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        run_tests
    fi
    
    echo ""
    print_success "Setup completed! Happy coding! 🎉"
}

# Check if script is run with arguments
if [ "$1" = "quick" ]; then
    print_status "Running quick setup (skipping tests)..."
    # Run main without tests
    check_prerequisites
    setup_environment
    install_go_deps
    install_frontend_deps
    start_infrastructure
    setup_databases
    build_services
    start_services
    show_status
elif [ "$1" = "help" ]; then
    echo "Usage: $0 [option]"
    echo ""
    echo "Options:"
    echo "  (no option)  Full setup with tests"
    echo "  quick        Quick setup without tests"
    echo "  help         Show this help message"
    echo ""
    echo "Examples:"
    echo "  $0           # Full setup"
    echo "  $0 quick     # Quick setup"
    echo "  $0 help      # Show help"
else
    # Run main function
    main "$@"
fi
