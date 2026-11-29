#!/usr/bin/env python3
"""hive_providers.py - one-shot provider + remote-access patch for HIVE.

  1. Removes orphans from the abandoned first design.
  2. Writes the preset picker for the existing LLMProfile form.
  3. Patches the LLM page (import, applyPreset, mount).
  4. Writes server/llm_seed.go and hooks it into RepairLLMProfiles.
  5. Asks for a default provider + key and writes .env.
  6. Offers Cloudflare / dnscrypt / Tor as compose overlays.

  python hive_providers.py
  python hive_providers.py --check
  python hive_providers.py --revert
  python hive_providers.py --no-prompt
  python hive_providers.py --access cloudflare,tor
"""

import argparse
import os
import re
import shutil
import sys
import time
from pathlib import Path

ROOT = Path.cwd()
STAMP = time.strftime("%Y%m%d-%H%M%S")
BACKUPS = ROOT / "_hive_providers_backup" / STAMP

LLM_PAGE = ROOT / "web" / "src" / "app" / "(main)" / "system" / "llm" / "page.tsx"
PRESETS = ROOT / "web" / "src" / "app" / "(main)" / "system" / "llm" / "_components" / "presets.tsx"
SEED = ROOT / "server" / "llm_seed.go"
POOL = ROOT / "server" / "llmpool.go"
SERVER = ROOT / "server" / "server.go"
ENV = ROOT / ".env"
DEPLOY = ROOT / "deploy" / "access"

ORPHAN_GO = ROOT / "server" / "providers.go"
ORPHAN_CARD = ROOT / "web" / "src" / "components" / "providers-card.tsx"
OLD_SETTINGS = ROOT / "web" / "src" / "app" / "settings" / "page.tsx"

APP_PORT = "8080"

A_IMPORT = 'import { ProfileRetryFields, RetryPolicyPanel, ZERO_OVERRIDE } from "./_components/retry";'
A_SHEET = '<div className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-4 pb-4">'
A_PROFILE_ID = "const profileId = profile ? Number(profile.id) : undefined;"
A_POOL = "profs, err := s.m.pg.ListProfiles()"

M_IMPORT = 'from "./_components/presets"'
M_SHEET = "<ProviderPresets onPick={applyPreset} />"
M_APPLY = "function applyPreset"
M_SEED = "seedProfileFromEnv()"


def ok(m):
    print("  ok    " + m)


def warn(m):
    print("  warn  " + m)


def die(m):
    print("  FAIL  " + m)
    sys.exit(1)


def rel(p):
    try:
        return str(Path(p).relative_to(ROOT))
    except ValueError:
        return str(p)


def save(path):
    BACKUPS.mkdir(parents=True, exist_ok=True)
    shutil.copy2(path, BACKUPS / path.name)


def write(path, text):
    path.parent.mkdir(parents=True, exist_ok=True)
    if path.exists():
        save(path)
    path.write_text(text, encoding="utf-8", newline="\n")
    ok(rel(path) + " written")


def patch(path, anchor, text, marker):
    src = path.read_text(encoding="utf-8")
    if marker in src:
        ok(rel(path) + ": already patched")
        return
    idx = src.find(anchor)
    if idx < 0:
        die("anchor vanished in " + rel(path) + ": " + repr(anchor) + "\n        insert by hand:\n" + text)
    save(path)
    at = idx + len(anchor)
    path.write_text(src[:at] + text + src[at:], encoding="utf-8", newline="\n")
    ok(rel(path) + ": patched")


