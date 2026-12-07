#!/usr/bin/env node
/**
 * @openfable/installer - Install OpenFable CLI globally
 */

const { execSync } = require("child_process");
const fs = require("fs");
const path = require("path");
const os = require("os");

const HOME = process.env.HOME;
const LOCAL_BIN = `${HOME}/.local/bin`;
const OPENFABLE_BIN = `${LOCAL_BIN}/openfable`;

function run(cmd) {
  console.log(`+ ${cmd}`);
  return execSync(cmd, { stdio: "inherit" });
}

function have(cmd) {
  try {
    execSync(`command -v ${cmd}`, { stdio: "pipe" });
    return true;
  } catch (e) {
    return false;
  }
}

console.log("==========================================");
console.log("  OpenFable Installer");
console.log("==========================================");
console.log("");

// Check if bun is installed
if (!have("bun")) {
  console.log("Installing bun...");
  run("curl -fsSL https://bun.sh/install | bash");
}
console.log("bun already installed\n");

// Check if openfable repo exists, clone if not
if (!fs.existsSync("package.json")) {
  console.log("Cloning OpenFable repository...");
  run("git clone https://github.com/ProjectZeroDays/OpenFable-v2.git .");
}

// Install dependencies
console.log("\nInstalling dependencies...");
run("bun install");

// Build OpenFable binary
console.log("\nBuilding OpenFable binary...");
try {
  run("bun run --cwd packages/opencode script/build.ts --single");
} catch (e) {
  console.log("Build failed, will use source launcher instead");
}

// Install openfable binary
const ROOT = process.cwd();
const OPENFABLE_BIN = `${LOCAL_BIN}/openfable`;

if (!fs.existsSync(LOCAL_BIN)) {
  fs.mkdirSync(LOCAL_BIN, { recursive: true });
}

let built = false;
const distDir = `${ROOT}/packages/opencode/dist`;
if (fs.existsSync(distDir)) {
  for (const dir of fs.readdirSync(distPath)) {
    const binPath = `${dist}/${dir}/bin/openfable`;
    if (fs.existsSync(binPath)) {
      built = binPath;
      break;
    }
  }
}

if (built) {
  fs.copyFileSync(built, OPENFABLE_BIN);
  fs.chmodSync(OPENFABLE_BIN, 0o755);
  console.log(`Installed openfable binary: ${OPENFABLE_BIN}`);
} else {
  // Fallback launcher
  const launcher = `#!/usr/bin/env bash
set -euo pipefail
ROOT="${ROOT}"
export PATH="$HOME/.bun/bin:$PATH"
exec bun run --conditions=browser "$ROOT/packages/opencode/src/index.ts" "$@"
`;
        fs.writeFileSync(OPENFABLE_BIN, launcher);
        fs.chmodSync(OPENFABLE_BIN, 0o755);
        console.log(`Installed openfable launcher: ${OPENFABLE_BIN}`);
      }
    }
  }

  // Add to PATH
  const bashrc = `${HOME}/.bashrc`;
  const zshrc = `${HOME}/.zshrc`;
  const exportLine = `export PATH="${LOCAL_BIN}:$PATH"`;

  function ensureLine(file, line) {
    if (!fs.existsSync(file)) {
      fs.writeFileSync(file, "");
    }
    const content = fs.readFileSync(file, "utf8");
    if (!content.includes(line)) {
      fs.writeFileSync(file, content + (content.endsWith("\n") ? "" : "\n") + line + "\n");
      return true;
    }
    return false;
  }

  ensureLine(bashrc, exportLine);
  if (fs.existsSync(zshrc)) {
    ensureLine(zshrc, exportLine);
  }

  export PATH = `${LOCAL_BIN}:${process.env.PATH}`;

  console.log("\n========================================");
  console.log("  OpenFable Installer");
  console.log("==========================================");
  console.log("");
  console.log("Run: openfable --version");
  console.log('Run: openfable run "your prompt"');
  console.log("");
