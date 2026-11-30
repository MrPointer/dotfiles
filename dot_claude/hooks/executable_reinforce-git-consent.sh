#!/usr/bin/env bash
# Reinforce the commit and push consent rule on every user turn.
#
# The global rules file states when an agent may commit or push, but a long
# session drifts away from instructions it read once at session start. This
# UserPromptSubmit hook re-injects the rule as additional context before each
# prompt. It always runs, regardless of the active output style.
set -euo pipefail

reminder="Git consent reminder:
Commit or push only when the user asks for it as part of the current task (an ongoing piece of work, not a single agent run).
Permission lasts until that task ends and does not carry over to a later task, even in the same session. When unsure whether the task has changed, ask.
A commit request does not include pushing; a push needs its own request.
A request to create a pull request on an unpushed branch allows exactly one push to publish that branch; later pushes need a new request.
Exception: an approved Spec Kit run (tasks.md has authorization: approved) may commit, push branches it created, and open draft PRs, including fix pushes on review feedback. Never push the default branch, force-push only with --force-with-lease to its own branches, and never mark ready, enable auto-merge, or merge."

jq -cn --arg ctx "$reminder" \
  '{hookSpecificOutput: {hookEventName: "UserPromptSubmit", additionalContext: $ctx}}'
