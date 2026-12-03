#!/usr/bin/env bash

set +e

echo ""
echo "========================================"
echo " STARTUP HEALTH CHECK"
echo "========================================"

########################################
# GO CHECK
########################################

if [ -f go.mod ]; then

    go list ./... >/dev/null 2>&1

    if [ $? -ne 0 ]; then

        echo "[RECOVERY] Go modules broken"

        go mod download

        go mod tidy
    fi
fi

########################################
# NPM CHECK
########################################

FRONTEND=""

if [ -f package.json ]; then
    FRONTEND="."
elif [ -f web/package.json ]; then
    FRONTEND="web"
elif [ -f frontend/package.json ]; then
    FRONTEND="frontend"
fi

if [ -n "$FRONTEND" ]; then

    cd "$FRONTEND"

    if [ ! -d node_modules ]; then

        echo "[RECOVERY] node_modules missing"

        npm install

    fi

    if [ ! -f package-lock.json ]; then
        echo "[WARN] package-lock.json missing"
    fi

    cd ..
fi

########################################
# TOOL VALIDATION
########################################

for tool in git node npm go; do

    if command -v "$tool" >/dev/null 2>&1; then
        echo "[OK] $tool"
    else
        echo "[MISSING] $tool"
    fi

done

echo ""
echo "Health check completed"
echo ""

exit 0