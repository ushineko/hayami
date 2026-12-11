# 123 — the panel does not grow on NVIDIA's driver

**Issue**: #452

## Status: COMPLETE

## Executive Summary

On Linux with NVIDIA's proprietary driver, the desktop panel still grows by
about 2.5 MB an hour after spec 122. The cause is inside the driver: an array
in `libnvidia-eglcore` grows by about 48 bytes for every frame and is never
trimmed. A driver key found by users, `__GL_4718a5=0`, stops it. The panel
sets that key for itself before its first window, only when the variable is
unset and NVIDIA's EGL library is installed. A reviewer should look first at
`internal/desktop/driverprofiler_linux.go`.

## Context

Measured after 0.26.1 on two machines: driver 620.70.06 and 620.85,
egl-wayland2 1.0.2, KWin 6.8, with explicit sync off as spec 122 sets it.

- **Steady growth.** Over 12 and 25 hours, unnamed anonymous memory grew
  2.1–2.6 MB an hour, at the same rate in each half of the run. The C
  `[heap]`, the Go heap and the other mappings stayed flat.
- **heaptrack** shows live malloc memory rising in steps, each about 1.5 times
  the last: 0.7, 1.1, 1.6 and 2.4 MB at 0.69, 1.04, 1.56 and 2.34 hours. Each
  step divided by the time since the one before is 3.1 MB an hour. That is
  one array, reallocated 1.5 times larger whenever it fills, whose contents
  grow at a constant rate: about 48 bytes a frame at the panel's frame rate.
  An allocation that size gets its own mapping from glibc, which is why the
  growth shows up as unnamed memory.
- **Who allocates it.** The largest holder at the peak, 12.4 MB over 20
  allocations, is allocated in `libnvidia-eglcore` (12 frames), called from
  `libnvidia-egl-wayland2` (2 frames) and `libEGL_nvidia` during a swap.
  There are no hayami, Fyne, GLFW or libwayland frames below the cgo call.
  Both NVIDIA libraries are stripped, and debuginfod has no symbols for this
  egl-wayland2 build, so the functions are not named.
- **Not hayami's.** Neither hayami nor Fyne creates a GL or EGL sync object.
  The panel's frame rate is intentional (spec 122) and sets only how fast the
  driver's array grows.
- **Reported upstream, unanswered.** On NVIDIA's forums, users report a
  host-memory leak in `libnvidia-eglcore` that grows one array without
  bound: a compositor reached a 10 GiB array in 12 days (thread 385726, driver
  615). It reproduces without Wayland. In thread 371770 a user found that
  `__GL_4718a5=0` keeps the process flat. A decompilation reading takes the
  key for the switch of a per-context GPU busy-time profiler that is on by
  default; another, unconfirmed, says only NVIDIA's power daemon reads the
  profiler's figures. NVIDIA has not replied, and no driver is known to be
  fixed.
- **The key, measured.** On one machine, the same panel:

  | | unnamed anonymous memory |
  |---|---|
  | without the key, 12.4 h | 6.7 → 34.3 MB, +2.37 MB/h |
  | with `__GL_4718a5=0`, 4.1 h | 6.5 → 6.8 MB, +0.06 MB/h |

  With the key, total anonymous memory went 71.4 → 70.7 MB.

Decided with the operator (2026-12-10):

- **The panel sets the key itself**, as spec 122 sets explicit sync, so no
  launcher change is needed.
- **Only when NVIDIA's driver is installed**, read from the presence of
  `libnvidia-eglcore.so.*` in the library directories spec 122 reads. No
  driver version is gated on, since none is known to be fixed.
- **Only when unset.** Setting it to anything, such as `1`, keeps the
  driver's default.
- **No upstream report.** The forum threads cover it.

## Requirements

- **R1.** On Linux, before cobra runs and before any window is made, the
  desktop panel sets `__GL_4718a5=0` when both of these hold:
  - the variable is not set in its environment;
  - a file matching `libnvidia-eglcore.so.*` is in one of `/usr/lib`,
    `/usr/lib64`, `/usr/lib/x86_64-linux-gnu` and
    `/usr/lib/aarch64-linux-gnu`.
