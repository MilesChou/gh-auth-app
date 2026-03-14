# gh-auth-app

A CLI tool that lets AI agents propose GitHub operations, with human confirmation via Telegram before execution.

## Why

AI agents can automate GitHub workflows, but some operations (merging PRs, creating repos, adding collaborators) need a human in the loop. This tool solves two problems:

1. **Fine-grained permissions** — Uses GitHub App authentication instead of OAuth, so access can be scoped to specific repositories and permissions.
2. **No server required** — Uses Telegram inline buttons for confirmation instead of a local HTTP server, so it works anywhere without port forwarding.

## How It Works

```
Agent proposes operation
        │
        ▼
 Send Telegram message
 with Confirm / Cancel
        │
        ▼
  User taps button ──► Cancel ──► Abort
        │
     Confirm
        │
        ▼
 GitHub App auth (JWT → installation token)
        │
        ▼
   Execute via GitHub API
        │
        ▼
   Return result (JSON or human-readable)
```

## Installation

```bash
go install github.com/MilesChou/gh-auth-app@latest
```

Or build from source:

```bash
git clone https://github.com/MilesChou/gh-auth-app.git
cd gh-auth-app
go build -o gh-auth-app .
```

## Prerequisites

1. **Create a GitHub App** with the permissions you need (e.g., `contents: write`, `pull_requests: write`, `administration: write`, `members: write`)
2. **Install the App** on your account or organization (note the Installation ID)
3. **Download the private key** (PEM file) from the App settings
4. **Create a Telegram Bot** via [@BotFather](https://t.me/BotFather) and get the bot token
5. **Get your Telegram Chat ID** (send a message to [@userinfobot](https://t.me/userinfobot))

## Configuration

Copy the example config and fill in your values:

```bash
cp config.yaml.example config.yaml
```

```yaml
github:
  app_id: 12345
  private_key_path: ~/.config/gh-auth-app/private-key.pem
  installation_id: 67890

  # Optional: scope token to specific repos (max 500)
  repositories:
    - my-repo

  # Optional: reduce token permissions
  permissions:
    contents: write
    pull_requests: write

telegram:
  bot_token: ${TELEGRAM_BOT_TOKEN}  # supports environment variable expansion
  chat_id: 150208596

confirmation:
  timeout_seconds: 60  # how long to wait for confirmation
```

### Token Scoping

By default, the installation token gets access to all repositories and permissions the App is installed with. You can restrict this:

- **`repositories`** — Only allow access to listed repos (up to 500)
- **`permissions`** — Only grant specified permissions (e.g., `contents: read` instead of `write`)

This follows the [principle of least privilege](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app/authenticating-as-a-github-app-installation#using-an-installation-access-token).

## Usage

### Create a repository

```bash
gh-auth-app create-repo --name my-repo --visibility public --description "My new repo"

# Under an organization
gh-auth-app create-repo --name my-repo --org myorg --visibility private
```

### Merge a pull request

```bash
gh-auth-app merge-pr --repo owner/repo --pr 42 --method squash
```

### Create a tag

```bash
# Tag the HEAD of the default branch
gh-auth-app create-tag --repo owner/repo --tag v1.0.0 --message "Release v1.0.0"

# Tag a specific commit
gh-auth-app create-tag --repo owner/repo --tag v1.0.0 --sha abc1234
```

### Add a collaborator

```bash
gh-auth-app add-collaborator --repo owner/repo --user someone --permission push
```

### Global flags

| Flag | Description |
|------|-------------|
| `--config` | Config file path (default: `config.yaml`) |
| `--json` | Output machine-readable NDJSON events |
| `--auto-approve` | Skip Telegram confirmation (for testing) |

## JSON Output

Use `--json` for machine-readable output, useful for AI agent integration:

```bash
gh-auth-app create-repo --name my-repo --json
```

```json
{"event":"pending","action":"create-repo","params":{"name":"my-repo","visibility":"private"},"message":"Waiting for Telegram confirmation..."}
{"event":"confirmed","action":"create-repo","message":"Confirmed by miles"}
{"event":"success","action":"create-repo","result":"myorg/my-repo","message":"myorg/my-repo"}
```

Event types: `pending`, `confirmed`, `success`, `cancelled`, `timeout`, `error`.

## License

MIT
