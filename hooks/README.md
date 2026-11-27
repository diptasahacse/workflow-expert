# Hooks (optional)

A hook is a small script your AI tool runs automatically before or after an action (for example before it edits a file). Hooks turn some of the rules in `AGENTS.md` from instructions into actual blocks. They are **optional**: the workflow works without them, because the user reviews every stage.

**Hook formats differ per tool**, and many tools have none. Nothing here was verified against every tool's current documentation. Treat every file in this folder as an **example**: read your tool's hooks documentation, adapt, and test before relying on it.

## What hooks are useful for in this workflow

| Purpose | When it runs | What it does |
|---|---|---|
| Protect approved documents | Before a file edit | Block the edit if the file's front matter says `status: approved` (`rules/06-approval-change-audit.md` 6.2) |
| Remind to ask before deciding | When the user sends a message, or at session start | Add a reminder: "Never decide silently; ask with options, a recommendation, free text and help me decide" |
| Keep the index current | Before a commit | Remind the agent (or check) that every new or changed document is in `docs/INDEX.md` |
| Block secrets | Before a commit | Run a secrets scanner of your choice on the staged changes and block on findings |

The last two can also be plain git pre-commit hooks, which work with every AI tool because they run in git itself.

## Without any hook: the pre-commit reminder

`AGENTS.md` section 6.2 asks the agent, before each commit, to list the staged files (`git diff --cached --name-only`) and confirm that no `approved` document under `docs/` changed, unless the commit is the approval itself or an approved supersede. You can do the same check by hand before you accept a commit.

## Examples in this folder

`claude-code/` holds examples for one tool (Claude Code):

- `settings-snippet.json`: a hook entry that runs the bash script before Edit, Write and MultiEdit tool calls. Merge it into the tool's project settings file.
- `settings-snippet-powershell.json`: the same entry for Windows PowerShell.
- `block-approved-edit.sh` and `block-approved-edit.ps1`: read the tool call from standard input, find `file_path`, and exit with code 2 (block, with a message) when that file's front matter has `status: approved`. Otherwise exit 0.

The scripts were tested by hand with sample input on Windows (Git Bash and Windows PowerShell 5.1). How the tool passes input, which exit code blocks, and the tool names to match were taken from the author's understanding of Claude Code at the time of writing and were **not verified** against its current documentation.

## Known gaps

- The approved-document hook also blocks the one allowed edit: marking an approved document `superseded` after a change request is approved. The user makes that edit, or allows it once.
- A hook only sees edits made through the tool's edit actions. Edits through shell commands are not caught.
- Other tools (Codex CLI, Gemini CLI, Cursor, Copilot) need their own formats. Add a folder per tool when you write and test one.
