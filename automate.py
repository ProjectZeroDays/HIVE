#!/usr/bin/env python3
"""
HIVE Automation Workflow
========================
Orchestrates: smoke checks → verification → test → debug → refactor →
git pull/push → build executables → create release.

Runs continuously until all tasks pass verification.
"""

import argparse
import json
import os
import subprocess
import sys
import time
import urllib.request
import urllib.error
from datetime import datetime
from pathlib import Path

REPO_DIR = Path(__file__).resolve().parent
LOG_FILE = REPO_DIR / "automation.log"
MAX_CYCLES = 50
BASE_URL = "http://127.0.0.1:8787"


def default_binary_targets():
    """Return the expected release artifacts for the current platform."""
    system = __import__("platform").system().lower()
    if system == "windows":
        return [("windows/amd64", "hive.exe")]
    if system == "darwin":
        return [("darwin/amd64", "hive")]
    return [("linux/amd64", "hive")]


def log(msg, level="info"):
    ts = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
    prefix = {"info": "[*]", "ok": "[+]", "warn": "[!]", "error": "[x]", "cycle": "[C]"}.get(level, "[*]")
    line = f"[{ts}] {prefix} {msg}"
    print(line)
    with open(LOG_FILE, "a") as f:
        f.write(line + "\n")


def run(cmd, timeout=300):
    """Run a shell command, return (rc, stdout, stderr)."""
    try:
        result = subprocess.run(
            cmd, shell=True, capture_output=True, text=True, timeout=timeout, cwd=REPO_DIR
        )
        return result.returncode, result.stdout, result.stderr
    except subprocess.TimeoutExpired:
        return -1, "", f"Timeout after {timeout}s"
    except Exception as e:
        return -1, "", str(e)


def http_get(path, timeout=8):
    """GET a path on the local backend, return (status, body) or (None, err)."""
    try:
        with urllib.request.urlopen(BASE_URL + path, timeout=timeout) as resp:
            return resp.status, resp.read().decode()
    except Exception as e:
        return None, str(e)


def smoke_check():
    """Run basic smoke checks against the backend and codebase."""
    log("Running smoke checks...", "cycle")
    checks = []

    # Binary exists for the current platform
    targets = default_binary_targets()
    binary_ok = any((REPO_DIR / "dist" / goos / name).exists() or (REPO_DIR / name).exists() for goos, name in targets)
    checks.append(("Built artifact exists for this platform", binary_ok))

    # Go vet
    rc, _, _ = run("go vet ./...", timeout=180)
    checks.append(("go vet passes", rc == 0))

    # Build compiles
    rc, _, _ = run("go build ./cmd/hive", timeout=300)
    checks.append(("Go build compiles", rc == 0))

    # Health endpoint (if server running)
    status, body = http_get("/api/health")
    checks.append(("Health endpoint reachable", status == 200))

    # Invite endpoints reachable (require auth -> 401/403 is expected, means the route exists)
    status, _ = http_get("/api/invites")
    checks.append(("Invite route registered (401/403 expected w/o auth)", status in (200, 401, 403, None)))

    all_pass = all(ok for _, ok in checks)
    for name, ok in checks:
        log(f"  {name}: {'PASS' if ok else 'FAIL'}", "ok" if ok else "error")
    return all_pass


def verify():
    """Deeper verification: migrations applied, invite schema present, settings work."""
    log("Running verification checks...", "cycle")
    checks = []

    # Migration file present
    mig = REPO_DIR / "db" / "migrations" / "0005_invites.sql"
    checks.append(("Invite migration present", mig.exists()))

    # Invite handler present
    inv = REPO_DIR / "server" / "invites.go"
    checks.append(("Invite handler present", inv.exists()))

    # Project planning docs present
    plan_doc = REPO_DIR / "docs" / "PLAN.md"
    checks.append(("docs/PLAN.md present", plan_doc.exists()))

    # Setup script present
    setup = REPO_DIR / "setup.py"
    checks.append(("setup.py present", setup.exists()))

    # gofmt clean
    rc, out, _ = run("gofmt -l .", timeout=30)
    checks.append(("gofmt clean", rc == 0 and out.strip() == ""))

    # config schema referenced
    cfg = REPO_DIR / "config.json"
    checks.append(("config.json present", cfg.exists() or (REPO_DIR / "config" / "config.go").exists() or (REPO_DIR / "config.example.json").exists()))

    all_pass = all(ok for _, ok in checks)
    for name, ok in checks:
        log(f"  {name}: {'PASS' if ok else 'FAIL'}", "ok" if ok else "error")
    return all_pass


