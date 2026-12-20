#!/usr/bin/env python3
"""
AI Orchestrator - Decides when and how to use defensive tools.

Evaluates system state, targets, and module results to select
appropriate defensive modules and execution parameters.
"""

import json
import logging
import re
from dataclasses import dataclass, field
from datetime import datetime
from enum import Enum
from pathlib import Path
from typing import Any, Dict, List, Optional

from core.plugin_base import (
    BasePlugin,
    ModuleCategory,
    ModuleConfig,
    ModuleResult,
    PluginManager,
)

logger = logging.getLogger("defense.ai.orchestrator")


class ThreatLevel(Enum):
    LOW = "low"
    MEDIUM = "medium"
    HIGH = "high"
    CRITICAL = "critical"


class DecisionContext(Enum):
    ROUTINE = "routine"
    ALERT = "alert"
    INCIDENT = "incident"
    POST_INCIDENT = "post_incident"
    HARDENING_REVIEW = "hardening_review"


@dataclass
class OrchestratorDecision:
    """A single module execution decision made by the AI."""
    module_name: str
    category: ModuleCategory
    reason: str
    priority: int  # 1 = highest
    parameters: Dict[str, Any] = field(default_factory=dict)
    depends_on: List[str] = field(default_factory=list)


@dataclass
class OrchestrationPlan:
    """Full execution plan: ordered list of module decisions."""
    context: DecisionContext
    target: Optional[str]
    threat_level: ThreatLevel
    decisions: List[OrchestratorDecision] = field(default_factory=list)
    created_at: str = field(default_factory=lambda: datetime.utcnow().isoformat() + "Z")
    executed: bool = False
    results: List[ModuleResult] = field(default_factory=list)

    def to_dict(self) -> Dict[str, Any]:
        return {
            "context": self.context.value,
            "target": self.target,
            "threat_level": self.threat_level.value,
            "decisions": [
                {
                    "module_name": d.module_name,
                    "category": d.category.value,
                    "reason": d.reason,
                    "priority": d.priority,
                    "parameters": d.parameters,
                    "depends_on": d.depends_on,
                }
                for d in self.decisions
            ],
            "created_at": self.created_at,
            "executed": self.executed,
            "results": [r.to_dict() for r in self.results],
        }


