---
schema: approval-record@1
id: AP-000
target: D-000
role: tech-lead
commit: "0000000000000000000000000000000000000000"
date: 2026-01-01
---

<!-- This record must reference a SIGNED commit made by an approver (a person holding an approver role).
Agents never create approval records, never sign, and never hold approver keys.
Copy only when the real signed approval commit exists: set target to the approved document id, role to the approver's role,
commit to the full 40-character hex id of that signed commit (keep the quotes), and date to YYYY-MM-DD. -->

# Approval record

Describe what was approved and by which approver role.
