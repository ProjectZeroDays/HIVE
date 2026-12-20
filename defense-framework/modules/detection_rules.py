#!/usr/bin/env python3
"""
Detection Rules Module

Generates and manages detection rules for:
- Sigma (SIEM-agnostic detection format)
- YARA (file/malware pattern matching)
- Snort/Suricata (network IDS rules)

The module can generate rules from scan findings and validate rule syntax.
"""

import json
import logging
import os
import shutil
import subprocess
from datetime import datetime
from pathlib import Path
from typing import Any, Dict, List, Optional

from core.plugin_base import BasePlugin, ModuleCategory, ModuleConfig, ModuleResult

logger = logging.getLogger("defense.modules.detection_rules")


class DetectionRulesModule(BasePlugin):
    """
    Detection rules module.

    Capabilities:
    - Generate Sigma rules from vulnerability findings
    - Generate YARA rules from observed patterns
    - Generate Snort/Suricata rules from network indicators
    - Validate rule syntax where tooling is available
    """

    name = "detection_rules"
    category = ModuleCategory.DETECTION_RULES
    description = "Generate and manage Sigma, YARA, and Snort detection rules"
    version = "1.0.0"
    dependencies = []

    def __init__(self, config: ModuleConfig):
        super().__init__(config)
        self.rule_dirs: List[Path] = []
        self.yara_path = shutil.which("yara")
        self.snort_path = shutil.which("snort")

    def health_check(self) -> bool:
        return True  # Rule generation doesn't require external binaries

    def run(self, **kwargs) -> ModuleResult:
        rule_dirs = kwargs.get(
            "rule_dirs", self.config.parameters.get("rule_dirs", ["rules/sigma", "rules/yara"])
        )
        generate_from_findings = kwargs.get(
            "generate_from_findings", self.config.parameters.get("generate_from_findings", True)
        )
        target = kwargs.get("target", self.config.parameters.get("target", "/var/log"))

        results: Dict[str, Any] = {
            "target": target,
            "rules_generated": [],
            "rules_validated": [],
            "errors": [],
        }

        # Ensure rule directories exist
        for d in rule_dirs:
            Path(d).mkdir(parents=True, exist_ok=True)

        # Generate Sigma rules
        sigma_results = self._generate_sigma_rules(rule_dirs, generate_from_findings, target)
        results["rules_generated"].extend(sigma_results["generated"])
        results["errors"].extend(sigma_results["errors"])

        # Generate YARA rules
        yara_results = self._generate_yara_rules(rule_dirs, generate_from_findings, target)
        results["rules_generated"].extend(yara_results["generated"])
        results["errors"].extend(yara_results["errors"])

        # Generate Snort rules
        snort_results = self._generate_snort_rules(rule_dirs, generate_from_findings, target)
        results["rules_generated"].extend(snort_results["generated"])
        results["errors"].extend(snort_results["errors"])

        # Validate if tooling available
        if self.yara_path:
            val = self._validate_yara(rule_dirs)
            results["rules_validated"].extend(val)

        success = len(results["errors"]) == 0
        return ModuleResult(
            module_name=self.config.name,
            category=self.config.category,
            success=success,
            data=results,
            errors=results["errors"],
            metadata={
                "generated_at": datetime.utcnow().isoformat() + "Z",
                "total_rules": len(results["rules_generated"]),
            },
        )

    def _generate_sigma_rules(
        self, rule_dirs: List[str], generate_from_findings: bool, target: str
    ) -> Dict[str, Any]:
        """Generate Sigma detection rules."""
        generated: List[Dict[str, Any]] = []
        errors: List[str] = []

        # A basic Sigma rule for detecting brute-force authentication attempts
        sigma_brute = {
            "title": "Potential Brute Force Authentication Attempts",
            "id": "sigma-bruteforce-001",
            "status": "experimental",
            "description": "Detects multiple failed authentication attempts from a single source",
            "author": "Defense Framework",
            "date": "2026-12-20",
            "logsource": {
                "category": "authentication",
                "service": "ssh",
            },
            "detection": {
                "selection": {
                    "event_type": "failed_login",
                },
                "timeframe": "5m",
                "condition": "selection | count() > 5",
            },
            "level": "high",
            "tags": ["attack.bruteforce", "attack.t1110"],
        }

        sigma_path = Path(rule_dirs[0]) if rule_dirs else Path("rules/sigma")
        sigma_path.mkdir(parents=True, exist_ok=True)
        sigma_file = sigma_path / "brute_force_ssh.yml"
        try:
            sigma_file.write_text(self._sigma_to_yaml(sigma_brute))
            generated.append({
                "format": "sigma",
                "file": str(sigma_file),
                "title": sigma_brute["title"],
                "level": sigma_brute["level"],
            })
        except Exception as exc:  # noqa: BLE001
            errors.append(f"sigma generation: {exc}")

        # Web attack Sigma rule
        sigma_web = {
            "title": "Potential Web Application Attack",
            "id": "sigma-web-001",
            "status": "experimental",
            "description": "Detects common web attack patterns in HTTP logs",
            "author": "Defense Framework",
            "date": "2026-12-20",
            "logsource": {
                "category": "webserver",
            },
            "detection": {
                "selection": {
                    "method": ["GET", "POST"],
                    "uri|contains": ["../", "exec(", "cmd=", "select ", "union "],
                },
                "condition": "selection",
            },
            "level": "medium",
            "tags": ["attack.web", "attack.t1190"],
        }

        sigma_file2 = sigma_path / "web_attack.yml"
        try:
            sigma_file2.write_text(self._sigma_to_yaml(sigma_web))
            generated.append({
                "format": "sigma",
                "file": str(sigma_file2),
                "title": sigma_web["title"],
                "level": sigma_web["level"],
            })
        except Exception as exc:  # noqa: BLE001
            errors.append(f"sigma web generation: {exc}")

        return {"generated": generated, "errors": errors}

    def _sigma_to_yaml(self, rule: Dict[str, Any]) -> str:
        """Convert a Sigma rule dict to YAML string."""
        lines = []
        for key, value in rule.items():
            if isinstance(value, list):
                lines.append(f"{key}:")
                for item in value:
                    lines.append(f"  - {item}")
            elif isinstance(value, dict):
                lines.append(f"{key}:")
                for k, v in value.items():
                    lines.append(f"  {k}: {v}")
            else:
                lines.append(f"{key}: {value}")
        return "\n".join(lines) + "\n"

    def _generate_yara_rules(
        self, rule_dirs: List[str], generate_from_findings: bool, target: str
    ) -> Dict[str, Any]:
        """Generate YARA rules."""
        generated: List[Dict[str, Any]] = []
        errors: List[str] = []

        yara_rule = '''
rule Suspicious_PowerShell_EncodedCommand
{
    meta:
        description = "Detects base64-encoded PowerShell commands"
        author = "Defense Framework"
        date = "2026-12-20"
    strings:
        $encoded1 = /-enc [A-Za-z0-9+/=]{20,}/i
        $encoded2 = /-encodedcommand [A-Za-z0-9+/=]{20,}/i
        $bypass = /-ExecutionPolicy Bypass/i
    condition:
        any of ($encoded*) or $bypass
}
'''

        yara_path = Path(rule_dirs[1]) if len(rule_dirs) > 1 else Path("rules/yara")
        yara_path.mkdir(parents=True, exist_ok=True)
        yara_file = yara_path / "suspicious_powershell.yara"
        try:
            yara_file.write_text(yara_rule.strip() + "\n")
            generated.append({
                "format": "yara",
                "file": str(yara_file),
                "title": "Suspicious_PowerShell_EncodedCommand",
            })
        except Exception as exc:  # noqa: BLE001
            errors.append(f"yara generation: {exc}")

        return {"generated": generated, "errors": errors}

    def _generate_snort_rules(
        self, rule_dirs: List[str], generate_from_findings: bool, target: str
    ) -> Dict[str, Any]:
        """Generate Snort/Suricata network detection rules."""
        generated: List[Dict[str, Any]] = []
        errors: List[str] = []

        snort_rules = [
            # Detect potential web shell upload attempts
            'alert http any any -> any 80 (msg:"DEFENSE Potential Web Shell Upload"; flow:to_server,established; content:"PHP"; content:"move_uploaded_file"; nocase; classtype:web-application-attack; sid:1000001; rev:1;)',
            # Detect repeated failed SSH attempts (conceptual pattern)
            'alert tcp any any -> any 22 (msg:"DEFENSE SSH Brute Force Pattern"; flow:to_server,established; content:"SSH"; detection_filter:track by_src, count 5, seconds 60; classtype:attempted-recon; sid:1000002; rev:1;)',
        ]

        snort_path = Path(rule_dirs[0]) if rule_dirs else Path("rules/sigma")
        # Snort rules usually live in their own dir; place next to others for simplicity
        snort_dir = Path("rules/snort")
        snort_dir.mkdir(parents=True, exist_ok=True)
        snort_file = snort_dir / "defense.rules"
        try:
            snort_file.write_text("\n".join(snort_rules) + "\n")
            generated.append({
                "format": "snort",
                "file": str(snort_file),
                "rules": len(snort_rules),
            })
        except Exception as exc:  # noqa: BLE001
            errors.append(f"snort generation: {exc}")

        return {"generated": generated, "errors": errors}

    def _validate_yara(self, rule_dirs: List[str]) -> List[Dict[str, Any]]:
        """Validate YARA rules if yara binary is available."""
        validated: List[Dict[str, Any]] = []
        if not self.yara_path:
            return validated

        yara_dir = Path("rules/yara")
        if not yara_dir.exists():
            return validated

        for yara_file in yara_dir.glob("*.yara"):
            try:
                proc = subprocess.run(
                    [self.yara_path, str(yara_file), "/dev/null"],
                    capture_output=True,
                    text=True,
                    timeout=30,
                )
                validated.append({
                    "file": str(yara_file),
                    "valid": proc.returncode == 0,
                    "errors": proc.stderr.strip() if proc.returncode != 0 else [],
                })
            except Exception as exc:  # noqa: BLE001
                validated.append({
                    "file": str(yara_file),
                    "valid": False,
                    "errors": [str(exc)],
                })
        return validated
