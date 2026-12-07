---
name: network-manager
description: Invoke this skill for unified network tunneling management across Tailscale, Opentunnel.xyz, Cloudflare Tunnel, and ngrok. Prevents incompatible option selection and applies recommended settings based on AI decision engine analysis.
mcps: []
hiveIntegration: true
consensusRequired: true
---

# Network Manager - Unified Tunneling

Manages network tunneling across multiple providers (Tailscale, Opentunnel.xyz, Cloudflare Tunnel, ngrok) with intelligent incompatibility prevention and AI-recommended settings.

## Supported Tunnel Providers

| Provider | Type | Best For | Incompatible With |
|---|---|---|---|
| Tailscale | Mesh VPN | Private network access | Cloudflare Tunnel (port conflicts) |
| Opentunnel.xyz | Reverse tunnel | Bypassing firewalls | ngrok (both use HTTP tunnels) |
| Cloudflare Tunnel | Reverse proxy | Web exposure without public IP | Tailscale (port 443 conflicts) |
| ngrok | HTTP/TCP tunnel | Quick public exposure | Opentunnel.xyz (tunnel conflicts) |

## Incompatibility Matrix

| | Tailscale | Opentunnel | Cloudflare | ngrok |
|---|---|---|---|---|
| Tailscale | - | ✅ | ❌ | ✅ |
| Opentunnel | ✅ | - | ✅ | ❌ |
| Cloudflare | ❌ | ✅ | - | ✅ |
| ngrok | ✅ | ❌ | ✅ | - |

## HIVE Integration

**Agent Assignments:**
- `network-evasion` - Tunnel selection and identity management
- `planner` - Network topology planning with tunneling constraints
- `worker` - Tunnel deployment and maintenance

## Consensus Workflow

1. **Propose Tunnel** - Agent proposes tunnel provider and configuration
2. **Incompatibility Check** - Verify no conflicts with existing tunnels
3. **AI Recommendation** - AI decision engine recommends optimal settings based on target OS, hardware, and use case
4. **Byzantine Consensus** - 2/3 majority before tunnel deployment
5. **Deploy** - Queen authorizes tunnel activation
6. **Monitor** - Continuous tunnel health and compatibility monitoring

## Outputs

- Active tunnel URL and credentials
- Tunnel health status
- Incompatibility warnings
- Recommended settings based on host analysis

## AI Decision Engine

The AI analyzes:
- Host OS (Linux, Windows, macOS)
- Available hardware resources
- Target network restrictions
- Anonymity requirements
- Performance requirements
- Recommends optimal tunnel provider and settings
