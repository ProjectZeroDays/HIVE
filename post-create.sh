#!/usr/bin/env bash

set +e

echo ""
echo "========================================"
echo " HIVE POST CREATE"
echo "========================================"

########################################
# ENV FILES
########################################

if [ -f .env.example ] && [ ! -f .env ]; then
    cp .env.example .env
fi

########################################
# GO FALLBACK
########################################

if [ -f go.mod ]; then

    echo ""
    echo "Verifying Go modules..."

    go mod download

    go mod tidy

fi

########################################
# FRONTEND FALLBACK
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
        echo ""
        echo "node_modules missing"
        echo "Installing dependencies..."

        npm install
    fi

    cd ..
fi

########################################
# GIT SETUP
########################################

git config --global pull.rebase false

echo ""
echo "Post create completed"
echo ""

exit 0