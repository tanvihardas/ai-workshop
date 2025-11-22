# Docker Makefile Usage

This Makefile allows you to build and run Docker containers without using docker-compose.

## Prerequisites

- Docker installed and running
- Make installed (for Windows: use WSL, Git Bash, or install via Chocolatey: `choco install make`)

## Quick Start

### Build and Run Container
```bash
make docker-run
```

This will:
1. Build the Docker image
2. Run the container with all necessary environment variables
3. Mount the Firebase service account file

### Other Useful Commands

```bash
# Build Docker image only
make docker-build

# Stop the container
make docker-stop

# Remove the container
make docker-rm

# View container logs
make docker-logs

# Open shell in container
make docker-shell

# Clean up (remove container and image)
make docker-clean

# Rebuild and restart
make docker-rebuild
```

## Environment Variables

You can override default values by setting environment variables or creating a `.env` file:

```bash
# Example: Run with custom port
PORT=3000 make docker-run

# Example: Use different Firebase project
FIREBASE_PROJECT_ID=my-project make docker-run
```

### Available Variables:
- `IMAGE_NAME` - Docker image name (default: `ai-workshop-app`)
- `CONTAINER_NAME` - Container name (default: `ai-workshop-container`)
- `PORT` - Host port to map (default: `8080`)
- `FIREBASE_SERVICE_ACCOUNT` - Path to Firebase service account JSON (default: `./firebase-service-account.json`)
- `FIRESTORE_SUBCOLLECTION_ID` - Firestore subcollection ID (default: `workshop-2024`)
- `ADMIN_PASSWORD` - Admin password (default: `1712`)
- `JWT_SECRET` - JWT secret key (default: `etgw4vgfddbg`)
- `FIREBASE_PROJECT_ID` - Firebase project ID (default: `ai-workshop`)

## Windows Users

If `make` is not available, you can:

1. **Install Make via Chocolatey:**
   ```powershell
   choco install make
   ```

2. **Use Git Bash** (includes Make)

3. **Use WSL** (Windows Subsystem for Linux)

4. **Run Docker commands directly:**
   ```powershell
   # Build
   docker build -t ai-workshop-app .

   # Run
   docker run -d --name ai-workshop-container -p 8080:8080 -e FIREBASE_SERVICE_ACCOUNT=/app/firebase-service-account.json -e FIRESTORE_SUBCOLLECTION_ID=workshop-2024 -e ADMIN_PASSWORD=1712 -e JWT_SECRET=etgw4vgfddbg -e PORT=8080 -e FIREBASE_PROJECT_ID=ai-workshop -e ENV=production -v "${PWD}/firebase-service-account.json:/app/firebase-service-account.json:ro" --restart unless-stopped ai-workshop-app
   ```

## Notes

- Ensure `firebase-service-account.json` exists in the project root before running
- The container runs in detached mode (`-d`) by default
- Container will auto-restart unless stopped (`--restart unless-stopped`)
- Port 8080 is exposed by default (change via `PORT` variable)

