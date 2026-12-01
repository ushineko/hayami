# 119 — The Fyne fork on a newer base

**Issue**: #431

## Status: COMPLETE

## Executive Summary

The desktop panel builds against the fork's `v2.9.0-ushineko.5`: Fyne
`develop` at a01a7aa, 143 commits past the old base, with the fork's fixes
rebased onto it and eight more. The panel's own memory falls from about
180 MB to about 104 MB at rest. Look first at `go.mod`, then the B7
"Accepted" paragraph in `docs/threat-model.md`.

## Context

Spec 084 put the panel on `github.com/ushineko/fyne` at `v2.8.3-ushineko.4`,
later `.5`, on Fyne `develop` at b655332. The fork has since been measured
in a benchmark of the same card in GTK, Qt and Fyne (guibench), which found
where Fyne's memory goes:

- A theme change leaked its fonts: each settings change parsed the fonts
  again and kept the old faces in the shaper, the glyph atlas and the
  parsed-font cache.
- A widget taken out of a window stayed registered, with its renderer, for a
  minute after it was last drawn, and the canvas caches never gave back their
  map space.
- Each text style parsed five fonts when first measured: the theme's, the
  default font, the emoji and symbol fonts and the locale's system font,
  though the fallbacks are only asked for runes the theme's font lacks. In a
  window of labels, 18 MB of a 31 MB live heap was fallback fonts.
- A picture no bigger than where it is drawn was resampled to its own size.
- `golang.org/x/image` v0.24.0, which Fyne required, has four advisories in
  its TIFF decoder that Fyne reaches.

The fork was rebased onto `develop` at a01a7aa as `v2.9.0-ushineko.1`, with
the font and cache-space fixes; upstream had taken the font cache key fix
(fyne-io/fyne#6642), so that commit went. The removed widgets, `x/image`,
the resampling and the fallback fonts followed as `.2` to `.5`. Upstream
`develop` had none of these fixes on 2026-11-30.

## Requirements

- R1 `fyne.io/fyne/v2` is required at a01a7aa and replaced by the fork at
  `v2.9.0-ushineko.5`; fynedesygn stays at 0.1.126.
- R2 `go.mod` says what the fork carries and when the `replace` goes.
- R3 The translucent panel's text does not lower the window's alpha below the
  card it is drawn on (spec 084's R3).
- R4 `cmd/hayami-tui` still builds with `CGO_ENABLED=0`.
- R5 `make vuln`'s second scan reads upstream Fyne at the new base.

## Acceptance Criteria

- [x] R1, R2: `go.mod`; `go mod verify` passes; `go version -m` on the built
      panel names the fork at `v2.9.0-ushineko.5` and Fyne at a01a7aa.
- [x] R3: a picture of the real window on each build: the same card alpha
      (206) and the pixels below it within a few hundred of `main`'s.
      (E2E 1: 24,139 against 24,106.)
- [x] R4: built with `CGO_ENABLED=0`.
- [x] R5: the required version is a01a7aa's, so the copy without the
      `replace` downloads and scans it; both scans pass. (The second scan
      copies the git index: run with `go.mod` staged, it named a01a7aa.)
- [x] Tests with the race detector, lint and `make vuln` pass.
- [x] B7's adversarial review run; what survives filed, what is refuted under
      "Checked". (`make vuln` reading the index filed as #432; the rest in
      the red-team table and "Checked".)

## Threat model delta

B7. The fork moves to a newer upstream base: 143 more upstream commits, not
reviewed here, and the fork's own commits change from five to twelve, each
with its tests in the fork. The ways in are unchanged: one `replace` to a tag,
held by `go.sum` and the checksum database, with no ruleset on the fork. The
B7 paragraph's base and count are updated in the same PR.

## Risks & Assumptions

- The base is still an untagged `develop` commit, now 622 past v2.8.2, and a
  large change to the painter and the canvas caches since b655332.
- A removed widget's renderer is now destroyed at the next canvas sweep, at
  most 10 s after it left the window, instead of a minute after it was last
  drawn. A widget put back gets a new renderer, as it already did after the
  minute.
- Fallback fonts load when a rune first needs one, during a paint. Text in a
  script or emoji the theme's font lacks pays that parse the first time it is
  drawn, as the locale's font search already did.
- The fork's tests cover each fix; three of the fork's GLFW window tests fail
  on this machine on plain upstream as well.
- Rollback: revert the commit; the panel returns to `v2.8.3-ushineko.5`.

## E2E Test Plan

1. Build `cmd/hayami` at this commit and at `main`, run `tools/screenshot.sh
   --what panel` with each, and compare alpha by region. (R3)
2. Run each build from a throwaway copy of the settings for two minutes and
   read its own memory (`Pss_Anon`) at 60 s and 120 s, twice.

### Results (2026-12-01, the desk)

1. Both pictures show the same panel. Card alpha 206 on both; pixels between
   transparent and the card's alpha 24,106 on `main` and 24,139 here, the
   difference being the readings' changed text.
2. Own memory at 120 s: `main` 181.2 and 179.8 MB, this branch 106.2 and
   103.8 MB. Transparent huge pages fall from about 110 MB to 46 MB with the
   smaller heap.

### Prod visibility

Not applicable: a desktop program with no telemetry.
