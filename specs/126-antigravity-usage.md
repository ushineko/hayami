# 126 — Antigravity usage

**Issue**: #487

## Status: COMPLETE

## Executive Summary

Add Google Antigravity (`agy`) as a third usage provider beside Claude Code
(`CC`) and Codex (`CX`), following the provider-table pattern of spec 045.
When `agy` is on the user's `PATH`, hayami runs `agy usage --json` behind the
shared usage cache's two-minute gate (`usage-antigravity.json`), reduces the
reply to its quota groups and buckets, and draws them as `AG <group>` meters.
Antigravity reports two independent allowance pools: **Gemini Models**
(`AG gemini`) and **Claude and GPT models** (`AG 3p`, third-party). Both live
in the single cache file so concurrent panels make one `agy` call per TTL;
`AG gemini` is shown by default and `AG 3p` is off by default, configurable
in `settings.yaml` (`sectionSettings.usage.antigravityThirdParty`) and in
Preferences → Sections.

A reviewer should look first at `internal/antigravity` (the subprocess boundary
and normaliser), then at `internal/usage` (group-scoped windows and
breakdowns), and then at `internal/panel/usage.go` (provider table, group
filtering, and per-group breakdown lookup).

## Context

Antigravity's CLI (`agy`) exposes `agy usage --json`, which uses `agy`'s own
Google sign-in, consumes no model quota (`num_turns: 0`), requires no trusted
workspace, and works under a minimal `HOME` + `PATH` environment (so
`hayami-api` under systemd can run it). Its reply carries two independent
quota groups under `command.data.groups[]`:

- `Gemini Models` (`gemini-weekly`, `gemini-5h`)
- `Claude and GPT models` (`3p-weekly`, `3p-5h`)

Each bucket reports `remaining_fraction` (`0..1`, left) and an optional RFC
3339 `reset_time` (absent when unused). hayami's `usage.Window.Fraction` is
used (`1 - remaining_fraction`).

hayami draws one meter per account, its bar being the shortest window (`Span`).
Showing both groups under one `AG` account would break across every shell:
`leading()` breaks `Span` ties with strict `<` so `3p 5h` would never get a
bar; `spread()` and `strip()` skip windows matching the lead name so every
window would need a group prefix, widening the desktop card past 260 px,
shifting TUI `CC`/`CX` columns right, and truncating in Herdr's fixed 44 px /
36 px / 250 px dock columns.

Emitting one visual account per group (`AG gemini`, `AG 3p`) from a single
cache file (`usage-antigravity.json`) keeps standard `5h`/`7d` windows,
preserves every layout (desktop, TUI, Herdr), guarantees one `agy` invocation
per TTL across processes, and lets users toggle `AG 3p` live from the existing
cache without extra fetches.

## Requirements

- R1 **Provider table.** Add `ProviderAntigravity = "antigravity"`
  (`internal/usage/path.go`), `ShortAntigravity = "AG"`
  (`internal/usage/accounts.go`), and the Antigravity entry in
  `usage.providers` (`internal/usage/providers.go`) and `panel.usageProviders`
  (`internal/panel/usage.go`). Keep provider names out of non-table logic
  (spec 045 AC2). Update `usage.Displays()` to comma-join three or more
  providers (`"Claude, Codex or Antigravity"`). Tighten `account(suffix)` in
  `internal/usage/accounts.go` so a provider prefix matches only at the end
  of the suffix or before `-`.
- R2 **Subprocess boundary (`internal/antigravity`).** Run `agy usage --json`
  from `exec.LookPath("agy")` with constant arguments, a 15-second timeout,
  `cmd.Cancel` killing the process, a 1 MiB stdout ceiling (`io.LimitReader`),
  and stderr discarded (never forwarded to errors, UI, or logs). Return
  `ErrNotInstalled` when `agy` is absent. Read no Antigravity credentials.
- R3 **Normalisation (`internal/antigravity.Normalise`).** Parse the JSON
  reply and keep only `provider: "antigravity"` and `groups: [{id, name,
  buckets: [{window, utilization, resets_at}]}]`. Drop `conversation_id`,
  `response`, `usage`, and all descriptions. Reject non-object JSON,
  non-`"SUCCESS"` `status` when present, or missing/empty `groups`. Derive
  each group's short `id` from its bucket ID prefix (`gemini-5h` → `gemini`,
  `3p-weekly` → `3p`), sanitised to `[a-z0-9_-]`. Skip buckets without a
  finite `remaining_fraction`, clamp `remaining_fraction` to `[0, 1]`, and
  convert to `utilization = (1 - remaining_fraction) * 100`. Sanitize kept
  text through `safetext.Printable`.
- R4 **Decoders (`internal/usage`).** Add optional `Group string` on
  `usage.Window` and `usage.Limit` (empty for Claude and Codex). Add
  `usage.Antigravity` and `usage.AntigravityBreakdown`: map `"5h"` to
  `Name: "5h"`, `Span: 5 * time.Hour`, and `"weekly"` to `Name: "7d"`,
  `Span: 7 * 24 * time.Hour`; parse `resets_at` with `isoTime` (zero time
  when absent); clamp utilization to `0..100` (`Fraction` `0..1`); order
  shorter spans first (`5h` before `7d`). `AntigravityBreakdown` decodes
  resiliently (`keys`/`part`) and rejects non-object JSON.