CATALOG = [
    ("numes", "Numes", "free", "openai", "https://api.numes.ai/api/v1", True,
     ["uniboshi/kimi-k3-abliterated-v1", "deepseek/deepseek-v4.1-flash"],
     "marketplace gateway; free route only"),
    ("openrouter-free", "OpenRouter free", "free", "openai", "https://openrouter.ai/api/v1", True,
     ["openrouter/free"], "aggregator; pinned to the free route"),
    ("abliteration", "Abliteration", "uncensored", "openai", "https://api.abliteration.ai/v1", False,
     ["abliterated-model"], "uncensored; also speaks Anthropic and Responses shapes"),
    ("venice", "Venice", "uncensored", "openai", "https://api.venice.ai/api/v1", False,
     ["venice-uncensored"], "uncensored; private"),
    ("zai", "Z.ai", "subscription", "openai", "https://api.z.ai/api/paas/v4", False,
     ["glm-5.3"], "GLM coding plan"),
    ("xiaomi", "Xiaomi MiMo", "subscription", "openai", "https://api.xiaomimimo.com/v1", False,
     ["mimo-7b-rl"], "MiMo; cheap, strong at tool calls"),
    ("kimi-sub", "Kimi subscription", "subscription", "anthropic", "https://api.kimi.com/coding", False,
     ["kimi-k2-turbo"], "Claude-Code-compatible subscription endpoint"),
    ("kimi-dev", "Kimi developer", "cloud", "openai", "https://api.moonshot.ai/v1", False,
     ["kimi-k2-turbo"], "pay-as-you-go developer key"),
    ("openai", "OpenAI", "cloud", "openai", "https://api.openai.com/v1", False,
     ["gpt-5", "gpt-4o"], "native; needs OPENAI_API_KEY"),
    ("anthropic", "Anthropic", "cloud", "anthropic", "https://api.anthropic.com", False,
     ["claude-opus-4-8", "claude-sonnet-4-5"], "native; needs ANTHROPIC_API_KEY"),
    ("google", "Google", "cloud", "openai", "https://generativelanguage.googleapis.com/v1beta/openai", False,
     ["gemini-3-pro", "gemini-2.5-flash"], "OpenAI-compatible surface"),
    ("hf", "Hugging Face", "cloud", "openai", "https://router.huggingface.co/v1", False,
     ["Qwen/Qwen3-Coder-480B-A35B-Instruct"], "router; many open models"),
    ("copilot", "GitHub Copilot", "cloud", "openai", "https://api.githubcopilot.com", False,
     ["gpt-5"], "ghu_ token; short-lived, re-paste when it 401s"),
    ("alibaba", "Alibaba DashScope", "cloud", "openai",
     "https://dashscope-intl.aliyuncs.com/compatible-mode/v1", False,
     ["qwen3-coder-plus"], "international endpoint; never append :free"),
    ("ollama", "Ollama (local)", "local", "ollama", "http://127.0.0.1:11434/v1", False,
     ["qwen4:q4_k_m"], "keyless; runs on this machine"),
]

BY_ID = {}
for _c in CATALOG:
    BY_ID[_c[0]] = _c

GROUPS = ["free", "uncensored", "subscription", "cloud", "local"]


def wire_model(pid, model):
    if pid == "openrouter-free":
        return "openrouter/free"
    if BY_ID[pid][5] and not model.endswith(":free"):
        return model + ":free"
    return model


def env_key(pid):
    return "HIVE_KEY_" + pid.upper().replace("-", "_")


def mask(k):
    if len(k) > 12:
        return k[:6] + "..." + k[-4:]
    return "set"


PRESETS_SRC = '''"use client";

// hive-providers: preset picker for the model-profile form.
// Free-only providers carry their ":free" route in the model id, so a saved
// profile cannot silently fall through to a billed variant.

export type ProviderPreset = {
  id: string;
  name: string;
  label: string;
  group: string;
  format: "anthropic" | "openai" | "openai-responses" | "ollama";
  base_url: string;
  model: string;
  freeOnly: boolean;
  note: string;
};

export const PROVIDER_PRESETS: ProviderPreset[] = [
%s
];

const GROUP_ORDER = %s;

export function ProviderPresets({
  onPick,
}: {
  onPick: (p: ProviderPreset) => void;
}) {
  return (
    <div className="grid gap-2 rounded-lg border border-dashed p-3">
      <p className="text-xs text-muted-foreground">
        Start from a preset: it fills the name, format, base URL and model.
        Paste the key in the field below, then save.
      </p>
      {GROUP_ORDER.map((group) => {
        const items = PROVIDER_PRESETS.filter((p) => p.group === group);
        if (items.length === 0) return null;
        return (
          <div key={group} className="flex flex-wrap items-center gap-1.5">
            <span className="w-24 shrink-0 text-[11px] uppercase tracking-wide text-muted-foreground">
              {group}
            </span>
            {items.map((p) => (
              <button
                key={p.id}
                type="button"
                title={p.note}
                onClick={() => onPick(p)}
                className="rounded-md border px-2 py-1 text-xs transition-colors hover:border-foreground/40 hover:bg-accent"
              >
                {p.label}
                {p.freeOnly ? (
                  <span className="ml-1 rounded bg-emerald-500/15 px-1 text-[10px] text-emerald-600 dark:text-emerald-400">
                    free
                  </span>
                ) : null}
              </button>
            ))}
          </div>
        );
      })}
    </div>
  );
}
'''

