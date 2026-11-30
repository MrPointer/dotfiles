#!/usr/bin/env bash
# Shared pattern list for the secret-leak guards of Claude Code, Codex, and
# OpenCode. Each harness calls this script from a thin adapter, so the blocked
# patterns cannot drift between harnesses.
#
# Usage: check-secret-leak.sh [COMMAND]   (reads the command from stdin when
# COMMAND is omitted)
# Exit 0: command allowed. Exit 1: command blocked; one line naming the matched
# pattern is printed on stdout.
#
# Quoted strings, heredoc bodies, and comments are removed before matching, so
# text such as a commit message that mentions `set -x` does not match. Commands
# nested in $(...) are still checked. The only raw-text check is the gh
# credential file path, which is matched even inside quotes.
set -eo pipefail
export LC_ALL=C

if [ "$#" -gt 0 ]; then
  command_text="$1"
else
  command_text="$(cat)"
fi

S=""
I=0
LEN=0
OUT=""

# Append the unquoted text of S[I..] to OUT. With nested=1, stop after the ")"
# that closes the enclosing $(...).
scan() {
  local nested="$1" p=0 c rest line d delim prev
  local -a pending=()
  local heredoc_re="^[<][<]-?[[:space:]]*[\"']?([A-Za-z_][A-Za-z0-9_]*)[\"']?"
  while ((I < LEN)); do
    c="${S:I:1}"
    case "$c" in
      "\\")
        OUT+="_"
        I=$((I + 2))
        ;;
      "'")
        I=$((I + 1))
        rest="${S:I}"
        if [[ "$rest" == *"'"* ]]; then
          rest="${rest%%"'"*}"
          I=$((I + ${#rest} + 1))
        else
          I=$LEN
        fi
        OUT+='""'
        ;;
      '"')
        I=$((I + 1))
        while ((I < LEN)); do
          c="${S:I:1}"
          if [ "$c" = "\\" ]; then
            I=$((I + 2))
          elif [ "$c" = '"' ]; then
            I=$((I + 1))
            break
          elif [ "$c" = '$' ] && [ "${S:I+1:1}" = "(" ]; then
            I=$((I + 2))
            OUT+=$'\n'
            scan 1
            OUT+=$'\n'
          else
            I=$((I + 1))
          fi
        done
        OUT+='""'
        ;;
      "#")
        prev=""
        ((${#OUT} > 0)) && prev="${OUT: -1}"
        if [ -z "$prev" ] || [[ "$prev" == [[:space:]\;\&\|\(] ]]; then
          rest="${S:I}"
          line="${rest%%$'\n'*}"
          I=$((I + ${#line}))
        else
          OUT+="#"
          I=$((I + 1))
        fi
        ;;
      "<")
        rest="${S:I}"
        if [[ "$rest" =~ $heredoc_re ]]; then
          pending+=("${BASH_REMATCH[1]}")
          I=$((I + ${#BASH_REMATCH[0]}))
          OUT+=" "
        else
          OUT+="<"
          I=$((I + 1))
        fi
        ;;
      $'\n')
        OUT+=$'\n'
        I=$((I + 1))
        while ((${#pending[@]} > 0)); do
          delim="${pending[0]}"
          pending=("${pending[@]:1}")
          while ((I < LEN)); do
            rest="${S:I}"
            line="${rest%%$'\n'*}"
            I=$((I + ${#line} + 1))
            d="${line#"${line%%[!$'\t']*}"}"
            [ "$d" = "$delim" ] && break
          done
        done
        ;;
      "(")
        p=$((p + 1))
        OUT+=$'\n'
        I=$((I + 1))
        ;;
      ")")
        I=$((I + 1))
        if ((nested == 1 && p == 0)); then
          return 0
        fi
        ((p > 0)) && p=$((p - 1))
        OUT+=$'\n'
        ;;
      *)
        OUT+="$c"
        I=$((I + 1))
        ;;
    esac
  done
}

block() {
  printf '%s\n' "$1"
  exit 1
}

if [[ "$command_text" == *gh/hosts.yml* ]]; then
  block "reading gh/hosts.yml (the gh credential file)"
fi

S="$command_text"
LEN=${#S}
scan 0

# Drop redirections, then split into one simple command per line.
cleaned="$(printf '%s' "$OUT" | sed -E 's/[0-9]*(>>?|<)&?[[:space:]]*[^[:space:]]*//g' | tr ';&|`' '\n')"

while IFS= read -r segment; do
  read -r -a tokens <<<"$segment" || true
  ((${#tokens[@]} > 0)) || continue

  # Skip leading assignments and transparent wrapper words.
  while ((${#tokens[@]} > 0)); do
    t="${tokens[0]}"
    base="${t##*/}"
    if [[ "$t" =~ ^[A-Za-z_][A-Za-z0-9_]*= ]] || [[ "$base" =~ ^(sudo|command|exec|time|nohup|builtin|nice)$ ]]; then
      tokens=("${tokens[@]:1}")
    else
      break
    fi
  done
  ((${#tokens[@]} > 0)) || continue

  cmd="${tokens[0]##*/}"
  args=("${tokens[@]:1}")

  if [ "$cmd" = "env" ]; then
    if ((${#args[@]} == 0)); then
      block "bare env (prints every environment variable, including tokens)"
    fi
    # env with options or assignments: check the command it runs.
    rest=("${args[@]}")
    while ((${#rest[@]} > 0)) && [[ "${rest[0]}" == -* || "${rest[0]}" == *=* ]]; do
      rest=("${rest[@]:1}")
    done
    ((${#rest[@]} > 0)) || continue
    cmd="${rest[0]##*/}"
    args=("${rest[@]:1}")
  fi

  case "$cmd" in
    printenv)
      if ((${#args[@]} == 0)); then
        block "bare printenv (prints every environment variable, including tokens)"
      fi
      ;;
    set)
      for ((k = 0; k < ${#args[@]}; k++)); do
        a="${args[k]}"
        [ "$a" = "--" ] && break
        if [ "$a" = "-o" ] && [ "${args[k + 1]:-}" = "xtrace" ]; then
          block "set -o xtrace (command tracing)"
        fi
        if [[ "$a" =~ ^-[A-Za-z]*x[A-Za-z]*$ ]]; then
          block "set -x (command tracing)"
        fi
      done
      ;;
    bash | sh | zsh | dash | ksh)
      for ((k = 0; k < ${#args[@]}; k++)); do
        a="${args[k]}"
        [ "$a" = "--" ] && break
        if [ "$a" = "-o" ]; then
          [ "${args[k + 1]:-}" = "xtrace" ] && block "$cmd -o xtrace (command tracing)"
          k=$((k + 1))
          continue
        fi
        if [[ "$a" =~ ^-[A-Za-z]*x[A-Za-z]*$ ]]; then
          block "$cmd -x (command tracing)"
        fi
        [[ "$a" == -* ]] || break
      done
      ;;
    gh)
      if [ "${args[0]:-}" = "auth" ]; then
        if [ "${args[1]:-}" = "token" ]; then
          block "gh auth token (prints the GitHub token)"
        fi
        if [ "${args[1]:-}" = "status" ]; then
          for a in "${args[@]:2}"; do
            if [ "$a" = "--show-token" ] || [[ "$a" =~ ^-[A-Za-z]*t[A-Za-z]*$ ]]; then
              block "gh auth status --show-token (prints the GitHub token)"
            fi
          done
        fi
      fi
      ;;
  esac
done <<<"$cleaned"

exit 0
