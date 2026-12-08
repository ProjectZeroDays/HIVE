#!/bin/sh
set -e

# Tunnel renewal script for keeping cloudflared tunnel alive
# This is called daily by cron to renew tokens

TUNNEL_NAME="${HIVE_TUNNEL_NAME:-hive-tunnel}"
LOG_FILE="/var/log/hive/tunnel-renew.log"

log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1" >> "$LOG_FILE"
}

# Check if tunnel process is running
check_tunnel() {
    if pgrep -f "cloudflared.*$TUNNEL_NAME" > /dev/null; then
        return 0
    else
        return 1
    fi
}

# Renew cloudflared tunnel
renew_cloudflared() {
    log "Checking Cloudflare Tunnel..."
    
    if check_tunnel; then
        log "Tunnel is running, no renewal needed"
        return 0
    fi
    
    log "Tunnel not running, attempting restart..."
    
    if [ -n "$CLOUDFLARE_TUNNEL_TOKEN" ]; then
        cd /var/lib/hive/.cloudflared
        nohup cloudflared tunnel --token "$CLOUDFLARE_TUNNEL_TOKEN" run "$TUNNEL_NAME" >> "$LOG_FILE" 2>&1 &
        log "Tunnel restarted"
    elif [ -n "$CLOUDFLARE_API_TOKEN" ]; then
        nohup cloudflared tunnel run "$TUNNEL_NAME" >> "$LOG_FILE" 2>&1 &
        log "Tunnel restarted"
    else
        log "ERROR: No Cloudflare credentials available for renewal"
        return 1
    fi
}

# Main execution
case "${HIVE_TUNNEL_TYPE:-cloudflared}" in
    cloudflared)
        renew_cloudflared
        ;;
    tailscale)
        # Tailscale connections are persistent, just check status
        if ! tailscale status &>/dev/null; then
            log "WARNING: Tailscale not connected"
        fi
        ;;
    tunnel.xyz)
        if ! pgrep -f "tunnel" > /dev/null; then
            log "Tunnel not running, restarting..."
            tunnel start >> "$LOG_FILE" 2>&1 &
        fi
        ;;
esac

exit 0