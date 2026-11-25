# workflow-expert

An AI-tool-independent software development workflow kit: stage documents, roles and skills, plus a Go checker (`wf`) that mechanically enforces the gates.

Design specs are in `docs/superpowers/specs` and implementation plans are in `docs/superpowers/plans`.

## What Phase 0 implements

Phase 0 is a thin working slice of the whole idea:

- the checker `wf` with the commands `check`, `status`, `next` and `version`;
- JSON schemas for the kit's documents;
- the vision and plan stage documents;
- five roles and two core skills;
- a tiny-vision conformance scenario that the checker is tested against.

## What it does not do yet

- later stages (requirements, contracts, risk review, tasks, implementation, verify);
- adapters for specific AI tools;
- the `init`, `approve` and `upgrade` commands;
- evidence packs;
- approvals that are bound to the content they approve.

## Build and run

Go 1.22 or newer is needed to build. The program itself runs offline and is a single binary.

```
go build -o wf ./cmd/wf        # on Windows: go build -o wf.exe ./cmd/wf
./wf version
./wf check --root . --mode local
./wf status --root .
./wf next --root .
```

Commands: `check`, `status`, `next`, `version`. On a project with no vision yet, `wf status` prints `no visions` and `wf next` says to start a vision interview with the `interviewer` role (stage doc `01-vision`, step V1).

Exit codes: `0` pass, `1` findings that fail the check, `2` checker error (bad input, missing files, git problems).

Modes of `wf check`:

- `local`: reads the working tree. Its only git calls verify the signatures of approval records (`git log -1 --format=%G?%n%GF <commit>`), so a project with no approved document makes no git call. This is the blocking gate for this repository.
- `precommit`: checks the staged changes (`git diff --cached`); trust anchors and the base status of documents are read from `HEAD`.
- `ci`: checks the changes between `--base` (default `origin/main`) and `HEAD`, reads the trust anchors (`workflow/roles.yaml`, `workflow/protected-paths.yaml`) from the base ref, and needs `--root` to be the repository top level.

In `precommit` and `ci`, a changed path needs a verified approval record in the same change when it matches a protected pattern (`workflow/**` always, plus the patterns in `workflow/protected-paths.yaml`) or when it is a document whose status at the base revision is `approved` or `superseded` (a base version that cannot be read or parsed counts as protected). New documents, for example a new decision with `status: proposed`, need no approval record.

The CI definition (`.github/**`) cannot be protected by a check that the edited workflow itself runs; protect it with branch protection and required status checks.

## Layout

In a project, the kit is installed under `workflow/`: `workflow/stages`, `workflow/roles`, `workflow/skills`, `workflow/templates`, plus `workflow/roles.yaml`, `workflow/config.yaml`, `workflow/protected-paths.yaml` and `workflow/allowed_signers`. This repository is the kit's source, so the same content sits at the top level (`stages/`, `roles/`, `skills/`, `templates/`) and is protected by this repository's `workflow/protected-paths.yaml`. The checker reads documents from `docs/`, `roles/` and `workflow/roles/`.

## Bootstrap rule

`wf check --root . --mode local` must pass before every commit in this repository. The CI workflow (`.github/workflows/ci.yml`) runs vet, tests, builds the binary on Windows, Linux and macOS, configures git's allowed-signers file from `workflow/allowed_signers` when it exists, and runs the built binary's local self-check as a blocking step. The `ci`-mode step is advisory for now.

## How to approve a document

Only the owner does this. Agents never sign, never write approval records and never change a document's status to `approved`.

1. The owner makes a SIGNED commit (`git commit -S`, SSH signing key) that contains the document content to be approved, still with its current status (for example `proposed`).
2. In a follow-up commit the owner adds an approval record (copy `templates/approval-record.md`) whose `commit` is the SHA of the signed commit from step 1, whose `target` is the document id and whose `role` is the approving role, and in the same commit flips the document's `status` to `approved`. The bootstrap rule is satisfied because the record arrives together with the status flip.
3. Verification needs two files: `workflow/allowed_signers` holds the owner's public key in git's allowed-signers format (`<email> ssh-ed25519 AAAA...`), and `workflow/roles.yaml` maps each role to key fingerprints. Locally, run `git config --local gpg.ssh.allowedSignersFile workflow/allowed_signers` once. The fingerprint comparison is case-sensitive and uses git's `%GF` format (for SSH keys `SHA256:...`, as printed by `git log --format=%GF`).

The checker enforces that an approved document has an approval record whose commit is signed by a key listed for the role named in the record.

## Owner-only steps (an agent cannot do these)

Agents never push, never create approvals and never hold approver keys. These steps are for the repository owner:

1. Create the GitHub repository and push this branch.
2. Turn on branch protection requiring the `ci` check and signed commits.
3. Create the signing key, write `workflow/allowed_signers`, and write `workflow/roles.yaml` with one entry per approver role you hold. Role names are role names you define (examples: tech-lead, product-owner):
   ```
   roles:
     tech-lead: ["SHA256:<fingerprint>"]
     product-owner: ["SHA256:<fingerprint>"]
   ```
4. Approve the six seeded decisions D-001 to D-006 with the procedure above: first a signed commit containing their content, then a commit that adds their approval records (citing that signed commit) and sets their status to approved.
5. Remove `continue-on-error` from the advisory `ci`-mode step in `.github/workflows/ci.yml`.
6. Decide the open design items in section 15 of the design spec: the pilot project idea and the acceptable effort per stage.

## Known Phase 0 gaps

- Approvals are not yet bound to the content they approve, so an approval can be replayed.
- The role named in a record is not yet checked against the document type or the document's approver list.
- `wf next` has no "interview complete" signal: it may name the vision reviewers before the interview has happened, and it never advances a full-size vision past `run_roles`. Follow the step list in the stage document.
- `wf status` and `wf next` read `workflow/roles.yaml` from the working tree, so a local edit can mislead them; `ci` mode reads it from the base revision.
- Signature verification (`git log %G?`) runs repository-local gpg configuration; hardening is planned.
- Projects in a subdirectory are not supported for `precommit` and `ci`.
- The checker is not yet a pinned, signed release; CI builds it from source.
