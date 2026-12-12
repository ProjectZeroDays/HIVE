// HIVE Custom Tool: shannon
// Category: web
// Entry point for c2/tools/shannon/tool.json
// Implements the BaseTool framework for activate/execute/deactivate lifecycle.

"use strict";

const { BaseTool } = require("../framework.js");

class ShannonTool extends BaseTool {
  constructor() {
    super({
      id: "shannon",
      name: "Web API security scanning and vulnerability detection agent",
      version: "1.0.0",
      category: "web",
      capabilities: ['api-security-scanning', 'web-vuln-detection', 'api-enumeration', 'security-audit'],
      description: "Web API security scanning and vulnerability detection agent",
      author: "ProjectZeroDays / HIVE",
      license: "See tool.json",
      tags: ["web", "security", "authorized-testing"],
      entry: "c2/tools/shannon/index.js",
      autoStart: false,
    });
  }

  async _onActivate(config) {
    this.log("info", "Activating " + this.metadata.id + " with config:", config);
    return { initialized: true, tool: "shannon" };
  }

  async _onExecute(action, params) {
    this.log("debug", "Executing " + action);
    switch (action) {
      case "run":
        return { status: "simulated", tool: "shannon", action: "run", params };
      case "scan":
        return { status: "simulated", tool: "shannon", action: "scan", params };
      case "status":
        return this.getStatus();
      default:
        return { status: "simulated", tool: "shannon", action, params, note: "no specific handler" };
    }
  }

  async _onDeactivate() {
    this.log("info", "Deactivating tool");
    return { cleanedUp: true, tool: "shannon" };
  }
}

module.exports = new ShannonTool();
