#!/bin/bash

# SIAKAD Backend - Migration Runner
# This script runs all database migrations in order

set -e

echo "🗄️  SIAKAD Database Migration Runner"
echo "===================================="
echo ""

# Database configuration
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-3306}"
DB_USER="${DB_USER:-root}"
DB_PASS="${DB_PASS:-}"
DB_NAME="${DB_NAME:-siakad}"

# Check if mysql client is available
if ! command -v mysql &> /dev/null; then
    echo "❌ Error: mysql client not found!"
    echo "Please install MySQL client first."
    exit 1
fi

echo "📋 Migration Info:"
echo "   Host: $DB_HOST:$DB_PORT"
echo "   Database: $DB_NAME"
echo "   User: $DB_USER"
echo ""

# Ask for confirmation
read -p "Continue with migrations? (y/n) " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "Migration cancelled."
    exit 0
fi

# Find all migration files
MIGRATION_DIR="./migrations"
MIGRATION_FILES=$(ls -1 $MIGRATION_DIR/*.sql 2>/dev/null | sort)

if [ -z "$MIGRATION_FILES" ]; then
    echo "❌ No migration files found in $MIGRATION_DIR"
    exit 1
fi

echo ""
echo "📂 Found migrations:"
echo "$MIGRATION_FILES" | while read file; do
    echo "   - $(basename $file)"
done
echo ""

# Build mysql command
MYSQL_CMD="mysql -h $DB_HOST -P $DB_PORT -u $DB_USER"
if [ ! -z "$DB_PASS" ]; then
    MYSQL_CMD="$MYSQL_CMD -p$DB_PASS"
fi
MYSQL_CMD="$MYSQL_CMD $DB_NAME"

# Test connection
echo "🔌 Testing database connection..."
if ! echo "SELECT 1;" | $MYSQL_CMD > /dev/null 2>&1; then
    echo "❌ Failed to connect to database!"
    echo "Please check your database credentials."
    exit 1
fi
echo "✅ Database connection successful!"
echo ""

# Run migrations
echo "🚀 Running migrations..."
echo ""

SUCCESS_COUNT=0
FAIL_COUNT=0

echo "$MIGRATION_FILES" | while read migration_file; do
    migration_name=$(basename $migration_file)
    
    echo -n "   Running $migration_name ... "
    
    if $MYSQL_CMD < "$migration_file" 2>&1 | grep -v "^$" > /tmp/migration_error.log; then
        if grep -i "error" /tmp/migration_error.log > /dev/null; then
            echo "❌ FAILED"
            echo "      Error: $(cat /tmp/migration_error.log)"
            FAIL_COUNT=$((FAIL_COUNT + 1))
        else
            echo "✅ SUCCESS"
            SUCCESS_COUNT=$((SUCCESS_COUNT + 1))
        fi
    else
        echo "✅ SUCCESS"
        SUCCESS_COUNT=$((SUCCESS_COUNT + 1))
    fi
done

echo ""
echo "📊 Migration Summary:"
echo "   Total: $(echo "$MIGRATION_FILES" | wc -l | tr -d ' ')"
echo "   Success: $SUCCESS_COUNT"
echo "   Failed: $FAIL_COUNT"
echo ""

if [ $FAIL_COUNT -eq 0 ]; then
    echo "✅ All migrations completed successfully!"
else
    echo "⚠️  Some migrations failed. Please check the errors above."
    exit 1
fi

echo ""
echo "🎉 Migration complete!"