class AIOrchestrator:
    """
    AI-driven orchestrator for defensive security modules.

    Analyzes context (threat level, target type, recent alerts)
    and produces an ordered execution plan for defensive modules.
    """

    # Module priority weights per context
    _CONTEXT_PRIORITIES: Dict[DecisionContext, Dict[ModuleCategory, int]] = {
        DecisionContext.ROUTINE: {
            ModuleCategory.VULNERABILITY_SCAN: 2,
            ModuleCategory.DETECTION_RULES: 3,
            ModuleCategory.HARDENING: 4,
            ModuleCategory.LOG_ANALYSIS: 5,
            ModuleCategory.HONEYPOT: 6,
        },
        DecisionContext.ALERT: {
            ModuleCategory.LOG_ANALYSIS: 1,
            ModuleCategory.DETECTION_RULES: 2,
            ModuleCategory.VULNERABILITY_SCAN: 4,
            ModuleCategory.HARDENING: 5,
            ModuleCategory.HONEYPOT: 6,
        },
        DecisionContext.INCIDENT: {
            ModuleCategory.LOG_ANALYSIS: 1,
            ModuleCategory.DETECTION_RULES: 2,
            ModuleCategory.HARDENING: 3,
            ModuleCategory.VULNERABILITY_SCAN: 5,
            ModuleCategory.HONEYPOT: 4,
        },
        DecisionContext.POST_INCIDENT: {
            ModuleCategory.LOG_ANALYSIS: 1,
            ModuleCategory.HARDENING: 2,
            ModuleCategory.VULNERABILITY_SCAN: 3,
            ModuleCategory.DETECTION_RULES: 4,
            ModuleCategory.HONEYPOT: 5,
        },
        DecisionContext.HARDENING_REVIEW: {
            ModuleCategory.HARDENING: 1,
            ModuleCategory.VULNERABILITY_SCAN: 2,
            ModuleCategory.DETECTION_RULES: 3,
            ModuleCategory.LOG_ANALYSIS: 4,
            ModuleCategory.HONEYPOT: 5,
        },
    }

    # Default targets per category if none specified
    _DEFAULT_TARGETS: Dict[ModuleCategory, str] = {
        ModuleCategory.VULNERABILITY_SCAN: "http://127.0.0.1:3000",
        ModuleCategory.DETECTION_RULES: "/var/log",
        ModuleCategory.HARDENING: "localhost",
        ModuleCategory.LOG_ANALYSIS: "/var/log",
        ModuleCategory.HONEYPOT: "0.0.0.0",
    }

    def __init__(self, plugin_manager: Optional[PluginManager] = None):
        self.pm = plugin_manager or PluginManager()
        self.decision_history: List[OrchestrationPlan] = []
        self.logger = logging.getLogger("defense.ai.orchestrator")

    def assess_context(
        self,
        context: DecisionContext,
        target: Optional[str] = None,
        threat_level: ThreatLevel = ThreatLevel.MEDIUM,
        recent_alerts: Optional[List[Dict[str, Any]]] = None,
        available_modules: Optional[List[str]] = None,
    ) -> OrchestrationPlan:
        """
        Analyze context and produce an execution plan.

        The orchestrator decides:
        - Which modules to run
        - In what order (by priority)
        - What parameters to pass to each
        """
        plan = OrchestrationPlan(
            context=context,
            target=target,
            threat_level=threat_level,
        )

        # Determine which categories to include based on threat level and context
        priorities = self._CONTEXT_PRIORITIES.get(context, {})

        # For critical threats, always include vulnerability scan and detection
        if threat_level in (ThreatLevel.HIGH, ThreatLevel.CRITICAL):
            if ModuleCategory.VULNERABILITY_SCAN not in priorities:
                priorities[ModuleCategory.VULNERABILITY_SCAN] = 1
            if ModuleCategory.DETECTION_RULES not in priorities:
                priorities[ModuleCategory.DETECTION_RULES] = 1

        # Adjust based on recent alerts
        if recent_alerts:
            alert_severities = [a.get("severity", "low").lower() for a in recent_alerts]
            if any(s in ("high", "critical") for s in alert_severities):
                # Escalate log analysis and detection rules
                if ModuleCategory.LOG_ANALYSIS in priorities:
                    priorities[ModuleCategory.LOG_ANALYSIS] = max(1, priorities[ModuleCategory.LOG_ANALYSIS] - 1)
                if ModuleCategory.DETECTION_RULES in priorities:
                    priorities[ModuleCategory.DETECTION_RULES] = max(1, priorities[ModuleCategory.DETECTION_RULES] - 1)

        # Filter to available/loaded modules
        available = available_modules or list(self.pm.plugins.keys())

        # Build decisions sorted by priority
        sorted_categories = sorted(priorities.items(), key=lambda x: x[1])
        priority_counter = 1
        for cat, _prio in sorted_categories:
            # Find a module in this category
            for mod_name in available:
                mod = self.pm.get(mod_name)
                if mod and mod.config.category == cat and mod.config.enabled:
                    target_for_mod = target or self._DEFAULT_TARGETS.get(cat, "localhost")
                    parameters = self._build_parameters(cat, target_for_mod, threat_level, context)
                    plan.decisions.append(
                        OrchestratorDecision(
                            module_name=mod_name,
                            category=cat,
                            reason=self._reason_for(cat, context, threat_level, recent_alerts),
                            priority=priority_counter,
                            parameters=parameters,
                        )
                    )
                    priority_counter += 1
                    break  # one module per category per plan

        self.decision_history.append(plan)
        self.logger.info(
            "Orchestration plan created: context=%s threat=%s modules=%d",
            context.value, threat_level.value, len(plan.decisions),
        )
        return plan

    def _build_parameters(
        self,
        category: ModuleCategory,
        target: str,
        threat_level: ThreatLevel,
        context: DecisionContext,
    ) -> Dict[str, Any]:
        """Build execution parameters for a category."""
        base = {"target": target, "threat_level": threat_level.value, "context": context.value}
        if category == ModuleCategory.VULNERABILITY_SCAN:
            base.update({
                "scan_type": "web" if target.startswith("http") else "network",
                "aggressive": threat_level in (ThreatLevel.HIGH, ThreatLevel.CRITICAL),
                "output_format": "json",
            })
        elif category == ModuleCategory.DETECTION_RULES:
            base.update({
                "rule_dirs": ["rules/sigma", "rules/yara"],
                "generate_from_findings": True,
            })
        elif category == ModuleCategory.HARDENING:
            base.update({
                "check_ssh": True,
                "check_firewall": True,
                "check_headers": target.startswith("http"),
                "apply_fixes": False,  # safe default: report only
            })
        elif category == ModuleCategory.LOG_ANALYSIS:
            base.update({
                "log_paths": [target] if target else ["/var/log"],
                "lookback_hours": 24 if threat_level == ThreatLevel.LOW else 72,
                "detect_bruteforce": True,
            })
        elif category == ModuleCategory.HONEYPOT:
            base.update({
                "bind_address": "0.0.0.0",
                "services": ["http", "ssh"],
                "log_connections": True,
            })
        return base

    def _reason_for(
        self,
        category: ModuleCategory,
        context: DecisionContext,
        threat_level: ThreatLevel,
        recent_alerts: Optional[List[Dict[str, Any]]],
    ) -> str:
        reasons = {
            ModuleCategory.VULNERABILITY_SCAN: (
                f"Identify exposed services and misconfigurations on {context.value} schedule"
            ),
            ModuleCategory.DETECTION_RULES: (
                "Ensure detection coverage for known attack patterns"
            ),
            ModuleCategory.HARDENING: (
                "Reduce attack surface and enforce baseline security controls"
            ),
            ModuleCategory.LOG_ANALYSIS: (
                "Correlate logs for indicators of compromise and anomalous behavior"
            ),
            ModuleCategory.HONEYPOT: (
                "Deploy decoy services to detect and study attacker behavior"
            ),
        }
        base = reasons.get(category, "Defensive posture assessment")
        if recent_alerts:
            base += f"; {len(recent_alerts)} recent alert(s) observed"
        if threat_level in (ThreatLevel.HIGH, ThreatLevel.CRITICAL):
            base += f"; elevated threat level: {threat_level.value}"
        return base

    def execute_plan(
        self,
        plan: OrchestrationPlan,
        dry_run: bool = False,
    ) -> OrchestrationPlan:
        """
        Execute an orchestration plan by running modules in priority order.

        If dry_run=True, only logs what would be run without executing.
        """
        plan.executed = True
        plan.results = []

        # Sort decisions by priority
        ordered = sorted(plan.decisions, key=lambda d: d.priority)

        for decision in ordered:
            self.logger.info(
                "Executing decision: %s (priority %d) - %s",
                decision.module_name, decision.priority, decision.reason,
            )
            if dry_run:
                plan.results.append(
                    ModuleResult(
                        module_name=decision.module_name,
                        category=decision.category,
                        success=True,
                        data={"dry_run": True, "planned_parameters": decision.parameters},
                    )
                )
                continue

            result = self.pm.run_plugin(
                decision.module_name,
                **decision.parameters,
            )
            if result:
                plan.results.append(result)
                if not result.success:
                    self.logger.warning(
                        "Module %s reported failure: %s",
                        decision.module_name, result.errors,
                    )

        self.logger.info(
            "Plan execution complete: %d modules, %d successful",
            len(plan.results),
            sum(1 for r in plan.results if r.success),
        )
        return plan

    def decide_and_execute(
        self,
        context: DecisionContext,
        target: Optional[str] = None,
        threat_level: ThreatLevel = ThreatLevel.MEDIUM,
        recent_alerts: Optional[List[Dict[str, Any]]] = None,
        dry_run: bool = False,
    ) -> OrchestrationPlan:
        """Convenience: assess context and execute immediately."""
        plan = self.assess_context(
            context=context,
            target=target,
            threat_level=threat_level,
            recent_alerts=recent_alerts,
        )
        return self.execute_plan(plan, dry_run=dry_run)

    def export_plan(self, plan: OrchestrationPlan, path: str) -> None:
        p = Path(path)
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(json.dumps(plan.to_dict(), indent=2))
        logger.info("Plan exported to %s", path)
