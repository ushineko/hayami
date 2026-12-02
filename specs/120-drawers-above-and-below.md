# 120 — drawers above and below the cards

**Issue**: #435

## Status: COMPLETE

## Executive Summary

The detail drawers can open above or below the cards, in a column, for a
panel down a side of the screen: three new drawer sides, Above or below by
the room, Below and Above. The compositor is asked for the room on four
sides, a column holds a corner of the window on Plasma so the cards stay put,
and each drawer's height is held to the room. Built on fynedesygn 0.1.127
(spec 089); tried on Plasma 6.8 and Windows 11. A reviewer should look first
at `placeDrawer` in `internal/gui/drawer.go` and `sizeInColumn` in
`internal/gui/columns.go`.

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
  on the screen. On Plasma a column holds a corner of the window while it is
  out, in place of the edge script: the bottom one above the cards, the top
  one below them (Plasma 6.8 keeps a window's centre when its height changes,
  found on the desk), the right one for a panel nearer the screen's right
  edge. On Windows the window moves itself. **A drawer that cannot grow
  upwards opens below**, for the reason a left drawer that cannot grow
  leftwards opens on the right.
- R4 **Above or below (auto)** picks by the room above and below the window
  when the first drawer opens: below if a drawer fits there, above if it fits
  only there, otherwise the side with more room. A row that is open keeps its
  side.
- R5 **A column, not a row.** Further drawers (Shift-click, spec 088) go
  beyond the last one, furthest from the cards. The window's width is the
  largest of the cards' width and each open drawer's width (spec 093
  `wantEms`), held to the room to the right of the cards where the
  compositor says it; the cards and every drawer are drawn at that width. The
  column widens towards the side with room: rightwards, or leftwards for a
  panel nearer the screen's right edge, so the cards' far edge stays where
  it is.
- R6 **A drawer's height is its own and fixed while it is open.** It is
  `DrawerHeightInEms` text sizes (20), held to the room on the column's side
  when it opens, and does not change with a reading, so a value arriving does
  not reflow the panel (the glance rule).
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

- [x] `config.DrawerSides()` lists the six choices; `DrawerSideOrDefault`
      resolves each of them and resolves anything else to `auto` (unit test).
- [x] The preferences window offers the six choices and saves the one chosen
      (headless test on the preferences page).
- [x] fynedesygn: `Side` has `Below` and `Above`; `ChooseIn`, `RoomIn`,
      `FitsIn` and `FillIn` take the room on four sides; layout tests cover
      the cards' width following the widest open drawer, a column of three,
      the edge held for `Above`, and Fill to the edge (fynedesygn spec 089).
- [x] fynedesygn: `kwin.ReportRoomAroundScript` reports the room on four
      sides, and `kwin.HoldTopCornerScript` holds a top corner as
      `HoldCornerScript` holds a bottom one; the panel's room report is
      tested on a bus of its own with a KWin that calls it back
      (`TestTheRoomArrivesOnAllFourSides`, falsified by a method of two ints).
- [x] Real window, Plasma, panel at the top of the screen: auto opens a
      drawer below; the cards do not move; the window's width is the
      drawer's; geometry is recovered from a screenshot (test falsified once).
- [x] Real window, Plasma, panel at the bottom: auto opens above; the
      cards' screen position is unchanged before and after (screenshot
      geometry).
- [x] Real window, Plasma: Shift-click adds a second and third drawer in the
      column until the room runs out; Fill reaches the edge; a second press
      puts them back.
- [x] Real window, Windows VM: the same for below and above.
- [x] A reading arriving in an open vertical drawer does not change the
      window's size (real-window test, measured across several polls).
- [x] With each beside choice the existing drawer tests and real-window
      checks pass unchanged.
- [x] The README says what the choices do and the changelog has its line
      under `### Unreleased`. `docs/architecture.md` names no drawer side and
      has nothing to change.

## Risks & Assumptions

