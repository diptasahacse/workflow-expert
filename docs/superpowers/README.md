# Design history

This folder holds the original design spec and plans for the workflow kit.

On 2026-11-26 the Go checker approach was dropped in favor of the plain file-based kit: markdown instructions that any AI coding tool reads and follows, with no program to build or run. See `AGENT.md` at the repository root for the current workflow. The old checker work lives on the branch `phase0-thin-slice`.

The spec here is still the source of intent. Where it describes checker mechanics (schemas, signed approvals, CI enforcement), the plain kit replaces them with instructions, user approval in the conversation, and optional hooks.
