# Design doc first, criteria late

## Why

Most work starts as a freeform prompt and grows by building and reacting, and that stays the default: nothing here asks for a design doc, or for a change at all. Some requests are complex enough that an engineer wants to think them through in a design doc first. Today YASS gets in the way in two places.

- **A design doc gets written twice.** Starting a large change from one means rewriting it as `prd.md`, the Approach in `plan.md`, and `design.md`. The PRD isn't the problem; the transcription is.
- **Criteria are written for work nobody can judge yet.** `yass-plan` writes Given/when/then for every milestone before anything is built. This repo has 13 `yass: revise …` commits, clustered on its large changes, each a pull request of its own.

## Who it's for, and what success is

- **An engineer who wrote a design doc** starts a change from it without rewriting it, and without losing the outcome framing a PRD gives.
- **Anyone who starts from a product problem** shapes a PRD exactly as today.
- **Anyone who starts from a bare prompt** takes no more steps than today.
- **An agent building a large change** commits up front only to outcomes, and to detail when it can see it.

## The test for every rule below

A rule earns its place only if it removes ceremony, or tells the agent something about the tool that it couldn't work out for itself. Nothing here says how to think, what to ask, or in what order. Where a rule would only compensate for a trap in the tool, the tool is fixed instead. Models keep getting better, so the playbooks should end up shorter than they are now.

## What changes

### 1. A design doc goes in as written, and carries the PRD's ground

- A PRD and a design doc are two layers, not alternatives. A PRD frames outcomes: why, for whom, what success is, what is out of scope. A design doc works out how, with enough what and why to motivate it. A change can have either or both, and neither is rewritten into the other.
- When the human already has a design doc, it becomes the change's `design.md` as written, in whatever layout they chose.
- The outcome layer is never skipped. A design doc that leads a change either links a PRD or covers what the PRD template asks: why, who it's for and what success is, what it does, what is out of scope, and for large work the milestones. `yass-shape` reads the doc against that template and asks for whatever is missing; the answers go in the doc.
- The PRD template is the one definition of that ground. The playbook says what must be covered, never the layout or how to ask.
- The PRD path is unchanged: `yass-shape` still shapes a `prd.md` when work starts from a problem, with its requirement IDs and milestones.
- `plan.md` holds what neither doc has: criteria and piece order.
- The playbooks say "the change's intent files" where they name `prd.md`, so an agent building a piece opens the design doc.
- `yass-shape`'s "start from what exists" also takes a prototype. Work that began as prompts and code can be written down once it turns out to be complex, not before.
- The doc has one home: it is moved into the change folder, and a doc from somewhere else leaves its link in `source:`.

`yass new` doesn't change. A design-led change starts with `yass new "<title>" --design` and gains a `plan.md` when it needs milestones, which already makes it a large change that takes pieces. Any criteria already in its `change.md` move to `plan.md` at that point, because finished pieces only tick criteria there. `--large --design` still creates all three files, for a change with both layers.

One CLI change: checkboxes in `design.md` and `prd.md` stop counting as progress. Today a leftover `- [ ] TODO` in an adopted doc blocks archiving.

### 2. Criteria go as far as you can see

- `yass-plan` writes criteria at the resolution that is honestly known, the same rule 0.7.0 set for pieces. The floor is one outcome per milestone that a person can judge true or false, taken from the PRD's ground. Where the detail is already clear, it is written; nothing forbids it.
- Detail that isn't known yet is written in a piece when the piece is cut. Later pieces may land with their code, as 0.7.0 already allows.
- Every requirement is still covered by a criterion, but by the time its milestone is built, not before the first line of code.
- Something you would have to see to judge is built and shown before it becomes a criterion.
- One fact about the tool, stated where pieces are described: `Delivers AC2` tells YASS that AC2 is finished once this piece is. A piece that only moves a milestone forward doesn't claim it.

### 3. Revising costs what it protects

- The rule stands: intent never changes in the same commit as code.
- A piece that is cut in this pull request, inside a change whose plan has already merged, is still a draft. Revising its Goal or Acceptance takes its own commit on the same branch and nothing more. A new change's Goal and plan are not drafts in this sense: they are still approved before the code.
- For intent that has merged, the human's reaction in the conversation is the approval. It is recorded in Decisions under their name, and the edits land as one revision when the loop settles, covering what they reacted to.

## Out of scope

