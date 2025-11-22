# Backend startup script with error handling

Write-Host "Loading environment variables..." -ForegroundColor Yellow

# Load .env file
if (Test-Path ".env") {
    Get-Content .env | ForEach-Object {
        if ($_ -match '^\s*([^#][^=]+)=(.*)$') {
            $key = $matches[1].Trim()
            $value = $matches[2].Trim()
            $value = $value -replace '^["'']|["'']$', ''
            [Environment]::SetEnvironmentVariable($key, $value, "Process")
            Write-Host "  $key = $value" -ForegroundColor Gray
        }
    }
} else {
    Write-Host "Error: .env file not found!" -ForegroundColor Red
    exit 1
}

# Verify required variables
$requiredVars = @("FIREBASE_SERVICE_ACCOUNT", "FIRESTORE_SUBCOLLECTION_ID", "ADMIN_PASSWORD", "FIREBASE_PROJECT_ID")
$missing = @()
foreach ($var in $requiredVars) {
    $value = [Environment]::GetEnvironmentVariable($var, "Process")
    if ([string]::IsNullOrEmpty($value)) {
        $missing += $var
    }
}

if ($missing.Count -gt 0) {
    Write-Host "Error: Missing required environment variables: $($missing -join ', ')" -ForegroundColor Red
    exit 1
}

# Check if service account file exists
$serviceAccount = [Environment]::GetEnvironmentVariable("FIREBASE_SERVICE_ACCOUNT", "Process")
if (-not (Test-Path $serviceAccount)) {
    Write-Host "Error: Firebase service account file not found at: $serviceAccount" -ForegroundColor Red
    exit 1
}

Write-Host "`nStarting backend server..." -ForegroundColor Green
Write-Host "Backend will be available at: http://localhost:8080" -ForegroundColor Cyan
Write-Host "Press Ctrl+C to stop the server`n" -ForegroundColor Yellow

cd backend
go run main.go