- R5 **Single cache file, per-group accounts.** Cache under
  `usage-antigravity.json` + `.lock` behind the shared `usage.Cached` gate
  (`UsageTTL = 2 * time.Minute`). When `agy` is on `PATH` (checked per poll
  via `exec.LookPath`, not `sync.OnceValue`, so live installs and `PATH`-swapping
  tests work), `loadAntigravity` announces `{Provider: "antigravity", Name: ""}`
  and provides `fetchAntigravity`. When `agy` is absent, announce nothing and
  return no fetcher (existing cache files stay read-only; machines without
  `agy` stay silent). In `gather`, windows with a non-empty `Group` are
  labelled `usage.Account{Provider: a.Provider, Name: w.Group}.Label()`
  (`"AG gemini"`, `"AG 3p"`) and filtered by the provider's `showGroup`
  predicate.
- R6 **Third-party quota configurable, off by default.** Add
  `AntigravityThirdParty bool` (`json:"antigravityThirdParty,omitempty"`) to
  `config.UsageSettings`. Default `false`: `AG 3p` is hidden on cards, TUI,
  CLI, API, and drawers until enabled. Expose a checkbox in Preferences →
  Sections (Development block) that saves immediately and applies live to
  running panels and services (`panel.ApplySettings`).
- R7 **Per-group breakdown.** `cachedBreakdown(label)` resolves group-scoped
  labels (`"AG gemini"`, `"AG 3p"`) against the single `usage-antigravity.json`
  entry, returning only that group's limits, with turned-over limits filtered
  like other providers.
- R8 **Live GUI meter updates.** Update `internal/gui/gui.go` so toggling
  `AG 3p` (or gaining/losing any usage meter while running) adds missing
  `glance.Meter` instances via `Card.Add`, shows active meters, hides excess
  ones, wakes the usage source on `Apply`, and resizes the panel cleanly.
- R9 **Provider-aware login message.** Update `needsLogin` in
  `internal/panel/usage.go` to name the provider's display string rather than
  hardcoding Claude Code where appropriate, preserving existing Claude text.
- R10 **Fuzzing and documentation.** Add `FuzzNormalise`
  (`internal/antigravity/fuzz_test.go`) and `FuzzAntigravityPayload`
  (`internal/usage/fuzz_test.go`). Update `README.md` (sections table,
  `### Unreleased` changelog), `docs/architecture.md` (usage layer table and
  rule 9), `docs/threat-model.md` (B3, B4, B5), and
  `internal/panel/testdata/usage.golden`.

## Acceptance Criteria

- [x] `internal/antigravity` runs `agy usage --json` with fixed args, timeout,
      process-group isolation, `WaitDelay`, bounded stdout collector, and null
      stderr; `Normalise` strips non-quota fields, clamps fractions, derives
      unique bounded group IDs, handles missing `reset_time`, and rejects
      invalid/non-SUCCESS payloads; all fixtures use invented figures.
- [x] `usage.Antigravity` and `usage.AntigravityBreakdown` decode normalised
      payloads into `5h`/`7d` windows with accurate `Span` and `Group`, enforce
      the same group/bucket/ID bounds and sanitisation against forged cache
      files, and pass `TestEveryProviderHasABreakdown` and
      `TestAPayloadThatIsNotAnObjectIsAnError`.
- [x] `panel.Usage` announces and fetches Antigravity when `agy` is on `PATH`,
      stays silent when absent, emits `AG gemini` only by default, and emits
      both `AG gemini` and `AG 3p` when `AntigravityThirdParty` is enabled,
      making one fetch per TTL; `cachedBreakdown` returns scoped breakdowns for
      `"AG gemini"` and `"AG 3p"`.
- [x] Preferences, Sections includes the `AG 3p` toggle, unchecked by default,
      saving `sectionSettings.usage.antigravityThirdParty` on tap.
- [x] GUI `Panel.Draw` dynamically adds/shows/hides meters when meter count
      changes and wakes `Usage` on `Apply`.
- [x] `FuzzNormalise` and `FuzzAntigravityPayload` run cleanly via `go test`.
- [x] `make test` (`go test -race ./...`), `CGO_ENABLED=0` build of
      `hayami-tui`, `CGO_ENABLED=1` build of `hayami`, and `make lint` pass
      with 0 issues.
- [x] Adversarial security review completed for B3/B4/B5/B6 and all findings
      resolved with regression tests and documented in `docs/threat-model.md`.
- [x] Live verification in an isolated cache and config directory confirmed
      `hayami-tui readings --sections usage`, `--arrangement row --once`, and
      `detail` match `agy usage` at the same moment (with `AG 3p` off and on).
- [x] `README.md`, `docs/architecture.md`, and `docs/threat-model.md` updated.

## Threat model delta

