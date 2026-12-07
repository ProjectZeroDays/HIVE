#!/usr/bin/env python3
"""
HIVE Universal Setup Script
===========================
Cross-platform setup for HIVE - AI autonomous penetration testing platform.

Supports: Windows, macOS, Linux, Android (Termux), iOS (via Pythonista/Shell)
Installs all missing dependencies, configures the app, and deploys locally or on a VPS.

Usage:
    python3 setup.py                 # Interactive local setup
    python3 setup.py --vps           # VPS deployment mode
    python3 setup.py --headless      # Non-interactive (uses env vars)
    python3 setup.py --pwa           # Enable PWA install
    python3 setup.py --install-tor --install-dnscrypt --install-tailscale
    python3 setup.py --help          # Show help
"""

import argparse
import getpass
import json
import os
import platform
import secrets
import shutil
import socket
import subprocess
import sys
import tempfile
import time
import urllib.parse
from pathlib import Path

# ── Constants ──────────────────────────────────────────────────────────────

HIVE_REPO = "https://github.com/ProjectZeroDays/HIVE.git"
APP_PORT = 8787
PROXY_PORT = 8788
MIN_GO_VERSION = "1.26"
MIN_NODE_VERSION = "18"
SETUP_TOKEN_LEN = 32
REMOTE_PROVIDERS = ("opentunnel", "cloudflare", "ngrok", "caddy")
DATABASE_PROVIDERS = ("local", "supabase")

# ── OS Detection ───────────────────────────────────────────────────────────

def detect_os():
    """Detect the operating system."""
    system = platform.system().lower()
    if system == "windows":
        return "windows"
    elif system == "darwin":
        return "macos"
    elif system == "linux":
        # Check for Termux (Android)
        if "com.termux" in os.environ.get("PREFIX", ""):
            return "android"
        return "linux"
    elif system == "ios":
        return "ios"
    else:
        return system


def detect_arch():
    """Detect CPU architecture."""
    return platform.machine().lower()


# ── Logging ────────────────────────────────────────────────────────────────

class Colors:
    HEADER = "\033[95m"
    OKBLUE = "\033[94m"
    OKCYAN = "\033[96m"
    OKGREEN = "\033[92m"
    WARNING = "\033[93m"
    FAIL = "\033[91m"
    ENDC = "\033[0m"
    BOLD = "\033[1m"
    UNDERLINE = "\033[4m"


def log(msg, level="info"):
    prefix = {
        "info": f"{Colors.OKBLUE}[*]{Colors.ENDC}",
        "ok": f"{Colors.OKGREEN}[+]{Colors.ENDC}",
        "warn": f"{Colors.WARNING}[!]{Colors.ENDC}",
        "error": f"{Colors.FAIL}[x]{Colors.ENDC}",
        "header": f"{Colors.HEADER}{Colors.BOLD}",
    }.get(level, "[*]")
    suffix = Colors.ENDC if level == "header" else ""
    print(f"{prefix} {msg}{suffix}")


def header(msg):
    print(f"\n{Colors.HEADER}{Colors.BOLD}{'=' * 60}{Colors.ENDC}")
    print(f"{Colors.HEADER}{Colors.BOLD}{msg}{Colors.ENDC}")
    print(f"{Colors.HEADER}{Colors.BOLD}{'=' * 60}{Colors.ENDC}\n")


# ── Dependency Checking ────────────────────────────────────────────────────

def which(cmd):
    return shutil.which(cmd)


def run_cmd(cmd, check=True, timeout=300, capture=True):
    """Run a shell command, return (returncode, stdout, stderr)."""
    try:
        result = subprocess.run(
            cmd, shell=True, capture_output=capture, text=True,
            timeout=timeout, check=False
        )
        return result.returncode, result.stdout, result.stderr
    except subprocess.TimeoutExpired:
        return -1, "", f"Command timed out after {timeout}s"
    except Exception as e:
        return -1, "", str(e)


def check_go():
    if not which("go"):
        return False, "Go not found"
    rc, out, _ = run_cmd("go version")
    if rc != 0:
        return False, "Go not working"
    return True, out.strip()


