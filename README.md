# gitpal

An AI-powered git workflow CLI built in Go. Keeps your branches clean and your PRs well-documented.

## Features

| Command | Description |
|---|---|
| `gitpal sweep` | Delete local branches already merged into main |
| `gitpal stale` | List branches with no commits in the last N days |
| `gitpal summary` | Generate a PR description from your commit history |
| `gitpal diff-review` | AI code review of your current staged/unstaged diff |
| `gitpal changelog v1.0 v1.1` | Generate a changelog between two git tags |
| `gitpal config` | Manage API keys and preferences |

## Installation

```bash
git clone https://github.com/layi/gitpal
cd gitpal
go build -o gitpal .
mv gitpal /usr/local/bin/  # or anywhere on your PATH
```

## Setup

```bash
# Set your OpenAI API key
gitpal config set openai_api_key sk-...

# Optional: set your default base branch (defaults to main)
gitpal config set default_base main

# Optional: set GitHub details for remote branch queries
gitpal config set github_owner your-username
gitpal config set github_repo your-repo
```

You can also set `OPENAI_API_KEY` and `GITHUB_TOKEN` as environment variables instead.

## Usage

```bash
# Clean up merged branches (with confirmation)
gitpal sweep

# Clean up without prompt
gitpal sweep --force

# Find branches inactive for 14+ days
gitpal stale --days 14

# Generate a PR description comparing against a specific branch
gitpal summary --base develop

# Review your current changes
git add .
gitpal diff-review

# Generate a changelog
gitpal changelog v1.2.0 v1.3.0

# See all config values
gitpal config list
```

## Tech Stack

- **Go** — compiled, fast, great for CLI tooling
- **Cobra** — the standard Go CLI framework (used by Docker, Kubernetes, Helm)
- **Viper** — config file management
- **OpenAI GPT-4o** — powers PR summaries, code review, and changelogs
- **GitHub REST API** — branch metadata queries

## Project Structure

```
gitpal/
├── main.go
├── cmd/
│   ├── root.go         # Entry point, registers all commands
│   ├── sweep.go        # Delete merged branches
│   ├── stale.go        # Find inactive branches
│   ├── summary.go      # Generate PR descriptions
│   ├── diff_review.go  # AI code review
│   ├── changelog.go    # Generate changelogs
│   └── config.go       # Config management
└── internal/
    ├── git/            # Git command wrappers
    ├── ai/             # OpenAI API client
    ├── config/         # Config file read/write
    └── github/         # GitHub REST API client
```
