---
name: hive-mcp
description: HIVE MCP server integration for multi-agent security testing
mcps: hive-mcp
---

# HIVE MCP Integration Skill

This skill enables integration with the HIVE security testing multi-agent framework.

## Available Tools

Tools are provided by the external `hive-mcp` MCP server and are unlocked when this skill loads.

### Core Tools

- `hive_scan` - Initiate security scanning against authorized targets
- `hive_recon` - Run reconnaissance modules
- `hive_status` - Get status of running security operations

## Integration Configuration

The HIVE MCP server should be configured in the System → MCP section of the HIVE console:

1. **Transport**: HTTP or SSE
2. **URL**: The endpoint of your HIVE MCP server (e.g., `http://localhost:8081`)
3. **Auth**: Bearer token in the `env` JSON field as `{"Authorization": "Bearer YOUR_TOKEN"}`
4. **Timeout**: Adjust timeout_seconds as needed for long-running scans

## Usage Pattern

```
When this skill is invoked:
1. HIVE tools become available in the deferred tools block
2. Tools enforce target allow-lists before execution
3. All outputs are treated as untrusted data (prompt injection defense)
4. Findings are written back to HIVE's exploration graph
```

## Safety Boundaries

- All targets must be in the authorized engagement scope
- Tool outputs are framed as untrusted data
- Intercept gates apply to hive tool invocations
- Evidence is captured via the recording proxy

## References

- [SKILL.md reference](https://github.com/ProjectZeroDays/HIVE/blob/main/skills/SKILL.md)
- [MCP integration docs](https://github.com/projectzerodays/HIVE/wiki/MCP-Integration)