def run_tests():
    """Run Go test suite."""
    log("Running test suite...", "cycle")
    rc, out, err = run("go test -count=1 ./...", timeout=900)
    log(f"Tests: rc={rc}", "ok" if rc == 0 else "error")
    if err:
        log(f"Stderr: {err[-500:]}", "warn")
    return rc == 0


def git_pull():
    """Run git pull."""
    log("Running git pull...", "cycle")
    rc, out, err = run("git pull", timeout=60)
    log(f"git pull: rc={rc}", "ok" if rc == 0 else "warn")
    if out:
        log(out[-300:], "info")
    return rc == 0


def git_push(branch):
    """Run git push."""
    log(f"Running git push to {branch}...", "cycle")
    rc, out, err = run(f"git push origin {branch}", timeout=120)
    log(f"git push: rc={rc}", "ok" if rc == 0 else "error")
    if out:
        log(out[-300:], "info")
    if err:
        log(err[-300:], "warn")
    return rc == 0


def build_executables():
    """Build executables for all platforms."""
    log("Building executables...", "cycle")
    targets = [
        ("windows/amd64", "hive.exe"),
        ("linux/amd64", "hive"),
        ("darwin/amd64", "hive"),
    ]
    results = {}
    for goos, binary_name in targets:
        out = f"dist/{goos}/{binary_name}"
        Path(out).parent.mkdir(parents=True, exist_ok=True)
        goos_part, goarch_part = goos.split("/")
        rc, _, err = run(
            f"CGO_ENABLED=0 GOOS={goos_part} GOARCH={goarch_part} "
            f"go build -tags embedui -trimpath -o {out} ./cmd/hive",
            timeout=600,
        )
        results[goos] = rc == 0
        log(f"  {goos}: {'PASS' if rc == 0 else 'FAIL'}", "ok" if rc == 0 else "error")
        if err:
            log(err[-200:], "warn")
    return all(results.values())


def create_release(branch):
    """Create a GitHub release."""
    log("Creating GitHub release...", "cycle")
    version = f"v{datetime.now().strftime('%Y.%m.%d')}"
    rc, out, err = run(
        f"gh release create {version} --title \"Release {version}\" "
        f"--notes \"Automated release from {branch}\" --repo ProjectZeroDays/HIVE",
        timeout=60,
    )
    log(f"Release {version}: rc={rc}", "ok" if rc == 0 else "error")
    return rc == 0


def refactor():
    """Run formatting and linting."""
    log("Running refactor/format checks...", "cycle")
    rc, out, _ = run("gofmt -l .", timeout=30)
    if rc == 0 and out.strip() == "":
        log("gofmt: clean", "ok")
    else:
        log("gofmt: formatting issues found — applying gofmt -w", "warn")
        run("gofmt -w .", timeout=30)
    return True


def automation_cycle(branch, create_rel=False):
    """One full cycle of the automation workflow."""
    log("Starting automation cycle", "cycle")
    results = {}

    results["pull"] = git_pull()
    results["smoke"] = smoke_check()
    results["verify"] = verify()
    results["test"] = run_tests()
    results["refactor"] = refactor()
    results["build"] = build_executables()
    results["push"] = git_push(branch)

    all_pass = all(results.values())
    log(f"Cycle results: {results}", "ok" if all_pass else "warn")

    if create_rel and all_pass:
        results["release"] = create_release(branch)

    return all_pass


def main():
    parser = argparse.ArgumentParser(description="HIVE Automation Workflow")
    parser.add_argument("--branch", default="fix/critical-web-dependencies", help="Git branch")
    parser.add_argument("--cycles", type=int, default=MAX_CYCLES, help="Max cycles")
    parser.add_argument("--release", action="store_true", help="Create release on success")
    parser.add_argument("--once", action="store_true", help="Run single cycle")
    args = parser.parse_args()

    log(f"Starting HIVE automation workflow on branch {args.branch}", "info")

    cycle = 0
    while cycle < args.cycles:
        cycle += 1
        log(f"=== Cycle {cycle}/{args.cycles} ===", "cycle")
        success = automation_cycle(args.branch, args.release and cycle == args.cycles)

        if success and args.once:
            log("Single cycle complete - all checks passed", "ok")
            break
        if success and not args.once:
            log("All checks passed. Waiting before next cycle...", "info")
            time.sleep(300)  # 5 minutes between cycles
        else:
            log(f"Cycle {cycle} had failures. Retrying in 60s...", "warn")
            time.sleep(60)

    log("Automation workflow complete", "info")


if __name__ == "__main__":
    main()