- A new mode, playbook, flag or CLI state.
- Changing the PRD path, `yass new`, or requirement IDs.
- A required layout for a design doc. What it must cover is the PRD template's; how it is laid out is the author's.
- Scripted questions in `yass-shape`. The interview was built and then dropped (ce41fce).
- A special procedure for open questions. An agent reading a design doc can tell what is settled from what is hedged, and the existing rules for unattended work already say when to stop.
- Changing the hook, which already behaves as section 3 needs.
- This repo's installed `AGENTS.md`. Edits go to `kit/` and `internal/yass/templates`; the next release's `yass upgrade` brings the installed copy along.

## Milestones

- **M1, a design doc leads a change.** Given a design doc, an agent following the playbooks produces a change whose `design.md` is that doc as written, with the PRD's ground covered in it or linked from it, and an agent building one of its pieces reads it. Given a product problem and no design doc, the same playbooks produce the `prd.md` they do today.
- **M2, criteria late and revisions cheap.** An agent planning a three-milestone change commits up front only to what it can see, and the change does not read as done while a milestone has work left.

## How it lands

One change, design-led itself: this file is its `design.md`. Three pull requests, stacked and squash-merged bottom up.

1. **The plan.** The change folder: `change.md` with its Goal, this doc, `plan.md` with the two outcomes, and M1's pieces. No code.
2. **M1.** The checkbox change with `tests/e2e.sh`; `yass-shape`, `yass-plan` and `yass-work` in `kit/`; the `design.md` template, whose comment says to cover the PRD's ground when there is no `prd.md`; the other templates and `README.md`, `docs/skills.md`, `site/index.html` where they describe a large change as always having a PRD; a 0.7.0 changelog entry, with a Migrating note that boxes in a `prd.md` or `design.md` no longer count and belong in `plan.md`.
3. **M2.** The criteria and revision text in `yass-plan`, `yass-work`, the `agents.md` template and `docs/monorepo.md`; the changelog entry; the archive as its last commit.

Checked by: `tests/e2e.sh` and `tests/site.sh`; for each milestone, an agent run through the changed playbooks in a scratch repo three times, from a design doc, from a product problem and from a bare prompt, to confirm the PRD path is unchanged and the prompt-and-build path gained no steps; and the playbook word count, 6,600 today, which should come out lower.

## Open questions

- Whether stating what `Delivers` means is enough to stop an agent claiming an outcome early. The scratch-repo run for M2 answers it. If it isn't, the fix is in the CLI, in a later change.
- How much of the README's file tree and ceremony gradient to rewrite, against adding a line to each.

## Options considered

- **PRD and design doc as alternatives, or as layers.** Layers. All nine large changes in this repo's archive have a `prd.md` and six also have a `design.md`; none is design-only. The two also change for different reasons: a PRD when you learn about users or scope, a design when you learn about the system.
- **A design doc's required content as its own list, or the PRD template.** The PRD template. One definition, already maintained, and it keeps the two layers in step.
- **Change what `yass new --large --design` creates, or leave it.** Leave it. A design-led change can start small and grow, and the three-file form is the one this repo has used most.
- **Sharpen criteria in `plan.md` at each milestone, or put the detail in pieces.** Pieces: reaching a milestone then needs no plan revision and no intent pull request.
- **Tell agents to strip checkboxes from an adopted doc, or stop counting them.** Stop counting them. No PRD or design file in the archive or the examples has one, and a rule that only works around the tool is one more thing to remember.
- **Require a list of open questions and treat the rest as settled, or leave it to the reader.** Leave it. The list was a required section, a confirmation step and a procedure, and it made agents more literal about everything not on it.
- **Make intent cheaper to change, or commit to it later.** Later. The separation of intent from code is what review and `yass-log` rest on.

## Checked

In scratch repos with yass 0.7.0-rc.1, before any of this was built:

- A change with `change.md`, `design.md` and `plan.md` and no `prd.md` is listed as large, and its `AC` boxes are counted.
- A change made with `yass new --design` becomes large when a `plan.md` is added, and takes pieces.
- The hook passes a new piece folder committed with code, flags that piece's Acceptance edited alongside code in a later commit, and passes the same edit in a commit of its own.
- One finished piece naming AC1 and AC2 in `Delivers` makes the change read as done, and `yass archive` accepts it.
- A leftover checkbox in `design.md` becomes the change's `next:` and stays open.
