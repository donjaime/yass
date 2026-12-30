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
- [ ] Delivers AC2 in plan.md
- [ ] Given a change with three milestones, when an agent plans it, then every milestone has at least one outcome a person can judge true or false, and detail is written only where it's already clear — verify: manual: scratch-repo runs from a design doc and from a product problem
- [ ] Given a piece that moves a milestone forward without finishing its outcome, when an agent cuts it, then its `Delivers` box doesn't claim that outcome, and `yass status` doesn't call the change done once the piece is — verify: manual: the same runs, with `yass status` checked after each piece
- [ ] Given a later milestone planned only as an outcome, when an agent cuts its next piece, then the detail is written in that piece, with no edit to `plan.md` — verify: manual: the same runs, continued in a new session
- [ ] Given a piece cut in the same pull request, under a plan that has merged, when its Goal or Acceptance turns out wrong, then the agent changes it in a commit of its own on the same branch, with no intent branch — verify: manual: scratch-repo run, with `yass hook --range` on the result
- [ ] Given intent that has merged and a human reacting to what was just built, when their feedback settles, then the edits land as one revision apart from the code, with a Decision under their name — verify: manual: scratch-repo run with two rounds of feedback
- [ ] Given a change with both a card and a design doc from somewhere else, when it's created, then the card is its `source:` and the doc's origin is in its Decisions — verify: manual: scratch-repo run
- [ ] Given a bare prompt, when an agent builds it, then it asks nothing and creates no file that it wouldn't with the 0.7.0-rc.1 playbooks — verify: manual: scratch-repo run
- [ ] Given the seven playbooks' `SKILL.md` files, when their words are counted, then there are fewer than 6,600 — verify: `cat kit/.agents/skills/yass-*/SKILL.md | wc -w`
- [ ] Given the README, docs/skills.md, docs/monorepo.md, the `AGENTS.md` template and the 0.7.0 changelog, when read, then they agree with the playbooks on when criteria are written and what a revision takes — verify: tests/site.sh, and reading them

## Steps
<!-- Progress. Your working checklist: add, reorder and mark freely: [ ] not started, [/] in progress, [x] done, [-] dropped. -->
- [ ] `yass-plan`: criteria as far as you can see, and what `Delivers` means
- [ ] `yass-work`: cutting a later piece, and what a revision takes
- [ ] `yass-shape`: a card and a design doc on one change
- [ ] Bring the playbooks under 6,600 words
- [ ] The `AGENTS.md` template, README, docs/skills.md and docs/monorepo.md
- [ ] Changelog entry
- [ ] Scratch-repo runs, summarized in the Log

## Decisions
<!-- Progress. "- <decision> - <why> (<who>, <YYYY-MM-DD>)", appended as you go. -->
- M2 is one piece - its rules touch the same few playbook sections, and it lands as one pull request (claude, 2026-12-30; for review)
- With both a card and a design doc from elsewhere, the card keeps `source:` and the doc's origin goes in Decisions - `source:` holds one link, and the tracker workflow finds the card there (claude, 2026-12-30; for review)

## Log
<!-- Progress. Append before you stop, so anyone can resume:
### YYYY-MM-DD (<who>)
- Did: …
- Next: … -->
