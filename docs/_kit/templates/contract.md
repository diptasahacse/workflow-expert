---
id: C-NNN
title: <boundary name>
status: draft
approved:
traces: [<R-NNN>, <D-NNN>]
version: 1
kind: <api | schema | event | integration | module | config | ui | inventory | standard>
provider: <part that implements it; "-" in a single-part project>
consumers: []
supersedes: []
---

<!-- Copy to docs/contracts/C-NNN-<slug>.md. Refer to it as C-NNN@<version>.
A machine-readable spec file may sit next to it: C-NNN-<slug>.<format>. -->

# C-NNN@1 <title>

## Boundary
<the two parts that meet; consumers and provider>

## Elements
<!-- One block per operation, event, table, interface, setting or screen. -->

### <element name>
- Purpose / requirement: <R-NNN>
- Shape: <request and response, columns, message, signature, setting type and default>
- Fields: | name | type | nullable | limits | classification (personal / financial / public) |
- Errors: <codes from the error catalog>
- Allowed roles: <from the role-permission matrix R-NNN>
- Resilience: timeout <...>, retry <...>, idempotency <...>, rate limit <...>, expected latency <...>
- Example: <one valid and one invalid example, used by tests>

## Versioning
<policy D-NNN; changes from the previous version; breaking: yes/no (if yes, D-NNN, migration note, consumers)>

## Migration (schema contracts)
<forward, rollback, risk class: additive | risky | destructive; backup and rehearsal for destructive>

## Interface skeletons
<files to create as stubs that fail with "not implemented">

## Review rounds
<!-- Filled during validation (rules/08-size-validation-lanes.md 8.2). Keep as written at approval. -->
| Round | Reviewer | Blocker | Important | Minor | Note (for example: second reviewer, seeded check) |
|---|---|---|---|---|---|
