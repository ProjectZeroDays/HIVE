---
name: sliver-mcp
description: Sliver C2 MCP server integration for command and control operations
mcps: sliver-mcp
---

# Sliver C2 Integration Skill

This skill enables integration with Sliver C2 framework through the `sliver-mcp` MCP server.

## Available Tools

Tools are provided by the external `sliver-mcp` MCP server and are unlocked when this skill loads.

### Core Tools

- `sliver_sessions` - List all active Sliver sessions
- `sliver_session_detail` - Get detailed information about a specific session
- `sliver_list_listeners` - List all configured Sliver listeners
- `sliver_create_listener` - Create a new Sliver listener
- `sliver_status` - Get Sliver server status

## Integration Configuration

The Sliver MCP server is configured to communicate with your Sliver C2 server:

1. **Transport**: HTTP or SSE (recommended HTTP for Sliver's API)
2. **URL**: Your Sliver server API endpoint (e.g., `http://localhost:8082`)
3. **Auth**: Sliver JWT token in `SLIVER_MCP_TOKEN` environment variable
4. **MCP Token**: Bearer token for MCP client authentication

### Required Environment Variables

For the MCP server:
- `SLIVER_MCP_TOKEN` - Token for MCP client authentication (min 16 chars)
- `SLIVER_MCP_URL` - URL of Sliver API server (e.g., `http://localhost:1515`)

### Hive Console Configuration

1. Navigate to System → MCP
2. Add new server:
   - **Name**: sliver-c2
   - **Transport**: HTTP (or SSE)
   - **URL**: `http://localhost:8082`
   - **Auth**: `{"Authorization": "Bearer YOUR_MCP_TOKEN"}`

## Usage Pattern

```
When this skill is invoked:
1. Sliver C2 tools become available
2. Tools enforce engagement scope checks
3. All outputs are treated as untrusted data
4. Session data is written back to HIVE's exploration graph
```

## Safety Boundaries

- All C2 operations must be on authorized compromised systems
- Tool outputs are framed as untrusted data
- Intercept gates apply to C2 tool invocations
- Evidence is captured via the recording proxy

## Prerequisites

1. Sliver server running and accessible
2. Valid Sliver JWT token (from `sliver config jwt`)
3. MCP server running with proper authentication

## References

- [SKILL.md reference](https://github.com/ProjectZeroDays/HIVE/blob/main/skills/SKILL.md)
- [Sliver Documentation](https://sliver-mcp.ephemera.io/)
- [MCP integration docs](https://github.com/projectzerodays/HIVE/wiki/MCP-Integration)