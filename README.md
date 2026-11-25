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
```

Commands: `check`, `status`, `next`, `version`.

Exit codes: `0` pass, `1` findings that fail the check, `2` checker error (bad input, missing files, git problems).

Modes of `wf check`:

- `local`: reads the working tree only and makes no git call. This is the blocking gate for this repository.
- `precommit`: checks what is about to be committed.
- `ci`: reads the trust anchors (`workflow/roles.yaml`, `workflow/protected-paths.yaml`) from the base ref, needs `--root` to be the repository top level and `--base <ref>`. Every change to a protected path needs an approval record signed by an approver role.

## Bootstrap rule

`wf check --root . --mode local` must pass before every commit in this repository. The CI workflow (`.github/workflows/ci.yml`) runs vet, tests, builds the binary on Windows, Linux and macOS, and runs the built binary's local self-check as a blocking step. The `ci`-mode step is advisory for now.

## Owner-only steps (an agent cannot do these)

Agents never push, never create approvals and never hold approver keys. These steps are for the repository owner:

1. Create the GitHub repository and push this branch.
2. Turn on branch protection requiring the `ci` check and signed commits.
3. Create the signing key and write `workflow/roles.yaml`, one entry per approver role you hold (product-owner, tech-lead, security-owner, test-approver):
   ```
   roles:
     tech-lead: ["SHA256:<fingerprint>"]
     product-owner: ["SHA256:<fingerprint>"]
   ```
4. Sign the approval of the six seeded decisions D-001 to D-006 (approval records that point at a signed commit), then set their status to approved.
5. Remove `continue-on-error` from the advisory `ci`-mode step in `.github/workflows/ci.yml`.
6. Decide the open design items in section 15 of the design spec: the pilot project idea and the acceptable effort per stage.

## Known Phase 0 gaps

- Approvals are not yet bound to the content they approve, so an approval can be replayed.
- `docs/decisions/**` is protected wholesale, so a new proposed decision also needs an approval record in `ci` mode.
- Signature verification (`git log %G?`) runs repository-local gpg configuration; hardening is planned.
- Projects in a subdirectory are not supported for `precommit` and `ci`.
- The checker is not yet a pinned, signed release; CI builds it from source.
