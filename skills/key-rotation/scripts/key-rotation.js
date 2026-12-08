// key-rotation.js — opencode plugin: per-provider round-robin API-key rotation.
//
// On every LLM call opencode fires "chat.headers" with the provider that will
// be used. We look up that provider's ordered key list (from rotation.json, the
// single source of truth shared with scripts/keyrotate.py), pick the current
// key for that provider, set the Authorization header to it, then advance the
// provider's cursor so the next call uses the next key (1 -> 2 -> ... -> N).
//
// This spreads a single provider's load/rate-limit across its keys. The
// *cross-provider* rotation (exhaust provider A, move to provider B) is the
// job of the keyrotate.py script / HIVE agent; opencode routes to whichever
// provider+model is selected in /models, and this plugin rotates that provider's keys.
//
// No secrets are stored here — keys are read from the process environment by
// env var name; cursors live in a small state file.

import { readFileSync, writeFileSync, mkdirSync, existsSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const HERE =
  typeof fileURLToPath === "function" && import.meta?.url
    ? dirname(fileURLToPath(import.meta.url))
    : "/home/node/HIVE/skills/key-rotation/scripts";
const SKILL_ROOT = join(HERE, "..");
const ROTATION = join(SKILL_ROOT, "rotation.json");
const STATE = join(SKILL_ROOT, "state", "opencode.keys.json");
const DEFAULT_ENV_FILE = "/home/node/HIVE/.env";

const FAIL_CODES = new Set([401, 403, 429]);

// Fallback key source: opencode does not necessarily load /home/node/HIVE/.env
// into its process env. Load it once (process env still wins) so key lookups
// resolve the same way they do for scripts/keyrotate.py.
let _envFallback = null;
function envFallback() {
  if (_envFallback) return _envFallback;
  _envFallback = new Map();
  let file = DEFAULT_ENV_FILE;
  try {
    const rotation = loadRotation();
    if (rotation?.env_file) file = rotation.env_file;
  } catch (e) {
    console.error("[key-rotation] failed to read rotation.json:", e?.message || e);
  }
  try {
    if (existsSync(file)) {
      for (const raw of readFileSync(file, "utf8").split(/\r?\n/)) {
        let line = raw.trim();
        if (!line || line.startsWith("#")) continue;
        if (line.startsWith("export ")) line = line.slice(7).trim();
        const eq = line.indexOf("=");
        if (eq < 1) continue;
        const k = line.slice(0, eq).trim();
        let v = line.slice(eq + 1).trim();
        if (v.length >= 2 && (v[0] === '"' || v[0] === "'") && v[v.length - 1] === v[0]) v = v.slice(1, -1);
        _envFallback.set(k, v);
      }
    }
  } catch (e) {
    console.error("[key-rotation] failed to parse env file:", e?.message || e);
  }
  return _envFallback;
}
function readKey(name) {
  return process.env[name] || envFallback().get(name) || "";
}

function loadRotation() {
  return JSON.parse(readFileSync(ROTATION, "utf8"));
}

function loadState() {
  try {
    if (existsSync(STATE)) return JSON.parse(readFileSync(STATE, "utf8"));
  } catch {}
  return {};
}

function saveState(st) {
  try {
    mkdirSync(dirname(STATE), { recursive: true });
    writeFileSync(STATE, JSON.stringify(st, null, 2) + "\n");
  } catch {}
}

// opencode provider id -> ordered list of env var names for its keys.
function providerKeys(providerId, rotation) {
  const p = rotation.order.find((x) => x.provider === providerId);
  if (!p) return null;
  return p.keys.map((k) => (typeof k === "string" ? k : k.env));
}

// Pick the key for a provider at the given cursor, skipping any whose value is
// empty; returns the key value or null.
function keyAt(envList, cursor) {
  const n = envList.length;
  for (let step = 0; step < n; step++) {
    const i = (cursor + step) % n;
    const val = readKey(envList[i]);
    if (val) return { key: val, index: i };
  }
  return null;
}

export default async function keyRotationPlugin(_input, _options) {
  let state = loadState();

  return {
    "chat.headers": async (_i, output) => {
      let rotation;
      try {
        rotation = loadRotation();
      } catch {
        return;
      }
      const providerId = _i?.provider?.info?.id;
      if (!providerId) return;

      const envList = providerKeys(providerId, rotation);
      if (!envList || envList.length === 0) return;

      const cursor = state[providerId] ?? 0;
      const hit = keyAt(envList, cursor);
      if (!hit) return;

      // Set the credential for this call, then advance so the next call rotates.
      output.headers.Authorization = `Bearer ${hit.key}`;
      state[providerId] = (hit.index + 1) % envList.length;
      saveState(state);
      state = loadState();
    },
  };
}

// Exposed for tests / manual use: advance a provider past a failed key.
export function advanceProvider(providerId, failStatus) {
  if (!FAIL_CODES.has(failStatus)) return false;
  let rotation;
  try {
    rotation = loadRotation();
  } catch {
    return false;
  }
  const envList = providerKeys(providerId, rotation);
  if (!envList) return false;
  const st = loadState();
  st[providerId] = ((st[providerId] ?? 0) + 1) % envList.length;
  saveState(st);
  return true;
}
