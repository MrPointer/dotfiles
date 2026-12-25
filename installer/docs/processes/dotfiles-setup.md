# Dotfiles Setup

## Overview

Installs chezmoi, produces the shared [chezmoi data contract][chezmoi-data-contract] from collected input, clones the dotfiles repository, and applies the dotfiles to the home directory. With `--prepare-only`, it stops after writing the config file and does not clone or apply. This is the main handoff from installer orchestration to template rendering in the [installation process][installation].

## Trigger

Called during the [installation process][installation] after shell and GPG setup are complete.

## Actors

- **Chezmoi manager**: Orchestrates installation, data initialization, and application
- **Package manager**: Installs chezmoi (primary method)
- **HTTP client**: Downloads the chezmoi install script (fallback method)
- **Chezmoi binary**: Clones the repo and applies dotfiles
- **Git**: Used by chezmoi under the hood for repository cloning

## Diagram

```mermaid
flowchart TD
    subgraph install ["Install Chezmoi"]
        A{Already<br>installed?}
        A -- Yes --> B([Skip])
        A -- No --> C[Install via package manager]
        C --> D{Succeeded?}
        D -- Yes --> B
        D -- No --> E[Download get.chezmoi.io script]
        E --> F["Run: sh script -b ~/.local/bin"]
        F --> B
    end

    subgraph init ["Initialize Data"]
        G[Build DotfilesData struct] --> H[Create ~/.config/chezmoi/]
        H --> I[Write chezmoi.toml]
    end

    subgraph apply ["Apply Dotfiles"]
        J["Remove existing clone dir"] --> K["chezmoi init --apply MrPointer"]
        K --> L([Dotfiles applied])
    end

    B --> G
    I --> PO{--prepare-only?}
    PO -- Yes --> PX([Prepared, not applied])
    PO -- No --> J

    style B fill:#36a,stroke:#248,color:#fff
    style L fill:#2d6,stroke:#183,color:#fff
    style PX fill:#2d6,stroke:#183,color:#fff
```

## Flow

### Step 1: Install Chezmoi

1. **Check if installed** — Ask the package manager if chezmoi is already present
2. **Try package manager** — Install `chezmoi` with version constraint `>= 2.60.0`
3. **Fallback to manual install** — If the package manager fails, download the install script from `get.chezmoi.io` and run `sh script -b ~/.local/bin`

### Step 2: Initialize Data

4. **Build data struct** — Assemble `DotfilesData` from all collected input:

   | Field | Source |
   |-------|--------|
   | `Email`, `FirstName`, `LastName` | Hardcoded (personal info) |
   | `Shell` | `--shell` flag (default: `zsh`) |
   | `BrewPathPosition` | `--brew-path-position` flag (`first` or `last`, default: `first`) |
   | `GpgSigningKey` | Selected/created during [GPG setup][gpg-setup] |
   | `WorkEnv`, `WorkName`, `WorkEmail` | `--work-env`, `--work-name`, `--work-email` flags |
   | `GenericWorkProfile` | Computed: `~/.work/profile` (if work env) |
   | `SpecificWorkProfile` | Computed: `~/.work/{work_name}/profile` (if work env) |

5. **Create config directory** — Ensure `~/.config/chezmoi/` exists
6. **Write config file** — Map the data struct to the [chezmoi data contract][chezmoi-data-contract] and write `~/.config/chezmoi/chezmoi.toml`. The contract owns the exact keys, presence rules, consumers, and known producer-consumer drift.

### Step 3: Apply Dotfiles

When the installer runs with `--prepare-only`, setup stops after Step 2 (the config file is written) and this step does not run. The chezmoi source is not cloned and no dotfiles are applied.

7. **Remove existing clone** — Delete `~/.local/share/chezmoi` unconditionally (ensures a fresh clone)
8. **Run chezmoi** — Execute `chezmoi init --apply MrPointer` with flags:
   - `--source ~/.local/share/chezmoi`
   - `--config ~/.config/chezmoi/chezmoi.toml`
   - `--ssh` (if `--git-clone-protocol=ssh`)
   - `--branch {branch}` (if `--git-branch` specified)

   Chezmoi clones the dotfiles repo from GitHub, reads the config file for template data, renders all templates, and copies managed files to `$HOME`.

Result: All dotfiles are applied — shell configs, git config, work profiles, SSH config, and everything else managed by chezmoi.

### Failure Scenarios

#### Both installation methods fail

- **Trigger**: Package manager can't install chezmoi AND the `get.chezmoi.io` download/execution fails
- **At step**: 1-3
- **Handling**: Error propagated, installer exits
- **User impact**: Must install chezmoi manually

#### Config directory creation fails

- **Trigger**: Filesystem permission issue
- **At step**: 5
- **Handling**: Error propagated, installer exits
- **User impact**: Must create `~/.config/chezmoi/` manually and re-run

#### Config file write fails

- **Trigger**: Filesystem error or viper serialization issue
- **At step**: 6
- **Handling**: Error propagated, installer exits
- **User impact**: Must create the chezmoi config manually

#### Clone directory removal fails

- **Trigger**: Filesystem permission issue or locked files
- **At step**: 7
- **Handling**: Error propagated, installer exits
- **User impact**: Must remove `~/.local/share/chezmoi` manually and re-run

#### `chezmoi init --apply` fails

- **Trigger**: Git clone fails (network, auth), template rendering error (missing data key), or file permission issue during apply
- **At step**: 8
- **Handling**: Installer logs chezmoi's stderr and exits
- **User impact**: Must fix the issue (network, template, permissions) and run `chezmoi init --apply` manually

## State Changes

- **Chezmoi binary**: Installed (via package manager or `~/.local/bin/chezmoi`)
- **`~/.config/chezmoi/chezmoi.toml`**: Created with all template data
- **`~/.local/share/chezmoi/`**: Deleted and re-cloned from GitHub (full install only; unchanged with `--prepare-only`)
- **Home directory**: All managed dotfiles applied (shell configs, git config, work profiles, SSH config, etc.) (full install only; nothing applied with `--prepare-only`)

## Dependencies

- Package manager (brew, apt, or dnf) for chezmoi installation
- `get.chezmoi.io` (fallback installer, requires HTTP access)
- Git (used by chezmoi for repository cloning)
- GitHub access (to clone `MrPointer/dotfiles`)
- Network access for both package installation and repo cloning

[installation]: installation.md
[gpg-setup]: gpg-setup.md
[chezmoi-data-contract]: ../../../docs/contracts/chezmoi-data.md
