# 125 — kill every process of a name

**Issue**: #483

## Status: COMPLETE

## Executive Summary

The drawer's Kill ends one process's tree, which leaves most of a program
running when its processes are siblings under a launcher. A **Kill all**
button now sits beside Kill on a process's page and alone on a name's page.
Its first press reads the process table (`core.ProcessesNamed`) and asks
"Kill N?". The second press ends that set and what each process started,
through the same `endAll` and grace as Kill. The panel's own process and its
ancestors are never in the set.

A reviewer should look first at `procTable.named` in
`internal/core/proctree.go` (the set, and what it leaves out), then at
`killButtons` in `internal/gui/drill.go` (where each question is drawn).

## Context

The drawer's Kill (spec 065 R24-R27) ends the process a page is about and
everything it started. A program is often several processes of one name
that are siblings under a launcher, not descendants of the one drilled into:
a browser's renderers are children of its zygote, not of the renderer a
person opened. So Kill ends one branch and leaves the program running.
Spec 065 deferred "a kill on the name level" as wanted and not yet asked
for. It is now asked for.

"Group" here means the name group, every process of the name a list's row
shows, and not a POSIX process group. That was chosen because it is what
the lists show and it works on Windows, which has no process groups.

## Requirements

- R1 A second button, **Kill all**, sits beside Kill on the page about one
  process, left of it, and is the only kill on the page about one name
  (`cpu/<name>`, `peers/<iface>/<name>`). It is offered only while the
  section carries the action (`view.KillNameAct(name)`), as Kill is.
- R2 It ends every process whose name, as the lists give it, is the page's
  name, and everything each of them started: TERM (Windows: close) to all of
  them, children before parents, then KILL (Windows: end) after the grace to
  whatever is still there. The same `endAll` and grace as Kill.
- R3 The set is read from the platform's process table when the button is
  first pressed (`core.ProcessesNamed`), not from the list's row, which
  holds only the processes that were busy in the last reading. The
  confirm acts on that set, so it ends what the person was shown and nothing
  that started later.
- R4 It is two presses. The first turns the button into **Kill N?**, where N
  is how many processes it will end, drawn in the button's own place, so
  the pointer is over the answer, as it is for Kill (spec 065 R25). Its
  Cancel takes Kill's place on a process's page and goes to its left on a
  name's page, where there is no Kill: to its right, the Cancel would take
  Kill all's place (gap 1). Each place keeps one pinned width whatever it
  holds. Kill is not offered while Kill all waits for its answer, and Kill
  all is not offered while Kill waits.
- R5 The set never holds hayami's own process or any of its ancestors. On
  Linux an ancestor is the terminal or session the panel was started from;
  ending it would end the panel too.
- R6 A name the lists use for what cannot be attributed
  (`view.OtherProcesses`, PID 0) carries no Kill all.
- R7 The outcome is said on the page with counts, as Kill's is (spec 065
  R27).

## Acceptance Criteria

- [x] `core.ProcessesNamed` (Linux, from `/proc`, through `core.ProcNamed`) returns every process of a
      name and its descendants, children before parents, excluding a given
      process and its ancestors; tested against a `/proc` tree under
      `t.TempDir()` that has two siblings of one name under a launcher of
      another, a child of one sibling, and the excluded process.
- [x] The Windows `ProcessesNamed` does the same from the process table;
      tested on the same shape with the table given to it.
- [x] Both sections' process and name pages carry the action, and a name
      page of `other` does not; tested in `internal/panel`.
- [x] On Linux, a real run ends two same-name sibling processes that are not
      each other's descendants, and the child of one: a test starts them
      and calls the GUI's kill-by-name path (`endAll` plus
      `core.ProcessesNamed`), not a mock.
- [x] Real window (Windows harness, `tests/window`): from the cooler's
      processor list, Kill all on the spinner's name page shows "Kill N?",
      then ends the spinner and its child. The spinner runs under a name
      of its own for this test (see Risks).
- [x] Real window on Linux: a screenshot of a process page with Kill all,
      Kill and Pause in the heading, and of the confirm, shown before this
      is called done.
- [x] `make lint` and `go test ./...` pass; `CGO_ENABLED=0` build of
      `hayami-tui` unaffected.
- [x] README changelog under `### Unreleased`; threat model B5 updated.

## Threat model delta

