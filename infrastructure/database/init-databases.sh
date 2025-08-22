#!/bin/bash

# Database Initialization Script for E-Commerce Platform
# This script creates all databases and runs migrations

set -e

echo "🚀 Starting database initialization..."

# Database configuration
DB_USER=${DB_USER:-postgres}
DB_PASSWORD=${DB_PASSWORD:-password}
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}

# Database names
DATABASES=("user_service" "product_service" "order_service" "payment_service")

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

# Function to wait for PostgreSQL to be ready
wait_for_postgres() {
    print_status "Waiting for PostgreSQL to be ready..."
    
    until PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -U $DB_USER -p $DB_PORT -d postgres -c '\q' >/dev/null 2>&1; do
        print_status "PostgreSQL is unavailable - sleeping for 5 seconds..."
        sleep 5
    done
    
    print_success "PostgreSQL is ready!"
}

# Function to create database
create_database() {
    local db_name=$1
    
    print_status "Creating database: $db_name"
    
    if PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -U $DB_USER -p $DB_PORT -d postgres -c "SELECT 1 FROM pg_database WHERE datname = '$db_name'" | grep -q 1; then
        print_warning "Database $db_name already exists. Dropping and recreating..."
        PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -U $DB_USER -p $DB_PORT -d postgres -c "DROP DATABASE $db_name;"
    fi
    
    PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -U $DB_USER -p $DB_PORT -d postgres -c "CREATE DATABASE $db_name;"
    print_success "Database $db_name created successfully!"
}

# Function to run migrations
run_migrations() {
    local db_name=$1
    local migration_file=$2
    
    print_status "Running migrations for $db_name..."
    
    if [ -f "$migration_file" ]; then
        PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -U $DB_USER -p $DB_PORT -d $db_name -f "$migration_file"
        print_success "Migrations completed for $db_name!"
    else
        print_error "Migration file $migration_file not found!"
        exit 1
    fi
}

# Function to verify database setup
verify_database() {
    local db_name=$1
    
    print_status "Verifying database: $db_name"
    
    # Check if database exists
    if ! PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -U $DB_USER -p $DB_PORT -d postgres -c "SELECT 1 FROM pg_database WHERE datname = '$db_name'" | grep -q 1; then
        print_error "Database $db_name does not exist!"
        return 1
    fi
    
    # Check if tables exist (basic verification)
    local table_count=$(PGPASSWORD=$DB_PASSWORD psql -h $DB_HOST -U $DB_USER -p $DB_PORT -d $db_name -t -c "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'public';" | tr -d ' ')
    
    if [ "$table_count" -gt 0 ]; then
        print_success "Database $db_name verified with $table_count tables!"
        return 0
    else
        print_error "Database $db_name has no tables!"
        return 1
    fi
}

# Main execution
main() {
    print_status "Starting database initialization for E-Commerce Platform..."
    
    # Wait for PostgreSQL
    wait_for_postgres
    
    # Create all databases
    for db in "${DATABASES[@]}"; do
        create_database "$db"
    done
    
    # Run migrations for each database
    print_status "Running database migrations..."
    
    # User Service
    run_migrations "user_service" "001_create_user_service_tables.sql"
    
    # Product Service
    run_migrations "product_service" "002_create_product_service_tables.sql"
    
    # Order Service
    run_migrations "order_service" "003_create_order_service_tables.sql"
    
    # Payment Service
    run_migrations "payment_service" "004_create_payment_service_tables.sql"
    
    # Verify all databases
    print_status "Verifying database setup..."
    local all_good=true
    
    for db in "${DATABASES[@]}"; do
        if ! verify_database "$db"; then
            all_good=false
        fi
    done
    
    if [ "$all_good" = true ]; then
        print_success "🎉 All databases initialized successfully!"
        echo ""
        echo "📊 Database Summary:"
        echo "  - User Service: user_service database"
        echo "  - Product Service: product_service database"
        echo "  - Order Service: order_service database"
        echo "  - Payment Service: payment_service database"
        echo ""
        echo "👤 Default Users Created:"
        echo "  - Admin: admin@ecommerce.com / admin123"
        echo "  - Customer: customer@ecommerce.com / customer123"
        echo ""
        echo "📦 Sample Data Includes:"
        echo "  - 5 product categories"
        echo "  - 5 sample products with attributes and images"
        echo "  - 4 shipping methods"
        echo "  - 5 payment methods with configurations"
        echo ""
        echo "🚀 You can now start your services!"
    else
        print_error "❌ Some databases failed verification!"
        exit 1
    fi
}

# Run main function
main "$@"