APPLY_SRC = """
  // hive-providers: prefill from a preset. Free-only presets already carry the
  // ":free" route, so the saved model cannot land on a paid variant.
  function applyPreset(p: ProviderPreset) {
    setName(p.name);
    setFormat(p.format as ProfileFormat);
    setModel(p.model);
    setBaseUrl(p.base_url);
    setProxy("");
    setModels([]);
    setModelsOpen(false);
  }
"""

IMPORT_SRC = '\nimport { ProviderPresets, type ProviderPreset } from "./_components/presets"; // hive-providers'

MOUNT_SRC = """
          {/* hive-providers */}
          <ProviderPresets onPick={applyPreset} />
"""

SEED_SRC = '''package server

// hive-providers: materialise one LLM profile from the environment at boot.
// The env path in agent.FromEnv already boots the engine, but it produces a
// config with no profile row - invisible in the LLM page and impossible to
// edit or clear from the UI. This turns that bootstrap into a normal profile.
// A profile already in the DB always wins.

import (
	"log"
	"os"
	"strings"

	"github.com/ProjectZeroDays/edg-hive/db"
)

// seedFormat maps HIVE_LLM_PROVIDER onto a stored profile format. The value is
// already a wire format (the wizard writes "openai"/"anthropic", never a
// provider id), so this only whitelists and defaults.
func seedFormat() string {
	switch v := strings.ToLower(strings.TrimSpace(os.Getenv("HIVE_LLM_PROVIDER"))); v {
	case "openai", "openai-responses", "ollama":
		return v
	}
	return "anthropic"
}

// seedProfileFromEnv creates and activates one profile from HIVE_LLM_* when the
// DB has no active profile. Best-effort: every failure is logged, never fatal,
// because the env fallback in New() still yields a working engine.
func (s *Server) seedProfileFromEnv() {
	if s.m == nil || s.m.pg == nil {
		return
	}
	if active, err := s.m.pg.ActiveProfile(); err == nil && active != nil {
		return
	}
	id := strings.ToLower(strings.TrimSpace(os.Getenv("HIVE_LLM_PROVIDER_ID")))
	if id == "" {
		id = strings.ToLower(strings.TrimSpace(os.Getenv("HIVE_LLM_PROVIDER")))
	}
	if id == "" {
		return
	}
	format := seedFormat()
	model := strings.TrimSpace(os.Getenv("HIVE_LLM_MODEL"))
	if model == "" {
		log.Printf("[llm-seed] %q: HIVE_LLM_MODEL is empty, not seeding", id)
		return
	}
	key := os.Getenv("HIVE_KEY_" + strings.ToUpper(strings.ReplaceAll(id, "-", "_")))
	if key == "" {
		switch format {
		case "ollama":
		case "anthropic":
			key = os.Getenv("ANTHROPIC_API_KEY")
		default:
			key = os.Getenv("OPENAI_API_KEY")
		}
	}
	if key == "" && format != "ollama" {
		log.Printf("[llm-seed] %q: no API key in the environment, not seeding", id)
		return
	}
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("HIVE_LLM_BASE_URL")), "/")

	newID, err := s.m.pg.SaveProfile(&db.LLMProfile{
		Name:      "default",
		Format:    format,
		Model:     model,
		BaseURL:   base,
		Proxy:     strings.TrimSpace(os.Getenv("HIVE_LLM_PROXY")),
		APIKey:    key,
		IsDefault: true,
		Streaming: true,
		Priority:  100,
	})
	if err != nil {
		log.Printf("[llm-seed] %q: save profile: %v", id, err)
		return
	}
	if err := s.m.pg.SetActiveProfile(newID); err != nil {
		log.Printf("[llm-seed] %q: activate profile: %v", id, err)
		return
	}
	log.Printf("[llm-seed] seeded profile %q from .env (%s / %s)", id, format, model)
}
'''

CF_YML = """# hive-providers: ephemeral Cloudflare quick tunnel (no account, no DNS).
# The public hostname is printed by: docker compose logs -f cloudflared
services:
  cloudflared:
    image: cloudflare/cloudflared:latest
    command: tunnel --no-autoupdate --url http://hive:%s
    depends_on:
      - hive
    restart: unless-stopped
""" % APP_PORT

