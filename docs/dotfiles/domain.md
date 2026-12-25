# Domain

## Overview

This document defines the dotfile and shell-runtime concepts used by the chezmoi source. The dotfiles support personal and work environments, with conditional rendering driven by the shared [chezmoi data contract][chezmoi-data-contract].

## Key Concepts

### Work Environment

The project implements a two-tier model for separating personal and work configuration.

- **Activation**: Controlled by the `personal.work_env` boolean in chezmoi data. When `false`, all work-related configuration is skipped.
- **Work Name**: A short identifier for the employer (e.g., `sedg`). Used to locate employer-specific files and derive environment variable prefixes.

**Two-tier profile system:**

| Layer | Path | Purpose |
|-------|------|---------|
| Generic work profile | `~/.work/profile` | Cross-employer shared config — sets `WORK_DIR`, `WORK_EXECUTABLES_DIR`, and shell extension paths (`WORK_ZSH_ENV_EXTENSION`, `WORK_ZSH_RC_EXTENSION`) |
| Specific work profile | `~/.work/{work_name}/profile` | Employer-specific config — sourced by the generic profile |

Both profiles export their path variables, so shells started from an already-initialized shell (subshells, tmux panes) still find the shell extensions even though the profiles are not sourced again.

The generic profile delegates to the specific profile. Both layers produce shell extension files (`.zshenv` and `.zshrc` fragments) that are sourced during shell startup. See the [work environment loading process][work-env-loading] for the full loading flow.

**File structure in chezmoi source:**

```
private_dot_work/
├── profile.tmpl              # Generic work profile (sets vars, sources specific profile)
├── zsh/
│   ├── dot_zshenv.tmpl       # Generic work zshenv extension
│   └── dot_zshrc.tmpl        # Generic work zshrc extension
└── private_{work_name}/
    ├── profile               # Employer-specific profile
    ├── agents/shell/         # Employer-specific agent launchers, sourced by the zshrc extension
    └── zsh/
        ├── dot_zshenv.tmpl   # Employer-specific zshenv extension
        └── dot_zshrc.tmpl    # Employer-specific zshrc extension
```

**Employer-specific nono profiles:** Employer profiles live with the personal profiles in `~/.config/nono/profiles/`, named `work-{work_name}-*`. A `.chezmoiignore` block per employer skips them unless `personal.work_env` is true and `personal.work_name` matches. Each employer project has its own profile and launcher. Project profiles extend `work-{work_name}-common`, an agent-neutral profile that holds the employer's shared access (domains, credentials, tool config), plus the personal profiles they need. The launchers live in `~/.work/{work_name}/agents/shell/` and call the shared wrapper helpers from `~/.agents/shell/` with these profile names.

### Agent Git Signing

OpenCode, Claude Code, and Codex launched through the shared nono helpers use `~/.config/git/agent.gitconfig`. The [agent Git template][agent-git-template] includes the common Git configuration, selects SSH signing with `~/.ssh/id_ed25519.pub`, and sets `core.sshCommand` to `~/.local/bin/nono-git-ssh` for Git SSH transport.

Signing method and Git identity are separate. The [common Git template][common-git-template] sets the shared name, personal email, and `user.useConfigOnly=true`. On work machines, conditional includes override the personal email with the work identity for configured GitLab and Azure DevOps repository URLs. These rules examine every remote, not only `origin`.

Unmatched repositories, including repositories without remotes, use the personal email. Existing repository-local settings and environment overrides still take precedence. URL spelling and SSH aliases affect matching. Identity here means Git authorship metadata, not signing or repository authentication. The conditional includes require Git 2.36 or later and must not define remote URLs.

The shared `_nono_agent_run` helper sets `GIT_CONFIG_GLOBAL`, attempts to preload the key into the host `ssh-agent`, and grants access to its socket. Sandboxed agents read public metadata, not private key files. Preloading is best-effort and does not guarantee that signing will succeed. Manual Git sessions use the GPG configuration in `~/.gitconfig`.

See the [agent commit signing process][agent-commit-signing] for host setup, sandbox access, and verification.

### Git Output Fallbacks

The [common Git template][common-git-template] uses optional tools for diff output but does not require them. The pager runs output through diff-so-fancy when it is installed and passes it through unchanged otherwise, then shows it in `less`. The external diff points to the managed [`~/.local/bin/git-external-diff`][git-external-diff] helper, which uses difftastic (`difft`) when it is installed and prints a standard unified diff otherwise. Git commands that show diffs therefore work on a machine where these tools are not installed yet.

