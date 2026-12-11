# 121 — the panel docked to a side of the screen

**Issue**: #436

## Status: COMPLETE

Both platforms are built and checked. The real-window checks left open at the merge were done in the first week of running the docked panel on the desk (operator, 2026-12-11).

## Executive Summary

On KDE Plasma and Windows the panel docks to any edge of a screen. On Plasma its
window is a layer surface, made by a small fork of GLFW, and on Windows an AppBar,
made by fynedesygn. The strip it reserves is its own size and follows it, so
maximized windows make room. Its drawers fill the edge, and it
comes back with them after a restart, which a change to Dock is. A reviewer should
look first at `remakeLayerSurface` in the fork's `wl_window.c`,
`internal/gui/dock.go`, `internal/gui/layout.go`, and the B7 paragraphs on the two
forks in `docs/threat-model.md`.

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
  **Changed on 2026-12-02**, below.

Decided with the operator after running the first build on the desk
(2026-12-02), docked left on the portrait screen:

- **The strip grows with the drawers**, in place of the overlay: a drawer
  wider than the cards covered about 70 units of the window beside it.
- **Docked drawers fill the strip.** At spec 120's fixed height over half of
  the portrait strip was empty, and the process lists were too short for
  their history.
- **Top and bottom edges**, with the drawers beside the cards along the edge.
  The first build stood the cards side by side in columns. On the portrait
  screen that was uneven, and the panel changing from a stack to columns at
  its start left KWin's unmaximized windows below the taller shape. The
  operator asked for the floating panel's own layout with its drawers filled.

## The spike

Each experiment is a throwaway branch and a note in this section: what was
tried, what the desk showed, and a screenshot where it is visual. None of it
is merged. The spike's code (the GLFW patch as a script, the example, and the
KWin probes) is kept on the branch `spike/dock`, under `spike/121`.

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
  and dropped: a KWin script (`spike/121/gap.js` on the spike branch) took the reach of the
  panels' windows, 16 here, and left a visible gap, because the window
  includes room the bar does not always draw in. Later runs showed the
  overlap comes and goes: at margins of 0, 1, 8 and 16 the bar's colour
  ended at 46 across the whole screen, and at 0 the strip met it flush,
  which the operator found good. The 54 of the first run was a state of the
  bar, not of the strip, and its cause is not known.
- **Decided with the operator:** the offset is a setting in the app,
  default 0 (flush with what the panels reserve), for a desktop whose panel
  draws below its reservation. No measuring script.

**Two screens, on the desk: works.** The desk has a landscape screen
(2560 by 1440 at 1.5) and, to its right, a portrait one (1440 by 2560 at
1.5) carrying the operator's panel. The patch took a fourth field, the
screen's connector name, and asked for that screen's `wl_output`. The
example docked on the portrait screen, beside the running panel:

| Docked | Portrait maximize area | Landscape maximize area | An unmaximized window on the portrait screen |
|---|---|---|---|
| Not | 2560,0 1440x2560 | 0,1120 2560x1440 | 2564,626 1432x1930 |
| Right (outer) edge | 2560,0 1200x2560 | unchanged | 2564,626 1192x1930 |
| Left edge, where the screens meet | 2800,0 1200x2560 | unchanged | 2804,626 1192x1930 |
| Quit | 2560,0 1440x2560 | unchanged | 2564,626 1432x1930 |

- The strip is reserved on the named screen only, including on the edge it
  shares with the other screen.
- KWin also moves and narrows an *unmaximized* window that overlaps the
  strip, and puts it back exactly when the strip goes.