DNSCRYPT_YML = """# hive-providers: dnscrypt-proxy resolver for outbound lookups.
networks:
  access:
    ipam:
      config:
        - subnet: 172.31.240.0/24

services:
  dnscrypt:
    image: klutchell/dnscrypt-proxy:latest
    volumes:
      - ./deploy/access/dnscrypt-proxy.toml:/config/dnscrypt-proxy.toml:ro
    networks:
      access:
        ipv4_address: 172.31.240.53
    restart: unless-stopped

  hive:
    dns:
      - 172.31.240.53
    networks:
      - default
      - access
"""

DNSCRYPT_TOML = """# hive-providers: minimal dnscrypt-proxy config. Encrypted, no-log, DNSSEC.
listen_addresses = ['0.0.0.0:53']
max_clients = 250
ipv4_servers = true
ipv6_servers = false
dnscrypt_servers = true
doh_servers = true
require_dnssec = true
require_nolog = true
require_nofilter = false
timeout = 5000
keepalive = 30
cache = true
cache_size = 4096
cache_min_ttl = 2400
cache_max_ttl = 86400
cache_neg_min_ttl = 60
cache_neg_max_ttl = 600

[sources]
  [sources.'public-resolvers']
  urls = ['https://raw.githubusercontent.com/DNSCrypt/dnscrypt-resolvers/master/v3/public-resolvers.md', 'https://download.dnscrypt.info/resolvers-list/v3/public-resolvers.md']
  cache_file = '/var/cache/dnscrypt-proxy/public-resolvers.md'
  minisign_key = 'RWQf6LRCGA9i53mlYecO4IzT51TGPpvWucNSCh1CBM0QTaLn73Y7GFO3'
  refresh_delay = 72
"""

TOR_YML = """# hive-providers: Tor hidden service for the web UI.
# Read the .onion with: docker compose exec tor cat /var/lib/tor/hive/hostname
services:
  tor:
    image: instrumentisto/tor:latest
    volumes:
      - ./deploy/access/torrc:/etc/tor/torrc:ro
      - tor-keys:/var/lib/tor
    depends_on:
      - hive
    restart: unless-stopped

volumes:
  tor-keys:
"""

TORRC = """# hive-providers: hidden service only, no SOCKS on the host.
SocksPort 0
Log notice stdout
DataDirectory /var/lib/tor
HiddenServiceDir /var/lib/tor/hive
HiddenServicePort 80 hive:%s
""" % APP_PORT


def check_catalog():
    print("id              label               group         format            free  base")
    for pid, label, group, fmt, base, free, models, note in CATALOG:
        print(pid.ljust(16) + label.ljust(20) + group.ljust(14) + fmt.ljust(18) + ("yes" if free else "no").ljust(6) + base)
    return 0


def revert():
    if not BACKUPS.parent.exists():
        die("no backups to revert")
    newest = sorted(BACKUPS.parent.iterdir())[-1]
    targets = {}
    for p in (LLM_PAGE, PRESETS, SEED, POOL, SERVER, ORPHAN_GO, ORPHAN_CARD):
        targets[p.name] = p
    for f in newest.iterdir():
        t = targets.get(f.name)
        if t:
            t.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(f, t)
            ok("restored " + rel(t))
    print("  backups kept at " + str(newest))
    return 0


def cleanup_orphans():
    removed = False
    for p in (ORPHAN_GO, ORPHAN_CARD):
        if p.exists():
            save(p)
            p.unlink()
            ok("removed orphan " + rel(p))
            removed = True
    if SERVER.exists():
        src = SERVER.read_text(encoding="utf-8")
        keep = []
        for ln in src.splitlines(keepends=True):
            if "registerProviders" not in ln:
                keep.append(ln)
        if len(keep) != len(src.splitlines(keepends=True)):
            save(SERVER)
            SERVER.write_text("".join(keep), encoding="utf-8", newline="\n")
            ok("removed registerProviders() from server.go")
            removed = True
    if OLD_SETTINGS.exists():
        src = OLD_SETTINGS.read_text(encoding="utf-8")
        out = re.sub(r"^import ProvidersCard.*\n", "", src, flags=re.M)
        out = re.sub(r"^\s*<ProvidersCard.*\n", "", out, flags=re.M)
        if out != src:
            save(OLD_SETTINGS)
            OLD_SETTINGS.write_text(out, encoding="utf-8", newline="\n")
            ok("removed providers-card from the settings page")
            removed = True
    if not removed:
        ok("no orphans present")


