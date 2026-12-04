#!/bin/bash

# Database Migration Runner Script
# This script runs all SQL migrations in order

set -e  # Exit on error

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}=== Ticket Booking System - Database Migration ===${NC}\n"

# Check if DATABASE_URL is set
if [ -z "$DATABASE_URL" ]; then
    echo -e "${RED}Error: DATABASE_URL environment variable is not set${NC}"
    echo "Please set it in your .env file or export it:"
    echo "export DATABASE_URL='postgres://user:password@localhost:5432/ticket_booking?sslmode=disable'"
    exit 1
fi

echo -e "${GREEN}✓ DATABASE_URL found${NC}"

# Parse DATABASE_URL to get connection parameters
# Format: postgres://username:password@host:port/database

# Extract components using parameter expansion
DB_URL_TEMP="${DATABASE_URL#postgres://}"
DB_URL_TEMP="${DB_URL_TEMP#postgresql://}"

# Get user:password part
USER_PASS="${DB_URL_TEMP%%@*}"
USERNAME="${USER_PASS%%:*}"
PASSWORD="${USER_PASS#*:}"

# Get host:port/database part
HOST_DB="${DB_URL_TEMP#*@}"
HOST_PORT="${HOST_DB%%/*}"
HOST="${HOST_PORT%%:*}"
PORT="${HOST_PORT#*:}"

# Remove query parameters
DATABASE="${HOST_DB#*/}"
DATABASE="${DATABASE%%\?*}"

echo -e "${GREEN}✓ Connecting to: $HOST:$PORT/$DATABASE as $USERNAME${NC}\n"

# Set password for psql
export PGPASSWORD="$PASSWORD"

# Check if psql is available
if ! command -v psql &> /dev/null; then
    echo -e "${RED}Error: psql command not found${NC}"
    echo "Please install PostgreSQL client tools"
    exit 1
fi

# Test connection
echo "Testing database connection..."
if ! psql -h "$HOST" -p "$PORT" -U "$USERNAME" -d "$DATABASE" -c "SELECT 1" > /dev/null 2>&1; then
    echo -e "${RED}Error: Cannot connect to database${NC}"
    echo "Please check your DATABASE_URL and ensure PostgreSQL is running"
    exit 1
fi
echo -e "${GREEN}✓ Database connection successful${NC}\n"

# Run migrations
echo "Running migrations..."
echo "===================="

MIGRATIONS_DIR="migrations"

for migration in $(ls $MIGRATIONS_DIR/*.sql | sort); do
    filename=$(basename "$migration")
    echo -e "\n${YELLOW}Running: $filename${NC}"
    
    if psql -h "$HOST" -p "$PORT" -U "$USERNAME" -d "$DATABASE" -f "$migration"; then
        echo -e "${GREEN}✓ $filename completed successfully${NC}"
    else
        echo -e "${RED}✗ $filename failed${NC}"
        exit 1
    fi
done

echo -e "\n===================="
echo -e "${GREEN}✓ All migrations completed successfully!${NC}\n"

# Unset password
unset PGPASSWORD
