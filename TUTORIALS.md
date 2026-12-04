# HIVE Tutorials

## First authorized task

1. Open **Tasks** and create a task.
2. Enter a specific goal.
3. Add only domains, IP addresses, CIDRs, or URLs covered by written authorization.
4. Add an LLM profile and start the task.
5. Review intents before approving risky actions.
6. Retest findings and export the outcome only after evidence is verified.

## Adding an LLM provider

1. Open **System → LLM**.
2. Create a profile with provider, model, endpoint, and credentials.
3. Test the profile.
4. Assign it globally or bind it to an agent/task.
5. Configure failover order and limits.

## Recording traffic

1. Enable traffic capture under **System settings**.
2. Route browser/tool traffic through the recording proxy.
3. Review captures under **Traffic**.
4. Link captured request/response pairs to findings.

## Adding a skill

1. Open **System → Skills**.
2. Create or upload a `.zip` archive containing `SKILL.md` at the root.
3. Include `name`, `description`, `version`, and `tags` in frontmatter.
4. Start the description with `Use this skill when` or `Invoke this skill when`.
5. Keep the instruction body explicit and authorized.