- The docked strip lies over a floating panel already on that edge (here
  the operator's own, a row along the top of the portrait screen). The
  real panel is the dock itself, so this is the example's case only.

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

Settled from the spike's results, and the three choices left after it with
the operator (2026-12-02): a change restarts the panel on both platforms,
the strip follows the docked screen, and a hidden panel keeps its strip.

### The setting

- R1 **Dock**: off (the default), left, right, top or bottom edge, in the
  preferences window under Detail drawer. Empty and unknown values are off, so a
  settings file from before this spec floats the panel as now.
- R2 **Where the mechanism is missing, Dock is not offered** and the panel
  floats. Offered on a Wayland session whose compositor advertises
  `zwlr_layer_shell_v1` version 5 or later (KWin 6.8 does; GNOME does not),
  and on Windows. Not offered on an X11 session, under XWayland, or on
  macOS. The check is a function of the session, tested on its own.
- R3 **Gap**: a number of units, 0 by default, in the preferences window
  beside Dock. The panel starts that far below the top of the work area, or
  above its bottom at the bottom edge. It is for a desktop whose top panel draws below what
  it reserves (found on the desk, Results).
- R4 **A change to Dock or to the gap applies by restarting the panel.** A
  Wayland window cannot change its role from an ordinary window to a layer
  surface, so on Plasma the window has to be made again; Windows does the
  same, so the two behave alike, although its AppBar could be changed live
  (decided with the operator). The preferences window says so beside the
  setting.

### Docked

- R5 **The panel reserves a strip** along the whole of that edge of its
  screen, as deep as the panel is: its width at the left and right, its
  height at the top and bottom. Maximized windows on that screen fit beside
  the strip.
- R6 **The cards sit in a corner of the strip**, the gap (R3) from the work
  area's edge: the top corner at the left and right, the left corner at the
  top and bottom. They are arranged as they are while floating.
- R7 **The drawers open along the edge** while the panel is docked, whatever
  the drawer side says: below the cards at the left and right, in the column
  of spec 120, and beside them at the top and bottom, as tall as the cards.
  The setting is kept for when the panel floats again.
- R8 **The strip follows the panel**: when a drawer makes the panel deeper,
  the windows beside it make room, and take it back when the drawer closes.
  Nothing of them is covered. At the top and bottom a drawer adds no depth,
  and they do not move.
- R9 **The drawers fill the strip** to its end, and share it again as one
  opens or closes; Fill is not offered. At the top and bottom each is made
  wider by the same, as Fill does. At the left and right the one breakdown that is read whole
  (Development) is as tall as its content, or an equal part where that is
  less; the lists take the rest equally. With no list open the column ends
  with its content. A reading does not change a drawer's height: a breakdown
  whose lines come and go, as the peers' do, takes an equal part as a list
  does (the first build sized it to its content, and every drawer moved
  at each reading). A list's summary and its history are drawn where five
  lines of the list are left (ten while floating). Another drawer fits while
  each would still have spec 120's height, or in a row its own width.
- R10 **The panel stays where it is docked.** It cannot be dragged; the
  position it had while floating is kept and is where it goes when Dock is
  turned off.
- R11 **It docks on any screen**: the one it was on when Dock was turned on,
  named in the settings, whether or not it is the primary one, and on either
  of its edges, including an edge that meets another screen. The strip is
  reserved on that screen only; maximized windows on the other screens are
  untouched. If that screen is gone at a start, or goes while the panel
  runs (the main monitor is switched off at night), it docks on the
  remaining screen and moves back when the named one returns. It follows
  the docked screen, not the primary one (decided with the operator).
- R12 **Hiding.** On Windows the panel still hides for a full-screen app
  (spec 051), and the strip stays reserved while it is hidden, so maximized
  windows do not jump. On Plasma a full-screen window has to cover the
  docked panel, as it covers a floating one now; if it does not, the panel
  hides for one as on Windows. **A docked panel keeps its strip on both
  platforms** (decided with the operator). On Plasma that holds because the
  panel never hides there: neither hayami nor fynedesygn hides the panel's
  window on Linux, since the full-screen hiding of spec 051 is Windows-only.
  A hidden layer surface gives its strip back (R18), and nothing in the
  panel hides it. A future reason to hide a docked panel on Plasma reopens
  this requirement.
- R13 **Quitting or crashing gives the strip back**: on Plasma the layer
  surface goes with the connection; on Windows the AppBar is removed on a
  close and the shell drops it when the process dies (both found in the
  spike).
- R14 **The preferences window is unchanged**: an ordinary window with its
  titlebar, on both platforms. Only the panel's window docks.
- R15 **The right-click menu, the detail drawers' keys, the opacity and the
  translucency are unchanged** while docked.

### Coming back

- R21 **The panel comes back as it was** after a restart, docked or floating:
  the same drawers in the same order, filled if they were filled, tucked if it
  was tucked (asked for by the operator on 2026-12-02; it replaces spec 060
  R19). A change to Dock restarts the panel (R4), so without this each change
  closed every drawer. What is out is saved at each change. A drill comes back
  as the list it was reached through, since its process or peer may be gone.
  A detail whose section is hidden, or that is no longer offered, or for which
  there is no longer room, is left out. A click while the drawers are being
  put back ends it.

### Everything else is unchanged

- R16 With Dock off, the panel is exactly as before this spec, on every
  platform. Existing tests pass unchanged.
- R17 The terminal panel is unaffected.

### The mechanism

- R18 **Plasma: a layer surface, through a GLFW fork.** A fork of
  `go-gl/glfw` (`ushineko/glfw`), taken by hayami alone through a `replace`
  in its `go.mod`, makes the panel's window a `zwlr_layer_surface_v1` on
  the top layer when an environment variable names the edge, the strip's
  width, the gap and the screen. The variable is set by hayami before the
  window is made; Fyne and its fork are unchanged. Hiding the window unmaps
  the surface and gives the strip back; showing it makes the surface again
  and takes the strip. Keeping a hidden surface mapped with a transparent
  buffer was tried in the fork and cannot work: Mesa's EGL uses explicit
  sync, and KWin ends the connection when a shared-memory buffer is
  attached to a surface that EGL draws to (R12 explains why it is not
  needed). The surface is
  anchored to a corner of the
  edge (R6) with `set_exclusive_edge`, takes keyboard focus on demand, and asks
  for the named screen's `wl_output`. Its exclusive zone is its own size across the
  edge and is sent with each resize (R8). When the compositor closes it (its
  screen went), GLFW makes it again on the remaining screen rather than
  closing the window (R11).
- R19 **Windows: an AppBar**, fynedesygn's (`glance.Window.Dock`, its spec 091).
  The window registers with `ABM_NEW`, sets the strip with `ABM_QUERYPOS` and
  `ABM_SETPOS`, sets it again at each change of its size and on
  `ABN_POSCHANGED`, and removes the AppBar on exit. Its place is corrected in
  the window's procedure as each move and resize is made, which settles the
  docking race found in the spike without a second move. `ABN_FULLSCREENAPP` is
  not answered: spec 051 already hides the panel for a full-screen app, and the
  strip stays.
- R20 The docked layout (R6–R9) is fynedesygn's: a glance panel that is told
  the strip's length shares it among its drawers. hayami does not lay drawers out itself.

## Acceptance Criteria

- [x] The spike's results for S1, S2 and S3 are recorded in this spec with
      screenshots, and the operator has chosen the Plasma mechanism
      (layer-shell; XWayland dropped).
- [x] The open questions in R4, R11 and R12 are settled with the operator
      (restart, follow the docked screen, keep the strip while hidden).
- [x] `config`: Dock resolves off, left, right, top and bottom, and anything else to
      off; the gap resolves to 0 when unset or negative, and to the largest
      offered when more (unit tests).
- [x] The capability check offers Dock on a session with layer-shell v5 and
      on Windows, and not on X11, under XWayland, with layer-shell older than
      v5, or on macOS (unit test on the check, fed sessions); the
      preferences page hides the setting where it is not offered (headless).
- [x] GLFW fork: a test program in the fork's CI builds; on the desk, the
      window is a layer surface with the exclusive zone asked for, stays one
      across hide and show (falsified by the first-window-only patch, which
      lost it), takes its strip again when shown after a hide (the maximize
      area returns to the docked width), and is made again on another
      screen when its own goes.
- [x] Real window, Plasma, docked right: a maximized window's right edge is
      the strip's left edge, from KWin's geometry and a screenshot
      (falsified by docking with an exclusive zone of 0).
- [x] Real window, Plasma, left and right: the drawers open below the cards
      and reach the bottom of the work area, one or several; a maximized
      window's edge is the panel's edge with and without a drawer wider than
      the cards (R7–R9).
- [x] Real window, Plasma, top and bottom: the cards are as they are while
      floating, the drawers beside them reach the end of the edge, and a
      maximized window starts or ends at the panel and does not move as they
      open (R6–R9).
- [x] Real window, Plasma: with a gap of 0 the strip meets the top panel;
      with a gap set, it starts that far lower (R3, screenshot).
- [x] Real window, Plasma: a full-screen video covers the docked panel, and
      the maximize area is unchanged while it plays and after it ends (R12).
- [x] Real window, Plasma: the main screen switched off moves the strip to
      the other screen, and it comes back with the screen (R11).
- [x] Real window, Windows VM: docked to each edge, a maximized window
      fits beside the strip, and the panel sits in the strip after docking
      (falsified by removing the correction of its place, which left it
      outside the strip); the drawers fill the edge as on Plasma; a
      full-screen app hides the panel and keeps the strip.
- [x] Two screens, Windows VM: docked on the secondary screen, its
      maximized window fits beside the strip and the primary screen's
      maximized window is unchanged; docked on the edge where the two screens
      meet, the same; the docked screen switched off moves the panel to the
      other, and it comes back with the screen (R11). Geometry from
      `GetWindowRect`.
- [x] Two screens, Plasma: the same maximized windows, on the secondary
      screen and where the two meet (R11). Geometry from KWin.
- [x] The drawers, their order, Fill and the tuck come back after a quit, a
      kill and a change of Dock (headless, and on a real window docked and
      floating) (R21).
- [x] Quitting and killing the panel give the strip back on both platforms
      (R13).
- [x] Turning Dock off restarts the panel floating where it was before
      docking (R4, R10).
- [x] With Dock off, the spec 120 real-window checks pass unchanged on both
      platforms (R16).
- [x] `docs/architecture.md` (the GLFW fork beside the Fyne fork) and
      `docs/threat-model.md` (B5, B7) updated; the README says what Dock
      does; a changelog line under `### Unreleased`.

## Risks & Assumptions

- **A second fork.** hayami carries `ushineko/glfw` beside the Fyne fork,
  and every GLFW update has to be carried across. The patch is small (about
  120 lines and the protocol's generated code) and touches only the Wayland
  window code. It is not to be upstreamed without the operator asking
  (standing decision).
- **The fork must reach the build.** Go's build cache does not see a change
  to GLFW's included C files (found in the spike); the fork is a module
  with its own version, so a change arrives as a new version, never as an
  edit in place.
- **Layer-shell v5** is assumed for `set_exclusive_edge`; without it a
  corner-anchored surface's exclusive zone is ignored. R2 does not offer
  Dock below v5.
- **The top panel's reach** varies with its state on Plasma (found in the
  spike); a gap of 0 is right in the usual case, and the setting covers the
  rest.
- **Two screens on Windows were not in the spike**: the VM has one. On
  Plasma the desk showed a named secondary screen and its shared edge
  working (Results); on Windows it is checked by an AC, with the VM's second
  output switched on.
- **On Plasma the strip is kept by never hiding.** A hidden layer surface
  gives its strip back, and keeping one mapped is ruled out (R18). The
  assumption is that a full-screen window covers the top layer, as it
  covers a floating panel now; the full-screen AC checks it. If it does
  not, hiding for a full-screen window on Plasma would give the strip back,
  and maximized windows would widen while the video plays.
- **A screen going away** closes the layer surface. GLFW turning that into a
  close request would quit the panel; R18 makes it a move instead, and an
  AC checks it.
- Rollback: revert the PR. An older build ignores the Dock setting and
  floats; the strip goes with the old process.

## Alternatives Considered

- XWayland with `_NET_WM_STRUT_PARTIAL` (S1): rejected. The desk runs no X11
  clients, the window rule and KWin scripts lose the window, and the strut
  set on a mapped window did not change the work area.
- A KWin script measuring the top panel's reach for the gap: rejected. It
  took the panel's window, which includes room the panel does not always
  draw in, and left a visible gap; a setting replaced it.
- A Fyne window option in place of the environment variable: rejected as
  unnecessary. GLFW reads the variable when it makes the window, so the
  Fyne fork stays as it is.
- A strip of fixed width with the drawers over the windows beside it: built
  first, and rejected by the operator on the desk, where it covered them.
- A hidden layer surface kept mapped with a fully transparent buffer, so a
  hidden panel keeps its strip on Plasma: rejected after trying it in the
  fork. Explicit sync makes the shared-memory buffer a protocol error, and
  the panel never hides on Linux, so there is nothing to keep.

## Threat model delta

B5 (what hayami does outside itself): docked, the panel changes the area
other programs' windows are maximized into. It does so only while Dock is
on and only on its own screen's edge; the mechanism (a layer surface's
exclusive zone, an AppBar) is the system's own and is released with the
window. B7 (the supply chain) gains a fork: `ushineko/glfw`, a C library
compiled into the panel, pinned by version and reviewed as the Fyne fork
is. The threat model gains both paragraphs in the same PR. No helper,
credential or privilege is involved.

