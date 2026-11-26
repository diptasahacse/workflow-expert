# 12. Known limitations

- **Enforcement is by instructions.** No program checks these rules. An agent can break them. The user's review of each stage and commit, the self-check and the documentation audit are the real controls.
- **Hooks are unverified examples** for one tool (`hooks/README.md`). Edits made through shell commands bypass them.
- **Approval is by conversation.** The `approved` line records what the approver said; it does not prove identity and does not stop someone editing files by hand.
- **Traceability is checked by reading.** Nothing guarantees every link resolves; run the documentation audit.
- **Role isolation varies.** Tools without separate agents run roles as fresh passes, which is weaker.
- **Not yet proven.** The stages, roles and skills have not been used end to end on a real project. Expect adjustments after the first one; record them as kit changes.
