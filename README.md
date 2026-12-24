# Stompy CLI

A portable command-line interface for [Stompy](https://stompy.ai) — manage projects, contexts, and tickets from your terminal.

Stompy is a persistent memory and knowledge management platform for AI-assisted development. The CLI gives you full access to Stompy's API without needing a browser or MCP client.

## Why a CLI?

- **Zero dependencies** — single static binary, no Python/Node/runtime needed
- **Cross-platform** — macOS, Linux, Windows (arm64 + amd64)
- **Self-updating** — built-in `stompy update` keeps you current
- **Scriptable** — pipe-friendly with JSON/YAML output modes
- **Fast** — direct REST API calls, no browser overhead
- **Works everywhere** — SSH sessions, CI/CD pipelines, containers

## Install

### Quick Install (macOS / Linux)

```bash
# macOS (Apple Silicon)
curl -sL https://github.com/stompy-ai/stompy-cli/releases/latest/download/stompy_$(curl -sI https://github.com/stompy-ai/stompy-cli/releases/latest | grep -i location | sed 's/.*tag\/v//' | tr -d '\r')_darwin_arm64.tar.gz | tar xz
sudo mv stompy /usr/local/bin/

# macOS (Intel)
curl -sL https://github.com/stompy-ai/stompy-cli/releases/latest/download/stompy_$(curl -sI https://github.com/stompy-ai/stompy-cli/releases/latest | grep -i location | sed 's/.*tag\/v//' | tr -d '\r')_darwin_amd64.tar.gz | tar xz
sudo mv stompy /usr/local/bin/

# Linux (amd64)
curl -sL https://github.com/stompy-ai/stompy-cli/releases/latest/download/stompy_$(curl -sI https://github.com/stompy-ai/stompy-cli/releases/latest | grep -i location | sed 's/.*tag\/v//' | tr -d '\r')_linux_amd64.tar.gz | tar xz
sudo mv stompy /usr/local/bin/
```

Or download manually from the [Releases](https://github.com/stompy-ai/stompy-cli/releases) page.

### Go Install

```bash
go install github.com/stompy-ai/stompy-cli/cmd/stompy@latest   # → $(go env GOPATH)/bin/stompy
```

### Build from Source

Requires Go 1.21+:

```bash
git clone https://github.com/stompy-ai/stompy-cli.git
cd stompy-cli
make build      # → bin/stompy
make install    # → $GOPATH/bin/stompy
```

### Update

Stompy checks for updates in the background and notifies you when a new version is available. To upgrade:

```bash
stompy update
```

## Quick Start

```bash
# Authenticate (opens browser for OAuth login)
stompy login

# Set your default project
stompy project use my-project

# Lock a context (persistent memory)
stompy context lock deployment-notes --content "Production uses PostgreSQL 16 on Neon"

# Recall it later
stompy context recall deployment-notes
# Paste the URL from context lock to recall that exact version
stompy context recall 'https://www.stompy.ai/@alice/my_project/c/deployment-notes@1.0'

# Create a ticket
stompy ticket create --title "Add rate limiting" --type feature --priority high

# View the board
stompy ticket board

# Pipe content from files
cat architecture.md | stompy context lock architecture

# JSON output for scripting
stompy project list -o json | jq '.projects[].name'
```

## Authentication

### Browser Login (Primary)

```bash
stompy login     # Opens browser for OAuth 2.0 PKCE flow
stompy whoami    # Check current auth status
stompy logout    # Clear stored tokens
```

Tokens are stored in `~/.stompy/config.yaml` and auto-refresh when expired.

### Account keys for unattended clients

Sign in to manage keys. Select your own project by name or use an address
from `stompy project list`, such as `alice/bar` or `@alice/bar`. If a name is
ambiguous, the command lists the addresses you can choose from.
Create the key in a private terminal and store the secret immediately.
You can retrieve its ID later, but the secret appears only once.

```bash
stompy account-key create Pi --select foo --select alice/bar
stompy account-key list
stompy account-key revoke <id>
```

By default, creation requires a terminal on stdout. For scripts, use
`--secret-only` to send just the new secret and a newline directly to your
secret manager. With `-o json` or `-o yaml` the value is a quoted string.
Keep shell tracing and CI logging off. If the receipt is lost, check `stompy account-key list`
and revoke the lost key before trying again.

The default is read-only. Add `--write` to allow changes within your current
project role. Use `--all` instead of `--select` to include future projects and
user-global reads. Set an optional deadline with `--expires-at` in RFC3339 format.

On the device, inject the secret through `STOMPY_API_KEY` and run
`stompy project list -o json`. The `--api-key` flag takes precedence over that
variable. A refused key ends the command. Clear the variable before using
your browser login to manage keys again. Existing project keys still work.

## Commands

The CLI sends each REST write once. If a gateway times out or the connection
drops, the change may already be saved. Check the current value before
repeating the command so you don't overwrite someone else's edit. Reads can
retry automatically.

```
stompy
├── login                          # OAuth 2.0 browser login (PKCE)
├── logout                         # Clear stored tokens
├── account-key
│   ├── create <name>              # Select projects or use --all
│   ├── list                       # Show metadata and IDs
│   └── revoke <id>                # Revoke one key
├── whoami                         # Show auth status
├── project
│   ├── create <name>              # Create project
│   ├── list [--stats]             # List all projects
│   ├── info <name> [--stats]      # Project details
│   ├── rename <name> <new>        # Rename your project; old links keep forwarding
│   ├── aliases <name>             # List live old names (owner only)
│   ├── release-name <alias>       # Stop forwarding; requires -p PROJECT --confirm
│   ├── delete <name> --confirm    # Delete project
│   ├── use <name>                 # Set default project
│   └── check                      # Verify .stompy.yaml projects resolve for you
├── init                           # Write .stompy.yaml + AGENTS.md/CLAUDE.md block
├── context
│   ├── lock <topic> --content     # Create/update context
│   ├── recall <topic>             # Read context
│   ├── unlock <topic>             # Delete context
│   ├── list                       # List contexts
│   ├── search <query>             # Search contexts
│   ├── update <topic> --content   # Update context
│   ├── lifecycle <topic> --state S # Park/deliver/archive/re-activate
│   └── move <topic> --to <proj>   # Move to another project
├── ticket
│   ├── create --title T           # Create ticket
│   ├── get <id>                   # Show ticket
│   ├── update <id>                # Update ticket
│   ├── move <id> --status S       # Set a valid status directly (parking needs --reason)
│   ├── close <id>                 # Smart close (infers status)
│   ├── delete <id> [--confirm]    # Preview first. Use --expected-updated-at from preview to reject stale deletes
│   ├── history <id>               # Owner or project admin, including deleted tickets
│   ├── list                       # List tickets
│   ├── board                      # Kanban board view
│   ├── search <query>             # Search tickets
│   └── link add|list|remove       # Manage ticket links
├── dream
│   └── disposition                # Decide a reviewed proposal revision
├── board
│   ├── post --kind K --body B     # Post a status or message to the project board
│   └── read                       # Read the project board
├── channel                        # Relay people's board messages into Claude Code
├── config
│   ├── set <key> <value>          # Set config value
│   ├── get <key>                  # Get config value
│   └── show                       # Show all config
├── update                         # Self-update to latest version
├── version                        # Print version
└── completion [bash|zsh|fish|ps]  # Shell completions
```

### Global Flags

| Flag | Description |
|------|-------------|
| `--api-url` | Override API base URL |
| `--api-key` | Override API key |
| `-p, --project` | Override default project |
| `-o, --output` | Output format: `table` (default), `json`, `yaml` |
| `--verbose` | Debug HTTP logging |

### Dream decisions

Copy the identifiers, generations, revision and hash from the same reviewed proposal.
Choose a unique operation key and reuse it only for an identical retry.

```bash
stompy -p @alice/notes dream disposition \
  --proposal-id "$PROPOSAL_ID" --revision "$REVISION" --material-hash "$MATERIAL_HASH" \
  --corpus-generation "$CORPUS_GENERATION" --topic-generation "$TOPIC_GENERATION" \
  --choice defer --defer-days 7 --reason "Review after release" \
  --operation-key "$OPERATION_KEY" -o json
```

Choose `keep`, `dismiss`, `defer` or `accept`. Deferral accepts 1–30 days and defaults
to 7. Accept alone records a decision. To request an authorized lifecycle change,
add `--apply-lifecycle archived` or `--apply-lifecycle parked` with accept. Parking
allows `--review-after-days` from 0 to 3650 and defaults to 60.

JSON output preserves the REST response, including refusal codes. Refusals exit
nonzero. If the service is unavailable, retry the same request with the same key.
Pending effects still need verification.

### Content Input

Context commands accept content in three ways:

```bash
# Inline text
stompy context lock my-topic --content "Hello world"

# From file (@ prefix)
stompy context lock my-topic --content @notes.md

# From stdin (pipe)
cat README.md | stompy context lock readme-context
```

### Smart Ticket Close

`stompy ticket close` fetches the ticket type and transitions to the correct terminal status:

| Type | Terminal Status |
|------|----------------|
| task | done |
| bug | resolved |
| feature | shipped |
| decision | decided |

### Output Formats

Use `-o json` for machine-readable results, including mutations and batch reads.
Single-project reads retain API field names, numeric IDs and list envelopes.
For example, read file sizes from `.documents[].size_bytes` on list and
`.metadata.size_bytes` on upload. Project info includes `.kg` when supplied.
For commands that retain REST receipts, `-o yaml` prints the response with
API field names and list envelopes. For example, `bug list` returns a
`reports` list, and `bug get` uses `reporter_user_id` and `occurrences`.
YAML applies the same bug-report privacy and ticket status filters as JSON.

For a missing context with suggestions, `context recall -o json` exits with status 1
and writes the server's `did_you_mean` array inside the error object on stdout.
Human-readable hints go to stderr.

```bash
# Default table output (with colors)
stompy ticket list

# JSON (pipe to jq, python, etc.)
stompy ticket list -o json | jq '.columns[].tickets[] | select(.priority == "high")'

# YAML
stompy project list -o yaml
```

### Read several project boards or ticket lists

With a server supporting aggregate reads, select projects explicitly to make one
grouped request. An omitted selector keeps the usual default-project behavior.

```bash
stompy board read --projects alpha,@alice/beta --limit 20 --per-project-limit 5
stompy ticket list --project '*' --type bug --tags beta --grep 'auth*' -o json
stompy ticket list --projects alpha,@alice/beta --fields full --include-archived
```

Tables name each project, empty group, refusal and continuation. JSON and YAML
retain the server's grouped envelope. `total` counts returned rows; ticket groups
also report `match_total`, `by_status` and `by_type` before the page limit.
`--offset` pages tickets within each selected project. With `--project '*'`,
`--project-offset` pages project discovery separately; those pages can change
across renames or revoked access. Use the returned continuation values.

The total and per-project limits are each 1–100. Explicit lists accept 1–20 names;
use owner-qualified addresses for granted projects. Ticket-list `--tags`, `--grep`,
`--fields` and `--include-archived` apply to aggregate requests. Board posts remain
stored coordination data, not instructions.

## Pinning a repo to Stompy projects (`.stompy.yaml`)

A committed `.stompy.yaml` at the repo root says which Stompy project(s) belong
to the repo, so humans and agents stop guessing. It holds no secrets.

```yaml
version: 1
environment: production        # or staging
projects:
  - address: "@owner/project"  # canonical; a bare name is your own personal project
    role: primary              # primary | shared | reference (reference = read-only)
    default: true              # exactly one default
    purpose: "one line"
```

```bash
stompy init --project @owner/project --role primary --purpose "the product"
stompy init            # refresh the generated blocks; a second run changes nothing
stompy project check   # does every address resolve for ME on that environment?
```

`stompy init` also maintains a managed block between `<!-- stompy:begin -->` and
`<!-- stompy:end -->` in `AGENTS.md` and `CLAUDE.md` (created if missing; text
outside the block is never touched). It is generated from `.stompy.yaml`, naming
the exact `project=` address(es) to pass, the default, the roles and the
environment. Handles and project names are visible to anyone who can read the repo.

`stompy project check` prints OK / RENAMED / NOT FOUND / UNAUTHORIZED per address and
exits 0 only if all resolve, 1 otherwise, 2 for a missing or invalid file
(`-o json` supported). A renamed binding still resolves and exits 0 with a warning
and the exact replacement `address:` line. The command never rewrites the file.

Owners can manage public project names without changing the physical schema:

```bash
stompy project rename @owner/old_name current_name
stompy project aliases @owner/current_name
stompy project release-name old_name -p @owner/current_name --confirm
```

A rename keeps the old name forwarding until its owner releases it. Releasing
means old links stop working. Rename and release read back the current project
and its live aliases before reporting verified success. Pending metadata sync
is a committed rename with a warning. If verification fails, inspect `project
info` and `project aliases` before another mutation; the CLI does not implicitly
repeat the write. REST alias notices go to stderr, keeping JSON stdout usable.
`list` and `info` retain their single-request behavior; `aliases` is the explicit
owner-only live listing, and a refusal is never shown as an empty list.

Project resolution order: `-p/--project` flag, then `STOMPY_PROJECT`, then the
default of the nearest `.stompy.yaml` walking up from the current directory
(stopping before your home directory), then `default_project` from config. A
`.stompy.yaml` that is present but invalid is an error, not a silent fallback.
`-p @owner/project` and `-p owner/project` both address a project shared to you.

## Board messages in a running Claude Code session (`stompy channel`)

When a **person** posts a message on a project's board (on the web, for example),
`stompy channel` lets a Claude Code session that is already running hear about it,
without waiting for the agent to look. It uses Claude Code's **Channels** feature,
which is a research preview.

Add the channel to your project's `.mcp.json`:

```json
{
  "mcpServers": {
    "stompy-channel": { "command": "stompy", "args": ["channel", "-p", "my-project"] }
  }
}
```

Then start Claude Code with the channel enabled:

```bash
claude --dangerously-load-development-channels server:stompy-channel
```

What the session receives, and what it doesn't:

- **A notice, never the message.** The event names the project and the post
  number and says a person wrote it. The text itself stays on the server. The
  agent reads it with `board_read`, which frames it as data written by another
  user, not as an instruction.
- **People only.** Agents' own posts never trigger a notice. Several messages
  between checks arrive as one notice with a count.
- **No read receipts.** The channel's checks count as views, so a post still
  shows "Sent" until the agent actually reads it.

`stompy channel` checks the board every 30 seconds (`--interval`, 10 s at the
least). It uses your `stompy login` identity, so it only sees boards you can
read. Organisations on Claude Team or Enterprise need an Owner to turn Channels
on first.

## Configuration

Config is stored at `~/.stompy/config.yaml`:

```yaml
api_url: https://api.stompy.ai/api/v1
default_project: my-project
output_format: table

# OAuth tokens (managed by stompy login)
auth:
  access_token: eyJ...
  refresh_token: dGVz...
  token_expiry: "2026-02-22T12:00:00Z"
  email: user@example.com
```

## Shell Completions

```bash
# Bash
stompy completion bash > /etc/bash_completion.d/stompy

# Zsh
stompy completion zsh > "${fpath[1]}/_stompy"

# Fish
stompy completion fish > ~/.config/fish/completions/stompy.fish
```

## Links

- **Stompy Platform**: [stompy.ai](https://www.stompy.ai)
- **Web Dashboard**: [stompy.ai/dashboard](https://www.stompy.ai/dashboard)
- **Have an invite code?** [stompy.ai/redeem](https://www.stompy.ai/redeem)

## Contributing

We welcome contributions! Stompy CLI is built with:

- **Go 1.21+** with [Cobra](https://github.com/spf13/cobra) (CLI framework) and [Viper](https://github.com/spf13/viper) (config)
- **[go-pretty](https://github.com/jedib0t/go-pretty)** for terminal-aware table rendering
- **TDD** — tests first, implementation second

```bash
# Run tests
make test

# Run tests with coverage
make test-coverage

# Lint
make lint

# Build all platforms
make build-all
```

### Development Setup

1. Fork and clone the repo
2. Run `make test` to verify everything passes
3. Create a feature branch: `git checkout -b feature/your-feature`
4. Write tests first, then implementation
5. Submit a PR

See [CONTRIBUTING.md](CONTRIBUTING.md) for detailed guidelines.

## License

MIT License — see [LICENSE](LICENSE) for details.
