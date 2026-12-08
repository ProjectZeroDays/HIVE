---
name: key-rotation
description: Rotate across the HIVE multi-provider LLM API keys — cycle key 1->2->... within a provider, then move to the next provider, wrapping around. Use when a provider call fails with 401/403/429 (bad key, quota, or rate limit) and you need the next key, when you want to spread load across many keys/providers, or when you need to know which key is currently active. Backed by scripts/keyrotate.py and the data-driven rotation.json schedule.
---

# Key Rotation

Spread LLM calls across every provider and every key so no single key/provider
gets exhausted. Order: within a provider go `key 1 -> 2 -> ... -> N`, then move
to the next provider, and wrap around the whole schedule.

## Schedule

Providers (and their key counts) in rotation order, from `rotation.json`:

1. hinoki (2) → 2. gateway (6) → 3. nvidia (5) → 4. zen (6) → 5. openrouter (1)
   → 6. numes (5) → 7. agnes (7) → 8. xiaomi (1) → 9. freemodel (1)
   → 10. venice (3) → 11. abliteration (1) → 12. moonshot (1) → 13. deepseek (1)

The cursor is persisted in `state/rotation.state.json`, so rotation survives
across calls and sessions.

## Usage

All commands run the executor; keys are read from the environment (falling back
to `/home/node/HIVE/.env`).

```bash
SKILL=/home/node/HIVE/skills/key-rotation
python3 $SKILL/scripts/keyrotate.py status    # full schedule + current position
python3 $SKILL/scripts/keyrotate.py peek      # show current key WITHOUT advancing
python3 $SKILL/scripts/keyrotate.py next      # show current key and advance
python3 $SKILL/scripts/keyrotate.py advance   # skip current (after a 401/403/429) and show next
python3 $SKILL/scripts/keyrotate.py reset     # back to the start
python3 $SKILL/scripts/keyrotate.py shell     # emit export HIVE_ACTIVE_KEY='{...}' for the current slot, then advance
```

`next` / `peek` / `advance` / `shell` print a JSON slot:

```json
{
  "provider": "nvidia",
  "key_env": "NVIDIA_3_API_KEY",
  "key": "nvapi-...",
  "base_url": "https://integrate.api.nvidia.com/v1",
  "model": "nvidia/nemotron-3-ultra-550b-a55b",
  "position": 13,
  "total": 39,
  "cursor": 12
}
```

## Driving a call

```bash
slot=$(python3 $SKILL/scripts/keyrotate.py next)
key=$(echo "$slot" | python3 -c 'import json,sys;print(json.load(sys.stdin)["key"])')
model=$(echo "$slot" | python3 -c 'import json,sys;print(json.load(sys.stdin)["model"])')
base=$(echo "$slot" | python3 -c 'import json,sys;print(json.load(sys.stdin)["base_url"])')
curl -s "$base/chat/completions" -H "Authorization: Bearer $key" ...
# on 401/403/429:
python3 $SKILL/scripts/keyrotate.py advance
```

## Failure handling

Advance on auth/rate-limit responses (the codes in `rotation.json`,
default `[401,403,429]`). `advance` moves the cursor past the failed key and
reports the slot you land on. Keys whose env var is empty are skipped
automatically by `_resolve`.

## Known caveats (verify before relying on these providers)

- **moonshot**: key in `.env` has a leading `-` as provided — likely a copy
  error that will fail auth.
- **xiaomi** (`mi-mimo`) and **freemodel** (`default`) model IDs are guesses —
  confirm against each provider.
- **venice**: three distinct key vars (AI / inference / admin) are treated as
  three rotation slots; only the AI key is normally valid for inference.

## Maintenance

Edit `rotation.json` to change provider order, add/remove keys, or change
models — no code changes needed. Override the config path with
`HIVE_KEYROTATE_CONFIG=/path/to/rotation.json`.
