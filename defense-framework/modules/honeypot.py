#!/usr/bin/env python3
"""
Honeypot Module

Deploys lightweight decoy services to detect and study attacker behavior.
Services are bound to localhost-safe ports by default and log all
connection attempts for analysis.
"""

import logging
import os
import shutil
import socket
import threading
from datetime import datetime
from typing import Any, Dict, List, Optional

from core.plugin_base import BasePlugin, ModuleCategory, ModuleConfig, ModuleResult

logger = logging.getLogger("defense.modules.honeypot")


class _DecoyService:
    """A single decoy TCP service that logs connections."""

    def __init__(self, name: str, host: str, port: int, banner: str):
        self.name = name
        self.host = host
        self.port = port
        self.banner = banner
        self.connections: List[Dict[str, Any]] = []
        self._stop = threading.Event()
        self._thread: Optional[threading.Thread] = None
        self._sock: Optional[socket.socket] = None

    def start(self) -> bool:
        try:
            self._sock = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
            self._sock.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
            self._sock.bind((self.host, self.port))
            self._sock.listen(5)
            self._sock.settimeout(1.0)
        except OSError as exc:
            logger.warning("Cannot bind %s:%d (%s)", self.host, self.port, exc)
            return False

        self._stop.clear()
        self._thread = threading.Thread(target=self._loop, daemon=True)
        self._thread.start()
        return True

    def _loop(self) -> None:
        while not self._stop.is_set():
            try:
                conn, addr = self._sock.accept()
            except socket.timeout:
                continue
            except OSError:
                break
            threading.Thread(target=self._handle, args=(conn, addr), daemon=True).start()

    def _handle(self, conn: socket.socket, addr: tuple) -> None:
        conn.settimeout(5.0)
        entry = {
            "service": self.name,
            "source_ip": addr[0],
            "source_port": addr[1],
            "connected_at": datetime.utcnow().isoformat() + "Z",
            "data_received": "",
        }
        try:
            try:
                conn.sendall(self.banner.encode() + b"\r\n")
            except OSError:
                pass
            data = conn.recv(1024)
            if data:
                entry["data_received"] = data.decode(errors="replace")[:500]
        except Exception as exc:  # noqa: BLE001
            entry["error"] = str(exc)
        finally:
            try:
                conn.close()
            except OSError:
                pass
        self.connections.append(entry)
        logger.info("Honeypot connection: %s from %s:%d", self.name, addr[0], addr[1])

    def stop(self) -> None:
        self._stop.set()
        if self._sock:
            try:
                self._sock.close()
            except OSError:
                pass
        if self._thread:
            self._thread.join(timeout=2.0)


class HoneypotModule(BasePlugin):
    """
    Decoy honeypot module.

    Spins up lightweight TCP services on configured ports. All connection
    attempts are logged for analysis. Defaults to localhost-only binding
    to avoid exposing decoys unnecessarily; override bind_address to
    listen on interfaces.
    """

    name = "honeypot"
    category = ModuleCategory.HONEYPOT
    description = "Lightweight decoy services for intrusion detection"
    version = "1.0.0"
    dependencies = []

    def __init__(self, config: ModuleConfig):
        super().__init__(config)
        self.services: List[_DecoyService] = []
        self.bind_address = self.config.parameters.get("bind_address", "127.0.0.1")
        self.services_cfg = self.config.parameters.get(
            "services",
            [
                {"name": "http-decoy", "port": 8080, "banner": "HTTP/1.1 200 OK - decoy"},
                {"name": "ssh-decoy", "port": 2222, "banner": "SSH-2.0-decoy"},
            ],
        )

    def health_check(self) -> bool:
        return True

    def run(self, **kwargs) -> ModuleResult:
        bind_address = kwargs.get("bind_address", self.bind_address)
        services_cfg = kwargs.get("services", self.services_cfg)
        log_connections = kwargs.get("log_connections", True)

        started: List[Dict[str, Any]] = []
        errors: List[str] = []

        for svc_cfg in services_cfg:
            name = svc_cfg.get("name", "decoy")
            port = int(svc_cfg.get("port", 8080))
            banner = svc_cfg.get("banner", "decoy service")
            decoy = _DecoyService(name, bind_address, port, banner)
            if decoy.start():
                self.services.append(decoy)
                started.append({
                    "name": name,
                    "host": bind_address,
                    "port": port,
                    "banner": banner,
                })
                logger.info("Honeypot started: %s on %s:%d", name, bind_address, port)
            else:
                errors.append(f"Failed to bind {name} on {bind_address}:{port}")

        # Return immediately; connections are logged asynchronously in background threads.
        # The caller can re-run to check accumulated connections.
        total_connections = sum(len(s.connections) for s in self.services)

        return ModuleResult(
            module_name=self.config.name,
            category=self.config.category,
            success=len(started) > 0,
            data={
                "bind_address": bind_address,
                "services_started": started,
                "active_connections_logged": total_connections,
                "recent_connections": self._collect_recent_connections(),
            },
            errors=errors,
            metadata={
                "started_at": datetime.utcnow().isoformat() + "Z",
                "services_count": len(started),
            },
        )

    def _collect_recent_connections(self) -> List[Dict[str, Any]]:
        """Gather all logged connections from active decoy services."""
        connections: List[Dict[str, Any]] = []
        for svc in self.services:
            connections.extend(svc.connections)
        # Sort newest first
        connections.sort(key=lambda c: c.get("connected_at", ""), reverse=True)
        return connections[:50]

    def get_connections(self) -> List[Dict[str, Any]]:
        """Public accessor for all logged honeypot connections."""
        return self._collect_recent_connections()

    def stop_all(self) -> None:
        for svc in self.services:
            svc.stop()
        self.services.clear()
