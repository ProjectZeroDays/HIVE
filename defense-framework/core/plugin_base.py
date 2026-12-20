#!/usr/bin/env python3
"""
Defense Framework Core - Base Plugin System

Defines the abstract base class for all defensive security modules
and the plugin registry/discovery system.
"""

import abc
import importlib
import inspect
import json
import logging
import os
import pkgutil
from dataclasses import dataclass, field
from datetime import datetime
from enum import Enum
from pathlib import Path
from typing import Any, Dict, List, Optional, Type

logger = logging.getLogger("defense.core.plugin")


class ModuleCategory(Enum):
    VULNERABILITY_SCAN = "vulnerability_scan"
    DETECTION_RULES = "detection_rules"
    HARDENING = "hardening"
    LOG_ANALYSIS = "log_analysis"
    HONEYPOT = "honeypot"


class ModuleStatus(Enum):
    DISABLED = "disabled"
    READY = "ready"
    RUNNING = "running"
    COMPLETED = "completed"
    FAILED = "failed"


@dataclass
class ModuleResult:
    """Standardized result from any defensive module."""
    module_name: str
    category: ModuleCategory
    success: bool
    timestamp: str = field(default_factory=lambda: datetime.utcnow().isoformat() + "Z")
    data: Dict[str, Any] = field(default_factory=dict)
    errors: List[str] = field(default_factory=list)
    metadata: Dict[str, Any] = field(default_factory=dict)

    def to_dict(self) -> Dict[str, Any]:
        return {
            "module_name": self.module_name,
            "category": self.category.value,
            "success": self.success,
            "timestamp": self.timestamp,
            "data": self.data,
            "errors": self.errors,
            "metadata": self.metadata,
        }


@dataclass
class ModuleConfig:
    """Configuration for a defensive module."""
    name: str
    category: ModuleCategory
    enabled: bool = True
    auto_execute: bool = False
    parameters: Dict[str, Any] = field(default_factory=dict)
    schedule: Optional[str] = None  # cron-like expression


class BasePlugin(abc.ABC):
    """Abstract base class for all defensive security modules."""

    name: str = "base_plugin"
    category: ModuleCategory = ModuleCategory.VULNERABILITY_SCAN
    description: str = "Base defensive plugin"
    version: str = "1.0.0"
    dependencies: List[str] = field(default_factory=list)

    def __init__(self, config: ModuleConfig):
        self.config = config
        self.status = ModuleStatus.DISABLED if not config.enabled else ModuleStatus.READY
        self.last_result: Optional[ModuleResult] = None
        self.logger = logging.getLogger(f"defense.plugin.{config.name}")

    @abc.abstractmethod
    def run(self, **kwargs) -> ModuleResult:
        """Execute the module's primary function."""
        raise NotImplementedError

    @abc.abstractmethod
    def health_check(self) -> bool:
        """Return True if the module's dependencies are available."""
        raise NotImplementedError

    def get_status(self) -> Dict[str, Any]:
        return {
            "name": self.config.name,
            "category": self.config.category.value,
            "status": self.status.value,
            "enabled": self.config.enabled,
            "auto_execute": self.config.auto_execute,
            "last_run": self.last_result.timestamp if self.last_result else None,
            "last_success": self.last_result.success if self.last_result else None,
        }

    def set_enabled(self, enabled: bool) -> None:
        self.config.enabled = enabled
        self.status = ModuleStatus.READY if enabled else ModuleStatus.DISABLED

    def execute(self, **kwargs) -> ModuleResult:
        """Wrapper around run() that manages status and logging."""
        if not self.config.enabled:
            return ModuleResult(
                module_name=self.config.name,
                category=self.config.category,
                success=False,
                errors=["Module is disabled"],
            )
        self.status = ModuleStatus.RUNNING
        self.logger.info("Starting module execution: %s", self.config.name)
        try:
            result = self.run(**kwargs)
            self.last_result = result
            self.status = ModuleStatus.COMPLETED if result.success else ModuleStatus.FAILED
            return result
        except Exception as exc:  # noqa: BLE001
            self.logger.exception("Module %s failed", self.config.name)
            self.status = ModuleStatus.FAILED
            error_result = ModuleResult(
                module_name=self.config.name,
                category=self.config.category,
                success=False,
                errors=[str(exc)],
            )
            self.last_result = error_result
            return error_result


class PluginManager:
    """Discovers, loads, and manages defensive modules."""

    def __init__(self, modules_dir: str = "modules"):
        self.modules_dir = Path(modules_dir)
        self.plugins: Dict[str, BasePlugin] = {}
        self.configs: Dict[str, ModuleConfig] = {}

    def discover(self, package_name: str = "modules") -> List[str]:
        """Discover available plugin modules in the package."""
        discovered = []
        try:
            package = importlib.import_module(package_name)
            package_path = getattr(package, "__path__", [])
            for finder, name, ispkg in pkgutil.iter_modules(package_path):
                if name.startswith("_"):
                    continue
                discovered.append(name)
                self.logger_debug(f"Discovered module: {name}")
        except Exception as exc:  # noqa: BLE001
            self.logger_debug(f"Discovery error: {exc}")
        return discovered

    def logger_debug(self, msg: str) -> None:
        logger.debug(msg)

    def load(self, module_name: str, config: Optional[ModuleConfig] = None) -> bool:
        """Load a single plugin by name."""
        try:
            module = importlib.import_module(f"modules.{module_name}")
        except ImportError as exc:
            logger.error("Cannot import module %s: %s", module_name, exc)
            return False

        # Find the plugin class (subclass of BasePlugin, not BasePlugin itself)
        plugin_class = None
        for name, obj in inspect.getmembers(module, inspect.isclass):
            if issubclass(obj, BasePlugin) and obj is not BasePlugin:
                plugin_class = obj
                break

        if plugin_class is None:
            logger.error("No BasePlugin subclass found in %s", module_name)
            return False

        if config is None:
            config = ModuleConfig(
                name=module_name,
                category=plugin_class.category,
            )

        try:
            instance = plugin_class(config)
            self.plugins[module_name] = instance
            self.configs[module_name] = config
            logger.info("Loaded plugin: %s (%s)", module_name, plugin_class.category.value)
            return True
        except Exception as exc:  # noqa: BLE001
            logger.error("Failed to instantiate %s: %s", module_name, exc)
            return False

    def load_all(self, configs: Optional[Dict[str, ModuleConfig]] = None) -> Dict[str, bool]:
        """Load all discovered plugins."""
        results = {}
        for name in self.discover():
            config = configs.get(name) if configs else None
            results[name] = self.load(name, config)
        return results

    def get(self, name: str) -> Optional[BasePlugin]:
        return self.plugins.get(name)

    def list_plugins(self) -> List[Dict[str, Any]]:
        return [p.get_status() for p in self.plugins.values()]

    def run_plugin(self, name: str, **kwargs) -> Optional[ModuleResult]:
        plugin = self.get(name)
        if plugin is None:
            logger.error("Plugin not loaded: %s", name)
            return None
        return plugin.execute(**kwargs)

    def run_category(self, category: ModuleCategory, **kwargs) -> List[ModuleResult]:
        results = []
        for name, plugin in self.plugins.items():
            if plugin.config.category == category and plugin.config.enabled:
                results.append(plugin.execute(**kwargs))
        return results

    def run_all(self, **kwargs) -> List[ModuleResult]:
        results = []
        for name in sorted(self.plugins.keys()):
            if self.plugins[name].config.enabled:
                results.append(self.plugins[name].execute(**kwargs))
        return results
