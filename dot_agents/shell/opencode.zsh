# Opt-in sandbox features per profile. These run when the file is sourced, not
# inside a launcher, because nono-agent-acp starts profiles by name without
# calling any launcher function below.
_nono_agent_enable opencode-chezmoi docker

# Sets `reply` to the given OpenCode arguments, with --standalone added when they
# start a session. OpenCode's shared background server runs the tools of every
# session that connects to it, inside the sandbox of whichever process started
# it. A private server keeps each session in the sandbox of its own profile.
# Management commands stay unchanged, because several of them reject the flag.
function _opencode_session_args() {
  reply=("$@")

  local arg
  for arg in "$@"; do
    case "$arg" in
      --) break ;;
      --standalone|--standalone=*|--server|--server=*) return 0 ;;
    esac
  done

  case "${1:-}" in
    api|auth|debug|login|machine|mcp|models|pair|plugin|reload|serve|service|session|stats|uninstall|upgrade) ;;
    run|mini) reply=("$1" --standalone "${@:2}") ;;
    *) reply=(--standalone "$@") ;;
  esac
}

function _opencode_nono() {
  local profile="$1"
  shift

  local command_name=opencode
  if [[ "${1:-}" == acp ]]; then
    shift
    command_name="$HOME/.agents/shell/opencode-acp"
    local -x NONO_AGENT_ACP=1
  else
    local -a reply
    _opencode_session_args "$@"
    set -- "${reply[@]}"
  fi

  _nono_agent_run \
    "$profile" \
    "$command_name" \
    "${OPENCODE_SSH_SIGNING_PUBLIC_KEY:-$HOME/.ssh/id_ed25519.pub}" \
    "${OPENCODE_SSH_SIGNING_KEY:-$HOME/.ssh/id_ed25519}" \
    "$@"
}

function opencode() { _opencode_nono my-opencode "$@" }

function opencode-go() { _opencode_nono opencode-go "$@" }

function opencode-rust() { _opencode_nono opencode-rust "$@" }

function opencode-chezmoi() { _opencode_nono opencode-chezmoi "$@" }

function opencode-personal-cv() { _opencode_nono opencode-personal-cv "$@" }

function opencode-feature-dev-kit() { _opencode_nono opencode-feature-dev-kit "$@" }

function opencode-agent-model-resolver() { _opencode_nono opencode-agent-model-resolver "$@" }
