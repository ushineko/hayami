# 124 — the Keychain before a file beside it

**Issue**: #478

## Status: COMPLETE

## Executive Summary

On macOS the usage section said "needs a login" while Claude Code on the same
Mac was signed in. The Mac had both stores: Claude Code's login Keychain item,
current, and a `~/.claude/.credentials.json` from 16 December. Spec 101 used
the Keychain only when there was no file, so hayami refreshed with a token
Claude Code no longer used, and the token endpoint refused it.

The default store on macOS is now the one Claude Code uses:

- the Keychain item when it can be read;
- the file when the item cannot be read, as from a process started over
  ssh. The file is then read and never refreshed, so such a process neither
  spends a token Claude Code may hold nor records a refused login for every
  viewer.

A reviewer should look first at `DefaultStore` in `internal/claude/store.go`,
then at `NoRefresh` in `Refresh` and in `fetchClaude`
(`internal/panel/fetch.go`).

## Context

Spec 101 (R1) made the Keychain the default store on macOS "when
`~/.claude/.credentials.json` is absent. When the file is present, nothing
changes", so a machine that still had the file kept using it. Claude Code
moved its macOS credentials into the Keychain and reads them from there first.
Once both exist, the file is one Claude Code no longer refreshes, and hayami
was reading it:

- The Keychain item `Claude Code-credentials` was written by Claude Code on
  25 December.
- The file was created and last written on 16 December. Both programs replace
  the file through a rename, so its dates do not say which of them wrote it.
- The last usage reading was from 15 December. Every refresh after that sent
  the file's refresh token, which the endpoint refused (`login_refused_at`,
  spec 089).

A Keychain item can be there and still unreadable. Over ssh the login
Keychain is locked. Looking an item up without its secret works there, and
reading or writing the secret fails (`security` exits 36). Claude Code uses
the file when it cannot use the Keychain, so over ssh the file can be the
store in use.

## Requirements

- **R1** On macOS, the default store is the Keychain item when its secret can
  be read now.
- **R2** Otherwise, when `~/.claude/.credentials.json` exists, the default
  store is the file:
  - with no Keychain item, it is refreshed like any file;
  - with an item that cannot be read, it is read and never refreshed
    (`NoRefresh`). `Refresh` refuses it, and a token of its that the server
    rejects is reported as the locked Keychain (`ErrKeychainLocked`), not as
    a refused login.
- **R3** Otherwise, the default store is the Keychain, so a locked Keychain
  with no file reports its read error rather than looking like no account.
  With no item and no file there is no default store.
- **R4** Off macOS nothing changes: the file, and the Keychain is never asked.
- **R5** The readability check drops the secret it read at once. It is never
  logged, printed or kept.

## Threat model delta

**B3 Credentials.** What changes is which store hayami reads and writes on
macOS when both exist. For the attacker:

- **Same-account program.** It could already write either store and the
  cache. A file it plants beside a readable Keychain item is no longer read.
  One planted while the Keychain is locked is read, and not refreshed.
- **No attacker, a locked Keychain.** The fallback could spend a token the
  Keychain holds, or be refused for one Claude Code spent and record "needs a
  login" for every viewer. The review found both, and `NoRefresh` closes them
  (R2).
- **No account boundary is crossed.** Both stores are the account's own.

`docs/threat-model.md` B3: the store order and `NoRefresh` under Defences,
the shared cache entry and the 30 s check under Accepted, #479 under Open
findings, the review in the red-team table and under "Checked".

## Adversarial review

One reviewer was given the change and B3's attackers, and asked also for ways
to lose a login with no attacker. A separate pass then tried to refute each
path against the code. Neither found an attacker gain across a boundary, and
neither refuted any of the three paths:

- **F1 and F2, fixed by R2's `NoRefresh`.** A process that could not read
  the Keychain refreshed from the stale file. It was refused and recorded
  "needs a login" for every viewer of the shared cache (F1). If the two
  stores ever shared a valid refresh token, it could also spend the one the
  Keychain held (F2).
- **F3, filed as #479.** It is older than this change. A Keychain write-back
  that fails, because the Keychain locked during the token request, drops
  the rotated token.
- **Accepted, in the threat model:** the shared gate moved by a locked
  process's failure; the check's wait on a locked Keychain; a spent item next
  to a live file reading as "needs a login".

## Acceptance Criteria

