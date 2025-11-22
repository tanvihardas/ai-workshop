# PowerShell setup script for Windows

Write-Host "Setting up AppDirect India AI Workshop..." -ForegroundColor Green

# Check if Node.js is installed
if (-not (Get-Command node -ErrorAction SilentlyContinue)) {
    Write-Host "Error: Node.js is not installed. Please install Node.js 18+ first." -ForegroundColor Red
    exit 1
}

# Check if Go is installed
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Host "Error: Go is not installed. Please install Go 1.21+ first." -ForegroundColor Red
    exit 1
}

# Install frontend dependencies
Write-Host "Installing frontend dependencies..." -ForegroundColor Yellow
npm install

# Install backend dependencies
Write-Host "Installing backend dependencies..." -ForegroundColor Yellow
go mod download
go mod tidy

# Check for Firebase service account
if (-not (Test-Path "firebase-service-account.json")) {
    Write-Host "Warning: firebase-service-account.json not found." -ForegroundColor Yellow
    Write-Host "Please download your Firebase service account JSON file and place it in the project root." -ForegroundColor Yellow
}

# Create .env file if it doesn't exist
if (-not (Test-Path ".env")) {
    if (Test-Path "env.example") {
        Write-Host "Creating .env file from env.example..." -ForegroundColor Yellow
        Copy-Item "env.example" ".env"
        Write-Host ".env file created from env.example. Please update it with your actual values." -ForegroundColor Green
    } else {
        Write-Host "Warning: env.example not found. Creating .env with default values..." -ForegroundColor Yellow
        @"
FIREBASE_SERVICE_ACCOUNT=./firebase-service-account.json
FIRESTORE_SUBCOLLECTION_ID=workshop-2024
ADMIN_PASSWORD=change-this-password
JWT_SECRET=change-this-secret
PORT=8080
FIREBASE_PROJECT_ID=your-project-id
"@ | Out-File -FilePath ".env" -Encoding utf8
        Write-Host ".env file created. Please update it with your actual values." -ForegroundColor Green
    }
}

Write-Host "Setup complete!" -ForegroundColor Green
Write-Host ""
Write-Host "Next steps:" -ForegroundColor Cyan
Write-Host "1. Update .env file with your Firebase credentials and admin password"
Write-Host "2. Place your firebase-service-account.json file in the project root"
Write-Host "3. Run 'npm run dev' in one terminal for frontend"
Write-Host "4. Run 'cd backend && go run main.go' in another terminal for backend"