def check_node():
    if not which("node"):
        return False, "Node.js not found"
    rc, out, _ = run_cmd("node --version")
    if rc != 0:
        return False, "Node.js not working"
    return True, out.strip()


def check_postgres():
    if not which("psql") and not which("pg_ctl"):
        return False, "PostgreSQL not found"
    return True, "PostgreSQL found"


def check_git():
    if not which("git"):
        return False, "Git not found"
    return True, "Git found"


def check_python():
    return True, f"Python {sys.version.split()[0]}"


def detect_remote_provider(os_name):
    """Detect remote-access binaries that are already available."""
    names = {
        "opentunnel": ("opentunnel", "opentunnel"),
        "cloudflare": ("cloudflared", "cloudflared"),
        "ngrok": ("ngrok", "ngrok"),
        "caddy": ("caddy", "caddy"),
    }
    del os_name  # Reserved for future platform-specific binary names.
    detected = {}
    for provider, (binary, _) in names.items():
        path = which(binary)
        detected[provider] = path if path else None
    return detected


def normalize_supabase_host(project_ref, host=""):
    host = host.strip()
    if host:
        return host
    project_ref = project_ref.strip()
    if not project_ref:
        return ""
    return f"db.{project_ref}.supabase.co"


def build_supabase_dsn(host, password, port=5432, user="postgres", dbname="postgres"):
    if not host or not password:
        return ""
    host = host.strip()
    password = urllib.parse.quote(password, safe="")
    port = int(port)
    user = user.strip() or "postgres"
    dbname = dbname.strip() or "postgres"
    options = urllib.parse.quote("-csearch_path=hive", safe="")
    return f"postgres://{user}:{password}@{host}:{port}/{dbname}?sslmode=require&options={options}"


def prepare_supabase_schema(host, password, port=5432, user="postgres", dbname="postgres"):
    """Create a non-public HIVE schema and revoke Supabase Data API roles."""
    psql = which("psql")
    if not psql:
        return False, "psql is required to prepare the Supabase HIVE schema"

    sql = """
CREATE SCHEMA IF NOT EXISTS hive;
REVOKE CREATE ON SCHEMA hive FROM PUBLIC;
REVOKE ALL ON ALL TABLES IN SCHEMA hive FROM PUBLIC;
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'anon') THEN
        EXECUTE 'REVOKE ALL ON ALL TABLES IN SCHEMA hive FROM anon';
        EXECUTE 'ALTER DEFAULT PRIVILEGES IN SCHEMA hive REVOKE ALL ON TABLES FROM anon';
    END IF;
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'authenticated') THEN
        EXECUTE 'REVOKE ALL ON ALL TABLES IN SCHEMA hive FROM authenticated';
        EXECUTE 'ALTER DEFAULT PRIVILEGES IN SCHEMA hive REVOKE ALL ON TABLES FROM authenticated';
    END IF;
END $$;
"""
    env = os.environ.copy()
    env["PGPASSWORD"] = password
    try:
        result = subprocess.run(
            [psql, "-h", host, "-p", str(port), "-U", user, "-d", dbname,
             "-v", "ON_ERROR_STOP=1", "-c", sql],
            capture_output=True,
            text=True,
            timeout=60,
            env=env,
            check=False,
        )
    except (OSError, subprocess.TimeoutExpired) as exc:
        return False, str(exc)
    if result.returncode != 0:
        detail = (result.stderr or result.stdout or "unknown PostgreSQL error").strip()
        return False, detail
    return True, "Supabase HIVE schema prepared"


