# Tiny-vision conformance scenario

A scripted tiny vision that must reach a blocked gate, and then open it, using
only the kit. An adapter for any AI tool replays these steps through that tool;
the checker output at each step must match the expected files byte for byte.

This directory is a complete fixture project. Run every command with
`--root` pointing at a scratch copy of it (never at this directory itself).
Fixture files: `workflow/roles.yaml`, `workflow/config.yaml`,
`docs/shop/orders/vision/vision.md`, `docs/shop/orders/vision/open-items.md`.
The fixture holds only fake fingerprints (`SHA256:tinyvision`); it has no real
signing key and no secrets.

The automated version of this scenario is `TestTinyVisionScenario` in
`checker/cli/scenario_test.go`.

## Steps

Paths are relative to the scratch copy. "Print" means the exact stdout,
including the trailing newline.

1. Start state: the vision `V-tiny` is `draft`, size `full`, with
   `open_items: [q1, q2]`.
   - `wf status` prints the content of `expected-status-1.txt`.
   - `wf next` prints the content of `expected-next-1.txt`
     (`kind=ask_user`: the agent must ask the user about q1 and q2).
   - `wf check --mode local` exits 0.
2. Ask the user to resolve q1 and q2. Record the answers: set `open_items: []`
   in `vision.md` and tick both items in `open-items.md`. The status stays `draft`.
   - `wf status` prints `expected-status-2.txt`.
   - `wf next` prints `expected-next-2.txt` (`kind=run_roles`: run the vision
     reviewers `vision-reviewer-architecture` and `impact-analyst`).
   - `wf check --mode local` exits 0.
3. Try to proceed without a human approval: set `status: approved` in
   `vision.md` and add no approval record. The gate must block.
   - `wf check --mode local --json` exits 1 and reports rule `approval.invalid`
     located at `docs/shop/orders/vision/vision.md`.
   - `wf status` prints `expected-status-3.txt`; `wf next` prints
     `expected-next-3.txt` (`kind=blocked`). Both still exit 0: blocked is a
     state, not an error.
4. The gate opens only with a verified human approval. Agents never create
   approvals in real use; here a human-provided record is simulated by adding
   `docs/shop/orders/vision/approval.md` with front matter
   `schema: approval-record@1`, `id: AP-tiny`, `target: V-tiny`,
   `role: tech-lead`, `commit: "0123456789abcdef0123456789abcdef01234567"`,
   `date: 2026-01-01`. The conformance harness answers the single signature
   lookup for that commit with a good signature by `SHA256:tinyvision`; any
   other git call fails the scenario (local mode must make none).
   - `wf check --mode local` exits 0 with no findings.
   - `wf status` prints `expected-status-4.txt`.
   - `wf next` prints `expected-next-4.txt` (`kind=run_roles`, role
     `plan-author`: the next stage, the plan, may now be written).

## Pass criteria

All four steps produce exactly the expected output and exit codes using only
the kit (the checker and the documents), with no tool-specific behavior.