def write_env(entries):
    mark = "# >>> hive-providers"
    end = "# <<< hive-providers"
    text = ""
    if ENV.exists():
        text = ENV.read_text(encoding="utf-8")
    text = re.sub(re.escape(mark) + r".*?" + re.escape(end) + r"\n?", "", text, flags=re.S)
    text = text.rstrip() + "\n"
    body = "\n".join(k + "=" + v for k, v in entries.items())
    if text.strip():
        text = text + "\n" + mark + "\n" + body + "\n" + end + "\n"
    else:
        text = mark + "\n" + body + "\n" + end + "\n"
    if ENV.exists():
        save(ENV)
    ENV.write_text(text, encoding="utf-8", newline="\n")
    try:
        os.chmod(ENV, 0o600)
    except OSError:
        pass


def wizard(default, key):
    print("\n  Providers:")
    n = 1
    for pid, label, group, fmt, base, free, models, note in CATALOG:
        print("   " + str(n).rjust(2) + ". " + label.ljust(22) + ("[free] " if free else "") + note)
        n += 1

    pid = default
    while not pid:
        raw = input("  number for the DEFAULT provider: ").strip()
        if raw.isdigit() and 1 <= int(raw) <= len(CATALOG):
            pid = CATALOG[int(raw) - 1][0]
        else:
            warn("pick a number from the list")
    if pid not in BY_ID:
        die("unknown provider " + pid)

    entry = BY_ID[pid]
    label = entry[1]
    fmt = entry[3]
    base = entry[4]
    free = entry[5]
    models = entry[6]

    model = input("  model [" + models[0] + "]: ").strip() or models[0]
    k = key
    if not k:
        k = input("  " + label + " API key: ").strip()
    if not k and pid != "ollama":
        die("a key is required for the default provider")
    model = wire_model(pid, model)

    entries = {}
    entries["HIVE_LLM_PROVIDER"] = fmt
    entries["HIVE_LLM_PROVIDER_ID"] = pid
    entries["HIVE_LLM_BASE_URL"] = base
    entries["HIVE_LLM_MODEL"] = model
    entries[env_key(pid)] = k
    if fmt == "anthropic":
        entries["ANTHROPIC_API_KEY"] = k
    elif fmt == "openai":
        entries["OPENAI_API_KEY"] = k

    if free:
        print("  free route pinned: the app calls " + model)
    shown = mask(k) if k else "(none)"
    print("\n  default: " + label + " / " + model + "  key " + shown)

    while True:
        more = input("  add a key for another provider? (y/N): ").strip().lower()
        if not more.startswith("y"):
            break
        raw = input("  number: ").strip()
        if not (raw.isdigit() and 1 <= int(raw) <= len(CATALOG)):
            warn("skipped")
            continue
        oid = CATALOG[int(raw) - 1][0]
        okey = input("  " + BY_ID[oid][1] + " key: ").strip()
        if okey:
            entries[env_key(oid)] = okey
            ok(BY_ID[oid][1] + " key stored as " + env_key(oid))
    return entries


def write_access(picks):
    DEPLOY.mkdir(parents=True, exist_ok=True)
    chains = ["-f docker-compose.yml"]
    if "cloudflare" in picks:
        (DEPLOY / "docker-compose.cloudflare.yml").write_text(CF_YML, encoding="utf-8", newline="\n")
        chains.append("-f deploy/access/docker-compose.cloudflare.yml")
        ok("cloudflare quick tunnel -> deploy/access/docker-compose.cloudflare.yml")
    if "dnscrypt" in picks:
        (DEPLOY / "docker-compose.dnscrypt.yml").write_text(DNSCRYPT_YML, encoding="utf-8", newline="\n")
        (DEPLOY / "dnscrypt-proxy.toml").write_text(DNSCRYPT_TOML, encoding="utf-8", newline="\n")
        chains.append("-f deploy/access/docker-compose.dnscrypt.yml")
        ok("dnscrypt-proxy -> deploy/access/docker-compose.dnscrypt.yml")
    if "tor" in picks:
        (DEPLOY / "docker-compose.tor.yml").write_text(TOR_YML, encoding="utf-8", newline="\n")
        (DEPLOY / "torrc").write_text(TORRC, encoding="utf-8", newline="\n")
        chains.append("-f deploy/access/docker-compose.tor.yml")
        ok("tor hidden service -> deploy/access/docker-compose.tor.yml")

    print("\n  bring up:")
    print("    docker compose " + " ".join(chains) + " up -d --build")
    if "cloudflare" in picks:
        print("  public URL:  docker compose logs -f cloudflared  (look for https://<name>.trycloudflare.com)")
    if "tor" in picks:
        print("  .onion:      docker compose exec tor cat /var/lib/tor/hive/hostname")
    if "dnscrypt" in picks:
        print("  resolver:    hive now resolves through dnscrypt on the access bridge")