def install_remote_provider(os_name, provider):
    """Install a provider when a known package manager is available."""
    if provider not in REMOTE_PROVIDERS:
        return False, "Unknown remote-access provider"

    if provider == "opentunnel":
        return False, "OpenTunnel.xyz has no unattended package install; complete setup at https://opentunnel.xyz"

    commands = {
        "cloudflare": {
            "windows": "winget install Cloudflare.cloudflared",
            "macos": "brew install cloudflared",
            "linux": "sudo apt-get update && sudo apt-get install -y cloudflared",
            "android": "pkg install cloudflared",
        },
        "ngrok": {
            "windows": "winget install ngrok.ngrok",
            "macos": "brew install ngrok",
            "linux": "curl -sSL https://ngrok-agent.s3.amazonaws.com/ngrok.asc | sudo tee /etc/apt/trusted.gpg.d/ngrok.asc >/dev/null && echo 'deb https://ngrok-agent.s3.amazonaws.com buster main' | sudo tee /etc/apt/sources.list.d/ngrok.list >/dev/null && sudo apt-get update && sudo apt-get install -y ngrok",
            "android": "pkg install ngrok",
        },
        "caddy": {
            "windows": "winget install CaddyServer.Caddy",
            "macos": "brew install caddy",
            "linux": "sudo apt-get update && sudo apt-get install -y caddy",
            "android": "pkg install caddy",
        },
    }
    command = commands[provider].get(os_name)
    if not command:
        return False, f"{provider} installation is not automated for {os_name}"
    rc, _, err = run_cmd(command, check=False)
    if rc != 0:
        return False, err.strip() or f"{provider} installation failed"
    return True, f"{provider} installed"


# ── Dependency Installation ────────────────────────────────────────────────

def install_go(os_name):
    log("Installing Go...", "info")
    if os_name == "windows":
        run_cmd('winget install Golang.Go', check=False)
    elif os_name == "macos":
        run_cmd('brew install go', check=False)
    elif os_name == "linux":
        run_cmd('sudo apt-get update && sudo apt-get install -y golang-go', check=False)
    elif os_name == "android":
        run_cmd('pkg install golang', check=False)


def install_node(os_name):
    log("Installing Node.js...", "info")
    if os_name == "windows":
        run_cmd('winget install OpenJS.NodeJS', check=False)
    elif os_name == "macos":
        run_cmd('brew install node', check=False)
    elif os_name == "linux":
        run_cmd('sudo apt-get update && sudo apt-get install -y nodejs npm', check=False)
    elif os_name == "android":
        run_cmd('pkg install nodejs', check=False)


def install_postgres(os_name):
    log("Installing PostgreSQL...", "info")
    if os_name == "windows":
        run_cmd('winget install PostgreSQL.PostgreSQL', check=False)
    elif os_name == "macos":
        run_cmd('brew install postgresql@16', check=False)
    elif os_name == "linux":
        run_cmd('sudo apt-get update && sudo apt-get install -y postgresql postgresql-contrib', check=False)
    elif os_name == "android":
        run_cmd('pkg install postgresql', check=False)


def install_git(os_name):
    log("Installing Git...", "info")
    if os_name == "windows":
        run_cmd('winget install Git.Git', check=False)
    elif os_name == "macos":
        run_cmd('brew install git', check=False)
    elif os_name == "linux":
        run_cmd('sudo apt-get update && sudo apt-get install -y git', check=False)
    elif os_name == "android":
        run_cmd('pkg install git', check=False)


# ── Network Privacy Tools ─────────────────────────────────────────────────

def install_tor(os_name):
    log("Installing Tor...", "info")
    if os_name == "windows":
        run_cmd("winget install TorProject.TorBrowser", check=False)
    elif os_name == "macos":
        run_cmd("brew install tor", check=False)
    elif os_name == "linux":
        run_cmd("sudo apt-get update && sudo apt-get install -y tor", check=False)
    elif os_name == "android":
        run_cmd("pkg install tor", check=False)


def install_dnscrypt(os_name):
    log("Installing DNSCrypt-Proxy...", "info")
    if os_name == "windows":
        run_cmd("winget install --id DNSCrypt.DNSCryptProxy", check=False)
    elif os_name == "macos":
        run_cmd("brew install dnscrypt-proxy", check=False)
    elif os_name == "linux":
        run_cmd("sudo apt-get update && sudo apt-get install -y dnscrypt-proxy", check=False)
    elif os_name == "android":
        run_cmd("pkg install dnscrypt-proxy", check=False)


def install_tailscale(os_name):
    log("Installing Tailscale...", "info")
    if os_name == "windows":
        run_cmd("winget install Tailscale.Tailscale", check=False)
    elif os_name == "macos":
        run_cmd("brew install tailscale", check=False)
    elif os_name == "linux":
        run_cmd("curl -fsSL https://tailscale.com/install.sh | sh", check=False)
    elif os_name == "android":
        log("Use the Android Tailscale app or Termux tailscale package", "warn")


