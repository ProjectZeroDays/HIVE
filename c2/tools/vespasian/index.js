// HIVE Custom Tool: vespasian
// Category: recon
// Entry point for c2/tools/vespasian/tool.json
// Implements the BaseTool framework for activate/execute/deactivate lifecycle.

"use strict";

const { BaseTool } = require("../framework.js");

class VespasianTool extends BaseTool {
  constructor() {
    super({
      id: "vespasian",
      name: "Web application reconnaissance and directory brute-forcing agent",
      version: "1.0.0",
      category: "recon",
      capabilities: ['web-recon', 'directory-brute-force', 'app-enumeration', 'vhost-discovery'],
      description: "Web application reconnaissance and directory brute-forcing agent",
      author: "ProjectZeroDays / HIVE",
      license: "See tool.json",
      tags: ["recon", "security", "authorized-testing"],
      entry: "c2/tools/vespasian/index.js",
      autoStart: false,
    });
  }

  async _onActivate(config) {
    this.log("info", "Activating " + this.metadata.id + " with config:", config);
    return { initialized: true, tool: "vespasian" };
  }

  async _onExecute(action, params) {
    this.log("debug", "Executing " + action);
    switch (action) {
      case "run":
        return { status: "simulated", tool: "vespasian", action: "run", params };
      case "scan":
        return { status: "simulated", tool: "vespasian", action: "scan", params };
      case "status":
        return this.getStatus();
      default:
        return { status: "simulated", tool: "vespasian", action, params, note: "no specific handler" };
    }
  }

  async _onDeactivate() {
    this.log("info", "Deactivating tool");
    return { cleanedUp: true, tool: "vespasian" };
  }
}

module.exports = new VespasianTool();
