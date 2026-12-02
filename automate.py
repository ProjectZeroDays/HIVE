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
from datetime import datetime
from pathlib import Path

REPO_DIR = Path.cwd()
LOG_FILE = REPO_DIR / "automation.log"
MAX_CYCLES = 50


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
            cmd, shell=True, capture_output=True, text=True, timeout=timeout
        )
        return result.returncode, result.stdout, result.stderr
    except subprocess.TimeoutExpired:
        return -1, "", f"Timeout after {timeout}s"
    except Exception as e:
        return -1, "", str(e)


def smoke_check():
    """Run basic smoke checks."""
    log("Running smoke checks...", "cycle")
    checks = []

    # Binary exists
    binary = REPO_DIR / "hive.exe"
    checks.append(("Binary exists", binary.exists()))

    # Go vet
    rc, _, _ = run("go vet ./...", timeout=120)
    checks.append(("go vet passes", rc == 0))

    # Build compiles
    rc, _, _ = run("go build ./cmd/hive", timeout=300)
    checks.append(("Go build compiles", rc == 0))

    # Health endpoint (if server running)
    import urllib.request
    try:
        with urllib.request.urlopen("http://127.0.0.1:8787/api/health", timeout=5) as resp:
            data = resp.read().decode()
            checks.append(("Health endpoint", data.strip() == '{"ok":true}'))
    except Exception:
        checks.append(("Health endpoint", False))

    all_pass = all(ok for _, ok in checks)
    for name, ok in checks:
        log(f"  {name}: {'PASS' if ok else 'FAIL'}", "ok" if ok else "error")
    return all_pass


def run_tests():
    """Run Go test suite."""
    log("Running test suite...", "cycle")
    rc, out, err = run("go test -count=1 ./...", timeout=600)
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
        rc, _, err = run(
            f"CGO_ENABLED=0 GOOS={goos.split('/')[0]} GOARCH={goos.split('/')[1]} "
            f"go build -tags embedui -trimpath -o {out} ./cmd/hive",
            timeout=600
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
        timeout=60
    )
    log(f"Release {version}: rc={rc}", "ok" if rc == 0 else "error")
    return rc == 0


def refactor():
    """Run formatting and linting."""
    log("Running refactor/format checks...", "cycle")
    rc, _, _ = run("gofmt -l .", timeout=30)
    if rc == 0:
        log("gofmt: clean", "ok")
    else:
        log("gofmt: formatting issues found", "warn")
        run("gofmt -w .", timeout=30)
    return True


def automation_cycle(branch, create_rel=False):
    """One full cycle of the automation workflow."""
    log(f"Starting automation cycle", "cycle")
    results = {}

    results["pull"] = git_pull()
    results["smoke"] = smoke_check()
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
