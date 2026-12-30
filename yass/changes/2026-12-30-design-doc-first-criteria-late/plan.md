# Design doc first, criteria late: plan
<!-- Intent: how, and how we'll know it's done. With code, only mark boxes here ([/] in progress, [x] done);
     anything else is a plan revision in its own commit. -->

The approach, and how the whole change is checked, are in [design.md](design.md). This holds what it doesn't: the criteria and the order of the pieces.

## Acceptance
### M1
- [ ] AC1 Given a design doc, when an agent follows the playbooks, then the change's `design.md` is that doc as written, with the PRD's ground covered in it or linked from it, and an agent building one of its pieces reads it; and given a product problem and no design doc, the same playbooks produce the `prd.md` they do today — verify: manual: scratch-repo runs from a design doc, a product problem and a bare prompt
### M2
- [ ] AC2 Given a change with three milestones, when an agent plans it, then it commits up front only to what it can see, and the change doesn't read as done while a milestone has work left — verify: manual: the same three scratch-repo runs, with `yass status` checked after each piece

## Pieces
1. `2026-12-30-a-design-doc-leads-a-change` is all of M1, in one pull request, so it delivers AC1.
2. M2 is still to be cut, once M1 is built: it edits the same playbooks, and M1's runs will show what its detail should be.
