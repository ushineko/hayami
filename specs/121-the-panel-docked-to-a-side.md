# 121 — the panel docked to a side of the screen

**Issue**: #436

## Status: INCOMPLETE

## Executive Summary

(Filled in before the PR.)

## Context

With drawers above and below (spec 120) the panel can be a strip down one
side of the screen. It still floats: a maximized window covers it, or it
covers the edge of the maximized window. The operator wants a "hybrid dock".
In this mode the panel holds the left or right edge of a screen, and the
system leaves that strip out of the area windows are maximized into, as it
does for a taskbar. The panel keeps the rest of its glance behaviour: cards,
drawers, the small right-click menu.

Each platform does this differently, and on Plasma the mechanism is not known
yet. This spec therefore starts with a spike, and its mechanism requirements
are settled by the spike's results with the operator.

Decided with the operator (2026-12-01):

- **Spike both Plasma mechanisms**, XWayland with a strut and layer-shell,
  and choose after seeing both on the desk.
- **Overlay.** The reserved strip is the cards' width and does not change. A
  drawer wider than the strip opens over the windows beside it (spec 120 R5
  widens the column), so maximized windows do not move when a drawer opens.

## The spike

Each experiment is a throwaway branch and a note in this section: what was
tried, what the desk showed, and a screenshot where it is visual. None of it
is merged.