## Test strategy

- Unit: the settings' resolution and the capability check, fed sessions.
- Headless: the preferences page shows or hides Dock and the gap.
- GLFW fork: builds in its own CI; its behaviour is checked on the desk,
  since a layer surface needs a real compositor.
- Real window: geometry from KWin and `GetWindowRect`, with screenshots, on
  the second Plasma host and the Windows VM, each falsified once (an
  exclusive zone of 0; no `ABN_POSCHANGED` placement).

## E2E Test Plan

1. Install the build on the desk with the fynstall CLI and restart the
   panel. Turn Dock to the right edge; the panel restarts docked. Maximize
   a browser: it ends at the strip (R5, R6).
2. Open the processor drawer and two more: they open below and reach the
   bottom of the screen, and the browser narrows to the panel's edge. Close
   them: it widens again (R7–R9). Repeat docked at the top and the bottom,
   where the browser does not move.
3. Set a gap of 8 and restart: the strip starts 8 units lower (R3).
4. Play a video full screen: it covers the panel (R12).
5. Quit the panel: the browser spans the screen again. Kill a docked panel:
   the same (R13).
6. Turn Dock off: the panel restarts floating where it was (R10).
7. Repeat 1, 2, 4 and 5 on the Windows VM, and dock left there.

### Prod visibility

