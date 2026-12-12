#!/bin/bash
# Persistent HIVE launcher - keeps server alive for remote access
# Usage: ./start-persist.sh

export HIVE_PG_DSN="postgres://hive:test123@127.0.0.1:5432/hive?sslmode=disable"
export HIVE_SECRET_KEY="MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
export HIVE_JWT_KEY_DIR="/tmp/hive-keys"
export HIVE_SKILL_DIR="/home/node/HIVE/skills"

# Ensure JWT key exists
mkdir -p /tmp/hive-keys
if [ ! -f /tmp/hive-keys/jwt.key ]; then
    cp /home/node/HIVE/jwt.key /tmp/hive-keys/jwt.key 2>/dev/null || echo "z0qsUSi4R3k5MGxfEQf66yZFDaUQQicV" > /tmp/hive-keys/jwt.key
fi

# Kill any existing instances
pkill -f "hive -addr" 2>/dev/null || true
sleep 1

# Start the server
cd /home/node/HIVE
echo "Starting HIVE on http://127.0.0.1:8787"
./hive -addr 127.0.0.1:8787 -proxy 127.0.0.1:8788 &

# Store PID
echo $! > /tmp/hive.pid

# Keep script alive and monitor
while true; do
    sleep 10
    if ! pgrep -f "hive -addr" > /dev/null; then
        echo "HIVE died, restarting..."
        ./hive -addr 127.0.0.1:8787 -proxy 127.0.0.1:8788 &
        echo $! > /tmp/hive.pid
    fi
done