{
  "name": "HIVE",

  "build": {
    "dockerfile": "Dockerfile"
  },

  "remoteUser": "vscode",

  "features": {
    "ghcr.io/devcontainers/features/go:1": {
      "version": "1.24"
    },
    "ghcr.io/devcontainers/features/node:1": {
      "version": "22"
    },
    "ghcr.io/devcontainers/features/github-cli:1": {},
    "ghcr.io/devcontainers/features/docker-in-docker:2": {}
  },

  "forwardPorts": [
    3000,
    5432,
    8080,
    8787
  ],

  "portsAttributes": {
    "3000": {
      "label": "Frontend",
      "onAutoForward": "notify"
    },
    "5432": {
      "label": "PostgreSQL"
    },
    "8080": {
      "label": "API",
      "onAutoForward": "notify"
    },
    "8787": {
      "label": "Dashboard",
      "onAutoForward": "openPreview"
    }
  },

  "hostRequirements": {
    "cpus": 4,
    "memory": "8gb",
    "storage": "32gb"
  },

  "updateContentCommand": "bash .devcontainer/prebuild.sh || true",

  "postCreateCommand": "bash .devcontainer/post-create.sh",

  "postStartCommand": "bash .devcontainer/startup-check.sh || true",

  "waitFor": "updateContentCommand",

  "customizations": {
    "vscode": {
      "extensions": [
        "golang.go",
        "github.copilot",
        "github.copilot-chat",
        "dbaeumer.vscode-eslint",
        "esbenp.prettier-vscode",
        "ms-azuretools.vscode-docker",
        "eamodio.gitlens",
        "github.vscode-github-actions",
        "ms-vscode.makefile-tools"
      ],
      "settings": {
        "editor.formatOnSave": true,
        "files.trimTrailingWhitespace": true,
        "go.useLanguageServer": true,
        "go.toolsManagement.autoUpdate": true,
        "terminal.integrated.defaultProfile.linux": "bash"
      }
    }
  }
}