- **B3 (Credentials & shared usage cache).** hayami reads no Antigravity
  credentials; `agy` uses its own Google sign-in. A new file
  `usage-antigravity.json` (plus `.lock`) is written in the shared usage cache
  directory (`0600`) under the existing non-blocking `flock` and two-minute
  gate, carrying only normalised group/window percentages and reset times
  (`conversation_id`, `response`, token usage, and descriptions are stripped
  before writing). Triggers B3 adversarial review.
- **B4 (What hayami parses).** New untrusted inputs: `agy usage --json` stdout
  (bounded to 1 MiB, parsed by `antigravity.Normalise`, fuzzed by
  `FuzzNormalise`) and `usage-antigravity.json` cache entries (parsed by
  `usage.Antigravity` and `usage.AntigravityBreakdown`, fuzzed by
  `FuzzAntigravityPayload`). Strings kept from the payload pass
  `safetext.Printable`.
- **B5 (What hayami does outside itself).** New subprocess: `agy usage --json`,
  found via `exec.LookPath("agy")` on the user's `PATH`, run as the user with
  constant arguments, a 15-second timeout, `Process.Kill` cancellation, no
  shell, and stderr discarded — matching `codex`. `agy` contacts Google's
  Antigravity service on its own login.
- **B6 (What hayami shows and prints).** Meter labels (`AG gemini`, `AG 3p`)
  and percentages/resets follow the same contract as Claude and Codex; no
  account email, conversation ID, token count, or home path enters the cache
  or output.

`docs/threat-model.md` is updated in the same PR.

## Risks & Assumptions

- **Older hayami builds sharing the cache:** `account()` in older builds treats
  any unknown `usage-<suffix>.json` as Claude (`CC antigravity`). The two
  legacy Python tools do not list the cache directory and are unaffected.
  Upgrade/restart running hayami instances (`hayami`, `hayami-tui`,
  `hayami-api`) together.
- **Unobserved `agy` failure outputs:** Signed-out, API-key-only, offline, and
  rate-limited JSON shapes have not been captured. Any non-zero exit, non-JSON
  output, non-`"SUCCESS"` status, or empty `groups` is treated as a fetch
  error, leaving the last good cached reading intact and moving the cache gate.
- **Rollback:** Revert the PR and optionally delete `usage-antigravity.json`
  and `usage-antigravity.lock` from the usage cache.

## E2E Test Plan

1. With `agy` installed and signed in, run `hayami-tui readings --sections usage`
   and `hayami-tui --sections usage --arrangement row --once` with default
   settings; compare `AG gemini` 5h/7d figures and resets against `agy usage`
   at the same moment, and confirm `AG 3p` is absent.
2. Enable `sectionSettings.usage.antigravityThirdParty: true` in a throwaway
   settings file (`XDG_CONFIG_HOME`), re-run `hayami-tui readings --sections usage`
   and `--once`, and confirm both `AG gemini` and `AG 3p` appear without
   triggering a second fetch inside the 2-minute cache gate.
3. Run `hayami-tui doctor` and confirm `usage` reports `ok` with `AG gemini`
   detail breakdown intact.

## Verification

- **Unit & race suite (`make test` / `go test -race ./...`)**: every package
  passed, including `internal/antigravity`, `internal/usage`, `internal/panel`,
  `internal/prefs`, `internal/gui`, `internal/api`, `internal/cli`,
  `internal/tui`, `tests/structure`, and root `readme_test.go`.
- **Linter (`make lint`, `golangci-lint v2.12.2`)**: `0 issues`.
- **Fuzzers**: `FuzzNormalise` (`internal/antigravity`) and
  `FuzzAntigravityPayload` (`internal/usage`) ran cleanly with no crashes.
- **Builds**: both `CGO_ENABLED=0` `hayami-tui` and `CGO_ENABLED=1` `hayami`
  (`-tags migrated_fynedo`) built cleanly.
- **Adversarial security review (B3/B4/B5/B6)**: independent review against
  `docs/threat-model.md` identified 8 weaknesses (descendant holding
  stdout/stderr, oversized stdout pipe deadlock, forged cache bypassing
  `Normalise` ceilings/sanitisation, two-pass `cachedBreakdown` shadowing and
  `break` bug, named-file fetch amplification, `uniqueID` collisions, large
  unmarshal error reflection, and reserved window names). All 8 were fixed and
  covered by regression tests.
- **Live verification (isolated `XDG_CACHE_HOME` / `XDG_CONFIG_HOME`)**:
  compared `hayami-tui readings --sections usage`,
  `hayami-tui --sections usage --arrangement row --once`, and
  `hayami-tui detail "usage/AG gemini"` / `"usage/AG 3p"` against `agy usage`
  at the same moment. Confirmed `AG gemini` 5h/7d percentages and reset times
  matched `agy usage`, `AG 3p` was hidden by default, enabling
  `sectionSettings.usage.antigravityThirdParty: true` showed `AG 3p` from the
  existing `usage-antigravity.json` cache file without re-fetching, and
  `ProviderAntigravity` appears only in the provider tables and constants
  (spec 045 AC2).