def configure_network_tools(repo_dir, os_name, install_tor_enabled=False,
                            install_dnscrypt_enabled=False, install_tailscale_enabled=False):
    """Install optional network tools and write safe default configuration."""
    runtime_dir = repo_dir / "runtime" / "network"
    runtime_dir.mkdir(parents=True, exist_ok=True)

    if install_tor_enabled:
        install_tor(os_name)
    if install_dnscrypt_enabled:
        install_dnscrypt(os_name)
    if install_tailscale_enabled:
        install_tailscale(os_name)

    tor_config = runtime_dir / "torrc"
    if not tor_config.exists():
        tor_config.write_text(
            "SocksPort 127.0.0.1:9050\n"
            "ControlPort 127.0.0.1:9051\n"
            "CookieAuthentication 1\n"
            "AvoidDiskWrites 1\n"
        )
        log(f"Written Tor config {tor_config}", "ok")

    dnscrypt_config = runtime_dir / "dnscrypt-proxy.toml"
    if not dnscrypt_config.exists():
        dnscrypt_config.write_text(
            'listen_addresses = ["127.0.0.1:5353"]\n'
            'server_names = ["cloudflare"]\n'
            'require_dnssec = true\n'
            'require_nolog = true\n'
            'require_nofilter = false\n'
        )
        log(f"Written DNSCrypt config {dnscrypt_config}", "ok")


# ── PostgreSQL Setup ───────────────────────────────────────────────────────

def setup_postgres(os_name, db_password):
    """Initialize PostgreSQL, create hive user/db."""
    log("Setting up PostgreSQL...", "info")

    # Start PostgreSQL
    if os_name == "linux":
        run_cmd("sudo service postgresql start 2>/dev/null || sudo systemctl start postgresql 2>/dev/null || true", check=False)
        time.sleep(2)
        # Create user and database
        run_cmd(f"sudo -u postgres psql -c \"CREATE USER hive WITH PASSWORD '{db_password}' SUPERUSER;\" 2>/dev/null || true", check=False)
        run_cmd(f"sudo -u postgres psql -c \"CREATE DATABASE hive OWNER hive;\" 2>/dev/null || true", check=False)
    elif os_name == "macos":
        run_cmd("brew services start postgresql@16 2>/dev/null || true", check=False)
        time.sleep(2)
        run_cmd(f"psql -U postgres -c \"CREATE USER hive WITH PASSWORD '{db_password}' SUPERUSER;\" 2>/dev/null || true", check=False)
        run_cmd(f"psql -U postgres -c \"CREATE DATABASE hive OWNER hive;\" 2>/dev/null || true", check=False)
    elif os_name == "windows":
        # Windows: assume PostgreSQL is running as a service
        run_cmd(f"psql -U postgres -c \"CREATE USER hive WITH PASSWORD '{db_password}' SUPERUSER;\" 2>/dev/null || true", check=False)
        run_cmd(f"psql -U postgres -c \"CREATE DATABASE hive OWNER hive;\" 2>/dev/null || true", check=False)


# ── Repository Setup ───────────────────────────────────────────────────────

def clone_or_update_repo(repo_dir):
    """Clone HIVE repo or update if exists."""
    if (repo_dir / ".git").exists():
        log("HIVE repo already exists, updating...", "info")
        os.chdir(repo_dir)
        run_cmd("git pull", check=False)
    else:
        log("Cloning HIVE repository...", "info")
        parent = repo_dir.parent
        parent.mkdir(parents=True, exist_ok=True)
        os.chdir(parent)
        run_cmd(f"git clone {HIVE_REPO} {repo_dir.name}", check=False)
        os.chdir(repo_dir)
    return repo_dir


# ── Configuration ──────────────────────────────────────────────────────────

def generate_secret_key():
    return secrets.token_urlsafe(32)


def generate_jwt_key():
    return secrets.token_hex(32)


