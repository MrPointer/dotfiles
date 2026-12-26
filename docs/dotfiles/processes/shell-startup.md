# Shell Startup

## Overview

Describes how the Zsh shell environment initializes, including PATH setup, Homebrew loading, guarded completion setup, work environment activation, and plugin loading. The startup is split across `.zshenv` (all shells) and `.zshrc` (interactive shells) with an emphasis on keeping non-interactive shell startup fast.

## Trigger

A new Zsh shell session starts — either interactive (terminal) or non-interactive (script execution, IDE subprocess).

## Actors

- **Zsh**: Executes `.zshenv` for all sessions, then `.zshrc` for interactive sessions
- **Chezmoi templates**: Generate the actual shell files from [`dot_zshenv.tmpl`][zshenv-tmpl] and [`dot_zshrc.tmpl`][zshrc-tmpl] using the shared [chezmoi data contract][chezmoi-data-contract]
- **Homebrew**: Provides the `shellenv` command that sets up its PATH entries and environment in interactive shells
- **macOS `path_helper`**: Reorders PATH in login shells, between `.zshenv` and `.zshrc`
- **Sheldon**: Plugin manager that loads Zsh plugins in interactive sessions

## Diagram

```mermaid
flowchart TD
    subgraph zshenv [".zshenv — All Shells"]
        direction TB
        A[Set base PATH] --> B[Set BREW_HOME]
        B --> C[Append existing Homebrew directories]
        C --> E[Append toolchain PATHs]
        E --> E1[Prepend mbx Cargo shim]
        E1 --> F{Linux + mold?}
        F -- Yes --> F1[Set RUSTFLAGS for mold]
        F -- No --> G
        F1 --> G{work_env?}
        G -- Yes --> G1[Load work environment]
        G -- No --> H([.zshenv done])
        G1 --> H
    end

    subgraph zshrc [".zshrc — Interactive Shells"]
        direction TB
        I[p10k instant prompt] --> J[Editor, locale, history]
        J --> K[compinit -C]
        K --> L{Homebrew installed?}
        L -- Yes --> L1[Run brew shellenv]
        L -- No --> L4
        L1 --> L2{brew_path_position?}
        L2 -- first --> L4[Put user-local directories in front]
        L2 -- last --> L3[Move Homebrew to end of PATH]
        L3 --> L4
        L4 --> M[Aliases & tool PATHs]
        M --> O[Cache guarded completions]
        O --> P{work_env?}
        P -- Yes --> P1[Source work RC extension]
        P -- No --> Q
        P1 --> Q[oh-my-zsh plugins]
        Q --> R[sheldon plugins]
        R --> S[p10k theme]
        S --> T[fzf + fzf-tab]
        T --> U{VS Code?}
        U -- Yes --> U1[Load VS Code integration]
        U -- No --> V([Shell ready])
        U1 --> V
    end

    H --> X{macOS login shell?}
    X -- Yes --> X1["path_helper moves system directories to front"]
    X -- No --> Y{Interactive?}
    X1 --> Y
    Y -- Yes --> I
    Y -- No --> Z([Shell ready])

    style H fill:#36a,stroke:#248,color:#fff
    style V fill:#2d6,stroke:#183,color:#fff
    style Z fill:#2d6,stroke:#183,color:#fff
```

## Flow

### `.zshenv` Phase (All Shells)

1. **Set base PATH** — Add `~/.local/bin`, `~/bin`, `/usr/local/bin` with duplicate removal
2. **Set Homebrew location** — Set `BREW_HOME` based on OS:
   - Linux: `/home/linuxbrew/.linuxbrew`
   - macOS: `/opt/homebrew`
3. **Append Homebrew directories** — Add Homebrew's `bin` and `sbin` to the end of PATH, each only if the directory exists. This step does not run `brew`. Appending never reorders directories already in PATH, such as an active Python virtual environment.
4. **Append toolchain PATHs** — Add `~/.cargo/bin`, `~/.bun/bin`, and `~/go/bin` to the end of PATH, each only if the directory exists. Existing commands keep precedence over packages installed there.
5. **Prepend the mbx Cargo shim** — Add mbx's shim directory to the front of PATH if it exists: `~/Library/Application Support/mbx/bin` on macOS, `~/.local/share/mbx/bin` on Linux. The shim is a `cargo` command that runs builds through the mbx build cache, so it must come before `~/.cargo/bin`.
6. **Set up Rust linker** — On Linux with mold available, configure `RUSTFLAGS` to use mold
7. **Load work environment** — If `personal.work_env` is true, see the [work environment loading process][work-env-loading]

### Between the Files (macOS Login Shells)

`/etc/zprofile` runs `path_helper`, which moves the system directories to the front of PATH. Any order set in `.zshenv` is lost here, so the final order is set in `.zshrc`.

### `.zshrc` Phase (Interactive Shells Only)

1. **Powerlevel10k instant prompt** — Load cached prompt for immediate visual feedback
2. **Set editor and locale** — `VISUAL`, `EDITOR`, `LANG`, `LC_ALL`
3. **Configure history** — History file, size, append mode
4. **Set up completions** — Configure fpath, add Homebrew's `share/zsh/site-functions` directory before `compinit`, then run `compinit -C` (cached).
5. **Load and place Homebrew** — If Homebrew is installed, run `brew shellenv`, then apply `system.brew_path_position`. See [Homebrew PATH placement][domain-brew-placement] for what each value means.
   - **`first`**: Keep Homebrew ahead of the system directories, where `brew shellenv` puts it
   - **`last`**: Move Homebrew's `bin` and `sbin` to the end of PATH
