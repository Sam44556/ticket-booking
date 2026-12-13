#!/usr/bin/env pwsh
# Generate Swagger documentation

Write-Host "🔄 Generating Swagger documentation..." -ForegroundColor Cyan

# Add Go bin to PATH if not already there
$goBinPath = Join-Path $env:USERPROFILE "go\bin"
if ($env:PATH -notlike "*$goBinPath*") {
    $env:PATH += ";$goBinPath"
}

# Navigate to backend directory
Set-Location $PSScriptRoot\..

# Check if swag is installed
$swagInstalled = Get-Command swag -ErrorAction SilentlyContinue
if (-not $swagInstalled) {
    Write-Host "❌ Swag CLI not found. Installing..." -ForegroundColor Yellow
    go install github.com/swaggo/swag/cmd/swag@latest
    
    if ($LASTEXITCODE -ne 0) {
        Write-Host "❌ Failed to install swag" -ForegroundColor Red
        exit 1
    }
    Write-Host "✅ Swag installed successfully" -ForegroundColor Green
}

# Generate Swagger docs
Write-Host "📝 Parsing API annotations..." -ForegroundColor Cyan
swag init -g ./cmd/api/main.go -o ./docs --parseInternal --parseDependency

if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Swagger generation failed" -ForegroundColor Red
    exit 1
}

Write-Host "✅ Swagger documentation generated successfully!" -ForegroundColor Green
Write-Host "📍 Access Swagger UI at: http://localhost:8080/swagger/index.html" -ForegroundColor Cyan
