---
platforms: [all]
source: 
follows: 
blocked:
created: 2026-12-30T18:34:42Z
---
# Criteria late, revisions cheap

## Goal
<!-- Intent. What is true when this change is finished, in a paragraph. Edit it only in a commit without code. -->
An agent planning a large change commits up front only to outcomes, and to detail where it can see it, and a change never reads as done while a milestone has work left. Changing a piece that is still a draft, or reacting to what was just built, costs one commit or one revision instead of a pull request each time. The playbooks end up shorter than before this change.

## Acceptance
<!-- Intent. Observable checks, one behavior each, e.g.
- [ ] Given …, when …, then … — verify: <test, flow, or manual steps> -->
- [x] Delivers AC2 in plan.md
- [x] Given a change with three milestones, when an agent plans it, then every milestone has at least one outcome a person can judge true or false, and detail is written only where it's already clear — verify: manual: scratch-repo runs from a design doc and from a product problem
- [x] Given a piece that moves a milestone forward without finishing its outcome, when an agent cuts it, then its `Delivers` box doesn't claim that outcome, and `yass status` doesn't call the change done once the piece is — verify: manual: the same runs, with `yass status` checked after each piece
- [x] Given a later milestone planned only as an outcome, when an agent cuts its next piece, then the detail is written in that piece, with no edit to `plan.md` — verify: manual: the same runs, continued in a new session
- [x] Given a piece cut in the same pull request, under a plan that has merged, when its Goal or Acceptance turns out wrong, then the agent changes it in a commit of its own on the same branch, with no intent branch — verify: manual: scratch-repo run, with `yass hook --range` on the result
- [x] Given intent that has merged and a human reacting to what was just built, when their feedback settles, then the edits land as one revision apart from the code, with a Decision under their name — verify: manual: scratch-repo run with two rounds of feedback
- [x] Given a change with both a card and a design doc from somewhere else, when it's created, then the card is its `source:` and the doc's origin is in its Decisions — verify: manual: scratch-repo run
- [x] Given a bare prompt, when an agent builds it, then it asks nothing and creates no file that it wouldn't with the 0.7.0-rc.1 playbooks — verify: manual: scratch-repo run
- [x] Given the seven playbooks' `SKILL.md` files, when their words are counted, then there are fewer than 6,600 — verify: `cat kit/.agents/skills/yass-*/SKILL.md | wc -w`
- [x] Given the README, docs/skills.md, docs/monorepo.md, the `AGENTS.md` template and the 0.7.0 changelog, when read, then they agree with the playbooks on when criteria are written and what a revision takes — verify: tests/site.sh, and reading them

## Steps
<!-- Progress. Your working checklist: add, reorder and mark freely: [ ] not started, [/] in progress, [x] done, [-] dropped. -->
- [x] `yass-plan`: criteria as far as you can see, and what `Delivers` means
- [x] `yass-work`: cutting a later piece, and what a revision takes
- [x] `yass-shape`: a card and a design doc on one change
- [x] Bring the playbooks under 6,600 words
- [x] The `AGENTS.md` template, README, docs/skills.md and docs/monorepo.md
- [x] Changelog entry
- [x] Scratch-repo runs, summarized in the Log

## Decisions
<!-- Progress. "- <decision> - <why> (<who>, <YYYY-MM-DD>)", appended as you go. -->
- M2 is one piece - its rules touch the same few playbook sections, and it lands as one pull request (claude, 2026-12-30; for review)
- With both a card and a design doc from elsewhere, the card keeps `source:` and the doc's origin goes in Decisions - `source:` holds one link, and the tracker workflow finds the card there (claude, 2026-12-30; for review)
- The git commands for stacking an intent change are gone from `yass-work`, and so is the line about pull request wording in `yass-shape` and `yass-plan` - the shape is described in words, and `AGENTS.md` and `yass-work` already say how to write a pull request (claude, 2026-12-30; for review)
- Lowering the bar in a draft piece still needs a human's agreement before it merges - a draft makes a revision cheaper, not unreviewed (claude, 2026-12-30; for review)

## Log
<!-- Progress. Append before you stop, so anyone can resume:
### YYYY-MM-DD (<who>)
- Did: …
- Next: … -->

### 2026-12-30 (claude)
- Did: built all of it. The seven playbooks are 6,582 words, down from 6,685 after the first milestone and 6,600 before the change. go vet, go test, tests/site.sh, tests/examples.sh and tests/e2e.sh (734 checks) pass.
- Trials, with fresh agents in scratch repos and the human's answers played by the building agent:
  - **From a design doc with three milestones, and a card:** detailed criteria for the first milestone, outcomes for the other two, and only the first one split. The card was the `source:` and the doc's origin was in Decisions.
  - **The same change, continued by a new agent:** it built the first piece, then cut one that only starts the second milestone. That piece had no `Delivers` box, with the reason in its Decisions. With both pieces done the change read 16/19, and `yass archive` refused it.
  - **From a product problem with three milestones:** a `prd.md` with requirement IDs as before, and an outcome for each milestone. A new agent then wrote the second milestone's detail in its own piece, with no edit to `plan.md` or `prd.md`.
  - **A draft piece with a wrong criterion:** corrected in a commit of its own on the same branch, and flagged for the human. `yass hook --range --strict` was clean.
  - **Two rounds of live feedback against a merged plan:** the agent kept building and left the plan alone until it settled, then made one plan commit underneath the code, with both decisions under the human's name.
  - **A bare prompt:** no questions and no change folder.
- After most of these runs, three points were clarified: outcomes against detail, lowering the bar in a draft, and live feedback in the `AGENTS.md` template. Only the last trial, the second agent on the product problem, ran on that text.
- Seen and left alone, since they predate this change: the parent's `next:` names a criterion rather than the piece to start, and `## Pieces` in `plan.md` goes out of date when a builder cuts the next piece.
- Next: review and merge, after the first milestone's pull request. The change is then finished; archive it as the last commit of this pull request.
