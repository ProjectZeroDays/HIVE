#!/usr/bin/env python3
"""
Hardening Module

Performs defensive configuration checks on:
- SSH daemon configuration
- Firewall status (ufw/iptables/nftables)
- Web server security headers (for HTTP targets)
- File permissions on sensitive files

Reports findings without applying changes by default (apply_fixes=False).
"""

import logging
import os
import shutil
import subprocess
from datetime import datetime
from pathlib import Path
from typing import Any, Dict, List, Optional

from core.plugin_base import BasePlugin, ModuleCategory, ModuleConfig, ModuleResult

logger = logging.getLogger("defense.modules.hardening")


class HardeningModule(BasePlugin):
    """
    System hardening assessment module.

    Checks:
    - SSH: root login, password auth, protocol version, max auth tries
    - Firewall: ufw/iptables/nftables active status
    - Web headers: HSTS, CSP, X-Frame-Options, etc. (HTTP targets)
    - Sensitive file permissions: /etc/passwd, /etc/shadow, SSH keys

    Safe by default: apply_fixes=False means it only reports.
    """

    name = "hardening"
    category = ModuleCategory.HARDENING
    description = "System hardening assessment and baseline checks"
    version = "1.0.0"
    dependencies = []

    def __init__(self, config: ModuleConfig):
        super().__init__(config)
        self.apply_fixes = self.config.parameters.get("apply_fixes", False)

    def health_check(self) -> bool:
        return True

    def run(self, **kwargs) -> ModuleResult:
        target = kwargs.get("target", self.config.parameters.get("target", "localhost"))
        check_ssh = kwargs.get("check_ssh", self.config.parameters.get("check_ssh", True))
        check_firewall = kwargs.get("check_firewall", self.config.parameters.get("check_firewall", True))
        check_headers = kwargs.get("check_headers", self.config.parameters.get("check_headers", target.startswith("http")))
        apply_fixes = kwargs.get("apply_fixes", self.apply_fixes)

        findings: List[Dict[str, Any]] = []
        errors: List[str] = []

        if check_ssh:
            ssh_findings = self._check_ssh()
            findings.extend(ssh_findings)

        if check_firewall:
            fw_findings = self._check_firewall()
            findings.extend(fw_findings)

        if check_headers:
            header_findings = self._check_web_headers(target)
            findings.extend(header_findings)

        # File permission checks
        perm_findings = self._check_file_permissions()
        findings.extend(perm_findings)

        high_count = sum(1 for f in findings if f.get("severity") == "high")
        medium_count = sum(1 for f in findings if f.get("severity") == "medium")

        return ModuleResult(
            module_name=self.config.name,
            category=self.config.category,
            success=True,
            data={
                "target": target,
                "apply_fixes": apply_fixes,
                "findings": findings,
                "summary": {
                    "total": len(findings),
                    "high": high_count,
                    "medium": medium_count,
                    "low": sum(1 for f in findings if f.get("severity") == "low"),
                },
            },
            errors=errors,
            metadata={
                "assessed_at": datetime.utcnow().isoformat() + "Z",
                "checks_performed": {
                    "ssh": check_ssh,
                    "firewall": check_firewall,
                    "web_headers": check_headers,
                    "file_permissions": True,
                },
            },
        )

    def _check_ssh(self) -> List[Dict[str, Any]]:
        """Check SSH daemon configuration."""
        findings: List[Dict[str, Any]] = []
        sshd_config = Path("/etc/ssh/sshd_config")
        if not sshd_config.exists():
            findings.append({
                "check": "ssh_config_exists",
                "severity": "low",
                "detail": "/etc/ssh/sshd_config not found",
                "remediation": "Ensure OpenSSH server is installed and configured",
            })
            return findings

        try:
            content = sshd_config.read_text()
        except Exception as exc:  # noqa: BLE001
            findings.append({
                "check": "ssh_config_readable",
                "severity": "medium",
                "detail": f"Cannot read sshd_config: {exc}",
                "remediation": "Fix permissions on /etc/ssh/sshd_config",
            })
            return findings

        checks = {
            "PermitRootLogin": ("no", "high", "Root login over SSH should be disabled"),
            "PasswordAuthentication": ("no", "medium", "Password auth should be disabled in favor of keys"),
            "MaxAuthTries": ("3", "medium", "Max auth tries should be low"),
            "Protocol": ("2", "high", "SSH protocol version 2 should be enforced"),
            "X11Forwarding": ("no", "low", "X11 forwarding should be disabled if not needed"),
        }

        for key, (expected, severity, detail) in checks.items():
            import re
            match = re.search(rf"^\s*{key}\s+(\S+)", content, re.MULTILINE | re.IGNORECASE)
            if match:
                value = match.group(1).lower()
                if value != expected.lower():
                    findings.append({
                        "check": f"ssh_{key}",
                        "severity": severity,
                        "detail": f"{key} is '{value}', recommended '{expected}'. {detail}",
                        "remediation": f"Set {key} {expected} in /etc/ssh/sshd_config",
                    })
            else:
                findings.append({
                    "check": f"ssh_{key}_missing",
                    "severity": "low",
                    "detail": f"{key} not explicitly set in sshd_config",
                    "remediation": f"Add {key} {expected} to /etc/ssh/sshd_config",
                })

        return findings

    def _check_firewall(self) -> List[Dict[str, Any]]:
        """Check firewall status."""
        findings: List[Dict[str, Any]] = []

        # Check ufw
        if shutil.which("ufw"):
            try:
                proc = subprocess.run(
                    ["ufw", "status"], capture_output=True, text=True, timeout=10
                )
                active = "Status: active" in proc.stdout
                if not active:
                    findings.append({
                        "check": "firewall_ufw_active",
                        "severity": "high",
                        "detail": "ufw firewall is not active",
                        "remediation": "Enable ufw: ufw enable",
                    })
            except Exception as exc:  # noqa: BLE001
                findings.append({
                    "check": "firewall_ufw_check",
                    "severity": "medium",
                    "detail": f"Could not check ufw: {exc}",
                    "remediation": "Verify ufw installation and permissions",
                })

        # Check iptables
        if shutil.which("iptables"):
            try:
                proc = subprocess.run(
                    ["iptables", "-L", "-n"], capture_output=True, text=True, timeout=10
                )
                # Basic check: if output is empty or just headers, no rules
                rules = [l for l in proc.stdout.splitlines() if l and not l.startswith("Chain") and not l.startswith("target")]
                if not rules:
                    findings.append({
                        "check": "firewall_iptables_rules",
                        "severity": "medium",
                        "detail": "iptables appears to have no rules configured",
                        "remediation": "Configure iptables firewall rules",
                    })
            except Exception as exc:  # noqa: BLE001
                findings.append({
                    "check": "firewall_iptables_check",
                    "severity": "medium",
                    "detail": f"Could not check iptables: {exc}",
                    "remediation": "Verify iptables installation and permissions",
                })

        if not shutil.which("ufw") and not shutil.which("iptables") and not shutil.which("nft"):
            findings.append({
                "check": "firewall_any",
                "severity": "high",
                "detail": "No firewall tool (ufw/iptables/nft) found",
                "remediation": "Install and configure a firewall",
            })

        return findings

    def _check_web_headers(self, target: str) -> List[Dict[str, Any]]:
        """Check HTTP security headers on a target."""
        findings: List[Dict[str, Any]] = []
        if not target.startswith("http"):
            return findings

        try:
            import urllib.request
            req = urllib.request.Request(target, method="GET")
            with urllib.request.urlopen(req, timeout=10) as resp:
                headers = {k.lower(): v for k, v in resp.headers.items()}
        except Exception as exc:  # noqa: BLE001
            findings.append({
                "check": "web_headers_fetch",
                "severity": "medium",
                "detail": f"Could not fetch headers from {target}: {exc}",
                "remediation": "Ensure the web server is reachable",
            })
            return findings

        required_headers = {
            "strict-transport-security": "HSTS should be enforced over HTTPS",
            "content-security-policy": "CSP should be configured to restrict resource sources",
            "x-frame-options": "X-Frame-Options prevents clickjacking",
            "x-content-type-options": "X-Content-Type-Options prevents MIME sniffing",
            "referrer-policy": "Referrer-Policy controls referrer information leakage",
        }

        for header, detail in required_headers.items():
            if header not in headers:
                findings.append({
                    "check": f"web_header_{header}",
                    "severity": "medium",
                    "detail": f"Missing security header: {header}. {detail}",
                    "remediation": f"Add {header} header to web server response",
                })

        return findings

    def _check_file_permissions(self) -> List[Dict[str, Any]]:
        """Check permissions on sensitive system files."""
        findings: List[Dict[str, Any]] = []
        sensitive_files = {
            "/etc/passwd": "0644",
            "/etc/shadow": "0000",  # should not be world readable
            "/etc/ssh/sshd_config": "0600",
        }

        for path, expected in sensitive_files.items():
            p = Path(path)
            if not p.exists():
                continue
            mode = p.stat().st_mode & 0o777
            expected_mode = int(expected, 8)
            if mode != expected_mode:
                findings.append({
                    "check": f"file_perm_{path.replace('/', '_')}",
                    "severity": "high" if path == "/etc/shadow" else "medium",
                    "detail": f"{path} permissions are {oct(mode)}, expected {oct(expected_mode)}",
                    "remediation": f"chmod {expected_mode} {path}",
                })

        return findings
