---
schema: role@1
id: reviewer
title: Reviewer
purpose: Review documents
stage: review
reads: [docs]
produces: [report]
never: [edit-approved-docs]
checklist: [check-schema]
skills: []
report_format: markdown
permissions:
  read: [docs]
  write: []
tier: standard
---

# Body
