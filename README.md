# WorkTree (wt) CLI

A modern, fast CLI tool in Go for managing Git worktrees with automatic setup, file copying, post-create commands, and native Docker Compose stack management.

## Features

- **Git Worktree Management**: Create, list, remove, and clean Git worktrees
- **Automatic File Copying**: Copy files matching patterns (e.g., `node_modules`) to new worktrees
- **Docker Compose Integration**: Manage Docker stacks with isolated or linked configurations
- **Post-Create Hooks**: Run commands after worktree creation
- **Orphaned Worktree Cleanup**: Automatically detect and clean worktrees whose remote branches are gone
- **Shortcut Syntax**: `wt <branch>` creates a worktree (no need to type `create`)
- **Smart Navigation**: If a worktree already exists, automatically navigates to it and opens your editor

## Installation

### Prerequisites

- Go 1.21 or later
- Git
  
### Build from Source

```bash
# Clone the repository
git clone https://github.com/jasperhino/wt.git
cd wt

# Build
make build

# Install
make install
```

Or install directly:

```bash
cd wt && go install ./cmd/wt
```

## Quick Start

1. **Create a configuration file** `.wt.toml` in your repository root:

```bash
cp .wt.toml.example .wt.toml
# Edit .wt.toml to match your project
```

2. **Create or navigate to a worktree**:

```bash
wt feature-branch
# or explicitly:
wt create feature-branch

# If the worktree already exists, wt will automatically navigate to it
# and open your editor (if configured)
```

3. **List worktrees**:

```bash
wt list
```

4. **Remove a worktree**:

```bash
wt remove feature-branch
```

5. **Clean orphaned worktrees**:

```bash
wt clean
```

6. **Get worktree path** (useful for shell integration):

```bash
cd $(wt cd feature-branch)
```

7. **Install shell completions**:

```bash
wt completion
# Automatically detects your shell (bash, fish, or zsh) and installs completions
# Or specify manually: wt completion bash
```

8. **Install shell wrapper** (for automatic navigation):

```bash
# Fish shell: Copy wt.fish.example to ~/.config/fish/functions/wt.fish
# Edit the file to set the correct path to your wt binary
cp wt.fish.example ~/.config/fish/functions/wt.fish
```

The wrapper enables automatic navigation to existing worktrees and opens your configured editor.

## Configuration

See `.wt.toml.example` for a complete configuration example. Key sections:

### Basic Configuration

- `source_branch`: Branch to create new branches from
- `worktree_path_template`: Template for worktree paths (supports `$PROJECT_NAME`, `$BRANCH_NAME`, `$REPO_ROOT`)
- `copy_files`: Patterns for files to copy to new worktrees
- `post_create`: Commands to run after worktree creation
- `open_editor`: Command to open editor (runs in background)

### Docker Configuration

The tool supports three stack modes:

1. **Isolated**: Full stack with independent data (clones volumes from main)
2. **Frontend Only**: Frontend in worktree, backend from main stack
3. **Backend Only**: Backend in worktree, shared database

Configure stacks in `[docker.stacks.*]` sections.

## Commands

### `wt create <branch>` or `wt <branch>`

Create a new worktree for a branch.

**Flags:**
- `--stack, -s`: Docker stack mode (default: `isolated`)

**Example:**
```bash
wt feature-branch --stack frontend_only
```

### `wt list`

List all worktrees for the current repository.

### `wt remove <branch>`

Remove a worktree and optionally delete the branch.

**Flags:**
- `--force, -f`: Skip confirmation prompt

**Example:**
```bash
wt remove feature-branch --force
```

### `wt clean`

Clean orphaned worktrees (whose remote tracking branches are gone).

**Flags:**
- `--force, -f`: Skip confirmation prompt

**Example:**
```bash
wt clean --force
```

### `wt cd <branch>`

Print the path to a worktree (useful for shell integration).

**Example:**
```bash
cd $(wt cd feature-branch)
```

### `wt completion [bash|fish|zsh]`

Install shell completions for bash, fish, or zsh. Automatically detects your shell and installs completions to the appropriate location.

**Example:**
```bash
# Auto-detect and install
wt completion

# Manually specify shell
wt completion bash
wt completion fish
wt completion zsh
```

**Note:** After installation, restart your shell or source your shell configuration file (`~/.bashrc` for bash, `~/.zshrc` for zsh). Fish completions are automatically loaded.

### Shell Wrapper for Navigation

To enable automatic navigation when a worktree already exists, install the shell wrapper:

**Fish:**
```bash
# Copy the example wrapper
cp wt.fish.example ~/.config/fish/functions/wt.fish
# Edit the file to set the correct path to your wt binary
```

The wrapper automatically changes directory to existing worktrees and opens your configured editor.

## Docker Compose Integration

### Isolated Stack

Creates a full independent stack with cloned volumes:

```toml
[docker.stacks.isolated]
description = "Full stack, independent data"
include = ["*"]
copy_volumes = ["db_data"]
auto_ports = true
```

### Partial Stacks

Link to services running in the main worktree:

```toml
[docker.stacks.frontend_only]
description = "Frontend in worktree, Backend from Main"
include = ["frontend"]
link_to_main = ["backend", "database"]
```

The tool automatically:
- Finds free ports for services in the worktree
- Injects main stack ports as environment variables
- Generates `docker-compose.override.yml` in the worktree

## Important Notes

⚠️ **Docker Compose Strategy**: The tool generates `docker-compose.override.yml` in worktrees to manage port mapping and volume cloning. This requires the Docker CLI to be available and authenticated.

⚠️ **Volume Cloning**: For "isolated" stacks, volumes are cloned from the main stack. This can be slow for large databases.

⚠️ **Clean Command**: The `clean` command will delete worktrees whose remote tracking branches are gone. This is destructive.

## Development

### Project Structure

```
wt/
├── cmd/
│   └── wt/
│       └── main.go              # Entry point
├── internal/
│   ├── config/
│   │   └── config.go            # TOML config parsing
│   ├── git/
│   │   └── worktree.go          # Git worktree operations
│   ├── docker/                  # Docker operations
│   │   ├── client.go
│   │   ├── ports.go
│   │   ├── volumes.go
│   │   └── compose.go
│   ├── files/
│   │   └── copy.go              # File copying
│   ├── commands/
│   │   ├── root.go
│   │   ├── create.go
│   │   ├── list.go
│   │   ├── remove.go
│   │   ├── clean.go
│   │   └── cd.go
│   └── utils/
│       ├── path.go
│       └── template.go
├── go.mod
├── .wt.toml.example
└── Makefile
```

### Running Tests

```bash
make test
```

### Building

```bash
make build
```

## License

[Your License Here]

## Contributing

[Contributing Guidelines Here]

