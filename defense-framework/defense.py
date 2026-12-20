#!/usr/bin/env python3
"""
Defense Framework CLI

Modular defensive security framework with AI-driven orchestration.
Modules can be run individually or via the AI orchestrator which
decides when and how to use each tool based on context.

Usage:
    python defense.py --list
    python defense.py --run vuln_scan --target http://127.0.0.1:3000
    python defense.py --orchestrate --context routine --target http://127.0.0.1:3000
    python defense.py --orchestrate --context alert --threat-level high
    python defense.py --module hardening --enable
    python defense.py --report
"""

import argparse
import json
import logging
import sys
from pathlib import Path

# Ensure package imports work when run as a script
FRAMEWORK_DIR = Path(__file__).resolve().parent
sys.path.insert(0, str(FRAMEWORK_DIR))

from core.plugin_base import ModuleCategory, PluginManager  # noqa: E402
from core.orchestrator import (  # noqa: E402
    AIOrchestrator,
    DecisionContext,
    OrchestrationPlan,
    ThreatLevel,
)

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(name)s: %(message)s",
    datefmt="%Y-%m-%d %H:%M:%S",
)

logger = logging.getLogger("defense.cli")


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        description="Modular Defensive Security Framework",
        epilog="Run individual modules or let the AI orchestrator decide which to use.",
    )
    sub = parser.add_subparsers(dest="command", required=True)

    # --list
    sub.add_parser("list", help="List all loaded modules and their status")

    # --run <module>
    run_p = sub.add_parser("run", help="Run a single module")
    run_p.add_argument("module", help="Module name (e.g. vuln_scan, hardening)")
    run_p.add_argument("--target", help="Target URL, host, or path")
    run_p.add_argument("--param", action="append", help="Key=value parameter (repeatable)")
    run_p.add_argument("--enable", action="store_true", help="Enable the module before running")

    # --orchestrate
    orch_p = sub.add_parser("orchestrate", help="Run AI orchestrator to decide and execute modules")
    orch_p.add_argument(
        "--context",
        choices=[c.value for c in DecisionContext],
        default="routine",
        help="Operational context (default: routine)",
    )
    orch_p.add_argument("--target", help="Target to scan/assess")
    orch_p.add_argument(
        "--threat-level",
        choices=[t.value for t in ThreatLevel],
        default="medium",
        help="Threat level (default: medium)",
    )
    orch_p.add_argument(
        "--dry-run",
        action="store_true",
        help="Show what would run without executing",
    )
    orch_p.add_argument(
        "--export",
        help="Export the plan to a JSON file",
    )

    # --enable / --disable
    mod_p = sub.add_parser("module", help="Enable or disable a module")
    mod_p.add_argument("name", help="Module name")
    mod_p.add_argument("action", choices=["enable", "disable"], help="Enable or disable")

    # --report
    sub.add_parser("report", help="Print last results from all modules")

    return parser


def format_params(param_list: Optional[list]) -> dict:
    params = {}
    if not param_list:
        return params
    for item in param_list:
        if "=" not in item:
            logger.warning("Skipping invalid param: %s", item)
            continue
        k, v = item.split("=", 1)
        # Try to cast booleans and numbers
        if v.lower() == "true":
            v = True
        elif v.lower() == "false":
            v = False
        else:
            try:
                v = int(v)
            except ValueError:
                try:
                    v = float(v)
                except ValueError:
                    pass
        params[k] = v
    return params


def cmd_list(pm: PluginManager) -> int:
    plugins = pm.list_plugins()
    if not plugins:
        print("No modules loaded.")
        return 0
    print(f"{'Module':<28} {'Category':<24} {'Status':<12} {'Enabled':<8} {'Auto':<6}")
    print("-" * 80)
    for p in plugins:
        print(
            f"{p['name']:<28} {p['category']:<24} {p['status']:<12} "
            f"{str(p['enabled']):<8} {str(p['auto_execute']):<6}"
        )
    return 0


def cmd_run(pm: PluginManager, args: argparse.Namespace) -> int:
    if args.enable:
        plugin = pm.get(args.module)
        if plugin:
            plugin.set_enabled(True)
            print(f"Enabled module: {args.module}")
        else:
            print(f"Module not loaded: {args.module}")
            return 1

    plugin = pm.get(args.module)
    if not plugin:
        print(f"Module not loaded: {args.module}")
        print("Loaded modules:", ", ".join(pm.plugins.keys()) or "none")
        return 1

    params = format_params(args.param)
    if args.target:
        params["target"] = args.target

    result = plugin.execute(**params)
    print(json.dumps(result.to_dict(), indent=2))
    return 0 if result.success else 1


def cmd_orchestrate(pm: PluginManager, args: argparse.Namespace) -> int:
    orch = AIOrchestrator(pm)
    context = DecisionContext(args.context)
    threat = ThreatLevel(args.threat_level)

    plan = orch.decide_and_execute(
        context=context,
        target=args.target,
        threat_level=threat,
        dry_run=args.dry_run,
    )

    print(json.dumps(plan.to_dict(), indent=2))

    if args.export:
        orch.export_plan(plan, args.export)
        print(f"\nPlan exported to: {args.export}")

    return 0


def cmd_module(pm: PluginManager, args: argparse.Namespace) -> int:
    plugin = pm.get(args.name)
    if not plugin:
        print(f"Module not loaded: {args.name}")
        return 1
    plugin.set_enabled(args.action == "enable")
    print(f"Module {args.name} {args.action}d")
    return 0


def cmd_report(pm: PluginManager) -> int:
    report = {}
    for name, plugin in pm.plugins.items():
        r = plugin.last_result
        report[name] = {
            "status": plugin.get_status(),
            "last_result": r.to_dict() if r else None,
        }
    print(json.dumps(report, indent=2))
    return 0


def main(argv: Optional[list] = None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)

    pm = PluginManager()
    pm.load_all()

    if args.command == "list":
        return cmd_list(pm)
    if args.command == "run":
        return cmd_run(pm, args)
    if args.command == "orchestrate":
        return cmd_orchestrate(pm, args)
    if args.command == "module":
        return cmd_module(pm, args)
    if args.command == "report":
        return cmd_report(pm)

    parser.print_help()
    return 1


if __name__ == "__main__":
    sys.exit(main())
