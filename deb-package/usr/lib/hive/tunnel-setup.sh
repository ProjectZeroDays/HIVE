#!/bin/sh
set -e

# Tunnel deployment script for HIVE
# Supports: cloudflared, tailscale, tunnel.xyz

TUNNEL_TYPE="${HIVE_TUNNEL_TYPE:-cloudflared}"
TUNNEL_NAME="${HIVE_TUNNEL_NAME:-hive-tunnel}"
TUNNEL_PORT="${HIVE_TUNNEL_PORT:-8787}"
TUNNEL_SUBDOMAIN="${HIVE_TUNNEL_SUBDOMAIN:-}"

# Log function
log() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1"
}

# Install cloudflared tunnel
setup_cloudflared() {
    log "Setting up Cloudflare Tunnel..."
    
    if ! command -v cloudflared &> /dev/null; then
        log "Installing cloudflared..."
        curl -L https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-linux-amd64.deb -o /tmp/cloudflared.deb
        dpkg -i /tmp/cloudflared.deb || apt-get install -f -y
        rm -f /tmp/cloudflared.deb
    fi
    
    # Create tunnel credentials directory
    mkdir -p /var/lib/hive/.cloudflared
    
    if [ -n "$CLOUDFLARE_TUNNEL_TOKEN" ]; then
        log "Configuring tunnel with token..."
        cloudflared tunnel --token "$CLOUDFLARE_TUNNEL_TOKEN" run "$TUNNEL_NAME" &
    elif [ -n "$CLOUDFLARE_API_TOKEN" ]; then
        log "Configuring tunnel with API token..."
        cloudflared tunnel create "$TUNNEL_NAME"
        cloudflared tunnel route dns "$TUNNEL_NAME" "${TUNNEL_SUBDOMAIN}.trycloudflare.com"
        cloudflared tunnel run "$TUNNEL_NAME" &
    else
        log "WARNING: No Cloudflare credentials found. Set CLOUDFLARE_TUNNEL_TOKEN or CLOUDFLARE_API_TOKEN"
        exit 1
    fi
}

# Install and configure Tailscale with Funnel
setup_tailscale() {
    log "Setting up Tailscale Funnel..."
    
    if ! command -v tailscale &> /dev/null; then
        log "Installing Tailscale..."
        curl -fsSL https://tailscale.com/install.sh | sh
    fi
    
    # Check if already authenticated
    if tailscale status &>/dev/null; then
        log "Tailscale already authenticated"
    else
        log "Tailscale needs authentication. Run: tailscale up --ssh --accept-routes --advertise-routes=0.0.0.0/0"
        log "Then enable Funnel: tailscale funnel enable"
    fi
    
    # Enable Funnel for the port
    tailscale funnel enable 2>/dev/null || log "Note: Funnel may need manual enable"
}

# Setup tunnel.xyz
setup_tunnel_xyz() {
    log "Setting up tunnel.xyz..."
    
    if [ -f /root/.tunnelxyz/config.json ] || [ -f /home/hive/.tunnelxyz/config.json ]; then
        log "tunnel.xyz config found, starting tunnel..."
        tunnel start --port "$TUNNEL_PORT" &
    else
        log "WARNING: tunnel.xyz not configured. Create config at /root/.tunnelxyz/config.json"
        log "Get started at: https://tunnel.xyz"
    fi
}

# Start the appropriate tunnel
case "$TUNNEL_TYPE" in
    cloudflared)
        setup_cloudflared
        ;;
    tailscale)
        setup_tailscale
        ;;
    tunnel.xyz)
        setup_tunnel_xyz
        ;;
    *)
        log "ERROR: Unknown tunnel type: $TUNNEL_TYPE"
        log "Supported types: cloudflared, tailscale, tunnel.xyz"
        exit 1
        ;;
esac

log "Tunnel setup complete!"