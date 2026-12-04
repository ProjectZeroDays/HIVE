# HIVE API

The API is served under `/api`. JWT bearer authentication is required except for public auth/setup and health endpoints.

## Health and auth

```text
GET  /api/health
POST /api/auth/login
POST /api/auth/init
GET  /api/auth/status
```

## Tasks

```text
GET    /api/tasks
POST   /api/tasks
GET    /api/tasks/{id}
POST   /api/tasks/{id}/chat
POST   /api/tasks/{id}/pause
POST   /api/tasks/{id}/resume
POST   /api/tasks/{id}/stop
```

## Evidence and traffic

```text
GET  /api/exploration/findings/{id}/traffic
POST /api/exploration/findings/{id}/deepen
GET  /api/traffic
POST /api/traffic/ingest
```

## Agents, tools, MCP, and skills

```text
GET    /api/agents
POST   /api/agents
PATCH  /api/agents/{key}
DELETE /api/agents/{key}
GET    /api/tools
POST   /api/tools/custom
GET    /api/mcp
POST   /api/mcp
GET    /api/skills
POST   /api/skills
POST   /api/skills/upload
```

## Example

```bash
curl -s \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Authorized test","goal":"Map the attack surface","scope":["example.com"]}' \
  http://127.0.0.1:8787/api/tasks
```
