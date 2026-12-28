# Neon DB Migration Script
# Runs all 8 migrations to set up the ticket booking database schema

Write-Host "=== Neon DB Migration Script ===" -ForegroundColor Cyan
Write-Host ""

# Database connection details
$host_name = "ep-lingering-art-bez1qwjm-pooler.c-9.us-east-2.aws.neon.tech"
$user = "neondb_owner"
$db = "neondb"
$port = "5432"
$password = "npg_dCxRW42qNVtc"

# Set password environment variable
$env:PGPASSWORD = $password

# List of migrations in order
$migrations = @(
    "001_create_users_and_organizers.sql",
    "002_create_events.sql",
    "003_create_ticket_types.sql",
    "004_create_bookings.sql",
    "005_create_payments.sql",
    "006_create_tickets_and_checkins.sql",
    "007_create_organizer_balances.sql",
    "008_create_payouts.sql",
    "009_add_organizer_verification_document.sql"
)

$completed = 0
$failed = 0

# Run each migration
foreach ($migration in $migrations) {
    $migration_path = "migrations/$migration"
    
    Write-Host "[$($completed + $failed + 1)/8] Running: $migration" -ForegroundColor Yellow
    
    # Check if file exists
    if (-not (Test-Path $migration_path)) {
        Write-Host "❌ File not found: $migration_path" -ForegroundColor Red
        $failed++
        continue
    }
    
    # Run migration
    try {
        # Read migration file
        $sql_content = Get-Content $migration_path -Raw
        
        # Remove everything after "+goose Down"
        if ($sql_content -match '-- \+goose Down') {
            $sql_content = $sql_content -split '-- \+goose Down' | Select-Object -First 1
        }
        
        # Remove "+ goose Up" line
        $sql_content = $sql_content -replace '^\s*--\s*\+goose\s+Up\s*$', '' -replace '^--\s*\+goose\s+Up\s*$', ''
        
        # Remove blank lines at beginning/end
        $sql_content = $sql_content.Trim()
        
        # Write to temp file
        $temp_file = [System.IO.Path]::GetTempFileName() + ".sql"
        Set-Content -Path $temp_file -Value $sql_content -Encoding UTF8
        
        # Run migration, capture output
        $output = @()
        & psql -h $host_name -p $port -U $user -d $db -f $temp_file -v ON_ERROR_STOP=1 2>&1 | ForEach-Object { $output += $_ }
        
        # Clean up temp file
        Remove-Item $temp_file -Force
        
        if ($LASTEXITCODE -eq 0) {
            Write-Host "✅ $migration completed successfully" -ForegroundColor Green
            $completed++
        } else {
            Write-Host "❌ $migration failed" -ForegroundColor Red
            if ($output) {
                $output | Where-Object { $_ -match 'ERROR|error' } | ForEach-Object { Write-Host "  $_" -ForegroundColor Red }
            }
            $failed++
            # Continue to next migration to see all failures
        }
    } catch {
        Write-Host "❌ Exception in $migration : $_" -ForegroundColor Red
        $failed++
    }
}

Write-Host ""
Write-Host "=== Migration Summary ===" -ForegroundColor Cyan
Write-Host "Completed: $completed/$($migrations.Count)" -ForegroundColor Green
Write-Host "Failed: $failed" -ForegroundColor $(if ($failed -eq 0) { "Green" } else { "Red" })

if ($failed -eq 0) {
    Write-Host ""
    Write-Host "✅ All migrations completed successfully!" -ForegroundColor Green
    Write-Host "Your database schema is ready to use." -ForegroundColor Green
    Write-Host ""
    Write-Host "Verify tables:" -ForegroundColor Yellow
    Write-Host "psql -h $host_name -U $user -d $db -c '\dt'" -ForegroundColor Cyan
} else {
    Write-Host ""
    Write-Host "❌ Migration failed. Please check the errors above." -ForegroundColor Red
}

Write-Host ""
