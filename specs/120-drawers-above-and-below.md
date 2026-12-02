# 120 — drawers above and below the cards

**Issue**: #435

## Status: INCOMPLETE

## Executive Summary

(Filled in before the PR.)

## Context

Today a drawer opens beside the card stack, on the right, on the left, or on
whichever side has room (spec 060 R16, fynedesygn specs 068, 079, 082). A row
of drawers makes the panel wider and Fill widens the row out to the screen's
edge (spec 090). This shape suits a panel that sits in a corner.

The operator wants a panel that runs down one side of the screen: the cards,
then the drawers in one column, opening downwards from a panel at the top and
upwards from a panel at the bottom, chosen by the room on the screen as the
beside-sides are chosen now, with Fill reaching the top or bottom edge. This
is also the shape a docked panel (spec 121) has.

Decided with the operator (2026-12-01):

- **One column.** In the vertical layout the window is as wide as its widest
  open drawer, and the cards stretch to that width. The panel stays one
  straight strip; the cards widen while a wide drawer is open.
- **One setting.** The drawer side setting gains the vertical choices:
  Beside (auto), Right, Left, Above or below (auto), Below, Above. Each auto
  picks by the room on the screen.
- The present sizing may not suit a vertical strip; the drawer's height is
  open to tuning on the desk (R6, Risks).

Most of the mechanism is fynedesygn's: `glance.Side`, `Drawer.Choose`,
`Panel.Room`, `Fill` and the KWin scripts that hold an edge and report the
room. Under the project rules the library gets a spec of its own (Gaps found),
and hayami does not lay drawers out itself.

## Requirements

### The setting

- R1 `drawerSide` takes `auto`, `right`, `left` (as now), and `vertical`,
  `below`, `above`. Empty and unknown values resolve to `auto`, as now, so a
  settings file from before this spec is unchanged.
- R2 The preferences window lists the six choices in that order, as Beside
  (auto), Right, Left, Above or below (auto), Below, Above. A change applies
  to the drawers that are open now, as a change of side does today.

### The vertical layout (fynedesygn)

- R3 **Below** opens the drawers under the cards: the window's top edge stays
  where it is and the window grows downwards. **Above** opens them over the
  cards: the window's bottom edge stays where it is, so the cards do not move
  on the screen. On Plasma a script holds the bottom edge, as
  `HoldRightEdgeScript` holds the right one; on Windows the window moves
  itself. **A drawer that cannot grow upwards opens below**, for the reason a
  left drawer that cannot grow leftwards opens on the right.
- R4 **Above or below (auto)** picks by the room above and below the window
  when the first drawer opens: below if a drawer fits there, above if it fits
  only there, otherwise the side with more room. A row that is open keeps its
  side.
- R5 **A column, not a row.** Further drawers (Shift-click, spec 088) go
  beyond the last one, furthest from the cards. The window's width is the
  largest of the cards' width and each open drawer's width (spec 093
  `wantEms`), capped by the screen's width; the cards and every drawer are
  drawn at that width.
- R6 **A drawer's height is its own and fixed while it is open.** It is
  `DrawerHeightInEms` text sizes (proposed: 20) and does not change with a
  reading, so a value arriving does not reflow the panel (the glance rule).
  Lists are cut to the height (`Fit`), and breakdowns that have to be read
  whole scroll inside it, as they do in a beside drawer.
- R7 **Fits and Room** are asked of the room above and below. A drawer is
  added only where one of `DrawerHeightInEms` fits on the column's side.
  Where nothing can report the room, at most `DrawersWithoutRoom` open, as
  now.
- R8 **Fill** heightens every open drawer by the same number of pixels until
  the window reaches the top or bottom edge of the work area. A second press
  puts them back. It is offered under the same conditions as now.
- R9 **Tuck** (fynedesygn 081) tucks the column into the corner it is nearest
  to, as now; a tucked panel shows no drawers.

### Everything else is unchanged

- R10 With any beside choice, the window, its drawers and Fill behave as
  they do before this spec. Existing tests pass unchanged.
