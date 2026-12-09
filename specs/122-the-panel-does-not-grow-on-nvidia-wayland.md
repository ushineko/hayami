# 122 — the panel does not grow on NVIDIA Wayland

**Issue**: #449

## Status: INCOMPLETE

Built and verified on the desk. Open: `make test` on CI (one test needs a
Python module the desk lacks).

## Executive Summary

On Linux with NVIDIA's proprietary driver under Wayland, the desktop panel grows
by about 15 MB an hour for as long as it runs. The cause is NVIDIA's
egl-wayland2 1.0.2, not hayami. The panel sets the driver's documented switch,
`__NV_DISABLE_EXPLICIT_SYNC=1`, for itself before its first window. It does so
only when the variable is unset and the installed egl-wayland2 predates the
fixed release (1.0.3), so the workaround stops applying once the fixed library
is installed. A reviewer should look first at `internal/desktop/explicitsync_linux.go`.

## Context

Measured on two machines (driver 620.70 and 620.85, egl-wayland2 1.0.2, KWin 6.8,
libwayland 1.26), the desktop panel grows 11–17 MB an hour without levelling
off. After five and a half days it held 2.4 GB of anonymous memory.

- **Not the Go heap.** Under `GODEBUG=gctrace=1` the live heap after each
  collection stays at 19–29 MB while the resident size climbs. In the long-lived
  process, about 1.9 GB was in unlabelled anonymous mappings and 0.4 GB in the
  C `[heap]`.
- **heaptrack** shows live malloc memory rising linearly at 15.6 MB/h, matching
  the resident growth. The largest holder at the peak is
  `wl_display_read_events` ← GLFW `handleEvents` ← `_glfwPollEventsWayland`.
  Nearly all of it is freed at exit, so it is held on a queue, not lost.
- **`WAYLAND_DEBUG=client`** shows the mechanism. Under explicit sync
  (`wp_linux_drm_syncobj_v1`, the driver's default), egl-wayland2 creates each
  `wl_buffer` on its own named queue (`EGLSurface(N/0x…)`) and never dispatches
  those queues after the buffer is made. The compositor still sends
  `wl_buffer.release` for every frame.
  - With explicit sync, 0 releases were dispatched in about 3,000 frames.
  - Without it, 214 of 222 were dispatched.

  Each undispatched release is kept by libwayland until the queue is destroyed,
  about 235 bytes a frame.
- **The panel's frame rate is intentional.** It draws at about 15–18 fps
  because the sparklines are interpolated between ticks, so a per-frame leak is
  a steady one. The frame rate is not the defect, and this spec does not change
  it.

Upstream fixed it in NVIDIA/egl-wayland2#56 (merged 2026-10-20): under explicit
sync the per-swapchain queue is not created. The merge came after the version
number was set to 1.0.3, so every 1.0.3 build carries it. It is not released:
the latest tag is v1.0.2.

The fix sends the releases to libwayland's default queue instead, which a
client must dispatch. GLFW's poll dispatches it, so the panel needs nothing
further once 1.0.3 is installed.

With `__NV_DISABLE_EXPLICIT_SYNC=1` set for a two-hour run:

- the C `[heap]` was 15.1 MB at 2 h 5 min, against 25.5 MB at 66 min and
  44.7 MB at 93 min with explicit sync;
- the unlabelled anonymous memory stayed at 7.0 MB;
- the total growth was 13.2 MB/h in the first hour and 2.4 MB/h in the second,
  which is the Go heap settling, against a steady 16–17 MB/h with explicit sync.

Decided with the operator (2026-12-08):

- **The panel sets the variable itself**, early in its start, so no launcher
  script or desktop-entry change is needed.
- **Only when egl-wayland2 is older than 1.0.3**, read from the installed
  library's file name. No library means no change.
- **Only when unset.** `__NV_DISABLE_EXPLICIT_SYNC=0` still forces explicit
  sync on, for testing a fixed driver.

## Requirements

- **R1.** On Linux, before cobra runs and before any window is made, the
  desktop panel sets `__NV_DISABLE_EXPLICIT_SYNC=1` when both of these hold:
  - the variable is not set in its environment;
  - the newest egl-wayland2 found in the standard library directories has a
    version below 1.0.3.
- **R2.** When the variable is set to any value, including empty, `0` or `1`,
  the panel leaves it as it is.
- **R3.** When no egl-wayland2 library is found, or its version cannot be read,
  the panel does not set the variable. A machine without NVIDIA's Wayland
  library is unchanged.
- **R4.** The version is read from the file that the library's soname
  (`libnvidia-egl-wayland2.so.1`) resolves to, in `/usr/lib`, `/usr/lib64`,
  `/usr/lib/x86_64-linux-gnu` and `/usr/lib/aarch64-linux-gnu`. A directory
  that does not exist is skipped.
- **R5.** On Windows and other platforms the call does nothing.
- **R6.** The terminal panel (`hayami-tui`) is untouched. It draws no window
  and is built without cgo.
- **R7.** The code says what it works around and links NVIDIA/egl-wayland2#56,
  so it can be removed once 1.0.3 is the floor.

## Acceptance Criteria

- [x] With egl-wayland2 1.0.2 in a library directory and the variable unset,
  the variable is set to `1` (`TestExplicitSyncIsOffOnlyForALeakingEGLWayland2`).
- [x] With 1.0.3, or a later version such as 1.1.0, it is not set (same test,
  and `TestTheNewestEGLWayland2Decides`).
- [x] With the variable already set to `0`, `1` or empty, it is unchanged
  (`TestASetVariableIsLeftAlone`).
- [x] With no library, an unreadable version or a missing directory, it is not
  set (`TestNoReadableEGLWayland2ChangesNothing`).
- [x] `cmd/hayami` calls it before `cli.GUI` and `gui.Start`; `hayami-tui` does
  not call it (`cmd/hayami/main.go`, the only caller).
- [x] Built and run on the desk, with nothing set by the launcher: a 15-second
  `WAYLAND_DEBUG=client` run shows no `wp_linux_drm_syncobj` requests, and
  `wl_buffer.release` dispatched for 214 of 218 frames. The variable is set
  with `setenv` after the process starts, so `/proc/PID/environ`, which is the
  environment at `exec`, does not show it; the protocol is the evidence.
- [x] Run with `__NV_DISABLE_EXPLICIT_SYNC=0`, the panel keeps it: 422 syncobj
  requests for 211 frames, and only the four releases from the buffers'
  creation dispatched.
- [ ] `make test` and `make lint` pass on Linux, and the Windows build compiles.
  `make lint`: 0 issues. The desktop package linted as Windows shows only the
  five gosec findings `main` already has, and `hayami-tui` and the desktop
  package build for Windows and macOS. `make test` passes except
  `TestTheSlugAgreesWithThePythonItself`, which fails the same way on `main`
  on the desk (the Python it runs lacks `structlog`); left open for CI.
- [x] A changelog line under `### Unreleased` in `README.md`.

## Out of scope

- The panel's frame rate (intentional).
- Draining egl-wayland2's private queue from the panel, as some projects do.
  That would depend on the library's internals for a bug fixed upstream.
- The terminal panel, Windows and macOS.
