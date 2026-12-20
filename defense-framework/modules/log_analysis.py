#!/usr/bin/env python3
"""
Log Analysis / Incident Response Module

Analyzes system logs for:
- Failed authentication attempts (brute force)
- Suspicious process execution
- Privilege escalation indicators
- Network anomalies

Generates structured incident indicators for SIEM consumption.
"""

import glob
import logging
import os
import re
from datetime import datetime, timedelta, timezone
from pathlib import Path
from typing import Any, Dict, List, Optional

from core.plugin_base import BasePlugin, ModuleCategory, ModuleConfig, ModuleResult

logger = logging.getLogger("defense.modules.log_analysis")


class LogAnalysisModule(BasePlugin):
    """
    Log analysis and incident response module.

    Scans common Linux log files for indicators of compromise and
    anomalous behavior. Produces structured incident indicators.
    """

    name = "log_analysis"
    category = ModuleCategory.LOG_ANALYSIS
    description = "Log analysis and incident response indicator generation"
    version = "1.0.0"
    dependencies = []

    # Common log file locations
    DEFAULT_LOG_PATHS = [
        "/var/log/auth.log",
        "/var/log/syslog",
        "/var/log/messages",
        "/var/log/secure",
        "/var/log/nginx/access.log",
        "/var/log/apache2/access.log",
    ]

    # Suspicious patterns
    BRUTE_FORCE_PATTERNS = [
        re.compile(r"Failed password for", re.IGNORECASE),
        re.compile(r"authentication failure", re.IGNORECASE),
        re.compile(r"failed login", re.IGNORECASE),
    ]

    PRIVILEGE_ESCALATION_PATTERNS = [
        re.compile(r"\bsudo\b", re.IGNORECASE),
        re.compile(r"\bsu\b", re.IGNORECASE),
        re.compile(r"session opened for user root", re.IGNORECASE),
    ]

    SUSPICIOUS_PROCESS_PATTERNS = [
        re.compile(r"ncat|nc |netcat", re.IGNORECASE),
        re.compile(r"/bin/sh|/bin/bash.*-i", re.IGNORECASE),
        re.compile(r"wget|curl.*http", re.IGNORECASE),
    ]

    def __init__(self, config: ModuleConfig):
        super().__init__(config)
        self.lookback_hours = self.config.parameters.get("lookback_hours", 24)
        self.detect_bruteforce = self.config.parameters.get("detect_bruteforce", True)

    def health_check(self) -> bool:
        return True

    def run(self, **kwargs) -> ModuleResult:
        log_paths = kwargs.get("log_paths", self.config.parameters.get("log_paths", self.DEFAULT_LOG_PATHS))
        lookback_hours = kwargs.get("lookback_hours", self.lookback_hours)
        detect_bruteforce = kwargs.get("detect_bruteforce", self.detect_bruteforce)

        indicators: List[Dict[str, Any]] = []
        errors: List[str] = []
        cutoff = datetime.now(timezone.utc) - timedelta(hours=lookback_hours)

        for log_path in log_paths:
            p = Path(log_path)
            if not p.exists():
                continue
            try:
                file_indicators = self._analyze_file(p, cutoff, detect_bruteforce)
                for ind in file_indicators:
                    ind["source_file"] = log_path
                indicators.extend(file_indicators)
            except Exception as exc:  # noqa: BLE001
                errors.append(f"{log_path}: {exc}")

        # Deduplicate by type + source + detail
        seen = set()
        unique_indicators = []
        for ind in indicators:
            key = (ind.get("type"), ind.get("source_file"), ind.get("detail", "")[:80])
            if key not in seen:
                seen.add(key)
                unique_indicators.append(ind)

        high = sum(1 for i in unique_indicators if i.get("severity") == "high")
        medium = sum(1 for i in unique_indicators if i.get("severity") == "medium")

        return ModuleResult(
            module_name=self.config.name,
            category=self.config.category,
            success=True,
            data={
                "target": ",".join(log_paths),
                "lookback_hours": lookback_hours,
                "indicators": unique_indicators,
                "summary": {
                    "total": len(unique_indicators),
                    "high": high,
                    "medium": medium,
                    "low": sum(1 for i in unique_indicators if i.get("severity") == "low"),
                    "brute_force_sources": len(set(
                        i.get("source_ip", "") for i in unique_indicators if i.get("type") == "brute_force"
                    )),
                },
            },
            errors=errors,
            metadata={
                "analyzed_at": datetime.utcnow().isoformat() + "Z",
                "files_scanned": [lp for lp in log_paths if Path(lp).exists()],
            },
        )

    def _analyze_file(self, path: Path, cutoff: datetime, detect_bruteforce: bool) -> List[Dict[str, Any]]:
        indicators: List[Dict[str, Any]] = []

        try:
            with open(path, "r", errors="replace") as fh:
                for line in fh:
                    line = line.strip()
                    if not line:
                        continue

                    # Attempt to parse timestamp (best effort)
                    ts = self._extract_timestamp(line)
                    if ts and ts < cutoff:
                        continue

                    # Brute force detection
                    if detect_bruteforce:
                        for pat in self.BRUTE_FORCE_PATTERNS:
                            if pat.search(line):
                                ip = self._extract_ip(line)
                                indicators.append({
                                    "type": "brute_force",
                                    "severity": "high",
                                    "detail": "Repeated failed authentication attempt",
                                    "source_ip": ip,
                                    "raw": line[:200],
                                })
                                break

                    # Privilege escalation
                    for pat in self.PRIVILEGE_ESCALATION_PATTERNS:
                        if pat.search(line):
                            indicators.append({
                                "type": "privilege_escalation",
                                "severity": "medium",
                                "detail": "Privilege escalation command executed",
                                "source_ip": None,
                                "raw": line[:200],
                            })
                            break

                    # Suspicious process
                    for pat in self.SUSPICIOUS_PROCESS_PATTERNS:
                        if pat.search(line):
                            indicators.append({
                                "type": "suspicious_process",
                                "severity": "medium",
                                "detail": "Suspicious process execution detected",
                                "source_ip": self._extract_ip(line),
                                "raw": line[:200],
                            })
                            break
        except PermissionError:
            # Can't read the log; skip silently
            pass
        except Exception as exc:  # noqa: BLE001
            logger.debug("Log analysis error for %s: %s", path, exc)

        return indicators

    @staticmethod
    def _extract_timestamp(line: str):
        """Best-effort timestamp extraction from syslog-style lines."""
        # Matches "Dec 20 03:42:22" style
        match = re.match(r"(\w{3}\s+\d{1,2}\s+\d{2}:\d{2}:\d{2})", line)
        if not match:
            return None
        try:
            from datetime import datetime as _dt
            ts_str = match.group(1)
            ts = _dt.strptime(ts_str, "%b %d %H:%M:%S")
            ts = ts.replace(year=datetime.now().year, tzinfo=timezone.utc)
            return ts
        except Exception:
            return None

    @staticmethod
    def _extract_ip(line: str) -> Optional[str]:
        match = re.search(r"\b(\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3})\b", line)
        return match.group(1) if match else None
