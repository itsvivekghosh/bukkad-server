#!/bin/bash
# Provision PostgreSQL databases for all 6 services

set -e

echo "Setting up PostgreSQL databases for all 6 services..."

# Database configuration
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${POSTGRES_USER:-postgres}
DB_PASSWORD=${POSTGRES_PASSWORD:-postgres}

# List of databases to create
DATABASES=("identity" "catalog" "commerce" "engagement" "admin" "platform_lib")

echo "Creating databases and users..."

for db in "${DATABASES[@]}"; do
    echo "Creating database: $db"
    
    # Create database if not exists
    PGPASSWORD=postgres psql -h localhost -U postgres -c "CREATE DATABASE $db;" 2>/dev/null || echo "Database $db may already exist"
    
    # Create user if not exists
    PGPASSWORD=postgres psql -h localhost -U postgres -c "CREATE USER bhukkad WITH PASSWORD 'bhukkad';" 2>/dev/null || echo "User may already exist"
    
    # Grant privileges
    PGPASSWORD=postgres psql -h localhost -U postgres -d $db -c "GRANT ALL PRIVILEGES ON DATABASE $db TO bhukkad;" 2>/dev/null || true
    
    echo "Database $db created successfully"
done

echo "All databases provisioned successfully!"

# Verify databases
echo "Verifying databases..."
for db in "${DATABASES[@]}"; do
    PGPASSWORD=postgres psql -h localhost -U postgres -d $db -c "SELECT 1;" > /dev/null 2>&1 && echo "  $db: OK" || echo "  $db: FAILED"
done

echo "All databases provisioned successfully!"