### Agent Sandbox Features

An agent sandbox feature is extra access that `_nono_agent_run` adds at launch for selected profiles only, when the access cannot be expressed as a static nono profile grant. Each agent shell file declares its features at the top of the file with `_nono_agent_enable <profile> <feature>`. The shared launcher holds no profile names; it checks `_nono_agent_has_feature` for the profile being launched.

Agents start through two paths: shell launcher functions such as `claude-chezmoi`, and `~/.local/bin/nono-agent-acp`, which editors such as Zed run with a profile name. `nono-agent-acp` sources the agent shell files but calls the internal launch helpers directly, so features must be declared at file level, keyed by profile, and not inside launcher functions.

The `docker` feature grants trusted Docker engine sockets and a Docker client config without registry logins. See the [agent Docker access process][agent-docker-access].

### Homebrew PATH Placement

Homebrew PATH placement decides which command wins when Homebrew and the operating system provide one with the same name. The rules are the same on macOS and Linux.

In interactive shells, the `system.brew_path_position` setting controls the placement:

| Value | Homebrew's place in PATH | Same-name command |
|-------|--------------------------|-------------------|
| `first` (default) | Ahead of the system directories | Homebrew wins |
| `last` | At the end | The system wins |

With either value, commands in `~/.local/bin` and `~/bin` win over both Homebrew and system commands.

In non-interactive shells, the setting has no direct effect:

- **Clean PATH**: Homebrew commands are available, but system commands with the same name win.
- **PATH inherited from an interactive shell**: Homebrew keeps the place it has there.

See the [shell startup process][shell-startup] for how PATH is built, and the [chezmoi data contract][chezmoi-data-contract-position] for how to change the setting.

## Domain Rules

- **Work environment is all-or-nothing at the profile level**: If `work_env` is true, the entire generic profile is sourced. Individual work features cannot be toggled independently.
- **Docker access is opt-in and bypasses the sandbox boundary**: The Docker socket gives full control of an engine that runs outside the sandbox and can mount nono-denied host folders into containers. Only profiles that need Docker get the `docker` feature. On Linux this opt-in is untested and may not be enforced; see the [agent Docker access process][agent-docker-access].
- **Agents never read `~/.docker`**: Its `config.json` can hold registry logins, proxy credentials, and HTTP headers, and its credential helpers can read the keychain. Sandboxed agents use the separate agent Docker config instead.
- **Docker sockets are not listed in nono profiles**: A profile `unix_socket` entry grants whatever socket exists at that path at launch. Socket grants come from the shared launcher, which checks the runtime and socket ownership first.
- **Normal dotfile templates consume shared configuration**: They read the values defined by the [chezmoi data contract][chezmoi-data-contract] and do not write the chezmoi config. The repository-root config template is a separate init-time template that preserves existing template data when chezmoi regenerates its config.

## Glossary

| Term | Definition |
|------|-----------|
| Agent sandbox feature | Per-profile launch-time access, such as `docker`, declared with `_nono_agent_enable` in an agent shell file |
| Generic work profile | Shared work configuration at `~/.work/profile`, loaded for any employer |
| Homebrew PATH placement | Where Homebrew's directories sit in PATH, which decides whether Homebrew or system commands win |
| Specific work profile | Employer-specific configuration at `~/.work/{work_name}/profile` |
| Work environment | The conditionally rendered and loaded work-specific dotfile configuration |
| Work name | Short employer identifier (e.g., `sedg`) used in paths and environment variable prefixes |

[shell-startup]: processes/shell-startup.md
[work-env-loading]: processes/work-environment-loading.md
[chezmoi-data-contract]: ../contracts/chezmoi-data.md
[chezmoi-data-contract-position]: ../contracts/chezmoi-data.md#homebrew-path-position
[agent-git-template]: ../../private_dot_config/git/agent.gitconfig.tmpl
[common-git-template]: ../../private_dot_config/git/common.gitconfig.tmpl
[agent-commit-signing]: processes/agent-commit-signing.md
[git-external-diff]: ../../private_dot_local/bin/executable_git-external-diff
[agent-docker-access]: processes/agent-docker-access.md
