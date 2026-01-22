$ErrorActionPreference = "Stop"

Write-Host "Building client for Windows (Static linked GUI mode)..."

# Ensure icon generation
if (Test-Path "client/icon/generate_icon.ps1") {
    powershell -ExecutionPolicy Bypass -File client/icon/generate_icon.ps1
}

# Ensure rsrc embedding
# Check if rsrc is available
if (Get-Command "rsrc" -ErrorAction SilentlyContinue) {
    rsrc -ico client/icon/icon.ico -o cmd/client/rsrc_windows.syso
} else {
    Write-Warning "rsrc tool not found. Skipping resource embedding (icon will not show in Explorer)."
}

# Set environment variables for the build
$env:CGO_ENABLED = '1'
$env:GOOS = 'windows'
$env:GOARCH = 'amd64'

# Build
Write-Host "Running go build..."
go build -ldflags "-s -w -H=windowsgui -extldflags '-static'" -o bin/vhtunnel.exe ./cmd/client

if ($LASTEXITCODE -eq 0) {
    Write-Host "Build success!"
} else {
    Write-Error "Build failed."
    exit 1
}