- R11 The terminal panel is unaffected: it has no drawers.

## Acceptance Criteria

- [ ] `config.DrawerSides()` lists the six choices; `DrawerSideOrDefault`
      resolves each of them and resolves anything else to `auto` (unit test).
- [ ] The preferences window offers the six choices and saves the one chosen
      (headless test on the preferences page).
- [ ] fynedesygn: `Side` has `Below` and `Above`; `Choose` and `Room` and
      `Fits` take the room above and below; layout tests cover the cards'
      width following the widest open drawer, a column of three, the edge
      held for `Above`, and Fill to the edge.
- [ ] fynedesygn: `kwin.ReportRoomScript` reports the room above and below as
      well as beside; there is a script that holds the bottom edge; and both
      pass the existing script tests against Plasma 6.8.
- [ ] Real window, Plasma, panel at the top of the screen: auto opens a
      drawer below; the cards do not move; the window's width is the
      drawer's; geometry is recovered from a screenshot (test falsified once).
- [ ] Real window, Plasma, panel at the bottom: auto opens above; the
      cards' screen position is unchanged before and after (screenshot
      geometry).
- [ ] Real window, Plasma: Shift-click adds a second and third drawer in the
      column until the room runs out; Fill reaches the edge; a second press
      puts them back.
- [ ] Real window, Windows VM: the same for below and above.
- [ ] A reading arriving in an open vertical drawer does not change the
      window's size (real-window test, measured across several polls).
- [ ] With each beside choice the existing drawer tests and real-window
      checks pass unchanged.
- [ ] `docs/architecture.md` and the README's settings list name the new
      choices; a changelog line under `### Unreleased`.

## Risks & Assumptions

- **The proposed height of 20 ems is a guess.** It is set on the desk before
  the AC are checked off, and the number chosen is recorded here.
- **Cards widening with a drawer** may read badly with very wide lists (a
  process list with every column wants about 60 ems). If it does on the
  desk, the fallback is to hold a drawer to the cards' width plus a margin
  and let spec 092 drop columns; that is a change to R5, made with the
  operator.
- Holding the bottom edge on Plasma relies on the same KWin behaviour as the
  right edge (fynedesygn 071 found a 6.8 change there). The script tests
  catch a regression.
- Rollback: revert the PR. The new setting values resolve to `auto` in an
  older build, so a settings file written by this build is still read.

## Threat model delta

No boundary touched. The new KWin script is loaded and run the way the
existing ones are (B5, unchanged in kind).

## Test strategy

- Unit: settings resolution; the library's layout as plain geometry, the
  way `planFill` and the width tests do it.
- Headless: preferences page.
- Real window: geometry from screenshots on Plasma and on the Windows VM,
  each falsified once by breaking the edge hold or the width rule.

## E2E Test Plan

1. Install the build on the desk with the fynstall CLI and restart the
   panel. Set Above or below (auto). Move the panel to the top of the
   screen and click the processor card: the drawer opens below and the
   cards stay put (R3, R4, R5).
2. Shift-click two more cards: the column grows down to the room, then stops
   (R5, R7). Press Fill: the column reaches the bottom of the work area. Press
   again: it goes back (R8).
3. Move the panel to the bottom and repeat: the drawers open above (R3, R4).
4. Leave a process list open for a minute: the window does not change size
   (R6).
5. Set Right: everything is as it was before this spec (R10).
6. Repeat 1–3 on the Windows VM.

### Prod visibility

A desktop program with no telemetry: the release is checked on the desk and
on the Windows VM, nowhere else.

## Gaps found

- fynedesygn: `Side` values `Below` and `Above`, a column of drawers, the
  cards' width following the column, `DrawerHeightInEms`, Fits, Room and Fill
  on the vertical axis, a hold-bottom-edge KWin script, and the room above
  and below in `ReportRoomScript` and `roomBeside` (Windows). This becomes
  fynedesygn spec 089 (ushineko/fynedesygn#266), merged and released before
  this spec's hayami work.
