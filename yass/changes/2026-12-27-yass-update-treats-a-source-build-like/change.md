---
platforms: [all]
source: 
follows: 2026-10-08-yass-update-the-binary-updates-itself
blocked:
created: 2026-12-28T03:13:42Z
---
# yass update treats a source build like any other install

## Goal
Trying YASS from source follows the same flow as using a release: install it (`go install`, or a clone build and `install.sh`), run `yass init` or `yass upgrade` in a repo, and run `yass update` to pick up something newer. Today the last step breaks for a source build: `yass update` fails when the build is ahead of the latest release, refuses to install a newer release, and sends people on a release binary after a version that was never released when a repo's YASS files were written by a source build. When this is finished, `yass update` treats a source build like any other install: it installs a newer release over it, says so plainly when there is nothing newer, and never asks for a release that doesn't exist. This reverses R8 of the change it follows, which left source builds alone.

## Acceptance
- [ ] AC1 Given a source build newer than the latest release, when `yass update` or `yass update --check` runs, then it says this yass is ahead of the latest release, installs nothing and exits 0 — verify: e2e (a pseudo-version build against an older latest release)
- [ ] AC2 Given a source build and a newer release, when `yass update` runs, then it installs that release in place, verified as for a release build, and says it replaced a source build — verify: e2e (a clone build and a `go install` build, each replaced; the installed binary runs at the release's version)
- [ ] AC3 Given a source build and a newer release, when `yass update --check` runs, then it says what would be installed and that it would replace a source build, and changes nothing — verify: e2e
- [ ] AC4 Given a source build and nothing newer to install, then `yass update` also prints how to pick up newer source: `go install …` for a `go install` build, or pull, build and `./install.sh` for a clone build — verify: e2e (both kinds)
- [ ] AC5 Given a repo whose YASS files were written by a source build newer than the binary, then `yass update` doesn't try to install that version: it says the files came from a source build, and installs the latest release only when that is newer than the binary — verify: unit (the plan) and e2e (a release binary in such a repo)
- [ ] AC6 Given the same repo, then `yass status`'s version note and `yass upgrade`'s refusal say the files came from a source build and how to get one, instead of saying `yass update` gets that version — verify: e2e
- [ ] AC7 Given an explicit `--version` older than the binary, then `yass update` still refuses to downgrade, for source and release builds alike — verify: e2e
- [ ] AC8 Given `docs/install.md`, `README.md`, `docs/skills.md` and the `yass-update` playbook, then they describe one flow for source and release installs, and no longer say a source build isn't replaced — verify: manual: read each for "isn't replaced" and "won't replace"; `tests/site.sh` passes

## Steps
- [ ] Plan the update for source builds: ahead of the latest release is not an error; a source-build stamp is never a target
- [ ] Install a release over a source build, and say so
- [ ] Print how to pick up newer source when nothing is installed
- [ ] Reword the status note and the upgrade refusal for source-build stamps
- [ ] Unit tests for the plan; e2e for each criterion
- [ ] Docs and the yass-update playbook
- [ ] Changelog entry

## Decisions
<!-- Progress. "- <decision> - <why> (<who>, <YYYY-MM-DD>)", appended as you go. -->
- Source builds follow the same flow as releases, with no separate tooling in the repo - people should be able to try YASS from source as well as from a release, and `install.sh` already installs a clone build (Jaime, 2026-12-27)
- `yass update` installs a newer release over a source build by default, with no flag - it is the same flow, `yass update` is already an explicit request, and `--check` shows the plan first; this reverses R8 of 2026-10-08-yass-update-the-binary-updates-itself (Jaime, 2026-12-27)
- Upgrading several repos at once is left out - release users run `yass upgrade` per repo too, so it isn't a source-build problem (claude, 2026-12-27; agreed in conversation)

## Log
<!-- Progress. Append before you stop, so anyone can resume:
### YYYY-MM-DD (<who>)
- Did: …
- Next: … -->
