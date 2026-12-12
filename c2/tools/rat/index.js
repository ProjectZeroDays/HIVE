// HIVE Custom Tool: rat
// Category: c2
// Entry point for c2/tools/rat/tool.json
// Implements the BaseTool framework for activate/execute/deactivate lifecycle.

"use strict";

const { BaseTool } = require("../framework.js");

class RatTool extends BaseTool {
  constructor() {
    super({
      id: "rat",
      name: "Remote Access Trojan framework for remote system control and surveillance",
      version: "1.0.0",
      category: "c2",
      capabilities: ['remote-access', 'system-control', 'surveillance', 'session-management'],
      description: "Remote Access Trojan framework for remote system control and surveillance",
      author: "ProjectZeroDays / HIVE",
      license: "See tool.json",
      tags: ["c2", "security", "authorized-testing"],
      entry: "c2/tools/rat/index.js",
      autoStart: false,
    });
  }

  async _onActivate(config) {
    this.log("info", "Activating " + this.metadata.id + " with config:", config);
    return { initialized: true, tool: "rat" };
  }

  async _onExecute(action, params) {
    this.log("debug", "Executing " + action);
    switch (action) {
      case "run":
        return { status: "simulated", tool: "rat", action: "run", params };
      case "scan":
        return { status: "simulated", tool: "rat", action: "scan", params };
      case "status":
        return this.getStatus();
      default:
        return { status: "simulated", tool: "rat", action, params, note: "no specific handler" };
    }
  }

  async _onDeactivate() {
    this.log("info", "Deactivating tool");
    return { cleanedUp: true, tool: "rat" };
  }
}

module.exports = new RatTool();
