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
from pathlib import Path

# ── Constants ──────────────────────────────────────────────────────────────

HIVE_REPO = "https://github.com/ProjectZeroDays/HIVE.git"
APP_PORT = 8787
PROXY_PORT = 8788
MIN_GO_VERSION = "1.26"
MIN_NODE_VERSION = "18"
SETUP_TOKEN_LEN = 32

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
            'server_names = ["cloudflare", "google"]\n'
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


def write_env(repo_dir, db_password, secret_key, jwt_key, bind_addr="127.0.0.1"):
    """Write .env file."""
    env_path = repo_dir / ".env"
    env_content = f"""# HIVE Deployment Configuration
# Generated by setup.py on {time.strftime('%Y-%m-%d %H:%M:%S')}

HIVE_BIND_ADDR={bind_addr}
HIVE_TRUSTED_PROXIES=

POSTGRES_USER=hive
POSTGRES_PASSWORD={db_password}
POSTGRES_DB=hive

HIVE_SECRET_KEY={secret_key}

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
"""
    env_path.write_text(env_content)
    os.chmod(env_path, 0o600)
    log(f"Written {env_path}", "ok")


def write_config(repo_dir):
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
            "tailscale_enabled": False,
            "tailscale_accept_dns": True,
            "tailscale_accept_routes": False
        }
    }
    config_path.write_text(json.dumps(config, indent=2))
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
    rc, out, err = run_cmd(
        f"CGO_ENABLED=0 GOOS={platform.system()} GOARCH={platform.machine()} "
        f"go build -tags embedui -trimpath -ldflags \"-s -w -buildid= -X main.version=dev\" "
        f"-o hive.exe ./cmd/hive",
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
    proc = subprocess.Popen(
        ["./hive.exe", "-addr", "127.0.0.1:8787", "-proxy", "127.0.0.1:8788"],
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
    args = parser.parse_args()

    os_name = detect_os()
    arch = detect_arch()

    header("HIVE Universal Setup")
    log(f"OS: {os_name} ({arch})", "info")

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
        if not ok and name in install_map:
            install_map[name](os_name)

    # Get DB password
    db_password = args.db_password
    if not db_password and not args.headless:
        db_password = getpass.getpass("Enter database password: ")
    if not db_password:
        db_password = secrets.token_urlsafe(16)

    # Setup paths
    home = Path.home()
    repo_dir = Path(args.repo_dir) if args.repo_dir else home / "Desktop" / "HIVE"

    # Clone/update repo
    clone_or_update_repo(repo_dir)

    # Setup PostgreSQL
    secret_key = generate_secret_key()
    jwt_key = generate_jwt_key()
    setup_postgres(os_name, db_password)

    # Write config
    write_env(repo_dir, db_password, secret_key, jwt_key)
    write_config(repo_dir)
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
        "HIVE_PG_DSN": f"postgres://hive:{db_password}@127.0.0.1:5432/hive?sslmode=disable",
        "HIVE_SECRET_KEY": secret_key,
    }
    proc = run_server(repo_dir, env_vars)

    if proc:
        header("Setup Complete!")
        log(f"HIVE is running at: http://127.0.0.1:{APP_PORT}", "ok")
        log(f"Setup token: check logs at run.log or run.err.log", "info")
        log(f"Database password: {db_password}", "info")
        log("Press Ctrl+C to stop the server", "info")
        try:
            proc.wait()
        except KeyboardInterrupt:
            proc.terminate()
            log("Server stopped", "info")


if __name__ == "__main__":
    main()
