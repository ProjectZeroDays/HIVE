@echo off
:: run.cmd — Start Hive on Windows via WSL / Git Bash (background).
:: Installs a persistent `hive` alias so you can just type `hive` next time.
setlocal
cd /d "%~dp0"

echo [run.cmd] Installing persistent hive alias...
bash -c "if ! grep -q 'alias hive=' ~/.bash_aliases 2>/dev/null; then echo \"alias hive='bash $(cd "$(dirname "$0")" && pwd)/run.sh'\" >> ~/.bash_aliases; fi" 2>nul || (
    echo [run.cmd] Could not write alias automatically.
    echo [run.cmd] Add this manually to ~/.bash_aliases:
    echo [run.cmd]   alias hive='bash %~dp0run.sh'
)

echo [run.cmd] Starting Hive backend + dashboard + Cloudflare tunnel (background)...
start "" bash -c "cd '%~dp0' && nohup bash run.sh > run.log 2>&1 &"
echo [run.cmd] Started. Check run.log for the public URL, or type 'hive' to restart.