- **The height of 20 ems** was kept after the desk: a process list's five
  lines, its switch, filter and note, with a line and a half to spare.
- **Cards widening with a drawer** may read badly with very wide lists (a
  process list with every column wants about 60 ems). If it does on the
  desk, the fallback is to hold a drawer to the cards' width plus a margin
  and let spec 092 drop columns; that is a change to R5, made with the
  operator.
- Holding a corner on Plasma relies on KWin letting a script set a window's
  geometry as it changes, as the tuck and edge scripts do (fynedesygn 071
  found a 6.8 change there). The script tests catch a change to the scripts,
  not to KWin; the E2E run does that.
- Rollback: revert the PR. The new setting values resolve to `auto` in an
  older build, so a settings file written by this build is still read.

## Threat model delta

No boundary touched. The two new KWin scripts are loaded and run the way the
existing ones are, under the names the panel already uses (B5, unchanged in
kind). The room report's D-Bus method takes four ints in place of two, on the
connection's own name as before.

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

## Found on the desk

On a second Plasma 6.8.2 desktop, one screen of 2560 by 1440 at a scale of
1.5, the build on the Fyne fork's `v2.9.0-ushineko.5` and fynedesygn's
`feat/vertical-drawers`, run from a throwaway settings copy. Geometry from
`kdotool getwindowgeometry`, pictures from `spectacle`, clicks by `ydotool`.

| Case | Closed | Open | Closed again |
|---|---|---|---|
| Below, top left, the first build (left edge held) | 40,46 240x508 | 40,46 361x717 | **40,150.7**: half the column lower |
| Above, bottom right, the first build (bottom-left corner) | 2320,935 | 2198.7,722.7 | **2198.7,932**: pushed left for good |
| Below, top left | 40,46 240x508 | 40,46 361x717 | 40,46, twice over |
| Above, bottom right | 2320,932 240x508 | 2198.7,722.7 361x717 | 2320,932 |
| Above, bottom right, four drawers, Fill, Unfill, close all | 2320,932 | top 96; filled 46; unfilled 96 | 2320,932 |
| Below, top right | 2320,46 | 2198.7,46 361x717 | 2320,46 |
| Beside (auto), right edge, two drawers on the left | 2320,300 240x508 | 1580.7,300 979x508 | 2320,300 |

The first two rows are the falsification: a column holding an edge, as a
row does, moved the cards. With a drawer open for 18 seconds of readings the
window stayed 361.3 by 717.3. Fill was offered on the outermost of four
drawers above, with 50 units left under the top bar, and took the window to
it.

On Windows 11 (the VM, one screen of 3840 by 2160 at 150 %, work area
0,0-3840,2088), the same build cross-compiled with mingw and run from a
throwaway settings directory. Geometry in device pixels from `GetWindowRect`,
clicks injected from the host through QEMU. The window moves itself and reads
the room on four sides.

| Case | Closed | Open | Closed again |
|---|---|---|---|
| Above, bottom right | 3470,1524 370x568 | 3296,1210 544x882 | 3470,1524 |
| Above, four drawers, Fill, Unfill, close all | 3470,1524 | top 270; filled 0; unfilled 270 | 3470,1524 |
| Below, top left, two drawers | 100,100 370x568 | 100,100 544x1195 | 100,100 |
| Beside (auto), bottom right, two drawers on the left | 3470,1524 | 2356,1524 1484x568 | 3470,1524 |

The column widened leftwards at the right edge with the right edge at 3840
and the bottom at 2092 throughout; a drawer open for 15 seconds of readings
left the window at 544 by 882.

## Gaps found

- fynedesygn: `Side` values `Below` and `Above`, a column of drawers, the
  cards' width following the column, `DrawerHeightInEms`, Fits, Room and Fill
  on the vertical axis, a hold-top-corner KWin script, and the room above
  and below in a new `ReportRoomAroundScript` and in what the window reads on
  Windows. This is fynedesygn spec 089 (ushineko/fynedesygn#266), merged and
  released before this spec's PR.
