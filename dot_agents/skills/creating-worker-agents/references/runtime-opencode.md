# Runtime Adapter: OpenCode

Use this adapter only when OpenCode is the active runtime.

## Discovery And Placement

Search project-local `.opencode/agents/` before global `~/.config/opencode/agents/`. Use `.opencode/agents/` for project-local workers and `~/.config/opencode/agents/` for explicitly requested global workers.

In a chezmoi source repository, use the source-path equivalent when the requested artifact is global. Do not edit the applied target under `~` directly.

## Default Model And Effort

The default is `openai/gpt-6.1-terra#medium`. If the selected model is unavailable, stop and ask rather than substituting another.

Effort is a `#variant` on the model. Do not use `reasoningEffort:`; OpenCode v2 accepts the key but does not send it to the model.

The `subagent` tool's per-call `model` argument, `provider/model#variant`, overrides the worker's default. A worker without a model inherits the parent session's model.

## Worker Template

Create `.opencode/agents/{domain}-worker.md`:

```markdown
---
name: {domain}-worker
description: "Use this {domain} implementation worker for {bounded-purpose}."
mode: subagent
model: {provider/model}#{default-effort}
permission:
  edit: allow
  bash: allow
  task:
    "*": deny
  skill:
    {skill-id}: allow
---

You are a {domain} implementation worker.

Load {exact-skill-list} immediately before working.

{shared-worker-prompt-body}
```

Replace `{shared-worker-prompt-body}` with the exact prompt body from [shared-worker-prompt.md](../assets/shared-worker-prompt.md). Adapt role wording to the domain. List every required skill under both `permission.skill` and the prompt's immediate-load instruction because OpenCode does not preload skills declaratively.

## Capability Mapping

| Planned capability | OpenCode binding |
|---|---|
| `read` | Native read access; do not disable repository reads |
| `edit` | `permission.edit: allow` |
| `shell` | `permission.bash: allow` |

Keep `permission.task."*": deny` for normal implementation workers.

## Validation

- Confirm frontmatter parses, every skill is discoverable, and the worker has `mode: subagent` plus an explicit model with an effort variant.
- OpenCode does not guarantee hot reload of new agent files. If the worker is absent from native dispatch after creation, tell the user to restart the session.