| # | Platform | Mechanism | What it costs | Open question |
|---|----------|-----------|---------------|---------------|
| S1 | Plasma | Run the panel under XWayland (GLFW's X11 platform, chosen at start) and set `_NET_WM_STRUT_PARTIAL` and `_NET_WM_WINDOW_TYPE_DOCK` with Xlib, as `opacity_x11.go` writes a property now | Little code; the panel is an X11 client only while docked | Does KWin 6.8 honour the strut from an XWayland client in the work area that maximize uses? How does the panel look at the desk's fractional scale? Do the KWin position, room and edge scripts still find the window? |
| S2 | Plasma | `zwlr_layer_shell_v1` with an exclusive zone, anchored to the edge | A layer-shell path in a fork of go-gl/glfw and a window hint through the Fyne fork; may be large | Does KWin offer layer-shell to an ordinary client? Can GLFW's Wayland backend make a layer surface without breaking Fyne's driver? How do the drawer resizes and the context menu behave on a layer surface? |
| S3 | Windows | AppBar (`SHAppBarMessage`: `ABM_NEW`, `ABM_QUERYPOS`, `ABM_SETPOS`, `ABN_POSCHANGED`) | Small; well documented | Interaction with the full-screen hiding (spec 051) and with the panel's own move logic |

S3 is expected to work and is checked mainly so the requirements below are
written against both platforms. A mechanism the operator rejects, or one
that does not work, is recorded as rejected under Alternatives Considered.

### Results (2026-12-01)

On the second Plasma 6.8.2 desktop (one screen of 2560 by 1440 at 1.5, a
top bar of 46 units), the panel built from `main` on the Fyne fork's
`v2.9.0-ushineko.6`. Maximize area and window geometry read from KWin by a
script (`workspace.clientArea(KWin.MaximizeArea, …)`), in logical units.

**S1, XWayland: dropped.** The desk runs no X11 clients, and the operator
ruled XWayland out. Before it was stopped: `FYNE_PLATFORM=x11` runs the
panel under XWayland, crisp at 1.5, but its class is `hayami` and not
`io.ushineko.hayami`, so the window rule and every KWin script lose it.
`_NET_WM_WINDOW_TYPE_DOCK` and `_NET_WM_STRUT_PARTIAL` set on the mapped
window made KWin call it a dock but left the maximize area at 2560 by 1394.

**S2, layer-shell: works.** KWin offers `zwlr_layer_shell_v1` version 5 to
an ordinary client. A throwaway copy of `go-gl/glfw` v3.4 (about 100 lines
in `wl_init.c`, `wl_platform.h` and `wl_window.c`, plus the protocol's
generated code) makes the first window shown a layer surface on the top
layer. It is anchored top and right, with
`set_exclusive_edge(right)` and an exclusive zone of the cards' width (240),
and keyboard interactivity on demand. It has no change to Fyne or to
hayami. It is switched on by an environment variable.

| Step | Panel | Maximize area | A maximized browser |
|---|---|---|---|
| Floating, before | 2320,935 240x505 | 0,46 2560x1394 | 2560 wide |
| Docked right | 2320,46 240x508 | 0,46 2320x1394 | 0,46 2320x1394 |
| A drawer open below | 2199,46 361x717 | 0,46 2320x1394 | unchanged |
| Drawer closed | 2320,46 240x508 | 0,46 2320x1394 | unchanged |
| Quit (SIGTERM) | gone | 0,46 2560x1394 | 2560 wide again |
| Killed (SIGKILL) | gone | 0,46 2560x1394 | 2560 wide again |

- The surface sits under the top bar without being asked: KWin lays it out
  inside the other exclusive zones.
- The corner anchor does what the KWin corner scripts do for a floating
  column: the drawer grows the window down and to the left over the
  browser (overlay, R3). No script is needed.
- The right-click menu opens and works; Preferences opens as an ordinary
  window under its own app ID; translucency is kept.
- The layer surface is not found by app ID (KWin names it after the
  executable), so the room report and Fill have nothing to ask. Docked, the
  room is known without asking: the strip runs from the top bar to the
  bottom of the screen. Fill was not tried.

A small example (a Fyne window with a text field and buttons to widen,
heighten and hide it, on the same patched GLFW) was left docked for the
operator:

- Typing reaches a field in the layer surface; hiding gives the strip
  back and showing docks again. The first build of this failed: GLFW gave a
  shown-again window an ordinary window's role on a surface that already had
  the layer role, and KWin disconnected it. The patch must follow the
  window, not the first window shown, and Go's build cache does not see a
  change to GLFW's included C files, so a rebuild has to be forced.
- It works across virtual desktops (the operator).
- **It covered the bottom of the top bar.** The bar reserves 46 units but
  its window is 62 tall, and its colour ran to about 54 while the strip
  touched it (a floating panel, judging by the extra height). A top
  margin on the layer surface moves the strip down. Measuring it was tried
  and dropped: a KWin script (`spike/121/gap.js`) took the reach of the
  panels' windows, 16 here, and left a visible gap, because the window
  includes room the bar does not always draw in. Later runs showed the
  overlap comes and goes: at margins of 0, 1, 8 and 16 the bar's colour
  ended at 46 across the whole screen, and at 0 the strip met it flush,
  which the operator found good. The 54 of the first run was a state of the
  bar, not of the strip, and its cause is not known.
- **Decided with the operator:** the offset is a setting in the app,
  default 0 (flush with what the panels reserve), for a desktop whose panel
  draws below its reservation. No measuring script.

**S3, Windows AppBar: works.** On Windows 11 (the VM, one screen of 3840
by 2160 at 150 %, taskbar at the bottom), the same example cross-compiled
with mingw, as a frameless window. It registers with `ABM_NEW`, asks for a
strip of 240 units (360 pixels) down the edge with `ABM_QUERYPOS`, sets it
with `ABM_SETPOS`, and moves itself into the strip's top corner, on top.
Geometry in device pixels from `GetWindowRect` and the monitor's work area;
the maximized window is Notepad, whose rectangle includes 11 pixels of
invisible border on each side.

| Step | Demo | Work area | Maximized Notepad |
|---|---|---|---|
| Before | none | 0,0-3840,2088 | -11,-11 3862x2110 |
| Docked right | 3480,0 360x540 | 0,0-3480,2088 | -11,-11 3502x2110 |
| Widened (overlay) | 3120,0 720x540 | 0,0-3480,2088 | unchanged |
| Narrowed | 3480,0 360x540 | 0,0-3480,2088 | unchanged |
| Hidden for 3 s | not visible | 0,0-3480,2088 | unchanged |
| Closed (WM_CLOSE) | gone | 0,0-3840,2088 | 3862 wide again |
| Killed (TerminateProcess) | gone | 0,0-3840,2088 | 3862 wide again, within 2 s |
| Docked left | 0,0 360x540 | 360,0-3840,2088 | 349,-11 3502x2110 |

- The shell trims the strip to stop at the taskbar (`ABM_QUERYPOS` gave a
  bottom of 2088).
- **A race at docking.** The window moved itself before the shell had
  applied the new work area, and the shell then moved it back inside the
  work area, beside the strip (3120 on the right, 360 on the left). A second
  placement a second later fixes it in the example. The real thing places
  the window again on `ABN_POSCHANGED`, which needs the AppBar's callback
  message, and so a hook on GLFW's window procedure.
- **Hidden, Windows keeps the strip**; Plasma gives it back. Keeping it is
  the better of the two for a panel that hides for a full-screen app,
  because maximized windows do not jump.
- Not tried: the full-screen hiding (spec 051) against `ABN_FULLSCREENAPP`,
  a second monitor, and typing into the example on Windows.

## Requirements

(Provisional; settled with the operator after the spike.)

- R1 A setting **Dock**: off (default), left edge, right edge. Turning it on
  docks the panel to that edge of the screen it is on and selects the
  vertical layout (spec 120). Turning it off puts the panel back where it was
  before docking.
- R2 **Docked, the panel reserves a strip** of the cards' width, the full
  height of its screen, on that edge. Maximized windows on that screen fit
  beside the strip and are not covered.
- R3 **The strip does not change with a drawer** (overlay). A drawer wider
  than the strip draws over the windows beside it and gives them no new
  room; a maximized window does not move when a drawer opens or closes.
- R4 Docked, the panel cannot be dragged off the edge. Moving it to another
  screen is done in the preferences window (or by turning the dock off),
  depending on what the mechanism allows.
- R4a Docked, the strip starts at the top of the work area, plus a **gap
  below the top panel** set in the preferences window (units, default 0).
  It is applied when the panel docks.
- R5 Docked, the drawers open below the cards (the cards sit at the top of
  the strip) and Fill reaches the bottom of the work area.
- R6 The full-screen behaviour is unchanged: on Plasma a full-screen window
  covers the panel; on Windows the panel hides for one (spec 051).
- R7 Quitting or crashing gives the strip back. On Windows the AppBar is
  removed on exit and the system drops it when the process dies; on Plasma
  the strut or exclusive zone goes with the window.
- R8 Where the mechanism is missing (another compositor, an X11-only session
  without the property, a failed spike path), the Dock setting is not offered
  and the panel floats as now.

## Acceptance Criteria

(Provisional; to be firmed up after the spike.)

- [ ] The spike's results for S1, S2 and S3 are recorded in this spec with
      screenshots, and the operator has chosen the Plasma mechanism.
- [ ] Real window, Plasma: docked on the right, a maximized window's right
      edge is the strip's left edge (geometry from a screenshot; falsified by
      docking with no reservation).