def write_env(repo_dir, db_password, secret_key, jwt_key, bind_addr="127.0.0.1",
              remote_provider="", public_base_url="", database_provider="local",
              supabase_url="", supabase_api_key=""):
    """Write .env file."""
    if supabase_api_key:
        suffix = supabase_api_key[len("sb_publishable_"):]
        valid_key = (
            supabase_api_key.startswith("sb_publishable_")
            and suffix.isascii()
            and suffix.replace("_", "").replace("-", "").isalnum()
        )
        if not valid_key:
            import base64

            parts = supabase_api_key.split(".")
            if len(parts) == 3 and all(parts):
                try:
                    payload = base64.b64decode(
                        parts[1] + "=" * (-len(parts[1]) % 4),
                        altchars=b"-_", validate=True,
                    )
                    claims = json.loads(payload)
                    valid_key = isinstance(claims, dict) and claims.get("role") == "anon"
                except ValueError:
                    valid_key = False
        if not valid_key:
            raise ValueError(
                "Use a Supabase publishable key or legacy anon JWT, or leave the key blank; "
                "service_role, secret, and unrecognized keys are not allowed."
            )
    env_path = repo_dir / ".env"
    env_content = f"""# HIVE Deployment Configuration
# Generated by setup.py on {time.strftime('%Y-%m-%d %H:%M:%S')}

HIVE_BIND_ADDR={bind_addr}
HIVE_TRUSTED_PROXIES=

POSTGRES_USER=hive
POSTGRES_PASSWORD=
POSTGRES_DB=hive

HIVE_SECRET_KEY=

ANTHROPIC_API_KEY=
HIVE_LLM_PROXY=

HIVE_UNTRUSTED_BOUNDARY=

HIVE_LLM_FORMAT=openai
HIVE_LLM_PROVIDER=openai
HIVE_LLM_PROVIDER_ID=default
HIVE_LLM_BASE_URL=
HIVE_LLM_MODEL=
HIVE_KEY_DEFAULT=
OPENAI_API_KEY=
HIVE_REMOTE_PROVIDER={remote_provider}
HIVE_PUBLIC_BASE_URL={public_base_url}
HIVE_DATABASE_PROVIDER={database_provider}
SUPABASE_URL={supabase_url}
SUPABASE_API_KEY=
"""
    env_path.write_text(env_content)
    os.chmod(env_path, 0o600)
    log(f"Written {env_path}", "ok")


def write_config(repo_dir, remote_provider="", public_base_url="", database_provider="local",
                 database_dsn="", supabase_url="", supabase_project_ref="", supabase_host=""):
    """Write config.json."""
    config_path = repo_dir / "config.json"
    config = {
        "database": {
            "host": "127.0.0.1",
            "port": 5432,
            "user": "hive",
            "password": "${POSTGRES_PASSWORD}",
            "dbname": "hive",
            "sslmode": "disable"
        },
        "skill_dir": "skills/",
        "network": {
            "tor_enabled": False,
            "tor_socks_address": "127.0.0.1:9050",
            "dnscrypt_enabled": False,
            "dnscrypt_listen_address": "127.0.0.1:5353",
            "dnscrypt_resolver": "cloudflare",
            "dnscrypt_require_reverse_dns": False,
            "dnscrypt_require_nolog": True,
            "dnscrypt_require_dnssec": True,
            "tor_onion_enabled": False,
            "cloudflare_tunnel_enabled": False,
            "cloudflare_tunnel_url": "",
            "tailscale_enabled": False,
            "tailscale_accept_dns": True,
            "tailscale_accept_routes": False
        },
        "remote_access": {
            "provider": remote_provider,
            "public_base_url": public_base_url
        },
        "database_provider": database_provider,
        "supabase": {
            "url": supabase_url,
            "project_ref": supabase_project_ref,
            "host": supabase_host
        }
    }
    # Supabase credentials stay in HIVE_PG_DSN and the mode-0600 .env file.
    # Do not duplicate the DSN in config.json, which could expose database
    # credentials through plaintext application configuration.
    config_path.write_text(json.dumps(config, indent=2))
    os.chmod(config_path, 0o600)
    log(f"Written {config_path}", "ok")


# ── Build ──────────────────────────────────────────────────────────────────