A desktop program with no telemetry: checked on the desk and on the Windows
VM, nowhere else.

## Found on the desk and the second host (2026-12-02)

The real panel on the second Plasma host, one screen of 2560 by 1440, with a
browser maximized. Geometry from KWin.

| Docked | Drawers | Panel | Maximize area |
|---|---|---|---|
| Right | none | 2320,46 240x508 | 0,46 2320x1394 |
| Right | one, then three | 2199,46 361x1394 | 0,46 2199x1394 |
| Right | closed again | 2320,46 240x508 | 0,46 2320x1394 |
| Top | none | 0,46 240x508 | 0,554 2560x886 |
| Top | one, then three | 0,46 2560x508 | 0,554 2560x886 |
| Top | closed again | 0,46 240x508 | 0,554 2560x886 |

KWin names a layer surface after the program's file, not its app ID, so the
room script looks for the running program's own name.

**A screen that goes, on a headless KWin 6.8 with two virtual screens.** The real
panel, docked on one of them. When the screen was switched off the compositor
closed the layer surface; the panel made the next within a millisecond on the
screen left, and made it again on the named one when it returned. It drew its
clock each second throughout, also when the screens slept first.

**A real monitor switched off and on (R11).** Checked by the operator on the
desk: the panel, docked on the main screen, moved to the other when that monitor
was switched off and back when it was switched on. They also moved the dock
between the landscape and the portrait screen several times.

