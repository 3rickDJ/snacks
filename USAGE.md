# edo - Usage Manual

`edo` is a standalone config file manager that tracks and versions **any file on your system** — not just files in your home directory. It embeds git (via [go-git](https://github.com/go-git/go-git)), so no git installation is required.

## Installation

```bash
# Build from source
go build -o edo .

# Or cross-compile for all platforms
make build-all

# Install to PATH
make install
```

### Binaries

After `make build-all`, binaries are in `dist/`:

| Platform       | Binary                     |
|----------------|----------------------------|
| macOS (Intel)  | `edo-darwin-amd64`         |
| macOS (Apple)  | `edo-darwin-arm64`         |
| Linux (x64)    | `edo-linux-amd64`          |
| Linux (ARM)    | `edo-linux-arm64`          |
| Windows (x64)  | `edo-windows-amd64.exe`    |
| Windows (ARM)  | `edo-windows-arm64.exe`    |

## Quick Start

```bash
# 1. Initialize edo (scans for common config files)
edo init

# 2. Track additional files
edo add /etc/nginx/nginx.conf
edo add C:\inetpub\wwwroot\web.config  # Windows

# 3. See what's different
edo status -d

# 4. Save the current state
edo commit -m "feat: initial config snapshot"

# 5. View history
edo log
```

## Commands Reference

### `edo init`

Creates `~/.edo/` directory with embedded git repo. Scans for common config files and auto-tracks any that exist on your system.

```bash
edo init
```

**What it scans for (sane defaults):**
- Shell: `.bashrc`, `.zshrc`, `.zshenv`, `config.fish`
- Git: `.gitconfig`, `.gitignore_global`
- SSH: `.ssh/config`
- Editors: `.vimrc`, `nvim/init.lua`
- Terminal: `.tmux.conf`, `zellij/config.kdl`, `alacritty.toml`, `.wezterm.lua`
- Prompt: `starship.toml`
- Nix: `nix.conf`, `home.nix`, `flake.nix`
- macOS: `karabiner.json`, `aerospace.toml`, `sketchybarrc`, `/etc/hosts`
- Linux: `/etc/hosts`, i3/sway/hyprland configs
- Windows: IIS `web.config`, PowerShell profiles, Windows Terminal settings, `hosts`

### `edo add [-t] <file> [file...]`

Copy files into the edo repository and stage them.

```bash
edo add /etc/nginx/nginx.conf
edo add ~/.config/starship.toml /etc/hosts
edo add -t /etc/app.conf  # Mark as template
```

- `-t, --template`: Mark the file as a template for hydration

### `edo status [-d]`

Show sync status of all tracked files.

```bash
edo status      # Quick status
edo status -d   # With inline diffs
```

**Status indicators:**
- `=` — In sync (file on disk matches edo)
- `M` — Modified (disk differs from tracked version)
- `D` — Deleted from disk
- `?` — Not yet in repo

### `edo diff [file...]`

Show inline colored diff for tracked files.

```bash
edo diff                     # All modified files
edo diff /etc/nginx/nginx.conf  # Specific file
```

### `edo sync`

Re-copy all tracked files from disk into the edo repo and stage them.

```bash
edo sync
edo commit -m "chore: sync latest changes"
```

### `edo commit -m "message"`

Commit staged changes to the embedded git repo.

```bash
edo commit -m "feat: add nginx config"
```

### `edo log [-n N]`

Show commit history.

```bash
edo log       # Full history
edo log -n 5  # Last 5 commits
```

### `edo list` / `edo ls`

List all tracked files.

```bash
edo list
```

### `edo remove <file>` / `edo rm <file>`

Stop tracking a file. Does NOT delete the file from disk.

```bash
edo remove /etc/hosts
```

### `edo restore [--all] <file>`

Overwrite files on disk with the version from the edo repository.

```bash
edo restore /etc/nginx/nginx.conf  # Specific file
edo restore --all                   # All tracked files
```

### `edo remote <url>`

Set git remote origin for push/pull.

```bash
edo remote git@github.com:user/my-configs.git
```

### `edo push` / `edo pull`

Sync with remote repository.

```bash
edo push
edo pull
edo restore --all  # Apply pulled changes to disk
```

### `edo clone <url>`

Clone an existing edo repository (setup on a new machine).

```bash
edo clone git@github.com:user/my-configs.git
edo restore --all  # Apply configs to this machine
```

### `edo version`

Print version and platform info.

```bash
edo version
# edo 0.1.0 (darwin/arm64)
```

## Template Hydration

Templates let you version config files with placeholder variables that get replaced with machine-specific values. Useful for internal IPs, hostnames, and environment-specific settings.

### Workflow

```bash
# 1. Track a file as a template
edo add -t /etc/nginx/sites/myapp.conf

# 2. Create template by specifying replacements
edo template /etc/nginx/sites/myapp.conf \
  "192.168.1.100=AppServerIP" \
  "db.internal.mycompany.com=DBHost" \
  "10.0.0.50=RedisHost"

# 3. Set values for this machine
edo set AppServerIP "10.20.30.40"
edo set DBHost "prod-db.internal.corp"
edo set RedisHost "10.20.30.99"

# 4. Apply — hydrates template and writes to disk
edo apply

# 5. Commit the template
edo commit -m "feat: templatize nginx config"
```

### Template Syntax

Templates use triple-brace delimiters to avoid conflicts with other template systems:

```
server {
    proxy_pass http://{{{ .AppServerIP }}}:8080;
    upstream {{{ .DBHost }}};
}
```

### Managing Values

```bash
edo set Key Value    # Set a value
edo get              # Show all values
edo get Key          # Show specific value
```

## Use Cases

### 1. DevOps: Multi-Server Config Management

Track IIS configs, nginx configs, hosts files across Windows and Linux servers:

```bash
# On the config management machine
edo init
edo add C:\inetpub\wwwroot\web.config
edo add /etc/nginx/nginx.conf
edo add /etc/hosts
edo remote git@github.com:team/server-configs.git
edo commit -m "feat: baseline server configs"
edo push

# On a new server
edo clone git@github.com:team/server-configs.git
edo set InternalIP "10.0.5.20"
edo apply
```

### 2. Developer Dotfiles

Track your development environment configs:

```bash
edo init  # Auto-detects .zshrc, nvim, tmux, starship, etc.
edo add ~/.config/ghostty/config
edo commit -m "feat: initial dotfiles"
edo remote git@github.com:user/dotfiles.git
edo push

# New machine
edo clone git@github.com:user/dotfiles.git
edo restore --all
```

### 3. VPN/Internal Network Configs

Template files with internal IPs that change per environment:

```bash
edo add -t /etc/app/database.yml
edo template /etc/app/database.yml \
  "10.0.1.50=PrimaryDB" \
  "10.0.1.51=ReplicaDB" \
  "redis.internal=CacheHost"

# Staging
edo set PrimaryDB "staging-db.internal"
edo set ReplicaDB "staging-replica.internal"
edo set CacheHost "staging-cache.internal"
edo apply

# Production
edo set PrimaryDB "prod-db.internal"
edo set ReplicaDB "prod-replica.internal"
edo set CacheHost "prod-cache.internal"
edo apply
```

### 4. Windows + Linux Hybrid Environments

Track configs across both platforms in a single repo:

```bash
# Windows machine
edo add C:\Windows\System32\drivers\etc\hosts
edo add C:\inetpub\wwwroot\web.config
edo add "$HOME\Documents\PowerShell\Microsoft.PowerShell_profile.ps1"

# Linux machine
edo add /etc/nginx/nginx.conf
edo add /etc/hosts
edo add ~/.bashrc

# Both share the same remote
edo remote git@github.com:team/infra-configs.git
```

### 5. Version Tracking and Rollback

```bash
# Make a change
vim /etc/nginx/nginx.conf
edo sync
edo commit -m "feat: add rate limiting"

# Oops, rollback
edo restore /etc/nginx/nginx.conf
# Now the file on disk is back to the previous tracked version

# See history
edo log
```

## Architecture

```
~/.edo/
├── .git/              # Embedded git repository (go-git)
├── config.yaml        # Tracked files list + template values
├── tracked/           # Copies of tracked files (preserving full path)
│   ├── etc/
│   │   ├── hosts
│   │   └── nginx/
│   │       └── nginx.conf
│   └── Users/
│       └── john/
│           └── .zshrc
└── templates/         # Template versions of files
    └── etc/
        └── nginx/
            └── nginx.conf
```

**Key design decisions:**
- Uses `go-git` — pure Go git implementation, zero external dependencies
- File paths encoded as directory structure under `tracked/`
- Windows drive letters: `C:\foo\bar` → `tracked/C/foo/bar`
- Unix paths: `/etc/foo` → `tracked/etc/foo`
- Templates use `{{{ }}}` triple-brace to avoid conflicts with Go/JS/etc templates

## Running Tests

```bash
go test ./... -v
```
