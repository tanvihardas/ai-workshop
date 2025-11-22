#!/bin/bash

echo "Setting up AppDirect India AI Workshop..."

# Check if Node.js is installed
if ! command -v node &> /dev/null; then
    echo "Error: Node.js is not installed. Please install Node.js 18+ first."
    exit 1
fi

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed. Please install Go 1.21+ first."
    exit 1
fi

# Install frontend dependencies
echo "Installing frontend dependencies..."
npm install

# Install backend dependencies
echo "Installing backend dependencies..."
go mod download
go mod tidy

# Check for Firebase service account
if [ ! -f "firebase-service-account.json" ]; then
    echo "Warning: firebase-service-account.json not found."
    echo "Please download your Firebase service account JSON file and place it in the project root."
fi

# Create .env file if it doesn't exist
if [ ! -f ".env" ]; then
    if [ -f "env.example" ]; then
        echo "Creating .env file from env.example..."
        cp env.example .env
        echo ".env file created from env.example. Please update it with your actual values."
    else
        echo "Warning: env.example not found. Creating .env with default values..."
        cat > .env << EOF
FIREBASE_SERVICE_ACCOUNT=./firebase-service-account.json
FIRESTORE_SUBCOLLECTION_ID=workshop-2024
ADMIN_PASSWORD=change-this-password
JWT_SECRET=change-this-secret
PORT=8080
FIREBASE_PROJECT_ID=your-project-id
EOF
        echo ".env file created. Please update it with your actual values."
    fi
fi

echo "Setup complete!"
echo ""
echo "Next steps:"
echo "1. Update .env file with your Firebase credentials and admin password"
echo "2. Place your firebase-service-account.json file in the project root"
echo "3. Run 'npm run dev' in one terminal for frontend"
echo "4. Run 'cd backend && go run main.go' in another terminal for backend"