- **R2.** When the variable is set to any value, including empty, `0` or `1`,
  the panel leaves it as it is.
- **R3.** Without NVIDIA's EGL library in those directories, the panel does
  not set it. A directory that does not exist is skipped.
- **R4.** On Windows and other platforms the call does nothing.
- **R5.** The terminal panel (`hayami-tui`) is untouched.
- **R6.** The code says what it works around, that the key is undocumented
  and how it was found, so it can be removed when a fixed driver is known.
- **R7.** The changelog says the key is undocumented and how to keep the
  driver's default.

## Threat model delta

No boundary touched. The panel sets a variable in its own environment, read
by a library it already loads; nothing crosses an account or a privilege.

## Acceptance Criteria

- [x] With a `libnvidia-eglcore.so.<version>` in a library directory and the
  variable unset, it is set to `0`, whatever the version
  (`TestTheDriverProfilerIsOffWhereNVIDIAsDriverIs`), and one directory with
  it among several is enough (`TestTheDriverInAnyDirectoryCounts`).
- [x] With the variable already set to `0`, `1` or empty, it is unchanged
  (`TestASetProfilerKeyIsLeftAlone`).
- [x] With no NVIDIA EGL library, only other libraries, or a missing
  directory, it is not set (`TestNoNVIDIADriverChangesNothing`).
- [x] The tests fail when the value set is changed and when the library
  check is removed. Setting `1` fails
  `TestTheDriverProfilerIsOffWhereNVIDIAsDriverIs` and
  `TestTheDriverInAnyDirectoryCounts`; skipping the library check fails
  `TestNoNVIDIADriverChangesNothing`.
- [x] `cmd/hayami` calls it before `cli.GUI`, beside the spec 122 call;
  `hayami-tui` does not (`cmd/hayami/main.go`, the only caller). Built on the
  desk and run under gdb to `glfwInit`, before any window: `getenv` returns
  `0` for `__GL_4718a5` (and `1` for `__NV_DISABLE_EXPLICIT_SYNC`); started
  with `__GL_4718a5=1`, it returns `1`.
- [x] `make test` and `make lint` pass on Linux, and the desktop package
  builds for Windows and macOS. `make lint`: 0 issues. `make test` passes
  except `TestTheSlugAgreesWithThePythonItself`, which fails the same way on
  `main` on the desk (the Python it runs lacks `structlog`).
- [x] Installed on both desks and started by the autostart unit with nothing
  set by the launcher. The variable is set with `setenv` after the process
  starts, so `/proc/PID/environ` does not show it; the released binary run
  under gdb to `glfwInit` is the evidence that it is set. 0.26.2 on both
  desks (drivers 620.70.06 and 620.85.02): the launcher set no `__GL_`,
  `__NV_` or `CLAUDE` variables, and under gdb at `glfwInit` `getenv`
  returned `0` for `__GL_4718a5` and `1` for `__NV_DISABLE_EXPLICIT_SYNC`
  on both.
- [x] Monitored on both desks: unnamed anonymous memory stays flat (under
  0.5 MB an hour after the first 15 minutes) over at least four hours.
  Sampled every 5 minutes, fitted from 0.27 to 4.53 hours of uptime:

  | driver | unnamed anonymous memory | first half | second half |
  |---|---|---|---|
  | 620.70.06 | 6.4 → 6.6 MB, +0.04 MB/h | +0.07 | +0.02 |
  | 620.85.02 | 6.3 → 6.8 MB, +0.12 MB/h | +0.21 | +0.04 |

  Before 0.26.2 the same desks grew +2.37 and +2.63 MB/h. The C `[heap]`
  and other mappings grew at most 0.05 MB/h; the Go heap moves with
  garbage collection.
- [x] A changelog line under `### Unreleased` in `README.md`.

## Out of scope

- The panel's frame rate (intentional).
- Reporting upstream.
- The terminal panel, Windows and macOS.
