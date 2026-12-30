---
platforms: [all]
source: 
follows: 
blocked:
created: 2026-12-30T17:17:17Z
---
# A design doc leads a change

## Goal
<!-- Intent. What is true when this change is finished, in a paragraph. Edit it only in a commit without code. -->
Someone with a design doc can start a change from it without rewriting it, and the agents that build its pieces read it. Work that starts from a product problem still gets a PRD, and work that starts from a bare prompt takes no more steps than before. A checkbox left in a design doc or a PRD no longer counts as progress.

## Acceptance
<!-- Intent. Observable checks, one behavior each, e.g.
- [ ] Given …, when …, then … — verify: <test, flow, or manual steps> -->
- [ ] Delivers AC1 in plan.md
- [ ] Given a `design.md` or `prd.md` with open and ticked checkboxes, when `yass status` and `yass archive` run, then those boxes aren't counted, listed as open or shown as `next:`, and don't stop the archive, while boxes in `change.md` and `plan.md` still count — verify: tests/e2e.sh
- [ ] Given a design doc that lacks some of what the PRD template asks, when an agent shapes a change from it, then the doc becomes `design.md` as written, no `prd.md` is transcribed from it, the agent asks only for what's missing, and the answers go in the doc — verify: manual: scratch-repo run from a design doc
- [ ] Given a design doc that came from somewhere else, when it leads a change, then it's moved into the change folder and `source:` links where it came from — verify: manual: the same run
- [ ] Given a design-led change with no `prd.md`, when a fresh agent is pointed at one of its pieces, then it reads the parent's `design.md` before building — verify: manual: the same run, continued in a new session
- [ ] Given a small design-led change with criteria in its `change.md`, when it gains a `plan.md`, then those criteria move to `plan.md` — verify: manual: a scratch-repo run that starts small and grows
- [ ] Given a product problem and no design doc, when an agent shapes it, then it writes a `prd.md` with requirement IDs and milestones, as today — verify: manual: scratch-repo run from a product problem
- [ ] Given a bare prompt, when an agent builds it, then it asks nothing and creates no file that it wouldn't with today's playbooks — verify: manual: scratch-repo runs from the same prompt, with the playbooks before and after
- [ ] Given the README, docs/skills.md, the YASS page and the templates, when read, then a large change is described as led by a PRD, a design doc or both, and the `design.md` template says to cover the PRD's ground when there's no `prd.md` — verify: tests/site.sh, and reading them
- [ ] Given someone upgrading who keeps checkboxes in a `prd.md` or `design.md`, when they read the 0.7.0 changelog, then a Migrating note says those boxes no longer count and belong in `plan.md` — verify: reading it

## Steps
<!-- Progress. Your working checklist: add, reorder and mark freely: [ ] not started, [/] in progress, [x] done, [-] dropped. -->
- [ ] Stop counting boxes in `design.md` and `prd.md` (`ownBoxes` in internal/yass/repo.go), with `tests/e2e.sh`
- [ ] `yass-shape`, `yass-plan` and `yass-work` in `kit/`
- [ ] Templates, README, docs/skills.md and site/index.html
- [ ] Changelog entry with its Migrating note
- [ ] The three scratch-repo runs, summarized in the Log

## Decisions
<!-- Progress. "- <decision> - <why> (<who>, <YYYY-MM-DD>)", appended as you go. -->

## Log
<!-- Progress. Append before you stop, so anyone can resume:
### YYYY-MM-DD (<who>)
- Did: …
- Next: … -->
