# 129 — a docked panel's start, and its quit

**Issue**: #496

## Status: COMPLETE

## Executive Summary

A panel set to dock now waits up to 5 seconds for the compositor to say whether
it can, and says on stderr when it floats instead. Nothing is drawn from the
moment the panel begins to quit, where two readings arriving at once could end
the process. The docked strip is measured on a window that stands still, where a
drawer opening meanwhile made it longer than the screen. A reviewer should look first at `awaitDock` in
`internal/desktop/dock_linux.go`, then at `measureDock` in
`internal/gui/dock.go`, then at `quit` and `draw` in `internal/gui/gui.go`.

## Context

- The question whether a window can dock (spec 121 R2) was given 500 ms, and no
  answer was taken as a no. A KWin that had just started took 600 to 1400 ms,
  and every start against one floated without a word.
- Fyne runs what it is given on the caller's goroutine once its loop has ended.
  The panel dropped its draws from when `ShowAndRun` returned, a moment later. Two
  readings in between were drawn at once and wrote Fyne's font cache together,
  which ends a Go process: unwritten settings were lost, and so was the restart
  that a change to Dock asks for.
- A docked panel once came back at the wrong width and had left nothing to read.
  With the strip on stderr (R4) every start showed it: a restored drawer opened
  while the compositor was answering, and the longer window was added to the room
  beside the shorter one, 611 and 1196 on a screen of 1440. The measuring after
  the drawer opened put it right each time here. Nothing made it do so: the
  measurings ran side by side, and the last to answer counted.

## Requirements

- R1 At its start, a panel set to dock waits up to 5 seconds for the compositor's
  answer, asking again when the connection fails. The preferences page still
  waits 500 ms, since it asks on the UI thread.
- R2 A panel that floats although it is set to dock says why on stderr, telling
  a compositor that cannot dock a window from one that did not answer.
- R3 Nothing is drawn once the panel begins to quit, whether by the menu, a signal,
  a restart or the window's close, including what was asked for before.
- R4 The strip's length is written to stderr when it is taken up, with the two
  lengths it is made of. A strip that has not changed writes nothing.
- R5 A strip is taken up only from an answer about the window as it stands: one
  that did not change its size from before it settled until the answer came. A
  later measuring ends an earlier one, and a strip taken up is asked for once
  more.

## Acceptance Criteria

- [x] AC1 A slow compositor and one that hangs up are waited for
  (`TestAStartingPanelWaitsForTheCompositor`).
- [x] AC2 One without the layer shell is answered at once, and one that never
  answers is a different error (same test).
- [x] AC3 Nothing is drawn after Quit or the window's close
  (`TestNothingIsDrawnOnceThePanelBeginsToQuit`).
- [x] AC4 Real KWin: panels started against a KWin that has just started dock.
- [x] AC5 Real KWin: the race detector finds no draw on another goroutine as the
  panel quits.
- [x] AC6 Real KWin: the strip is on stderr, once per length.
- [x] AC7 A drawer that opens as the window is measured does not lengthen the
  strip (`TestAWindowThatGrowsWhileItIsMeasuredIsMeasuredAgain`), nor does a
  start with drawers on real KWin.

## Risks & Assumptions

- A compositor that never answers now delays the start by 5 seconds. There is no
  window to show without one.
- The wrong width was seen for a moment at each start, never to stay as it was
  first reported. R4 stays, for if it is seen again.
- Rollback is a revert; no setting or file changes.

## Threat model delta

No boundary touched: the same question to the same socket, asked for longer.

## E2E Test Plan

A headless KWin 6.8 with its own session bus, home and runtime directory, one
screen of 1440 by 2560: the panel docked along the top with three drawers saved,
started as KWin starts (AC4, AC6), and a race-detector build quit by a signal
several times (AC5). The build before the change is run the same way first.

### Results (2026-12-30, KWin 6.8, headless)

| Run | Before | After |
|---|---|---|
| Started as KWin starts, three drawers | floating, 611 wide, 3 of 3 | docked, 1440 wide, 3 of 3 |
| First strip taken up on a screen of 1440 | 1807, seen with R4 alone | 1440 on every start that measured one |
| Quit by a signal, race detector | nothing found in 18 | nothing found in 40 |

The crash was seen on a desk and never here, on either build, so the last row
shows no harm and not the fix. The fix is shown by the unit test, which fails
without it, as AC7's does.

One quit of the build after the change hung in Fyne's own shutdown, after the
draws had ended. The fault is in the fork and older than this change: #497.

### Prod visibility

Not applicable: a desktop program.
