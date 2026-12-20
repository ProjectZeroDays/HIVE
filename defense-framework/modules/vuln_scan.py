#!/usr/bin/env python3
"""
Vulnerability Scanner Module

Wraps Nikto (web server scanner) and Nuclei (template-based scanner)
into the defense framework plugin system.
"""

import json
import logging
import os
import shutil
import subprocess
from datetime import datetime
from typing import Any, Dict, List, Optional

from core.plugin_base import BasePlugin, ModuleCategory, ModuleConfig, ModuleResult

logger = logging.getLogger("defense.modules.vuln_scan")


class VulnerabilityScanner(BasePlugin):
    """
    Vulnerability scanning module.

    Supports:
    - nikto: web server configuration and outdated software checks
    - nuclei: template-based vulnerability scanning

    The module detects which scanner binaries are available and uses them.
    """

    name = "vulnerability_scanner"
    category = ModuleCategory.VULNERABILITY_SCAN
    description = "Web and network vulnerability scanning (Nikto, Nuclei)"
    version = "1.0.0"
    dependencies = []

    def __init__(self, config: ModuleConfig):
        super().__init__(config)
        self.nikto_path = shutil.which("nikto")
        self.nuclei_path = shutil.which("nuclei")
        self.available_scanners: List[str] = []
        if self.nikto_path:
            self.available_scanners.append("nikto")
        if self.nuclei_path:
            self.available_scanners.append("nuclei")

    def health_check(self) -> bool:
        return bool(self.available_scanners)

    def run(self, **kwargs) -> ModuleResult:
        target = kwargs.get("target") or self.config.parameters.get("target", "http://127.0.0.1:3000")
        scan_type = kwargs.get("scan_type", "web")
        aggressive = kwargs.get("aggressive", False)
        output_format = kwargs.get("output_format", "json")

        results: Dict[str, Any] = {
            "target": target,
            "scan_type": scan_type,
            "scanners_used": [],
            "findings": [],
            "summary": {},
        }
        errors: List[str] = []

        # If target is a URL, run nikto. Otherwise try nuclei.
        is_url = target.startswith("http://") or target.startswith("https://")

        if is_url and self.nikto_path:
            nikto_result = self._run_nikto(target, aggressive, output_format)
            results["scanners_used"].append("nikto")
            if nikto_result["success"]:
                results["findings"].extend(nikto_result["findings"])
                results["summary"]["nikto"] = nikto_result["summary"]
            else:
                errors.append(f"nikto: {nikto_result['error']}")

        if self.nuclei_path:
            nuclei_result = self._run_nuclei(target, aggressive, output_format)
            results["scanners_used"].append("nuclei")
            if nuclei_result["success"]:
                results["findings"].extend(nuclei_result["findings"])
                results["summary"]["nuclei"] = nuclei_result["summary"]
            else:
                errors.append(f"nuclei: {nuclei_result['error']}")

        if not self.available_scanners:
            errors.append("No vulnerability scanner binaries found (nikto, nuclei)")
            success = False
        else:
            success = len(errors) == 0 or len(results["findings"]) > 0

        return ModuleResult(
            module_name=self.config.name,
            category=self.config.category,
            success=success,
            data=results,
            errors=errors,
            metadata={
                "scanned_at": datetime.utcnow().isoformat() + "Z",
                "target": target,
                "scanners_available": self.available_scanners,
            },
        )

    def _run_nikto(self, target: str, aggressive: bool, output_format: str) -> Dict[str, Any]:
        """Run nikto against a web target."""
        host = target.replace("http://", "").replace("https://", "")
        # Strip path for nikto -h (it accepts -host and -port separately or a URL)
        cmd = ["nikto", "-h", target, "-Tuning", "123456789abcg"]
        if aggressive:
            cmd.insert(2, "-e")  # enable more tests after -h? nikto uses -e for CGIs
        try:
            proc = subprocess.run(
                cmd,
                capture_output=True,
                text=True,
                timeout=300,
            )
            output = proc.stdout + proc.stderr
            findings = self._parse_nikto(output)
            return {
                "success": proc.returncode == 0 or len(findings) > 0,
                "findings": findings,
                "summary": {
                    "requests": len(findings),
                    "return_code": proc.returncode,
                },
                "error": "" if proc.returncode == 0 else f"nikto exited {proc.returncode}",
                "raw_output": output[-2000:],  # tail of output
            }
        except subprocess.TimeoutExpired:
            return {
                "success": False,
                "findings": [],
                "summary": {"requests": 0},
                "error": "nikto timed out after 300s",
            }
        except FileNotFoundError:
            return {
                "success": False,
                "findings": [],
                "summary": {},
                "error": "nikto binary not found",
            }

    def _parse_nikto(self, output: str) -> List[Dict[str, Any]]:
        """Parse nikto text output into structured findings."""
        findings = []
        for line in output.splitlines():
            line = line.strip()
            if not line or line.startswith("-") or line.startswith("+"):
                # Nikto findings start with '+'
                if line.startswith("+"):
                    findings.append({
                        "type": "nikto_finding",
                        "raw": line[1:].strip(),
                        "severity": "info",
                    })
        return findings

    def _run_nuclei(self, target: str, aggressive: bool, output_format: str) -> Dict[str, Any]:
        """Run nuclei against a target."""
        cmd = ["nuclei", "-target", target, "-json", "-silent"]
        if aggressive:
            cmd.extend("-severity", "critical,high,medium,low,info")
        try:
            proc = subprocess.run(
                cmd,
                capture_output=True,
                text=True,
                timeout=300,
            )
            findings = []
            for line in proc.stdout.splitlines():
                line = line.strip()
                if not line:
                    continue
                try:
                    parsed = json.loads(line)
                    findings.append({
                        "type": "nuclei_finding",
                        "template": parsed.get("template-id", "unknown"),
                        "name": parsed.get("info", {}).get("name", "unknown"),
                        "severity": parsed.get("info", {}).get("severity", "unknown"),
                        "matched_at": parsed.get("matched-at", target),
                        "raw": parsed,
                    })
                except json.JSONDecodeError:
                    findings.append({
                        "type": "nuclei_raw",
                        "raw": line,
                        "severity": "unknown",
                    })
            return {
                "success": proc.returncode == 0 or len(findings) > 0,
                "findings": findings,
                "summary": {
                    "findings": len(findings),
                    "return_code": proc.returncode,
                },
                "error": "" if proc.returncode == 0 else f"nuclei exited {proc.returncode}",
            }
        except subprocess.TimeoutExpired:
            return {
                "success": False,
                "findings": [],
                "summary": {"findings": 0},
                "error": "nuclei timed out after 300s",
            }
        except FileNotFoundError:
            return {
                "success": False,
                "findings": [],
                "summary": {},
                "error": "nuclei binary not found",
            }
