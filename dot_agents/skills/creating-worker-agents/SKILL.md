---
name: creating-worker-agents
description: Create, repair, or update implementation worker agents and runtime bindings. Use whenever the user asks to add a project-local or global implementation worker or custom subagent, a repository lacks a worker for a technical domain, workers should follow a consistent template, or an existing worker has the wrong model, skills, permissions, or discoverability. Supports OpenCode, Claude Code, and Codex. Do not use for reviewer agents.
---

# Creating Worker Agents

Create thin, reusable implementation workers that encode runtime identity, default model and effort, skills, and permissions.

## Scope

Use this skill for implementation workers only. Use the appropriate reviewer-development workflow for review agents.

## Runtime Binding

Determine the active runtime from the system prompt and environment, then read exactly one adapter:

- OpenCode: [references/runtime-opencode.md](references/runtime-opencode.md)
- Claude Code: [references/runtime-claude.md](references/runtime-claude.md)
- Codex: [references/runtime-codex.md](references/runtime-codex.md)

If the runtime is ambiguous, ask rather than guessing. The adapter owns syntax, placement, model identifiers, skill loading, permissions, and discovery behavior. This file owns the common creation workflow.

## Required Inputs

Derive these values from the user's request, existing worker conventions, and the repository's documented skill mappings:

| Input | Requirement |
|---|---|
| Domain | A short stable label derived from the work and required skills |
| Required skills | Exact discoverable skill IDs; never descriptions or guessed aliases |
| Required capabilities | Normally `read`, `edit`, and `shell`; ask before omitting one because implementation verification commonly needs all three |
| Worker purpose | The bounded implementation domain the worker should cover |
| Default model | From the user's request, else the project's explicit convention, else the active adapter's default |
| Default effort | Same order of sources as the default model |

Do not create a worker if the exact skills or required capabilities are unresolved. Ask one focused question rather than guessing.

## Model Availability

Do not silently substitute a different model when a default is unavailable. Report the unavailable binding and ask the user to choose a replacement.

## Dispatching Agents

These rules apply to every skill that dispatches agents, not only to this one.

- For every agent you dispatch, choose a worker, a `size`, and an `effort`. Never choose the model yourself, and never name one in a skill or a request.
- `size` (`s | m | l | xl`) is the model class. Choose it by how much the worker must correctly infer that the request does not write down.
- `effort` (`low | medium | high | xhigh | max`) is the reasoning depth. Choose it by how many steps the worker must reason through before acting.
- Pick the lowest of each that is enough. When either would do, prefer a smaller size at higher effort over a larger size at lower effort.
- Before each dispatch, run `agent-model-resolver resolve --size <size> --effort <effort>` and use the first entry in `options`. Report any `warnings`.
  - Claude Code: pass its `dispatch` as `model` and its `effort` as `effort`.
  - OpenCode: pass its `dispatch` as `model`. It already includes the effort.
- This rule is the user's explicit request to set the model and effort on every dispatch.
- If the provider fails (quota, rate limit, or outage), resolve again with `--exclude <dispatch>`, or with `--exclude-provider <provider>` when the whole provider is down and the harness has others. Repeat all earlier exclusions, start the work fresh, and report the switch. Never switch models because the work was done badly.
- If no option is left (exit code 1), stop and ask the user. Do not change the size.
- If the resolver is missing or fails (any other error), use the worker's default model. Report that the requested size and effort were not applied.

## Workflow

### 1. Read Project Context

Read the repository's agent instructions and relevant documentation before inspecting worker files. Use documented skill mappings and existing workers to understand the project's conventions, not to infer requirements the user did not request.

### 2. Discover Existing Bindings

Use the active runtime adapter to inspect project-local workers before global workers.

A worker is eligible only when all of these match:

- its purpose covers the implementation domain;
- its default model source is unambiguous;
- it can load every exact required skill;
- its effective permissions cover every required capability without unsafe unrelated grants;
- it is invokable through the runtime's native worker mechanism.

If exactly one eligible worker exists, reuse it. If multiple eligible workers exist, ask the user to select one. Do not choose by filename order.

### 3. Decide Whether To Repair Or Create

Repair an existing project-local worker only when its intended domain already matches and the change preserves its other known consumers. Otherwise create a new project-local worker. Do not modify a global worker to satisfy one repository unless the user explicitly requests a global change.

Use `{domain}-worker` names, with one worker per domain.

Keep size, provider, and model identifiers out of the worker name. The default model belongs inside the runtime definition so it can change without renaming the worker.

Keep the domain short and skill-oriented, such as `frontend`, `backend`, `go`, `zsh`, `docs`, or `database`.

### 4. Render The Runtime Binding

Follow the selected adapter's template so the new or repaired worker satisfies every eligibility criterion from step 2. Set an explicit default model and, when the runtime supports it, a default effort. Append the canonical prompt body from [assets/shared-worker-prompt.md](assets/shared-worker-prompt.md) after the runtime-specific role and skill-loading instructions.

### 5. Validate Discovery

Validate the worker file's syntax and confirm its referenced skills exist. Use the runtime's read-only discovery mechanism when one exists.

If the runtime does not hot-reload worker definitions, tell the user exactly what must be restarted or reloaded. Creation is not complete until the worker is either discoverable or the restart requirement is clearly reported.

## Completion Report

Report:

- reused, repaired, or created binding identity;
- default model and default effort;
- exact skills and effective capabilities;
- definition path;
- validation performed;
- whether reload or restart is required; and
- any remaining reason the worker is not yet usable.