def build_binary(repo_dir):
    """Build the HIVE binary with embedded UI."""
    log("Building HIVE binary...", "info")
    os.chdir(repo_dir)

    # Build frontend
    web_dir = repo_dir / "web"
    if web_dir.exists():
        os.chdir(web_dir)
        rc, _, err = run_cmd("npm ci", timeout=300)
        if rc != 0:
            log(f"npm ci failed (non-fatal): {err}", "warn")
        rc, _, err = run_cmd("NEXT_EXPORT=1 npx next build", timeout=300)
        if rc != 0:
            log(f"Frontend build failed (non-fatal): {err}", "warn")
        # Sync to embed dir
        embed_dir = repo_dir / "server" / "webui" / "dist"
        embed_dir.mkdir(parents=True, exist_ok=True)
        out_dir = web_dir / "out"
        if out_dir.exists():
            for item in out_dir.iterdir():
                dest = embed_dir / item.name
                if item.is_dir():
                    shutil.copytree(item, dest, dirs_exist_ok=True)
                else:
                    shutil.copy2(item, dest)
        os.chdir(repo_dir)

    # Build Go binary
    goos = {"windows": "windows", "linux": "linux", "darwin": "darwin"}.get(platform.system().lower(), platform.system().lower())
    machine = platform.machine().lower()
    goarch = {"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"}.get(machine, machine)
    binary_name = "hive.exe" if goos == "windows" else "hive"
    rc, out, err = run_cmd(
        f"CGO_ENABLED=0 GOOS={goos} GOARCH={goarch} "
        f"go build -tags embedui -trimpath -ldflags \"-s -w -buildid= -X main.version=dev\" "
        f"-o {binary_name} ./cmd/hive",
        timeout=600
    )
    if rc != 0:
        log(f"Go build failed: {err}", "error")
        return False
    log("Binary built successfully", "ok")
    return True


# ── Run ────────────────────────────────────────────────────────────────────

def run_server(repo_dir, env_vars):
    """Start the HIVE server."""
    os.chdir(repo_dir)
    for k, v in env_vars.items():
        os.environ[k] = v

    log("Starting HIVE server...", "info")
    binary = "hive.exe" if detect_os() == "windows" else "./hive"
    proc = subprocess.Popen(
        [binary, "-addr", "127.0.0.1:8787", "-proxy", "127.0.0.1:8788"],
        stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True
    )
    time.sleep(5)
    if proc.poll() is None:
        log(f"HIVE running on http://127.0.0.1:{APP_PORT}", "ok")
        log(f"Recording proxy on http://127.0.0.1:{PROXY_PORT}", "ok")
        return proc
    else:
        out, err = proc.communicate()
        log(f"Server failed to start: {err}", "error")
        return None


# ── Main ───────────────────────────────────────────────────────────────────

