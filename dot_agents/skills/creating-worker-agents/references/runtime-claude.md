# Runtime Adapter: Claude Code

Use this adapter only when Claude Code is the active runtime.

## Discovery And Placement

Search project-local `.claude/agents/` before global `~/.claude/agents/`. Use `.claude/agents/` for project-local workers and `~/.claude/agents/` for explicitly requested global workers.

## Default Model And Effort

The default is model `sonnet` with effort `medium`. If the selected model is unavailable, stop and ask rather than substituting another.

The Agent tool's per-call `model` and `effort` override the file's defaults.

## Worker Template

Create `.claude/agents/{domain}-worker.md`:

```markdown
---
name: {domain}-worker
description: "Use this {domain} implementation worker for {bounded-purpose}."
model: {model-alias}
effort: {default-effort}
skills:
  - {skill-id}
---

You are a {domain} implementation worker.

{shared-worker-prompt-body}
```

Replace `{shared-worker-prompt-body}` with the exact prompt body from [shared-worker-prompt.md](../assets/shared-worker-prompt.md). Claude preloads every exact required skill through `skills`; do not depend on the worker discovering them from prose.

## Capability Mapping

Claude workers have full tool access when `tools` is omitted. Omit `tools` unless the user or repository conventions explicitly require restrictions.

Map capabilities to the smallest native tools that satisfy them:

- `read`: read and repository-search tools;
- `edit`: file-writing and editing tools;
- `shell`: shell execution.

## Validation And Discovery

- Confirm valid YAML frontmatter, an explicit `model` and `effort`, and exact skill IDs.
- Newly created or modified Claude worker files are not discoverable in an already-running session. Tell the user clearly that the session must restart before dispatch.