**A KWin tile keeps its share of what is left.** A window tiled to start 15 % down
the portrait screen, to leave room for a floating panel, started 15 % down what
the docked panel left, and so left the room twice. Maximized windows do not.

**The real panel on the Windows VM (2026-12-03).** Windows 11, one screen of 3840
by 2160 at 150 %, taskbar at the bottom, Notepad maximized. Device pixels.

| Docked | Drawers | Panel | Work area |
|---|---|---|---|
| Right | three | 3190,0 650x2088 | 0,0-3190,2088 |
| Left | three | 0,0 650x2088 | 650,0-3840,2088 |
| Top | three | 0,0 3840x515 | 0,515-3840,2088 |
| Bottom | three | 0,1573 3840x515 | 0,0-3840,1573 |
| Right, gap 8 | none | 3441,12 399x515 | 0,0-3441,2088 |
| Right, a full-screen window in front | three | hidden | 0,0-3190,2088 |
| Killed | | gone | 0,0-3840,2088 |

Docked left from Preferences by a click, a floating panel started again docked,
with its two drawers and Preferences open. Turned off there, it floated where it
had been and the work area was whole.

With a second screen of 1920 by 1080 at 175 % to the right of it, and a window
maximized on each. That window ended at the panel on the docked screen and was
whole on the other. Started with three drawers; the second screen has room for
one.

| Docked on | Panel | Work area of its screen |
|---|---|---|
| Second, right | 4980,0 780x996 | 3840,0-4980,996 |
| Second, left (where the two meet) | 3840,0 780x996 | 4620,0-5760,996 |
| Second, top | 3840,0 1920x618 | 3840,618-5760,996 |
| Second, bottom | 3840,378 1920x618 | 3840,0-5760,378 |
| Second, left, no drawer, gap 8 | 3840,14 467x618 | 4307,0-5760,996 |
| Main, right (where the two meet) | 3190,0 650x2088 | 0,0-3190,2088 |
| Second, right; that screen gone | 3190,0 650x2088, on the main one | 0,0-3190,2088 |
| the screen back | 4980,0 780x996 | 3840,0-4980,996 |
| the screen back at 2560 by 1440 | 5620,0 780x1356 | 3840,0-5620,1356 |
| Second one left of the main, left | -1920,0 780x996 | -1140,0-0,996 |
| Second one left of the main, right | -780,0 780x996 | -1920,0--780,996 |

The first build lost the panel when its screen went: Windows 11 minimises the
windows of a screen that goes away, and an empty strip was left on the other.
fynedesygn restores the window first now.

## Gaps found

- GLFW: no layer surface on Wayland. A fork, `ushineko/glfw` (R18).
- fynedesygn: a docked glance panel: told its edge and strip, it lays the
  column out below the cards, widens away from the edge and fills to the
  strip's bottom; on Windows, the AppBar with its window-procedure hook
  (R19, R20). A fynedesygn spec, released before this spec's PR.
