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
- [x] Delivers AC1 in plan.md
- [x] Given a `design.md` or `prd.md` with open and ticked checkboxes, when `yass status` and `yass archive` run, then those boxes aren't counted, listed as open or shown as `next:`, and don't stop the archive, while boxes in `change.md` and `plan.md` still count — verify: tests/e2e.sh
- [x] Given a design doc that lacks some of what the PRD template asks, when an agent shapes a change from it, then the doc becomes `design.md` as written, no `prd.md` is transcribed from it, the agent asks only for what's missing, and the answers go in the doc — verify: manual: scratch-repo run from a design doc
- [x] Given a design doc that came from somewhere else, when it leads a change, then it's moved into the change folder and `source:` links where it came from — verify: manual: the same run
- [x] Given a design-led change with no `prd.md`, when a fresh agent is pointed at one of its pieces, then it reads the parent's `design.md` before building — verify: manual: the same run, continued in a new session
- [x] Given a small design-led change with criteria in its `change.md`, when it gains a `plan.md`, then those criteria move to `plan.md` — verify: manual: a scratch-repo run that starts small and grows
- [x] Given a product problem and no design doc, when an agent shapes it, then it writes a `prd.md` with requirement IDs and milestones, as today — verify: manual: scratch-repo run from a product problem
- [x] Given a bare prompt, when an agent builds it, then it asks nothing and creates no file that it wouldn't with today's playbooks — verify: manual: scratch-repo runs from the same prompt, with the playbooks before and after
- [x] Given the README, docs/skills.md, the YASS page and the templates, when read, then a large change is described as led by a PRD, a design doc or both, and the `design.md` template says to cover the PRD's ground when there's no `prd.md` — verify: tests/site.sh, and reading them
- [x] Given someone upgrading who keeps checkboxes in a `prd.md` or `design.md`, when they read the 0.7.0 changelog, then a Migrating note says those boxes no longer count and belong in `plan.md` — verify: reading it

## Steps
<!-- Progress. Your working checklist: add, reorder and mark freely: [ ] not started, [/] in progress, [x] done, [-] dropped. -->
- [x] Stop counting boxes in `design.md` and `prd.md` (`ownBoxes` in internal/yass/repo.go), with `tests/e2e.sh`
- [x] `yass-shape`, `yass-plan` and `yass-work` in `kit/`
- [x] Templates, README, docs/skills.md and site/index.html
- [x] Changelog entry with its Migrating note
- [x] The three scratch-repo runs, summarized in the Log

## Decisions
<!-- Progress. "- <decision> - <why> (<who>, <YYYY-MM-DD>)", appended as you go. -->
- `yass-shape` points at `yass template prd` for what each section needs, instead of listing it too - one definition serves PRDs and design docs, and the playbook gets shorter (claude, 2026-12-30; for review)
- A small change that gains a `plan.md` loses its emptied Acceptance and Steps, and criteria name a design doc's section when it has no requirement IDs - two trial agents had to guess at both (claude, 2026-12-30; for review)

## Log
<!-- Progress. Append before you stop, so anyone can resume:
### YYYY-MM-DD (<who>)
- Did: …
- Next: … -->

### 2026-12-30 (claude)
- Did: built all of it. go vet, go test, tests/site.sh, tests/examples.sh and tests/e2e.sh (734 checks) pass.
- Trials, with fresh agents in scratch repos and the human's answers played by the building agent:
  - **From a design doc:** an incomplete doc became `design.md` byte for byte, with its link in `source:` and no `prd.md`. The agent asked how existing notes convert, what success is and what's out of scope, and added the answers to the doc. A new agent pointed at the first piece read the parent's `design.md` before writing code.
  - **A small change that grew:** its two criteria moved to `plan.md` unchanged, and only the first milestone was split. Run again after the wording changed (see Decisions), and the emptied sections went too.
  - **A product problem:** the agent offered options, then wrote a `prd.md` with R1-R10, two milestones and non-goals.
  - **A bare prompt, with the playbooks before and after:** no questions and no change folder either way; both changed only the code and its test.
- The seven playbooks are 6,685 words, up from 6,600. The next milestone has to bring them back down.
- Next: review and merge, after the plan's pull request.
