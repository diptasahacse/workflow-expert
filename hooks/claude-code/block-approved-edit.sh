#!/usr/bin/env bash
# EXAMPLE hook - verify against your tool's current hooks documentation before use.
# Blocks an edit when the target file's front matter says "status: approved".
# Expects the tool call as JSON on standard input with "file_path" inside it.
# Exit code 2 = block (message on standard error); exit 0 = allow.

input=$(cat)
path=$(printf '%s' "$input" | sed -n 's/.*"file_path"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)
path=$(printf '%s' "$path" | sed 's/\\\\/\\/g')

[ -z "$path" ] && exit 0
[ -f "$path" ] || exit 0

status=$(awk '
  NR == 1 { sub(/\r$/, ""); if ($0 != "---") exit; next }
  { sub(/\r$/, "") }
  $0 == "---" { exit }
  /^status:[[:space:]]*/ { sub(/^status:[[:space:]]*/, ""); sub(/[[:space:]]*(#.*)?$/, ""); print; exit }
' "$path")

if [ "$status" = "approved" ]; then
  echo "Blocked: $path has status: approved. Approved documents are never edited. Open a change request in docs/changes/ (rules/06-approval-change-audit.md), or ask the user to make this edit." >&2
  exit 2
fi
exit 0
