// HIVE Custom Tool Framework
// Shared base class and utilities for all C2 custom tools registered under
// c2/tools/<tool-id>/index.js. Each tool.json references its index.js as the
// entry point. Tools are activated on demand via the custom tool CRUD API.
//
// Convention:
//   - Export a singleton tool instance (module.exports = new Tool())
//   - Implement activate(config), execute(action, params), deactivate()
//   - Use BaseTool for standardized metadata, logging, and lifecycle

'use strict';

const { createHmac, randomBytes } = require('crypto');
const { EventEmitter } = require('events');

/**
 * BaseTool provides standardized metadata, lifecycle, and logging for
 * HIVE custom tools. Extend this class for each tool implementation.
 */
class BaseTool extends EventEmitter {
  constructor(metadata) {
    super();
    this.metadata = {
      id: metadata.id,
      name: metadata.name || metadata.id,
      version: metadata.version || '1.0.0',
      category: metadata.category || 'unknown',
      capabilities: metadata.capabilities || [],
      description: metadata.description || '',
      author: metadata.author || 'HIVE',
      license: metadata.license || 'UNLICENSED',
      tags: metadata.tags || [],
      entry: metadata.entry || `c2/tools/${metadata.id}/index.js`,
      autoStart: metadata.autoStart !== false, // default true unless explicitly false
    };
    this.state = {
      active: false,
      config: null,
      activatedAt: null,
      lastError: null,
      executionCount: 0,
    };
  }

  /**
   * Activate the tool with optional configuration. Subclasses should override
   * _onActivate() for tool-specific setup.
   */
  async activate(config = {}) {
    if (this.state.active) {
      this.emit('warn', { tool: this.metadata.id, message: 'already active' });
      return { status: 'already_active', tool: this.metadata.id };
    }
    try {
      this.state.config = config;
      await this._onActivate(config);
      this.state.active = true;
      this.state.activatedAt = new Date().toISOString();
      this.state.lastError = null;
      this.emit('activated', { tool: this.metadata.id, config });
      this.log('info', `Tool activated`);
      return { status: 'active', tool: this.metadata.id };
    } catch (err) {
      this.state.lastError = err.message;
      this.emit('error', { tool: this.metadata.id, error: err.message });
      this.log('error', `Activation failed: ${err.message}`);
      throw err;
    }
  }

  /**
   * Execute an action on the tool. Subclasses should override _onExecute().
   */
  async execute(action, params = {}) {
    if (!this.state.active) {
      throw new Error(`Tool ${this.metadata.id} is not active`);
    }
    try {
      this.state.executionCount++;
      const result = await this._onExecute(action, params);
      this.emit('executed', { tool: this.metadata.id, action, result });
      this.log('debug', `Executed action: ${action}`);
      return {
        tool: this.metadata.id,
        action,
        status: 'ok',
        result,
        timestamp: new Date().toISOString(),
      };
    } catch (err) {
      this.state.lastError = err.message;
      this.emit('error', { tool: this.metadata.id, action, error: err.message });
      this.log('error', `Execution failed (${action}): ${err.message}`);
      throw err;
    }
  }

  /**
   * Deactivate the tool. Subclasses should override _onDeactivate().
   */
  async deactivate() {
    if (!this.state.active) {
      return { status: 'already_inactive', tool: this.metadata.id };
    }
    try {
      await this._onDeactivate();
      this.state.active = false;
      this.state.config = null;
      this.emit('deactivated', { tool: this.metadata.id });
      this.log('info', 'Tool deactivated');
      return { status: 'inactive', tool: this.metadata.id };
    } catch (err) {
      this.state.lastError = err.message;
      this.emit('error', { tool: this.metadata.id, error: err.message });
      throw err;
    }
  }

  /**
   * Get the current tool status.
   */
  getStatus() {
    return {
      ...this.metadata,
      state: { ...this.state },
    };
  }

  // ---- Overridable lifecycle hooks (subclasses implement these) ----

  _onActivate(config) { return Promise.resolve(); }
  _onExecute(action, params) { return Promise.resolve({ simulated: true }); }
  _onDeactivate() { return Promise.resolve(); }

  // ---- Helpers ----

  log(level, message) {
    const ts = new Date().toISOString();
    console.log(`[${ts}] [c2-tool:${this.metadata.id}] [${level}] ${message}`);
  }

  /**
   * Generate a deterministic tool-scoped nonce for request signing.
   */
  nonce(payload) {
    const h = createHmac('sha256', this.metadata.id);
    h.update(JSON.stringify(payload));
    h.update(Date.now().toString());
    return h.digest('hex');
  }

  /**
   * Generate a random hex token.
   */
  token(len = 16) {
    return randomBytes(len).toString('hex');
  }
}

module.exports = { BaseTool };
