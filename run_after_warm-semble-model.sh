#!/bin/bash
set -euo pipefail

# Sandboxed agents run semble with HF_HUB_OFFLINE=1 and cannot reach
# huggingface.co, so the embedding model must already be cached. The model
# changes between semble releases, so download the current one once after
# each semble install or upgrade. chezmoi apply runs outside the sandbox.

if ! command -v semble >/dev/null 2>&1; then
  exit 0
fi

semble_version=$(semble --version 2>/dev/null || true)
if [[ -z "$semble_version" ]]; then
  exit 0
fi

stamp_dir="${XDG_CACHE_HOME:-$HOME/.cache}/chezmoi"
stamp_file="$stamp_dir/semble-model.stamp"

last_version=""
if [[ -f "$stamp_file" ]]; then
  IFS= read -r last_version <"$stamp_file" || true
fi

if [[ "$last_version" == "$semble_version" ]]; then
  exit 0
fi

warm_dir=$(mktemp -d)
trap 'rm -rf "$warm_dir"' EXIT

printf 'def warm():\n    return 1\n' >"$warm_dir/warm.py"

if ( unset HF_HUB_OFFLINE; semble search "warm" "$warm_dir" >/dev/null 2>&1 ); then
  mkdir -p "$stamp_dir"
  printf '%s\n' "$semble_version" >"$stamp_file"
else
  printf 'warning: failed to download the semble model; will retry on next apply\n' >&2
fi

exit 0