def main():
    parser = argparse.ArgumentParser(description="HIVE Universal Setup")
    parser.add_argument("--vps", action="store_true", help="VPS deployment mode")
    parser.add_argument("--headless", action="store_true", help="Non-interactive mode")
    parser.add_argument("--pwa", action="store_true", help="Enable PWA support")
    parser.add_argument("--install-tor", action="store_true", help="Install and configure Tor")
    parser.add_argument("--install-dnscrypt", action="store_true", help="Install and configure DNSCrypt-Proxy")
    parser.add_argument("--install-tailscale", action="store_true", help="Install Tailscale")
    parser.add_argument("--repo-dir", default=None, help="Repository directory")
    parser.add_argument("--db-password", default=None, help="Database password")
    parser.add_argument("--remote-provider", choices=REMOTE_PROVIDERS, default=None,
                        help="Remote access provider: opentunnel, cloudflare, ngrok, or caddy")
    parser.add_argument("--public-base-url", default=None,
                        help="Public HTTPS/HTTP base URL shown in settings and used for notification links")
    parser.add_argument("--database", choices=DATABASE_PROVIDERS, default=None,
                        help="Database backend: local PostgreSQL or Supabase")
    parser.add_argument("--supabase-project-ref", default=None,
                        help="Supabase project reference")
    parser.add_argument("--supabase-db-host", default=None,
                        help="Supabase PostgreSQL host")
    parser.add_argument("--supabase-db-password", default=None,
                        help="Supabase PostgreSQL database password")
    parser.add_argument("--supabase-api-key", default=None,
                        help="Supabase publishable/anon API key (never use service_role)")
    parser.add_argument("--supabase-url", default=None,
                        help="Supabase project URL, for example https://<ref>.supabase.co")
    args = parser.parse_args()

    os_name = detect_os()
    arch = detect_arch()

    header("HIVE Universal Setup")
    log(f"OS: {os_name} ({arch})", "info")

    database_provider = args.database
    if not database_provider:
        if args.headless:
            database_provider = "local"
        else:
            print("\nDatabase backend:")
            print("  1. Local PostgreSQL (recommended)")
            print("  2. Supabase")
            choice = input("Choose database backend [1]: ").strip() or "1"
            database_provider = "supabase" if choice == "2" else "local"
    # Check dependencies
    deps = {
        "go": check_go(),
        "node": check_node(),
        "postgres": check_postgres(),
        "git": check_git(),
        "python": check_python(),
    }
    for name, (ok, info) in deps.items():
        status = "OK" if ok else "MISSING"
        log(f"{name}: {status} - {info}", "ok" if ok else "warn")

    # Install missing
    install_map = {
        "go": install_go,
        "node": install_node,
        "postgres": install_postgres,
        "git": install_git,
    }
    for name, (ok, _) in deps.items():
        if name == "postgres" and database_provider == "supabase":
            log("postgres: SKIP - Supabase database selected", "info")
            continue
        if not ok and name in install_map:
            install_map[name](os_name)

    # Collect database credentials after dependency and repository setup.
    db_password = args.db_password
    database_dsn = ""
    supabase_project_ref = ""
    supabase_host = ""
    supabase_url = args.supabase_url or ""
    supabase_api_key = args.supabase_api_key or ""

    if not database_provider:
        if args.headless:
            database_provider = "local"
        else:
            print("\nDatabase backend:")
            print("  1. Local PostgreSQL (recommended)")
            print("  2. Supabase")
            choice = input("Choose database backend [1]: ").strip() or "1"
            database_provider = "supabase" if choice == "2" else "local"

    if database_provider == "supabase":
        supabase_project_ref = (args.supabase_project_ref or "").strip()
        supabase_host = (args.supabase_db_host or "").strip()
        db_password = args.supabase_db_password

        if not args.headless:
            if not supabase_project_ref:
                supabase_project_ref = input("Supabase project reference: ").strip()
            if not supabase_host:
                default_host = normalize_supabase_host(supabase_project_ref)
                supabase_host = input(f"Supabase PostgreSQL host [{default_host}]: ").strip() or default_host
            if not db_password:
                db_password = getpass.getpass("Supabase PostgreSQL database password: ")
            if not supabase_url:
                default_url = f"https://{supabase_project_ref}.supabase.co" if supabase_project_ref else ""
                supabase_url = input(f"Supabase project URL [{default_url}]: ").strip() or default_url
            if not supabase_api_key:
                supabase_api_key = getpass.getpass(
                    "Supabase publishable/anon API key (leave blank for no REST API key; never use service_role): "
                ).strip()
        else:
            supabase_host = normalize_supabase_host(supabase_project_ref, supabase_host)
            if not supabase_project_ref:
                log("Headless Supabase setup requires --supabase-project-ref", "error")
                sys.exit(2)
            if not db_password:
                log("Headless Supabase setup requires --supabase-db-password", "error")
                sys.exit(2)

        if not supabase_url and supabase_project_ref:
            supabase_url = f"https://{supabase_project_ref}.supabase.co"
        supabase_host = normalize_supabase_host(supabase_project_ref, supabase_host)
        database_dsn = build_supabase_dsn(supabase_host, db_password)
        if not database_dsn:
            log("Supabase database host/password are required", "error")
            sys.exit(2)
        schema_ready, schema_detail = prepare_supabase_schema(
            supabase_host, db_password, 5432, "postgres", "postgres"
        )
        if not schema_ready:
            log(f"Supabase HIVE schema preparation failed: {schema_detail}", "error")
            sys.exit(2)
        log(schema_detail, "ok")
        log(f"Supabase database: {supabase_host}/postgres", "ok")
    else:
        database_provider = "local"
        if not db_password and not args.headless:
            db_password = getpass.getpass("Enter local PostgreSQL database password: ")
        if not db_password:
            db_password = secrets.token_urlsafe(16)
        database_dsn = f"postgres://hive:{urllib.parse.quote(db_password, safe='')}@127.0.0.1:5432/hive?sslmode=disable"

    # Setup paths
    home = Path.home()
    repo_dir = Path(args.repo_dir) if args.repo_dir else home / "Desktop" / "HIVE"

    # Clone/update repo
    clone_or_update_repo(repo_dir)

    # Setup PostgreSQL
    secret_key = generate_secret_key()
    jwt_key = generate_jwt_key()
    if database_provider == "local":
        setup_postgres(os_name, db_password)

    remote_provider = args.remote_provider or ""
    public_base_url = (args.public_base_url or "").strip()
    if args.remote_provider:
        detected = detect_remote_provider(os_name)
        if detected.get(remote_provider):
            log(f"{remote_provider}: detected at {detected[remote_provider]}", "ok")
        else:
            installed, detail = install_remote_provider(os_name, remote_provider)
            log(detail, "ok" if installed else "warn")
    elif not args.headless:
        print("\nRemote access (optional):")
        detected = detect_remote_provider(os_name)
        for index, provider in enumerate(REMOTE_PROVIDERS, 1):
            marker = "detected" if detected[provider] else "not detected"
            print(f"  {index}. {provider} ({marker})")
        print("  5. do this later")
        choice = input("Choose remote access provider [5]: ").strip() or "5"
        table = {str(index): provider for index, provider in enumerate(REMOTE_PROVIDERS, 1)}
        if choice in table:
            remote_provider = table[choice]
            if not detected[remote_provider]:
                installed, detail = install_remote_provider(os_name, remote_provider)
                log(detail, "ok" if installed else "warn")

    if not public_base_url and remote_provider and not args.headless:
        public_base_url = input("Public base URL (blank = configure later): ").strip()
    if public_base_url:
        if not public_base_url.startswith(("http://", "https://")):
            log("Public base URL must start with http:// or https://; it will be saved for later correction", "warn")

    # Write config
    write_env(repo_dir, db_password, secret_key, jwt_key,
              remote_provider=remote_provider, public_base_url=public_base_url,
              database_provider=database_provider, supabase_url=supabase_url,
              supabase_api_key=supabase_api_key)
    write_config(repo_dir, remote_provider=remote_provider, public_base_url=public_base_url,
                 database_provider=database_provider, database_dsn=database_dsn,
                 supabase_url=supabase_url, supabase_project_ref=supabase_project_ref,
                 supabase_host=supabase_host)
    configure_network_tools(
        repo_dir,
        os_name,
        install_tor_enabled=args.install_tor,
        install_dnscrypt_enabled=args.install_dnscrypt,
        install_tailscale_enabled=args.install_tailscale,
    )

    # Build
    if not build_binary(repo_dir):
        log("Build failed", "error")
        sys.exit(1)

    # Run
    env_vars = {
        "HIVE_PG_DSN": database_dsn,
        "HIVE_SECRET_KEY": secret_key,
        "HIVE_REMOTE_PROVIDER": remote_provider,
        "HIVE_PUBLIC_BASE_URL": public_base_url,
        "HIVE_DATABASE_PROVIDER": database_provider,
        "SUPABASE_URL": supabase_url,
        "SUPABASE_API_KEY": supabase_api_key,
    }
    proc = run_server(repo_dir, env_vars)

    if proc:
        header("Setup Complete!")
        log(f"HIVE is running at: http://127.0.0.1:{APP_PORT}", "ok")
        log(f"Setup token: check logs at run.log or run.err.log", "info")
        log("Press Ctrl+C to stop the server", "info")
        try:
            proc.wait()
        except KeyboardInterrupt:
            proc.terminate()
            log("Server stopped", "info")


if __name__ == "__main__":
    main()