6. **Put user-local directories in front** — Move `~/.local/bin` and `~/bin` back to the front of PATH, so user-local defaults such as uv-managed `python`/`python3` symlinks win. This step runs even without Homebrew.
7. **Set up aliases** — Git, neovim, GPG unlock
8. **Add tool PATHs** — Ruby gems and clang-format (conditional on tool availability). Homebrew's separate clang-format directory goes to the front of PATH, whatever the Homebrew position.
9. **Cache completions** — Generate completion files for cargo, poetry, pip, pipx only if missing or older than 7 days. `pipx` completion generation requires both `pipx` and `register-python-argcomplete` to exist before invoking argcomplete.
10. **Source work RC extension** — If `personal.work_env` is true, source `WORK_ZSH_RC_EXTENSION` (see [work environment loading][work-env-loading])
11. **Load oh-my-zsh functions and plugins** — Vendored git functions, key-bindings, git, dotenv plugins
12. **Load sheldon plugins** — If `sheldon` is on PATH, `eval "$(sheldon source)"` loads the plugin set defined in [`plugins.toml`][sheldon-plugins]; otherwise the step is skipped
13. **Load Powerlevel10k theme** — Source `~/.p10k.zsh`
14. **Configure fzf and fzf-tab** — Fuzzy finder integration with completion system
15. **VS Code shell integration** — If running inside VS Code terminal, load VS Code's shell integration script

### Failure Scenarios

#### Homebrew not installed

- **Trigger**: Homebrew's directories and `brew` binary do not exist under `BREW_HOME`
- **At step**: `.zshenv` step 3 and `.zshrc` step 5
- **Handling**: `.zshenv` appends only directories that exist, and `.zshrc` skips `brew shellenv`. The user-local directories still move to the front in `.zshrc` step 6.
- **User impact**: No Homebrew-provided tools on PATH. Everything else works normally.

#### Invalid Homebrew PATH position

- **Trigger**: `system.brew_path_position` is set to a value other than `first` or `last`
- **At step**: Before startup, when chezmoi renders `.zshrc`
- **Handling**: Rendering fails with an error, so chezmoi does not write a new `.zshrc`. A missing value is not an error; it renders as `first`.
- **User impact**: `.zshrc` is not updated until the value is corrected. See [Homebrew PATH position][contract-brew-position] for how to change it.

#### Work profile not readable

- **Trigger**: `work_env` is true but the profile file doesn't exist or isn't readable
- **At step**: `.zshenv` step 7
- **Handling**: The `[[ -r ... ]]` guard skips sourcing. Shell starts without work config.
- **User impact**: Work-specific environment variables and paths won't be set. Run the installer with `--work-env` to regenerate.

#### Optional Python tooling not installed

- **Trigger**: `uv`, `pip`, `poetry`, `pipx`, or `register-python-argcomplete` is not installed
- **At step**: `.zshrc` steps 4 and 9
- **Handling**: Guarded completion setup skips missing tools. Brew-installed uv/uvx completions are available only when Homebrew provides completion files on `fpath` and zsh's completion cache recognizes them.
- **User impact**: Shell startup succeeds. Missing tools simply do not provide completions or commands until the user installs or activates them.

#### Sheldon not installed

- **Trigger**: `sheldon` is not on PATH, for example on a clean home before optional tools are installed
- **At step**: `.zshrc` step 12
- **Handling**: The `$+commands[sheldon]` guard skips plugin loading. The remaining steps still run.
- **User impact**: Shell startup succeeds, but plugins from [`plugins.toml`][sheldon-plugins], including the Powerlevel10k theme, fzf-tab, autosuggestions, and syntax highlighting, are missing until sheldon is installed and a new shell starts.

#### Stale zsh completion cache after Homebrew uv installation

- **Trigger**: `uv` is installed by Homebrew outside the interactive `brew` wrapper path, but `compinit -C` reuses an older `~/.zcompdump`
- **At step**: `.zshrc` step 4
- **Handling**: The Homebrew completion directory remains on `fpath`, but zsh may not immediately discover new `_uv` or `_uvx` completion files until the cache is refreshed
- **User impact**: uv commands work if installed, but uv/uvx completions may appear only after normal completion cache refresh or manual cache invalidation

## State Changes

- **Environment variables**: PATH, BREW_HOME, WORK_ENV_LOADED, and tool-specific vars in all shells; the variables from `brew shellenv` in interactive shells
- **Shell functions**: `brew` wrapper (invalidates completion cache on install/uninstall)
- **Completion system**: `compinit` initialized with cache, fpath populated

## Dependencies

- Chezmoi must have applied the dotfiles (`.zshenv` and `.zshrc` are generated from templates)
- The [chezmoi data contract][chezmoi-data-contract] must be populated for installer-owned values; templates also reference chezmoi's built-in `.chezmoi.*` data

[zshenv-tmpl]: ../../../dot_zshenv.tmpl
[zshrc-tmpl]: ../../../dot_zshrc.tmpl
[sheldon-plugins]: ../../../private_dot_config/sheldon/plugins.toml
[chezmoi-data-contract]: ../../contracts/chezmoi-data.md
[contract-brew-position]: ../../contracts/chezmoi-data.md#homebrew-path-position
[domain-brew-placement]: ../domain.md#homebrew-path-placement
[work-env-loading]: work-environment-loading.md
