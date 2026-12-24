@AGENTS.md

## Claude Code specifics

- `.claude/skills` and `.claude/rules` are symlinks to `.agents/skills` and `.agents/rules`. Edit files under `.agents/` only; never replace the symlinks with copies.
- Rules use dual frontmatter: `paths:` (Claude Code) and `trigger`/`globs` (Antigravity). Keep both in sync when adding or editing a rule.
- Claude-only settings (hooks, permissions) live in `.claude/settings.json`. Anything meant for every agent goes in `AGENTS.md` or `.agents/`.
