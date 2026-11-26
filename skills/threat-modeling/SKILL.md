---
name: threat-modeling
description: Use in risk review or for a change request's risk delta - assets, actors, trust boundaries, a STRIDE-style walk, abuse cases and a rated risk register.
---

# Threat modeling

## When
Use in risk review or for a change request's risk delta - assets, actors, trust boundaries, a STRIDE-style walk, abuse cases and a rated risk register.

## 1. Agree the frame with the user

- **Assets:** what is worth protecting (accounts, personal data, money, availability, reputation).
- **Threat actors:** who might attack or misuse (outsider, malicious member, curious member, compromised dependency, careless operator).
- **Rating anchors:** what "high impact" means here, in concrete terms (an amount of money, a number of users, any personal-data exposure). Reuse the scale from test design.

## 2. Draw the flows

From the approved diagrams, contracts and inventories, list every data flow and mark the **trust boundaries** (where data moves between parties with different trust: browser to server, service to third party, app to database). If a flow appears in a contract but not in a diagram, raise it.

## 3. STRIDE-style walk

For each flow crossing a boundary, ask:

| Letter | Threat | Question |
|---|---|---|
| S | Spoofing | Can someone pretend to be another user or system? |
| T | Tampering | Can data be changed in transit or at rest? |
| R | Repudiation | Can someone deny an action because nothing records it? |
| I | Information disclosure | Can data reach someone who should not see it? |
| D | Denial of service | Can someone exhaust a resource or block others? |
| E | Elevation of privilege | Can someone gain rights they should not have? |

Add failure modes per component and dependency (down, slow, wrong answer), and privacy questions for personal data (collection, purpose, location, retention, deletion, access).

## 4. Abuse cases

Write what must not be possible, in the user's terms, and check each against the design. Each abuse case links to a requirement.

## 5. Risk register

Each risk: ID, description, asset, flow or component, linked requirement, impact, likelihood, rating (impact x likelihood), and the user's decision:

- **Mitigate:** design change, requirement, task or test (with IDs).
- **Accept:** reason, owner, review date.
- **Avoid:** remove the feature or flow.
- **Transfer:** to a provider or insurer, with the agreement named.

**Mandatory-high floor:** any risk touching money, personal data, security, data loss or an irreversible decision is rated at least high. High and critical risks are major decisions.

Legal or compliance conclusions are flagged "needs expert confirmation".

## Worked example

Shared shopping list. Asset: who belongs to which list. Actor: a person with an old invite link.

```
Flow: phone app -> list service, "join list with invite link" (boundary: internet)
S: link holder joins without being invited by a member -> risk K-001.3
K-001.3 Old invite links let removed or unintended people join
  asset: list membership   requirement: R-009 (only invited people join)
  impact: medium (anchor: one family's list exposed)   likelihood: medium
  rating: medium -> raised to HIGH (personal data: names on the list)
  user decision: mitigate -> R-015 "invite links expire after 7 days",
                 test T-002 invite_link_expired_rejected, task TK-014
```
