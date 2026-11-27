# Project settings

Edit this file when you set up the kit in a project. Agents read it at the start of every session (`AGENTS.md` section 3). It is a setting file, not a staged document: it has no ID and needs no approval, but agents never edit it without the user's say-so.

| Setting | Value | Notes |
|---|---|---|
| Project name | `<name>` | |
| Project type(s) | `<to be decided at Stage 3 P1>` | See `docs/_kit/project-types/README.md`. |
| Situation | `<new project / existing project>` | Existing: run Stage 0 Adopt (`stages/00-adopt.md`) for each area before changing it. |
| Layout | `<single project / monorepo with several parts / workflow home plus separate part repos>` | See `rules/13-multi-part.md`. Decided at Stage 3 (Stage 0 for an existing project). |
| Parts | `<name, type, location; one per line, or "single part">` | For example `shop-api, service, ../shop-api`. Adding or moving a part is a decision. |
| Interview language | `<e.g. Bengali, English, or "match the user">` | Questions are asked in this language. |
| Document language | `<e.g. English>` | Free text in documents. Field names, IDs and statuses stay in English. |
| Approvers | `<name (role)>` | Solo: one name. Team: list per document type if they differ. |
| Approval rule (several approvers) | `all named approvers` | Alternative: `any one approver`. |
| Tie-breaker | `<name>` | Decides when approvers disagree. |
| Default size | `propose per stage` | Light or full is proposed at every stage; the user confirms. |
| Failed-attempt cap | `3` | Attempts at one task or one fix before stopping and asking the user. |
| Hotfix follow-up limit | `2 working days` | |
| Tech preferences | `<languages, frameworks, hosting, "none yet">` | Input to Stage 3; not decisions until approved there. |
| Licence policy | `permissive licences allowed; ask for copyleft, source-available or unknown` | Changing this is a decision. |
| Production access for agents | `none` | Agents never hold production credentials. |
| Hooks installed | `<none / list>` | See `hooks/README.md`. |
| Tool adapters | `<none yet: the agent proposes them on the first session, see rules/10-tool-setup.md>` | Tool, kit version and files created. |
| Kit version | `0.6.3` | From `docs/_kit/KIT-VERSION` when the kit was copied. |
