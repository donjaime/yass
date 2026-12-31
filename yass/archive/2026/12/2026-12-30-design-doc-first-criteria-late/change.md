---
platforms: [all]
source: 
follows: 
blocked:
created: 2026-12-30T17:17:16Z
archived: 2026-12-31T14:21:34Z
---
# Design doc first, criteria late

## Goal
<!-- Intent. What is true when this change is finished, in a paragraph. Edit it only in a commit without code. -->
A design doc can lead a change: it goes in as written, covers what a PRD would (or links one), and nobody rewrites it. Acceptance criteria are written only as far as anyone can see, and changing one's mind costs no more than it protects. Prompt-and-build stays the default and gains no steps, work that starts from a product problem still gets its PRD, and the playbooks come out shorter than they went in. The detail is in design.md (why, what and how) and plan.md (acceptance and pieces).

## Decisions
<!-- Progress. "- <decision> - <why> (<who>, <YYYY-MM-DD>)", appended as you go. -->
- A design doc is optional, and a freeform prompt-and-build path stays the default - most work starts as a prompt and grows by building and reacting (Jaime, 2026-12-30)
- Nothing that handcuffs the agent, and no rule a better model wouldn't need - models keep improving, so the playbooks should get shorter, not longer (Jaime, 2026-12-30)
- PRDs are not regressed: a PRD frames outcomes, and a design doc blends the how with the what and why, so a design doc that leads a change links a PRD or covers what one includes (Jaime, 2026-12-30)
- The direction in design.md is approved, for building locally; each pull request is shown to Jaime before it's pushed (Jaime, 2026-12-30)
- M1 is one piece - it lands as one pull request, and a piece is a pull request's worth (claude, 2026-12-30; for review)
- This file has no Acceptance or Steps of its own - the criteria are in plan.md, where finished pieces tick them, and each piece keeps its own steps (claude, 2026-12-30; for review)

## Log
<!-- Progress. Append before you stop, so anyone can resume:
### YYYY-MM-DD (<who>)
- Did: …
- Next: … -->