def access_menu(picks):
    if picks:
        out = [p.strip() for p in picks.split(",") if p.strip()]
        for p in out:
            if p not in ("cloudflare", "dnscrypt", "tor"):
                die("unknown access option: " + p)
        return out
    print("\n  Remote access (blank = none):")
    print("   1. Cloudflare quick tunnel - public https, no account")
    print("   2. dnscrypt-proxy         - encrypted DNS for the app")
    print("   3. Tor hidden service     - .onion, no public DNS")
    raw = input("  numbers, comma separated: ").strip()
    table = {"1": "cloudflare", "2": "dnscrypt", "3": "tor"}
    out = []
    for c in raw.split(","):
        c = c.strip()
        if c in table:
            out.append(table[c])
    return out


def build_presets_data():
    lines = []
    for pid, label, group, fmt, base, free, models, note in CATALOG:
        lines.append("  {")
        lines.append('    id: "' + pid + '",')
        lines.append('    name: "' + label + '",')
        lines.append('    label: "' + label + '",')
        lines.append('    group: "' + group + '",')
        lines.append('    format: "' + fmt + '",')
        lines.append('    base_url: "' + base + '",')
        lines.append('    model: "' + wire_model(pid, models[0]) + '",')
        if free:
            lines.append("    freeOnly: true,")
        else:
            lines.append("    freeOnly: false,")
        lines.append('    note: "' + note + '",')
        lines.append("  }")
    return ",\n".join(lines)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--check", action="store_true")
    ap.add_argument("--revert", action="store_true")
    ap.add_argument("--no-prompt", action="store_true")
    ap.add_argument("--default", default="")
    ap.add_argument("--key", default="")
    ap.add_argument("--access", default="")
    a = ap.parse_args()

    if a.check:
        return check_catalog()
    if a.revert:
        return revert()

    if not (ROOT / "go.mod").exists():
        die("run from the repo root (go.mod not found here)")
    if not LLM_PAGE.exists():
        die("missing " + rel(LLM_PAGE) + " - the LLM page is under (main)/system/llm, not app/settings")

    pairs = []
    pairs.append((LLM_PAGE, A_IMPORT, M_IMPORT))
    pairs.append((LLM_PAGE, A_PROFILE_ID, M_APPLY))
    pairs.append((LLM_PAGE, A_SHEET, M_SHEET))
    pairs.append((POOL, A_POOL, M_SEED))
    for path, anchor, marker in pairs:
        src = path.read_text(encoding="utf-8")
        if marker in src:
            continue
        if anchor not in src:
            die("anchor not found in " + rel(path) + ": " + repr(anchor))

    print("hive_providers.py - " + STAMP)
    cleanup_orphans()

    if PRESETS.exists():
        warn(rel(PRESETS) + " exists; left alone")
    else:
        groups = '"' + '", "'.join(GROUPS) + '"'
        write(PRESETS, PRESETS_SRC % (build_presets_data(), "[" + groups + "]"))

    if SEED.exists():
        warn(rel(SEED) + " exists; left alone")
    else:
        write(SEED, SEED_SRC)

    patch(LLM_PAGE, A_IMPORT, IMPORT_SRC, M_IMPORT)
    patch(LLM_PAGE, A_PROFILE_ID, APPLY_SRC, M_APPLY)
    patch(LLM_PAGE, A_SHEET, MOUNT_SRC, M_SHEET)
    patch(POOL, A_POOL, "\n\ts.seedProfileFromEnv() // hive-providers: .env bootstrap", M_SEED)

    if a.no_prompt:
        print("\n  no prompt: presets are on the New-profile sheet; .env and access untouched.")
        return 0

    entries = wizard(a.default, a.key)
    write_env(entries)
    print("\n  wrote " + str(len(entries)) + " variables to .env (0600)")

    picks = access_menu(a.access)
    if picks:
        write_access(picks)

    print("\n  done. rebuild, then: LLM page -> Create -> pick a preset.")
    print("  Free-only presets keep their :free route; nothing bills silently.")
    return 0


if __name__ == "__main__":
    sys.exit(main())

