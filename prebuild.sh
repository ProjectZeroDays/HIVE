#!/usr/bin/env bash

#
# HIVE Codespaces Prebuild Script
#
# Goals:
#  - Never break prebuild generation
#  - Cache Go modules
#  - Cache Node dependencies
#  - Build frontend when possible
#  - Compile backend when possible
#  - Detect missing components automatically
#  - Continue on recoverable failures
#

set +e

echo ""
echo "================================================="
echo " HIVE PREBUILD"
echo "================================================="
echo ""

ROOT_DIR="$(pwd)"

log() {
    echo "[PREBUILD] $1"
}

warn() {
    echo "[WARNING] $1"
}

########################################
# Toolchain Validation
########################################

log "Checking toolchain..."

if command -v go >/dev/null 2>&1; then
    log "Go: $(go version)"
else
    warn "Go not found"
fi

if command -v node >/dev/null 2>&1; then
    log "Node: $(node --version)"
else
    warn "Node not found"
fi

if command -v npm >/dev/null 2>&1; then
    log "npm: $(npm --version)"
else
    warn "npm not found"
fi

########################################
# Go Dependencies
########################################

if [ -f "$ROOT_DIR/go.mod" ]; then

    log "Found go.mod"

    log "Downloading Go dependencies..."
    go mod download

    log "Verifying Go dependencies..."
    go mod verify

    log "Running go mod tidy..."
    go mod tidy

    log "Compiling Go packages..."
    go build ./...

else

    warn "No go.mod found"

fi

########################################
# Frontend Discovery
########################################

FRONTEND_DIR=""

if [ -f "$ROOT_DIR/package.json" ]; then
    FRONTEND_DIR="$ROOT_DIR"
elif [ -f "$ROOT_DIR/web/package.json" ]; then
    FRONTEND_DIR="$ROOT_DIR/web"
elif [ -f "$ROOT_DIR/frontend/package.json" ]; then
    FRONTEND_DIR="$ROOT_DIR/frontend"
elif [ -f "$ROOT_DIR/ui/package.json" ]; then
    FRONTEND_DIR="$ROOT_DIR/ui"
elif [ -f "$ROOT_DIR/apps/web/package.json" ]; then
    FRONTEND_DIR="$ROOT_DIR/apps/web"
fi

########################################
# Frontend Dependencies
########################################

if [ -n "$FRONTEND_DIR" ]; then

    log "Frontend detected: $FRONTEND_DIR"

    cd "$FRONTEND_DIR"

    if [ -f package-lock.json ]; then

        log "Installing dependencies using npm ci..."

        npm ci

        if [ $? -ne 0 ]; then
            warn "npm ci failed, falling back to npm install"
            npm install
        fi

    else

        warn "No package-lock.json found"

        log "Running npm install..."
        npm install

    fi

    ####################################
    # Type Check
    ####################################

    npm run | grep -q "typecheck"

    if [ $? -eq 0 ]; then
        log "Running typecheck..."
        npm run typecheck
    fi

    ####################################
    # Lint
    ####################################

    npm run | grep -q "lint"

    if [ $? -eq 0 ]; then
        log "Running lint..."
        npm run lint
    fi

    ####################################
    # Build
    ####################################

    npm run | grep -q "build"

    if [ $? -eq 0 ]; then

        log "Running production build..."
        npm run build

        if [ $? -ne 0 ]; then
            warn "Build failed (prebuild continues)"
        fi

    else

        warn "No build script found"

    fi

    cd "$ROOT_DIR"

else

    warn "No frontend package.json found"

fi

########################################
# Optional Database Checks
########################################

if command -v psql >/dev/null 2>&1; then
    log "PostgreSQL client available"
else
    warn "PostgreSQL client not installed"
fi

########################################
# Summary
########################################

echo ""
echo "================================================="
echo " PREBUILD SUMMARY"
echo "================================================="
echo ""

if [ -f "$ROOT_DIR/go.mod" ]; then
    echo "✓ Go project detected"
else
    echo "- No Go project detected"
fi

if [ -n "$FRONTEND_DIR" ]; then
    echo "✓ Frontend detected"
else
    echo "- No frontend detected"
fi

echo ""
echo "Prebuild completed."
echo "All recoverable errors were ignored."
echo ""

exit 0