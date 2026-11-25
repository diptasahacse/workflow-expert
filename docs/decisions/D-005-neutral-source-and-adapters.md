---
schema: decision@1
id: D-005
title: Neutral source of truth with thin per-tool adapters
status: proposed
tier: major
reversibility: reversible
depends_on: []
supersedes: []
drivers: []
assumptions: []
---

# D-005 Neutral source of truth with thin per-tool adapters

## Need

The kit must work across Claude Code, Codex CLI, Gemini CLI and Cursor/GitHub Copilot without enforcement depending on any tool feature (spec section 10).

## Decision

The kit keeps a neutral source of truth: root `AGENTS.md`, roles as plain markdown, skills in the SKILL.md format. A thin adapter per tool generates native files marked "generated, do not edit", and the checker verifies they match the source. Tool-specific extras such as hooks live only inside the adapter. Enforcement never depends on a tool feature.

## Rejected options

- Single-tool first (approach E): fast, but contradicts tool independence.
- Hand-maintained per-tool copies: drift between tools.
- External orchestrator program (approach D): large project, loses interactive flow.

## Why

A neutral source plus generated, checkable adapters keeps one truth and lets any tool reach a minimum baseline through `AGENTS.md` and commands.
