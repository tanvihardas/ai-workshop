# Startup script for AppDirect AI Workshop

Write-Host "Starting AppDirect AI Workshop..." -ForegroundColor Green

# Load environment variables from .env file
if (Test-Path ".env") {
    Write-Host "Loading environment variables from .env..." -ForegroundColor Yellow
    Get-Content .env | ForEach-Object {
        if ($_ -match '^\s*([^#][^=]+)=(.*)$') {
            $key = $matches[1].Trim()
            $value = $matches[2].Trim()
            # Remove quotes if present
            $value = $value -replace '^["'']|["'']$', ''
            [Environment]::SetEnvironmentVariable($key, $value, "Process")
        }
    }
    Write-Host "Environment variables loaded." -ForegroundColor Green
} else {
    Write-Host "Warning: .env file not found. Using system environment variables." -ForegroundColor Yellow
}

# Check if service account file exists
$serviceAccount = [Environment]::GetEnvironmentVariable("FIREBASE_SERVICE_ACCOUNT", "Process")
if (-not (Test-Path $serviceAccount)) {
    Write-Host "Error: Firebase service account file not found at: $serviceAccount" -ForegroundColor Red
    Write-Host "Please update FIREBASE_SERVICE_ACCOUNT in .env file." -ForegroundColor Red
    exit 1
}

# Start backend
Write-Host "Starting backend server..." -ForegroundColor Yellow
$backendScript = @"
cd '$PWD\backend'
`$env:FIREBASE_SERVICE_ACCOUNT='$([Environment]::GetEnvironmentVariable("FIREBASE_SERVICE_ACCOUNT", "Process"))'
`$env:FIRESTORE_SUBCOLLECTION_ID='$([Environment]::GetEnvironmentVariable("FIRESTORE_SUBCOLLECTION_ID", "Process"))'
`$env:ADMIN_PASSWORD='$([Environment]::GetEnvironmentVariable("ADMIN_PASSWORD", "Process"))'
`$env:JWT_SECRET='$([Environment]::GetEnvironmentVariable("JWT_SECRET", "Process"))'
`$env:PORT='$([Environment]::GetEnvironmentVariable("PORT", "Process"))'
`$env:FIREBASE_PROJECT_ID='$([Environment]::GetEnvironmentVariable("FIREBASE_PROJECT_ID", "Process"))'
Write-Host 'Backend starting on port ' + `$env:PORT -ForegroundColor Cyan
Write-Host 'Press Ctrl+C to stop the server' -ForegroundColor Yellow
go run main.go
"@

Start-Process powershell -ArgumentList "-NoExit", "-Command", $backendScript

# Wait a bit for backend to start
Start-Sleep -Seconds 3

# Start frontend
Write-Host "Starting frontend development server..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$PWD'; npm run dev"

Write-Host ""
Write-Host "========================================" -ForegroundColor Green
Write-Host "Application started!" -ForegroundColor Green
Write-Host "Frontend: http://localhost:3000" -ForegroundColor Cyan
Write-Host "Backend API: http://localhost:8080" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Green
Write-Host ""
Write-Host "Press any key to exit this script (services will continue running)..." -ForegroundColor Yellow
$null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")

