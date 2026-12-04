# HIVE Help

## First-run setup

1. Start HIVE and open `http://127.0.0.1:8787/setup`.
2. Read the setup token from startup logs.
3. Create the initial admin account.
4. Add an LLM profile under **System → LLM**.
5. Create a task and declare an explicit authorized scope.

## Main areas

- **Dashboard:** service, task, and finding overview.
- **Chat:** operator-to-agent conversation.
- **Tasks:** create, run, pause, resume, stop, and review engagements.
- **Findings:** severity, evidence, verification, and retest state.
- **Traffic:** captured HTTP request/response evidence.
- **Assets:** shared target inventory and coverage.
- **Interception:** approve or deny risky tool calls.
- **System → LLM:** providers, models, failover, and usage.
- **System → Skills:** reusable agent procedures and MCP bindings.
- **System → Tools:** built-in/custom tool descriptions and schemas.
- **System → Logs:** live backend logs and redacted export.

## Authorization reminder

HIVE is for systems you own or are explicitly authorized to test. Scope declarations and intercept gates are safety controls, not substitutes for written authorization.
