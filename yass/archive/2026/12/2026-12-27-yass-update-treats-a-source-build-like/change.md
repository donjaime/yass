---
platforms: [all]
source: 
follows: 2026-10-08-yass-update-the-binary-updates-itself
blocked:
created: 2026-12-28T03:13:42Z
archived: 2026-12-28T03:19:55Z
---
# yass update treats a source build like any other install

## Goal
Trying YASS from source follows the same flow as using a release: install it (`go install`, or a clone build and `install.sh`), run `yass init` or `yass upgrade` in a repo, and run `yass update` to pick up something newer. Today the last step breaks for a source build: `yass update` fails when the build is ahead of the latest release, refuses to install a newer release, and sends people on a release binary after a version that was never released when a repo's YASS files were written by a source build. When this is finished, `yass update` treats a source build like any other install: it installs a newer release over it, says so plainly when there is nothing newer, and never asks for a release that doesn't exist. This reverses R8 of the change it follows, which left source builds alone.

## Acceptance
- [x] AC1 Given a source build newer than the latest release, when `yass update` or `yass update --check` runs, then it says this yass is ahead of the latest release, installs nothing and exits 0 — verify: e2e (a pseudo-version build against an older latest release)
- [x] AC2 Given a source build and a newer release, when `yass update` runs, then it installs that release in place, verified as for a release build, and says it replaced a source build — verify: e2e (a clone build and a `go install` build, each replaced; the installed binary runs at the release's version)
- [x] AC3 Given a source build and a newer release, when `yass update --check` runs, then it says what would be installed and that it would replace a source build, and changes nothing — verify: e2e
- [x] AC4 Given a source build and nothing newer to install, then `yass update` also prints how to pick up newer source: `go install …` for a `go install` build, or pull, build and `./install.sh` for a clone build — verify: e2e (both kinds)
- [x] AC5 Given a repo whose YASS files were written by a source build newer than the binary, then `yass update` doesn't try to install that version: it says the files came from a source build, and installs the latest release only when that is newer than the binary — verify: unit (the plan) and e2e (a release binary in such a repo)
- [x] AC6 Given the same repo, then `yass status`'s version note and `yass upgrade`'s refusal say the files came from a source build and how to get one, instead of saying `yass update` gets that version — verify: e2e
- [x] AC7 Given an explicit `--version` older than the binary, then `yass update` still refuses to downgrade, for source and release builds alike — verify: e2e
- [x] AC8 Given `docs/install.md`, `README.md`, `docs/skills.md` and the `yass-update` playbook, then they describe one flow for source and release installs, and no longer say a source build isn't replaced — verify: manual: read each for "isn't replaced" and "won't replace"; `tests/site.sh` passes

## Steps
- [x] Plan the update for source builds: ahead of the latest release is not an error; a source-build stamp is never a target
- [x] Install a release over a source build, and say so
- [x] Print how to pick up newer source when nothing is installed
- [x] Reword the status note and the upgrade refusal for source-build stamps
- [x] Unit tests for the plan; e2e for each criterion
- [x] Docs and the yass-update playbook
- [x] Changelog entry

## Decisions
<!-- Progress. "- <decision> - <why> (<who>, <YYYY-MM-DD>)", appended as you go. -->
- Source builds follow the same flow as releases, with no separate tooling in the repo - people should be able to try YASS from source as well as from a release, and `install.sh` already installs a clone build (Jaime, 2026-12-27)
- `yass update` installs a newer release over a source build by default, with no flag - it is the same flow, `yass update` is already an explicit request, and `--check` shows the plan first; this reverses R8 of 2026-10-08-yass-update-the-binary-updates-itself (Jaime, 2026-12-27)
- Upgrading several repos at once is left out - release users run `yass upgrade` per repo too, so it isn't a source-build problem (claude, 2026-12-27; agreed in conversation)
- A version counts as a source build's when it is a pseudo-version, carries build metadata (`+dirty`, a snapshot) or ends in `-dev`; a pre-release like `0.2.0-rc.1` is still a release - those are the versions no release is published under, so they are the ones `yass update` must never go looking for (claude, 2026-12-27)
- The hint for a clone build also names `go install …@main` - a `go install` from main carries a pseudo-version too, so the binary can't tell the two apart (claude, 2026-12-27)
- With `--latest`, a source build past the latest release is "ahead, nothing to install" and exits 0 as well; only an explicit older `--version` is refused - `--latest` asks for the newest there is, which isn't a request to downgrade (claude, 2026-12-27)

## Log
### 2026-12-27 (claude)
- Did: `yass update` plans, installs and reports for source builds (`update.go`); `yass status`'s note and `yass upgrade`'s refusal name the commit to build when a source build wrote the files (`upgrade.go`); unit tests for the plan and e2e for every criterion; `docs/install.md`, `README.md`, `docs/skills.md`, the `yass-update` playbook and an Unreleased changelog entry. `go test ./...`, `tests/e2e.sh` (727 pass), `tests/examples.sh` and `tests/site.sh` pass. A build from this branch run against the real releases says it is ahead of 0.6.1 and exits 0.
- Next: nothing; archived with this pull request.