- [ ] Real window, Plasma: opening and closing a wide drawer while docked
      does not move the maximized window (R3).
- [ ] Real window, Windows VM: the same two checks.
- [ ] Quitting the panel gives the strip back: a maximized window spans the
      screen again (R7), on both platforms.
- [ ] Undocking puts the panel back where it was (R1).
- [ ] The setting is not offered where the mechanism is missing (R8), as a
      unit test on the capability check.
- [ ] `docs/architecture.md` and `docs/threat-model.md` updated; a changelog
      line under `### Unreleased`.

## Risks & Assumptions

- **S1 changes how the panel is drawn on Plasma** while docked (X11 instead
  of native Wayland), which may cost crispness at fractional scale and may
  break assumptions in the KWin scripts that match the window.
- **S2 may grow the Fyne/GLFW fork** that spec 119 just rebased; a larger
  fork costs every later rebase. The fork is not to be upstreamed without
  the operator asking (standing decision).
- The work area is per screen; a dock on a screen that is switched off at
  night (the main monitor) moves with the panel, as KWin moves windows now.
- Rollback: revert the PR; the setting resolves to off in an older build.

## Threat model delta

B5 (what hayami does outside itself): docked, the panel changes the area
other programs' windows are maximized into. It does so only while the person
has docking on and only on its own screen edge; the mechanism (strut,
exclusive zone, AppBar) is the system's own and is released with the window.
The threat model's B5 section gains a paragraph in the same PR. No helper,
credential or privilege is involved.

## Test strategy

Set after the spike: real-window geometry on Plasma and the Windows VM is
the core, falsified once each by docking without a reservation.

## E2E Test Plan

Set after the spike. At minimum: dock right on the desk, maximize a browser,
open three drawers, Fill, undock, quit; the same on the Windows VM.

### Prod visibility

A desktop program with no telemetry: checked on the desk and on the Windows
VM.

## Gaps found

- fynedesygn: a way for a glance window to reserve an edge, per platform, with
  the Plasma path chosen by the spike; possibly a GLFW/Fyne fork change (S2).
