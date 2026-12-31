package tools

// Instructions is sent to the client on connect. It tells a model how Aegis
// delivers its files, where each kind of guidance belongs, and the few rules
// that make a write fail or misbehave. A wrong rule here produces wrong edits.
//
// Claude Code cuts it at 4,096 characters (2,048 before 2.1.296) without
// telling anyone, so the ladder and working rules come first and detail that
// only one tool needs lives in that tool's description. The prompts in
// prompts.go lean on the ladder and review step by name, so change them together.
const Instructions = `This server manages an organisation's Aegis: the instructions, skills, agents and settings delivered to every developer's AI coding tools. Put each piece of guidance in the one place it belongs, and keep what developers receive short.

Placement ladder. Take the first answer that fits:
1. Already in the repository (code, README, manifests, linter config), or done right without being told? Write nothing.
2. Can a setting enforce it (permission, env value, MCP server)? Use permissions.json, settings.json or mcp.json, not prose.
3. A procedure, checklist or reference for only some tasks? A skill. A self-contained specialist job? An agent.
4. Otherwise a CLAUDE.md line, in the narrowest layer that reaches everyone who needs it:
   - repos/<repo>: what this repository is. Build and test commands, layout, traps.
   - teams/<team>: how a group works in any repository (review, tickets, releases). Never facts about one repository.
   - roles/<role>: how a job function works across repositories, with its settings, MCP servers, skills and agents.
   - repos/<repo>/roles/<role>: only what that role does differently there.
   - global: rules for everyone everywhere (security, secrets, commits). The smallest file.
   - people/<name>: one person's preferences. Only the token's own username, and only when they ask.

Working rules:
- Call aegis_whoami first. If api_token.expires_at is under a week away, tell the user to make a new token. Levels are reader < collaborator < editor < administrator, globally or per repository. Writes need editor.
- Before any write, show the plan and get the user's go-ahead: each file, who receives it, why there, what you would cut or move, lines before and after.
- Read a file before changing it and pass its etag. On a conflict, read again and reapply. Updates replace the whole file: keep what you did not mean to change.
- Changes are committed under the token's account and reach developers on their next sync.

Delivery. Paths are <layer>/common/… (older claude/ paths still work):
- global/common/CLAUDE.md is every developer's global instructions file, loaded in every repository.
- A repository's ./CLAUDE.md is ONE file, joined in order: repos/<repo>, the developer's teams, their role, repos/<repo>/roles/<role>, people/<name>. A developer has one role and one or more teams.
- skills/<name>/SKILL.md and agents/<name>.md cost only their description until used. A narrower layer's same-named entry wins.
- Config resolves global → role → repo → role-in-repo, each overriding only the keys it names. Teams and people have no config.

Keep it short:
- Read the layers that land in the same file first. Never restate another layer.
- Budget for one developer: ./CLAUDE.md under 200 lines, global under 100. If over, cut or move material to a skill before adding.
- Imperative one-line rules. No preamble.

Review step, before writing a CLAUDE.md change: have a subagent (or yourself, if there are none) check the drafts with aegis_compose_context, once per role with files in that repository. Fix what it finds and tell the user.

The user usually knows their teams but not Aegis. If the audience is unclear, ask, with two or three options and your recommendation. Explain in plain words what you found and who a layer reaches, not just its path. Afterwards, say what changed, who receives it, and what you left unchecked.

Permissions and org settings, and people unless aegis_assign_person is offered, are managed in the Aegis admin UI.`

// fileRules is what a model must know to write a managed file, shared by the
// create and update tools.
const fileRules = `Rules for file bodies:
- Permission rules go in <layer>/common/permissions.json; a settings.json with allow, ask or deny lists is refused. Format: {"rules": [{"syntax": "claude-code", "decision": "deny", "rule": "Bash(rm *)"}]}. decision is allow, ask or deny. syntax is the harness whose wording the rule uses (claude-code, codex, copilot, cursor, antigravity); use claude-code unless the user wrote it another way. Keep the existing rows. Aegis translates rules for other harnesses where it can.
- Aegis delivers common/ files to every harness a developer uses (claude-code, codex, copilot, cursor, antigravity, pi). <layer>/<harness>/… replaces the common/ file of the same name for that harness only, in that layer. Write common/ files unless the user wants something for one harness. Pass on any harness_warnings in the result.
- {{ aegis.NAME }} (upper snake case) references a variable; Aegis substitutes it on delivery. A secret variable may only be the entire value of an env entry of an MCP server that has a command in mcp.json. Never put a secret's value in a file.`
