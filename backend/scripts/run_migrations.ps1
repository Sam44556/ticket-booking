# PowerShell Database Migration Runner Script
# This script runs all SQL migrations in order

$ErrorActionPreference = "Stop"

Write-Host "=== Ticket Booking System - Database Migration ===" -ForegroundColor Yellow
Write-Host ""

# Load .env file if it exists
if (Test-Path ".env") {
    Get-Content ".env" | ForEach-Object {
        if ($_ -match '^\s*([^#][^=]*)\s*=\s*(.*)$') {
            $name = $matches[1].Trim()
            $value = $matches[2].Trim()
            [Environment]::SetEnvironmentVariable($name, $value, "Process")
        }
    }
}

# Check if DATABASE_URL is set
$DATABASE_URL = $env:DATABASE_URL
if (-not $DATABASE_URL) {
    Write-Host "Error: DATABASE_URL environment variable is not set" -ForegroundColor Red
    Write-Host "Please set it in your .env file"
    exit 1
}

Write-Host "✓ DATABASE_URL found" -ForegroundColor Green

# Parse DATABASE_URL
# Format: postgres://username:password@host:port/database?params
$urlPattern = 'postgres(?:ql)?://([^:]+):([^@]+)@([^:]+):(\d+)/([^?]+)'
if ($DATABASE_URL -match $urlPattern) {
    $username = $matches[1]
    $password = $matches[2]
    $host = $matches[3]
    $port = $matches[4]
    $database = $matches[5]
} else {
    Write-Host "Error: Invalid DATABASE_URL format" -ForegroundColor Red
    exit 1
}

Write-Host "✓ Connecting to: $host:$port/$database as $username" -ForegroundColor Green
Write-Host ""

# Set password environment variable for psql
$env:PGPASSWORD = $password

# Check if psql is available
try {
    $null = Get-Command psql -ErrorAction Stop
} catch {
    Write-Host "Error: psql command not found" -ForegroundColor Red
    Write-Host "Please install PostgreSQL client tools and add to PATH"
    exit 1
}

# Test connection
Write-Host "Testing database connection..."
try {
    $testResult = psql -h $host -p $port -U $username -d $database -c "SELECT 1" 2>&1
    if ($LASTEXITCODE -ne 0) {
        throw "Connection failed"
    }
    Write-Host "✓ Database connection successful" -ForegroundColor Green
    Write-Host ""
} catch {
    Write-Host "Error: Cannot connect to database" -ForegroundColor Red
    Write-Host "Please check your DATABASE_URL and ensure PostgreSQL is running"
    exit 1
}

# Run migrations
Write-Host "Running migrations..."
Write-Host "===================="

$migrationsDir = "migrations"
$migrations = Get-ChildItem -Path $migrationsDir -Filter "*.sql" | Sort-Object Name

foreach ($migration in $migrations) {
    Write-Host ""
    Write-Host "Running: $($migration.Name)" -ForegroundColor Yellow
    
    try {
        $result = psql -h $host -p $port -U $username -d $database -f $migration.FullName 2>&1
        if ($LASTEXITCODE -ne 0) {
            throw "Migration failed"
        }
        Write-Host "✓ $($migration.Name) completed successfully" -ForegroundColor Green
    } catch {
        Write-Host "✗ $($migration.Name) failed" -ForegroundColor Red
        Write-Host $result
        exit 1
    }
}

Write-Host ""
Write-Host "===================="
Write-Host "✓ All migrations completed successfully!" -ForegroundColor Green
Write-Host ""

# Clean up
Remove-Item Env:\PGPASSWORD
