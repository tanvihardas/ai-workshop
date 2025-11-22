# Quick Start Guide

## ✅ Issues Fixed

1. **Environment Configuration**: Fixed `FIREBASE_PROJECT_ID` in `env.example` (was incorrectly set to a file path)
2. **Go Module Structure**: Moved `go.mod` and `go.sum` to `backend/` directory for proper module resolution
3. **Service Account Path**: Updated to use the correct path: `C:\Users\Asus\Downloads\service-account.json`
4. **Project ID**: Extracted and set to: `india-tech-meetup-2025`

## 🚀 Starting the Application

### Option 1: Use the Startup Script (Recommended)

```powershell
.\start.ps1
```

This script will:
- Load environment variables from `.env`
- Start the backend server
- Start the frontend development server

### Option 2: Manual Start

**Terminal 1 - Backend:**
```powershell
cd backend
$env:FIREBASE_SERVICE_ACCOUNT="C:\Users\Asus\Downloads\service-account.json"
$env:FIRESTORE_SUBCOLLECTION_ID="workshop-2024"
$env:ADMIN_PASSWORD="1712"
$env:JWT_SECRET="etgw4vgfddbg"
$env:PORT="8080"
$env:FIREBASE_PROJECT_ID="india-tech-meetup-2025"
go run main.go
```

**Terminal 2 - Frontend:**
```powershell
npm run dev
```

## 📍 Access Points

- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **Admin Login**: Use password `1712` (from footer)

## 🔧 Configuration

All configuration is in `.env` file:
- `FIREBASE_SERVICE_ACCOUNT`: Path to Firebase service account JSON
- `FIRESTORE_SUBCOLLECTION_ID`: Workshop identifier
- `ADMIN_PASSWORD`: Admin login password
- `JWT_SECRET`: JWT signing secret
- `FIREBASE_PROJECT_ID`: Firebase project ID

## 📝 Notes

- Frontend is currently running on port 3000 ✓
- Backend should start on port 8080
- If backend fails to start, check:
  1. Firebase service account file exists at the specified path
  2. Firestore is enabled in your Firebase project
  3. All environment variables are set correctly

## 🐛 Troubleshooting

If the backend doesn't start:
1. Check the backend terminal for error messages
2. Verify the service account file path is correct
3. Ensure Firestore is enabled in Firebase Console
4. Check that port 8080 is not already in use