- [x] With a readable Keychain item and a file beside it, the default store is
  the Keychain (R1; `TestOnMacOSTheKeychainComesBeforeAFileBesideIt`,
  falsified against the old rule).
- [x] With the item there but unreadable and a file, the default store is the
  file, not refreshed (R2;
  `TestOnMacOSALockedKeychainLeavesTheFileUnrefreshed`, falsified against a
  check by presence alone).
- [x] With no item and a file, the file, refreshed (R2;
  `TestOnMacOSTheFileIsTheStoreWhenTheKeychainHasNoItem`).
- [x] With a readable item and no file, the Keychain
  (`TestOnMacOSTheKeychainIsTheStoreWithNoFile`); with an unreadable item and
  no file, still the Keychain (R3;
  `TestOnMacOSALockedKeychainWithNoFileIsStillTheStore`); with neither, no
  default store (R3; `TestOnMacOSWithNeitherThereIsNoDefaultStore`).
- [x] A `NoRefresh` store whose token has expired asks nothing and writes
  nothing, and its error is not a refused login
  (`TestAFileInPlaceOfALockedKeychainIsNotRefreshed`, falsified without the
  guard in `Refresh`). One whose token the server rejects is not a refused
  login either
  (`TestAFileInPlaceOfALockedKeychainWhoseTokenIsRejectedIsNotARefusedLogin`,
  falsified without the mapping in `fetchClaude`). Without `NoRefresh`, a
  rejected token is still one (`TestAFileWithNoKeychainBesideItIsStillARefusedLogin`).
  (R2)
- [x] Against the real Keychain, in a login session on the Mac through a
  one-off launchd job: an item this program may read is readable and a
  missing one is not (`TestTheRealKeychainSaysWhetherAnItemCanBeRead`), and
  the existing round-trip and not-found tests still pass.
- [x] Off macOS the existing store tests pass unchanged (R4; `make test`).
- [x] The readability check drops what it read (R5; `keychainCanRead`, and
  the review's "Checked").
- [x] The adversarial review (B3) is done and `docs/threat-model.md` updated.
- [x] On the Mac, after the release: the service, in the login session, reads
  the Keychain and the usage section has a current reading; `hayami-tui` run
  over ssh, with the Keychain locked, reads the file and does not record a
  refused login. (0.26.8, 2026-12-25; see "E2E results".)

## Risks & Assumptions

- **Claude Code's order.** It is assumed that Claude Code on macOS reads the
  Keychain first and uses the file only when it cannot use the Keychain. If it
  ever preferred the file, the two would disagree again where both exist.
- **A Keychain prompt.** The first time hayami reads Claude Code's item, macOS
  may ask whether it may. Until it is answered the read fails, so the item
  counts as unreadable, and the file is read and not refreshed if there is
  one.
- **One more read.** Choosing the store reads the secret once, and the store's
  read reads it again: two `security` calls where there was one, at most each
  poll.
- **Rollback.** Revert the commit; the store is chosen as spec 101 chose it.

## E2E Test Plan

- **The Mac, the service.** Install the release's `hayami-tui` and update the
  service (`hayami-tui api-service install`), then `hayami-tui api get
  /v1/sections/usage`: no "needs a login" absence and a current `fetched_at`.
  Covers R1.
- **The Mac, over ssh.** `hayami-tui doctor --sections usage` from an ssh
  session, with the stale file in place: it reads the file and reports the
  locked Keychain, and the shared cache gains no `login_refused_at`. Covers
  R2.

### E2E results

0.26.8 on the Mac, 2026-12-25 (UTC), with the stale file from #478 still in
place:

- **The service (R1).** Updated with `hayami-tui api-service install`. When
  the gate opened at 07:26, the service read the Keychain and fetched: the
  cache's `fetched_at` moved from 15 December to 07:26:22, its
  `login_refused_at` was cleared, and `/v1/sections/usage` had no absences.
  It fetched again at 07:30:25, also with no refusal. No Keychain prompt was
  shown.
- **Over ssh (R2).** `hayami-tui doctor --sections usage`, run as the gate
  opened at 07:28:23 so that it made the fetch itself. It reported "CC ultra:
  not refreshed", with `ErrKeychainLocked`'s text, beside the figures it had.
  The cache's `login_refused_at` stayed null. Its failure moved the shared
  gate by two minutes, as the threat model records under Accepted.

### Prod visibility

Not applicable: a desktop program, observed on the machines it runs on.