B5, what hayami does outside itself. Kill signalled PIDs the person drilled
into. Kill all signals PIDs found by name, so a process that can choose its
own name can join the set: any program of the same account can call itself
`firefox`. That gives it nothing it did not have, because it runs as the
same account and the person sees the count before agreeing. Another
account's processes of the name are refused by the kernel and counted.
hayami's own process and its ancestors are never in the set (R5). The B5
bullet is updated in the same PR.

## Risks & Assumptions

- Rollback: revert the PR. Nothing is stored. The button is the only way
  in.
- A name is not an identity. Two unrelated programs can share a name (two
  `python3` scripts). The confirm's count is the guard: a person who expects
  12 browser processes and sees 40 can cancel.
- The Windows real-window test runs the spinner as the test binary, whose
  name is the test binary's. Kill all on that name would end the test too.
  The test copies the binary to a new name under `t.TempDir()` for the
  spinner. If Application Control refuses the copy, the test skips and says
  so.
- PID reuse between the first press and the confirm is possible but needs
  the PID to be freed and reused within a person's reaction time. Kill has
  the same window.
- macOS has no `/proc`, so its process pages do not exist yet. Nothing
  changes there.

## E2E Test Plan

Environment: the desk (Linux, Plasma 6, Wayland), installed through
fynstall; the Windows VM for the window harness.

1. Start `sh -c 'sleep 600 & sleep 600 & wait'` twice under names made
   distinct by `exec -a hayamitest`. Open Hardware → CPU by process, find
   `hayamitest`. Expect Kill all on the name page. Press it: expect
   "Kill N?" with N the count `pgrep -c hayamitest` gives. Confirm:
   `pgrep hayamitest` returns nothing. Covers R1-R4, R7.
2. On a process page of the same name: Kill all, Kill and Pause in the
   heading, left to right. Press Kill: Kill all goes away until it is
   answered. Covers R1, R4.
3. Windows harness: `go test ./tests/window -run KillAll`. Covers R2, R3
   on Windows.

## Verification

- Core: `TestEveryProcessOfANameIsEndedButThePanelsOwn` and its neighbours
  in `internal/core/proctree_test.go`; on Windows
  `TestWinNamedIsEveryProcessOfANameButThePanelsOwn`, run by CI's Windows
  job. Falsified by dropping the ancestor exclusion (fails) and the
  children-first reversal (fails).
- Panel: `internal/panel/killname_test.go`. Both sections' name and process
  pages carry the action; `other` does not.
- GUI on real processes (Linux):
  `TestKillAllEndsSiblingsOfANameAndWhatTheyStarted` starts two processes
  of a name of its own, siblings under the test, one with a child, and
  presses Kill all and its question; all three are gone and the page says
  "TERM sent to 3". Falsified by returning only the roots (the question
  read "Kill 2?") and by putting the name page's Cancel back on the right
  (fails). `TestKillAllOnAProcesssPageAsksInItsOwnPlace` holds the
  process page's places and that Cancel ends nothing.
- Real window, Windows VM: `TestKillAllFromTheCoolerEndsTheName` passed:
  list, the spinner's name page with Kill all, "Cancel · Kill 2?", and the
  spinner and its child ended. Its first two runs failed, and both are
  under "Gaps found".
- Real window, a second Plasma desktop, on a build of the branch: a process
  page of two busy `hk125` processes read "Kill all · Kill · Pause"; Kill
  all turned into "Kill 2? · Cancel"; the second press at the same spot
  ended both, and the page said "TERM sent to 2". The desk was in use, so
  the second desktop was used.

## Gaps found

1. **The name page's Cancel was where Kill all had been.** The first form
   put Cancel to the question's right always, which on a process page is
   Kill's place. On a name page there is no Kill, so the right-aligned row
   put Cancel where Kill all was, and the Windows window test's second
   press cancelled. Fixed in R4.
2. **The window tests' first list row is now the columns' heading** (spec
   092), which `figured` counts as a row because figures sit at its right.
   The new test skips rows with no word at the left. The older
   `TestAKillFromTheCoolerEndsTheTree` has the same fault, and also skips on
   a machine whose card does not report to D3DKMT; filed as #484.

### Prod visibility

Not applicable: a desktop program with no telemetry. A failure shows on the
page as the counts R7 gives.
