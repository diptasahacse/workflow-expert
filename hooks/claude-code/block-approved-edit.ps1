# EXAMPLE hook - verify against your tool's current hooks documentation before use.
# Blocks an edit when the target file's front matter says "status: approved".
# Expects the tool call as JSON on standard input with tool_input.file_path.
# Exit code 2 = block (message on standard error); exit 0 = allow.

$raw = [Console]::In.ReadToEnd()
try { $data = $raw | ConvertFrom-Json } catch { exit 0 }
$path = $null
if ($data.tool_input -and $data.tool_input.file_path) { $path = $data.tool_input.file_path }
if (-not $path) { exit 0 }
if (-not (Test-Path -LiteralPath $path -PathType Leaf)) { exit 0 }

$lines = Get-Content -LiteralPath $path -Encoding UTF8
if ($lines.Count -eq 0 -or $lines[0].Trim() -ne '---') { exit 0 }

for ($i = 1; $i -lt $lines.Count; $i++) {
    $line = $lines[$i].TrimEnd()
    if ($line -eq '---') { break }
    if ($line -match '^status:\s*approved\s*(#.*)?$') {
        [Console]::Error.WriteLine("Blocked: $path has status: approved. Approved documents are never edited. Open a change request in docs/changes/ (rules/06-approval-change-audit.md), or ask the user to make this edit.")
        exit 2
    }
}
exit 0
