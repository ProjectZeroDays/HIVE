#!/usr/bin/env python3
"""keyrotate.py - stateful round-robin API-key rotation for HIVE providers.

Cycles key 1 -> 2 -> ... within each provider, then moves to the next
provider, wrapping around the whole schedule. Advances immediately on failure
codes (401/403/429) when driven by `advance`.

The schedule is data-driven from rotation.json next to this script.

Usage:
  keyrotate.py next        # print current entry as JSON, then advance cursor
  keyrotate.py peek        # print current entry without advancing
  keyrotate.py advance     # skip current entry (call after a 401/403/429), advance
  keyrotate.py status      # print the full schedule with the current marker
  keyrotate.py reset       # set cursor back to 0
  keyrotate.py shell       # print a POSIX export line for the current entry (then advance)

Environment: keys are read from the process environment. If a var is missing,
the script falls back to loading rotation.json's `env_file` (HIVE/.env) for
vars that are still unset. The process environment always wins.
"""

import json
import os
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
ROTATION = HERE.parent / "rotation.json"
# Allow override for ad-hoc runs
if os.environ.get("HIVE_KEYROTATE_CONFIG"):
    ROTATION = Path(os.environ["HIVE_KEYROTATE_CONFIG"])


def _load_env_file(path: Path, env: dict) -> None:
    """Populate env with KEY=VALUE pairs, but never overwrite existing vars."""
    if not path or not path.exists():
        return
    for raw in path.read_text(encoding="utf-8", errors="replace").splitlines():
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        if line.startswith("export "):
            line = line[len("export "):].strip()
        if "=" not in line:
            continue
        k, _, v = line.partition("=")
        k = k.strip()
        v = v.strip()
        if len(v) >= 2 and v[0] == v[-1] and v[0] in ("'", '"'):
            v = v[1:-1]
        if k and k not in env:
            env[k] = v


def _build_env():
    env = dict(os.environ)
    env_file = None
    try:
        cfg = json.loads(ROTATION.read_text())
        env_file = cfg.get("env_file")
    except Exception:
        pass
    _load_env_file(Path(env_file) if env_file else (Path("/home/node/HIVE/.env")), env)
    return env


def _normalize_key(entry, provider_model):
    if isinstance(entry, dict):
        return {"env": entry["env"], "model": entry.get("model") or provider_model}
    return {"env": entry, "model": provider_model}


def build_schedule():
    """Flatten rotation.json into an ordered list of slots."""
    cfg = json.loads(ROTATION.read_text())
    env = _build_env()
    fail_codes = set(cfg.get("fail_status_codes", [401, 403, 429]))
    state_file = Path(cfg.get("state_file") or HERE / "state" / "rotation.state.json")

    slots = []
    for p in cfg["order"]:
        provider = p["provider"]
        base_url = env.get(p.get("base_url_env", "")) or p.get("base_url", "")
        for k in p.get("keys", []):
            nk = _normalize_key(k, p.get("model", ""))
            key_val = env.get(nk["env"], "")
            slots.append(
                {
                    "provider": provider,
                    "label": p.get("label", provider),
                    "key_env": nk["env"],
                    "key": key_val,
                    "has_key": bool(key_val),
                    "base_url": base_url,
                    "model": nk["model"],
                }
            )
    return cfg, slots, state_file, fail_codes


def _read_cursor(state_file: Path, total: int) -> int:
    try:
        cur = int(json.loads(state_file.read_text()).get("cursor", 0))
    except Exception:
        cur = 0
    return cur % total if total else 0


def _write_cursor(state_file: Path, cursor: int) -> None:
    state_file.parent.mkdir(parents=True, exist_ok=True)
    state_file.write_text(json.dumps({"cursor": cursor}, indent=2) + "\n")


def _resolve(slots, cursor):
    """Return (index, slot) skipping slots that have no key value."""
    n = len(slots)
    if n == 0:
        return -1, None
    for step in range(n):
        i = (cursor + step) % n
        if slots[i]["has_key"]:
            return i, slots[i]
    return cursor, slots[cursor]


def main():
    cmd = sys.argv[1] if len(sys.argv) > 1 else "peek"
    cfg, slots, state_file, _ = build_schedule()
    total = len(slots)
    if total == 0:
        print("No keys configured.", file=sys.stderr)
        return 1

    cursor = _read_cursor(state_file, total)
    idx, slot = _resolve(slots, cursor)

    def render(advance: bool):
        out = dict(slot)
        out["position"] = idx + 1
        out["total"] = total
        out["cursor"] = idx
        return out

    if cmd == "peek":
        print(json.dumps(render(False), indent=2))
    elif cmd == "next":
        print(json.dumps(render(True), indent=2))
        _write_cursor(state_file, (idx + 1) % total)
    elif cmd == "shell":
        s = render(True)
        meta = json.dumps({k: s[k] for k in ("provider", "key", "base_url", "model")})
        print(f"export HIVE_ACTIVE_KEY='{meta}'")
        _write_cursor(state_file, (idx + 1) % total)
    elif cmd == "advance":
        # Used after a failed call: move past the slot that just failed, then
        # report the slot we land on.
        new_cursor = (idx + 1) % total
        _write_cursor(state_file, new_cursor)
        ni, ns = _resolve(slots, new_cursor)
        out = dict(ns)
        out["position"] = ni + 1
        out["total"] = total
        out["cursor"] = ni
        out["advanced_past"] = slot["key_env"]
        print(json.dumps(out, indent=2))
    elif cmd == "reset":
        _write_cursor(state_file, 0)
        print("cursor reset to 0")
    elif cmd == "status":
        for i, s in enumerate(slots):
            mark = ">" if i == idx else " "
            flag = "" if s["has_key"] else "  [no-key]"
            print(f" {mark} {i+1:>2}. {s['provider']:<12} {s['key_env']:<22} {s['model']}{flag}")
        print(f"\nprovider order: {' -> '.join(p['provider'] for p in cfg['order'])}")
        print(f"cursor: {idx + 1}/{total}")
    else:
        print(f"unknown command: {cmd}", file=sys.stderr)
        return 2
    return 0


if __name__ == "__main__":
    sys.exit(main())
