# Changelog

Each release has a section headed `## <tag> — <date>`. The release workflow
publishes that section as the release notes and refuses a tag without one.

## v0.1.0-alpha.8 — 2026-12-31

- Claude Code cuts a server's instructions at 4,096 characters, and ours were longer. The model never saw most of the rules for where guidance belongs, how long files may be, and checking a change before writing it. The instructions now fit, with the most important rules first, and details about one tool moved into that tool's description.
- On a Mac, aegis-mcp now needs macOS 13 Ventura or later.
- Includes security fixes from a newer version of Go.
- Updates the libraries the server is built on. The tools work as before.
- If a prompt is missing a required value, the error now names the value and the prompt.

## v0.1.0-alpha.7 — 2026-12-28

- New tools `aegis_create_agent`, `aegis_new_agent_key`, `aegis_new_agent_token` and `aegis_delete_agent` manage accounts for your AI agents, each with its own API key, teams and role. They need Aegis 2.14.18 or later, and an API token that can assign people to teams and roles. Tokens you already have with that permission get these tools too.
- New keys and tokens are returned to the model, so they become part of the conversation. They are shown only once.
- `aegis_list_people` shows whether each account is a person or an agent, and `aegis_assign_person` works for both.

## v0.1.0-alpha.6 — 2026-12-23

- Works with Aegis 2.14.10, where permission rules live in each layer's `permissions.json`. The model now writes them there. Aegis refuses a `settings.json` that contains permission rules.
- The model knows the `permissions.json` format, and that a rule can be written in the syntax of Claude Code, Codex, Copilot, Cursor or Antigravity. It is told to read the file first and keep the rules already in it.

## v0.1.0-alpha.5 — 2026-12-16

- Works with Aegis 2.14. Files now live in each layer's `common/` folder, for example `global/common/CLAUDE.md`, and the model writes them there. With Aegis 2.13.9 or later, `aegis_compose_context` had shown no sections, because it still looked in the old `claude/` folder. It now shows them again.
- `aegis_compose_context` and `aegis_preview_role` take an optional harness, such as `codex` or `cursor`, to show what that harness receives. Files written for one harness only replace the shared ones, as Aegis delivers them.
- After a save, the model tells you which harnesses won't receive the file and why. The file is saved either way.

## v0.1.0-alpha.4 — 2026-12-06

- New tools `aegis_list_people` and `aegis_assign_person` set which teams and role each person has. They need Aegis 2.13.5 or later, and an API token made by an administrator with **Can assign people to teams and roles** ticked. Other tokens don't get these tools.
- A person's change is refused if their teams or role changed since they were listed, so another administrator's change is never overwritten.
- The `add-team` and `add-role` prompts now offer to assign people when the token can.
- MCP clients that show server icons now show the Aegis icon.

## v0.1.0-alpha.3 — 2026-11-12

- New tools `aegis_list_teams_and_roles` and `aegis_create_team_or_role`, and prompts `add-team` and `add-role`. The model checks for an existing or similar name, asks what the team or role is for, and moves guidance that belongs there instead of copying it. Assigning people stays in the Aegis admin UI, and the model says so.

## v0.1.0-alpha.2 — 2026-11-12

- Works with Aegis API tokens. Make one on your account page under **API tokens**.
- New tools for everything a token can do: manage variables, register repositories and import their existing files, and read the history of changes.
- A token limited to collaborator gets only the tools that read.
- `aegis-mcp setup` names the token it signed in with and when it expires. It explains when it's given a developer API key or a sign-in session instead.
- The server warns when its token expires within a week.
- The model now knows where each kind of guidance belongs: the repository, team, role, role-in-repository, personal or global layer, or a skill or setting instead of instructions. It keeps what developers receive short and free of repeats.
- New tool `aegis_compose_context` shows a repository's `CLAUDE.md` as a developer receives it, with line counts and repeated lines, and checks drafts before they are written.
- New prompts: `add-repo`, `add-guidance` and `health-check`.
- The model explains what it is doing in plain words, asks who guidance is for when that is unclear, and shows its plan before changing anything.
- Creating or updating a Markdown file reports its line count.

## v0.1.0-alpha.1 — 2026-11-11

First alpha. Needs an Aegis server that accepts admin tokens.

- Run as a local MCP server over stdio for Claude Code, Cursor and other MCP clients.
- Read tools: `aegis_whoami`, `aegis_list_files`, `aegis_read_file`, `aegis_list_repos`, `aegis_list_variables`, `aegis_preview_role`.
- Write tools: `aegis_create_file`, `aegis_update_file`, `aegis_delete_file`. Updates and deletes need the file's etag, so a change made by someone else in the meantime is never overwritten.
- `--read-only` (or `AEGIS_READ_ONLY=true`) offers only the read tools.
- One-line install for macOS, Linux and Windows. The installer checks the download against SHA256SUMS and needs no administrator rights.
- `aegis-mcp setup` asks for your Aegis address and token, checks them, saves them privately, and adds the server to Claude Code. It prints the config for other MCP clients.
- Docker image and a docker-compose.yml for running the server in a container.
- Binaries for Linux, macOS (Intel and Apple silicon) and Windows, with SHA256SUMS.
