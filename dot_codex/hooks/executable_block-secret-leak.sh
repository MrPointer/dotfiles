#!/usr/bin/env bash
# Block shell commands that are known to leak credentials into the transcript.
#
# This PreToolUse hook for the Bash tool of Codex passes the command to the shared
# pattern checker in ~/.agents/hooks and denies the tool call on a match. It
# fails open when jq or the checker is unavailable, so a broken setup never
# blocks all shell use.
set -euo pipefail

checker="$HOME/.agents/hooks/check-secret-leak.sh"

command -v jq >/dev/null 2>&1 || exit 0
[ -x "$checker" ] || exit 0

command_text="$(jq -r '.tool_input.command // empty')"
[ -n "$command_text" ] || exit 0

if reason="$("$checker" "$command_text")"; then
  exit 0
fi

jq -cn --arg reason "Blocked: $reason. This command can leak credentials into the session transcript." \
  '{hookSpecificOutput: {hookEventName: "PreToolUse", permissionDecision: "deny", permissionDecisionReason: $reason}}'
