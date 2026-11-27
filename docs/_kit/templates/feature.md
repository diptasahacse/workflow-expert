---
id: F-NNN
title: <feature or capability name>
status: active          # active | retired. Feature documents are living: no approval, edited by tasks.
traces: [<R-NNN>, <C-NNN>, <TK-NNN>]
part: <part name, or "-" in a single-part project>
covers: [<files or folders this document describes>]
verified: <commit or date the text was last checked against the code>
---

<!-- Copy to docs/features/F-NNN-<slug>.md. A feature document describes what the code does now, for people who maintain or use it.
It is not a requirement: requirements say what must be true, this says what is. A task that changes the feature updates this file
in the same commit. doc-sync checks it against the code. -->

## What it does
<plain description, the user's view>

## How it works
<main parts, data flow, key decisions by ID (D-NNN)>

## Where in the code
<files and entry points; contracts (C-NNN) it implements>

## Limits and known issues
<what it does not do; known debt>
