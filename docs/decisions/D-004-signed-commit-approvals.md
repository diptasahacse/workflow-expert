---
schema: decision@1
id: D-004
title: Approvals are signed commits or tags
status: proposed
tier: major
reversibility: reversible
depends_on: []
supersedes: []
drivers: []
assumptions: []
---

# D-004 Approvals are signed commits or tags

## Need

Approvals must be unforgeable and agents must never be able to approve their own work (spec section 5 principle 5, section 9 root of trust).

## Decision

Approvals are signed commits/tags verified against a roles file that maps keys to roles. Changing the roles file needs existing approvers' signatures. Key rotation, revocation and lost-key recovery are defined. Agents never hold approver keys, and agent commits have distinct identities. The signing mechanism details (SSH vs GPG) and roles-file format are left to the builder (spec section 14).

## Rejected options

- Approval flags or fields inside the documents: an agent could write them.
- Git-host approvals only: accepted as an additional source, but not sufficient alone.

## Why

Signed commits live where agents cannot write, can be verified offline against the roles file, and fit the protected-paths model.
