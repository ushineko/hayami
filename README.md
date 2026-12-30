# hayami (早見)

**Version**: 0.29.1

*a chart you read at a glance*

hayami is a small panel that shows, at a glance, four things about your desk:
the battery of your mouse, keyboard and headset, your network traffic, your
processor's, graphics card's and liquid cooler's temperatures, and how much of
your Claude Code and Codex allowance you have used. It runs as a frameless
window that stays on top of the desktop, and as a pane in a terminal. It runs
on Linux and on Windows; what differs between them is in
[Platform notes](#platform-notes).

The name means "quick look": a 早見表 is a chart read at a glance. hayami
replaces two Python programs, `peripheral-battery-monitor` and
`claude-usage-widget-windows`, and shares the usage cache with them while
they are still installed.

## Contents

- [The five sections](#the-five-sections)
- [Screenshots](#screenshots)
- [Installing](#installing)
- [Running it](#running-it)
- [Preferences and settings](#preferences-and-settings)
- [Platform notes](#platform-notes)
- [Architecture](#architecture)
- [Development](#development)
- [Credits](#credits)
- [Licence](#licence)
- [Changelog](#changelog)

## The five sections

Each reading is a **section**. A section is drawn only when it has something
to show, and you choose which sections appear and in what order. A hidden
section is not polled at all.

| Section | What it shows | Where it reads from |
|---|---|---|
| Clock | The time to the second and the date, as the card's heading: the time at the left, the date at the right. On by default, at the top | The system's clock, read at the turn of each second |
| Peripherals | Battery level and charging state of mice, keyboards, headsets and game controllers, a cell per kind of device | [sanshoku](https://github.com/ushineko/sanshoku): Logitech HID++ (including devices behind a receiver), Razer (including the Basilisk Ultimate on its dongle or its cable), SteelSeries, the AULA F75 through its 2.4 GHz receiver, the DualSense over USB or Bluetooth, Bluetooth headsets and other devices through BlueZ on Linux and Windows' own Bluetooth battery level on Windows, AirPods on Linux |
| Network | Download and upload rate and totals per interface, with a two-minute trend. A Wi-Fi interface also shows its signal, band, channel and link rate | `/proc/net/dev` and nl80211 on Linux; the interface table and the WLAN service on Windows. The network's name is never read |
| Hardware | Processor and graphics card load and temperature, the memory in use, and a liquid cooler's coolant temperature, fan and pump speeds, with a five-minute trend | hwmon by label, `/proc/stat`, `/proc/meminfo` and the NZXT Kraken's status report on Linux; on Windows, the system's load counters, `GlobalMemoryStatusEx`, D3DKMT and the `GPU Engine` counters, and the sensor helper (PawnIO) or LibreHardwareMonitor for the processor's temperature. `nvidia-smi` only for what those leave out |
| Development | One meter per account with the percentage used and when it resets, `CC` for Claude Code, `CX` for Codex and `AG` for Google Antigravity (`AG gemini`, plus optional `AG 3p` for third-party models switched on in Preferences). Its drawer adds, once switched on in Preferences, two weeks of your GitHub and GitLab activity, a day per cell, and each day's pull requests, merge requests, issues and pushes by repository | The Anthropic OAuth API, the Codex app-server and `agy usage --json`, through a cache shared with the Python tools. GitHub's GraphQL API with `gh`'s sign-in, and a GitLab host's API with `GITLAB_TOKEN` from `~/.secrets.env` or `glab`'s, or keys given in Preferences |

The sections can be laid out three ways, in either panel:

- **stack**: one card above another.
- **grid**: columns that reflow to the width, as in `btop`.
- **row**: one full-width line per reading, its bar stretching across. In the
  window, row has no card headings and no trend plots, except the clock's,
  whose heading is its reading.

A usage reading that is more than five minutes old stays on screen and is
marked stale: dim in the terminal, with its age in the window's hover note.
A window that has reset since the reading is left out, because its old figure
no longer applies. When the server refuses an account's Claude login, the
account says "needs a login" on its card, in every window and pane; sign in
with Claude Code again and it clears once the next reading arrives.

### What is behind a reading

In the window, a click anywhere on a card opens a drawer beside the panel, as
tall as the cards, with what the card has no room for. A second click
anywhere on the same card closes it, and a click on another card changes
what it shows.

| Click on | The drawer shows | Where it reads from |
|---|---|---|
| The cooler card, on **CPU** (`c`) | Programs by processor time, as a share of the whole machine | `/proc/<pid>/stat` on Linux; the system's process table on Windows |
| The cooler card, on **GPU** (`g`) | Programs by their busiest engine on that card | The `GPU Engine` counters on Windows; DRM fdinfo on Linux, and `nvidia-smi pmon` for a card on NVIDIA's own driver |
| The cooler card, on **Mem** (`m`) | Programs by the memory they hold | `/proc/<pid>/statm` on Linux; the private working set on Windows |
| The bandwidth card | Programs by download and upload rate | TCP socket counters on Linux; event tracing on Windows, where Windows allows it |
| The usage card | Every account, one under another: its limits, what the week went on, extra usage and credits | The same cache entries the meters are read from; opening the drawer makes no request |

The cooler's drawer has a switch under its heading, **CPU  GPU  Mem**, for
the lists the machine has. Click one or press its letter. The card opens
next on the list it last showed.

A list is as long as the drawer is tall and does not scroll, greatest first.
Press `f` to filter it by name, with a regular expression if you like; Return
keeps the filter and Escape clears it. Programs with one name are one line.
A program is shown by its name and never by its command line, its path or
its owner.

The usage drawer is not a list. When every account does not fit the cards'
height it scrolls inside the drawer, by the wheel or by Up, Down, Page Up,
Page Down, Home and End, and the panel stays the height it was.

**Several at once.** Shift-click a card to open its drawer beside the ones
already open; on the cooler card each Shift-click opens the next of its
lists, CPU, then GPU, then Mem. Shift-click a card whose drawer is open to
close just that one, or Shift-click a choice in a drawer's switch to open it
in a drawer of its own. A plain click with several open closes them all.
The drawers go as far as the screen has room; after that a Shift-click shows
the new detail in the outermost drawer.

**Fill.** Once the drawers reach the edge of the screen's room, the outermost
offers **Fill**, which widens every open drawer by the same amount until the
panel reaches the screen's edge; the cards stay as they are. Press it again
to put the drawers back. Opening or closing a drawer ends it. Where hayami
cannot learn the room beside the panel (a desktop other than Plasma or
Windows) Fill is not offered.

The CPU, GPU and Memory drawers open as wide as their lists need, where the
screen has the room: each program also shows how many processes share its
name, the list's other figures (memory in the CPU list, the processor share
in the Memory list, both in the GPU list) and, where the memory's total is
known, its share of all memory, under a line naming each column. With less
room the drawer is narrower and shows as many columns as fit whole, in that
order; filling gives it the rest. A drawer's width is decided when it opens,
so no reading resizes it. `hayami-tui detail cooler/cpu` prints every
column, and `--json` carries them.

**Above or below.** A panel down one side of the screen has no room beside
it. Choose **Above or below** for the detail drawer on the Window page of
Preferences and the drawers open in a column under the cards, or over them
when the panel is low on the screen; **Below** and **Above** name one. The column is one width:
the cards widen to the widest drawer while it is open, towards the side of
the screen with room. Each drawer is a fixed height, held to the room on
its side, and Fill makes them taller until the panel reaches the top or
bottom of the screen. The cards stay where they are on the screen. Plasma
and Windows only.

**Docked to an edge.** On KDE Plasma and Windows the panel can hold an edge of the screen,
as a taskbar does. Choose **Dock** on the Window page of Preferences: the left,
right, top or bottom edge of the screen the panel is on. Maximized windows on
that screen fit beside it, and make room as it grows; a full-screen window
covers it. The details always fill the edge. At the left and right they stand
below the cards and share the height, and at the top and bottom they stand
beside the cards and share the width. **Gap** keeps some space from the
desktop's own panel, for one that draws past the room it takes. Changing either
restarts the panel, which comes back with its drawers open. A docked panel
cannot be dragged or tucked; turn Dock off and it floats where it was before.
If its screen is switched off it moves to another, and comes back with it.

Windows you have put in a KWin tile keep their share of the room that is left,
so a tile that left space for a floating panel leaves it again below a docked
one. Maximize the window, or change the tile.

On Plasma, KWin knows a docked panel by the window class `hayami`, and the floating one
and Preferences by `io.ushineko.hayami`. A window rule, or a blur effect that
goes by class, needs both.

On Linux, Dock needs a Wayland session whose compositor has layer-shell version 5,
which Plasma 6.8 has and GNOME does not. Where it is missing the setting is not
shown. It is not there on macOS. On Windows the panel still hides for a
full-screen app while docked, and its strip is kept, so no window moves.

The Memory drawer sums up the machine over its list: the memory used of the
total, with a bar, what is available, the cache (buff/cache on Linux, the
system cache on Windows), and the swap or the page file in use of its size,
or "none". It is drawn whole where the drawer keeps at least ten lines of the
list under it, and not at all otherwise; a reading never draws or hides it.
`hayami-tui detail cooler/memory` prints it above the list.

The CPU drawer does the same for the processor: the load with a bar and a
plot of the last five minutes, a row of cells, one per core, each brighter
the busier it is (an offline core is an empty outline in its place), the
average clock of the highest a core reaches, the load average (on Windows,
which has none, the processor queue), and how many processes and threads
there are.

The GPU drawer sums up the card: its memory used of its total, with a bar,
its graphics and memory clocks, and the power it draws of its limit. These
come from nvidia-smi on an NVIDIA card, run only while the GPU list is shown,
and on Linux from an AMD card's driver; another card shows the lines with
"--" and says why.

The IO drawer is iotop's view without iotop's root: each program's reads
from and writes to the disks, a cell per disk coloured by how busy it is,
the read and write rates with a plot, the IO pressure (on Windows the disk
queue) and the rates swapped in and out. On Linux a program reads only the
IO of the programs it could trace, its owner's ordinary ones, so the rest
of what the disks did is one line, "other". On Windows every program's
figure is all of its IO, files, network and devices together, and the note
under the list says so.

**Tuck it away.** Hover over the cards and a small button appears in their
top-right corner. Click it and the panel tucks into a small square with
hayami's icon, at the cards' bottom corner nearest the screen's edge. Click
the square to bring the panel back where it was, drawers and all. While
tucked nothing is read. The square moves the way the panel does (Meta-drag
on Plasma, a drag on Windows), and the panel unfolds from wherever it is put,
kept inside the screen.

**It comes back as it was.** A restart brings back the drawers that were open,
in their order, filled if they were, and the panel tucked if it was. A page
opened from a row in a list comes back as the list. A drawer is left out when
its section is hidden or the screen has no room for it.

Nothing here is read until the drawer is open, and it stops when the drawer
closes. The drawers open on whichever side of the panel the screen has room
on; Preferences, Window can name a side.

The network list is partial and says so under the list:

- **Linux** counts TCP only on its own. UDP and QUIC have no per-socket
  counters, so video calls and much of a browser's traffic are missing, and a
  socket whose program your user cannot see is counted under "other". With
  hayami's network helper (see [The Linux network helper](#the-linux-network-helper))
  the list counts every protocol and every account's programs, and the Peers
  breakdown lists traffic forwarded for a virtual machine, a container or a
  Tailscale exit node by interface, so what is left is headers and multicast.
- **Windows** gives the network by program only to an administrator, and the
  panel runs as you. The list is read from hayami's network helper, a service
  the installer sets up when asked (see
  [The network helper](#the-network-helper)). Without it the drawer says
  "needs hayami's helper". With it, the list counts TCP and UDP.

The terminal panel has the drawer too, read-only. Tab (or the arrows) chooses a card
with something behind it and Enter opens it; inside, the list's letter
switches lists (c g m i, p e), `f` filters, the arrows or j/k mark a line and Enter
drills into it, space pauses the reading, PgUp and PgDn scroll the usage
breakdown, and Esc goes back a step: up from a program's page, out of the
filter, then the drawer closes. Where the pane is wide enough the drawer
stands beside the cards; otherwise, and in `row`, it takes the pane until
Esc. It turns no VPN on or off and ends no process; the window does those.
`hayami-tui detail` prints the same detail once.

The terminal panel reads the mouse, for the wheel over the Network card's VPN
lines, so selecting text in it takes Shift in most terminals.

## Screenshots

Taken by `make screenshots` from live readings on a Linux desk.

The desktop panel, in the Breeze Dark scheme:

![The desktop panel: four translucent cards stacked. Peripherals shows a mouse and a headset, each with its battery percentage, charging state and a bar; Bandwidth shows the download and upload rate and totals of two interfaces over a trend line; Cooler shows the processor's and graphics card's load and temperature, the coolant temperature and the fan and pump speeds over a trend line; Usage shows a meter for each of three accounts with its percentage and when it resets](docs/img/gallery-panel.png)

The terminal panel in a 100-column pane, where the grid makes two columns:

![The terminal panel at 100 columns in its grid: Peripherals and Bandwidth in the left column, Cooler and Usage in the right, the batteries' bars and the usage meters drawn in line characters and each trend as a small block chart](docs/img/gallery-pane-column.png)

The same readings at 160 columns in the row arrangement:

![The terminal panel at 160 columns in rows: a line for each device with its level and bar at the right, a line for each interface's rates, a block-chart trend line for each interface and direction, lines for the processor, graphics card, coolant and speeds, and one full-width meter per usage account with its figures and reset time](docs/img/gallery-pane-row.png)

The preferences window:

![Preferences, Sections page: a checkbox for each of the four sections with up and down buttons to reorder them, a choice of stack, grid or row, and a checkbox for each network interface the bandwidth section can watch, with a switch to show every interface](docs/img/gallery-prefs-sections.png)

![Preferences, Window page: the panel's own interface font, monospace font and text size, the checkbox that installs the frameless always-on-top window rule, and the slider for how opaque the cards are](docs/img/gallery-prefs-window.png)

![Preferences, Appearance page: the preferences window's own colour scheme, fonts, text size and interface scale, with a sample of regular, bold, monospace and status text](docs/img/gallery-prefs-appearance.png)

![Preferences, About page: the program's icon, name, version and summary, notes on its origin and what it writes, the facts table naming the settings file and the sections shown, and the start of this README below them](docs/img/gallery-prefs-about.png)

## Installing

### Checking a download

Every file a release publishes carries build provenance: GitHub signs that
it was built by this repository's release workflow, from the tagged
commit. Check one before running it, with the GitHub CLI:

```
gh attestation verify hayami-<version>-linux-amd64-installer -R ushineko/hayami \
  --signer-workflow ushineko/hayami/.github/workflows/build.yml \
  --source-ref refs/tags/v<version>
```

A file changed after the build, built anywhere else, or from another tag
fails. The check says nothing about the file's name, so use the version you
meant to install. A version with a hyphen (`0.11.14-rc.1`) is a pre-release,
whatever the release page says of it: it may be built from a branch, and is
not for installing unless you are trying it on purpose.
`SHA256SUMS` in the same release says a download is whole; the attestation
says who built it. How the repository's practices read from outside is its
[OpenSSF Scorecard](https://scorecard.dev/viewer/?uri=github.com/ushineko/hayami).
Releases before the first to carry it have no attestation.

### On Linux

**An installer.** A [release](https://github.com/ushineko/hayami/releases)
carries `hayami-<version>-linux-amd64-installer`: one program that holds both
panels and needs no toolchain and no archive. A download is not executable
until you say so:

```
chmod +x hayami-<version>-linux-amd64-installer
./hayami-<version>-linux-amd64-installer                # the wizard
./hayami-<version>-linux-amd64-cli-installer --yes       # no window: install with the defaults
./hayami-<version>-linux-amd64-cli-installer --dry-run   # list every change, make none
~/.local/share/hayami/uninstall                         # remove it, keeping your settings
```

It installs to `~/.local/share/hayami`, links both programs from
`~/.local/bin`, adds the launcher entry and the icon, starts the panel when
you log in, and starts it when it is done unless you say no
(`--launch=false`). A panel that is already running, from an earlier install
or from `install.sh`, is stopped first, so there is one panel afterwards and
not two; terminal panels are left running. It installs for you and not for
the computer, and asks for no password: the [udev rule](#the-udev-rule) is
copied to `/etc/udev/rules.d` only where that directory is yours to write,
and otherwise the installer prints the two commands that install it. What
the install replaced, a copy `install.sh` put in `~/.local/bin`, the
uninstaller puts back. To build the installers from a checkout:
`make installer`, which writes them to `dist/`.

**A tarball.** The same release has both programs built for linux-amd64 with
`install.sh` beside them:

```
tar xzf hayami-<version>-linux-amd64.tar.gz
cd hayami-<version>-linux-amd64
./install.sh
```

This needs no Go or C toolchain. The desktop panel links the system's OpenGL
and X11 or Wayland libraries, so it needs a glibc at least as new as the one
it was built against. If it does not start, build from a checkout instead.

From a checkout, which builds first:

```
./install.sh                # both programs, a launcher entry and an icon
./install.sh --autostart    # and start the panel when you log in
./install.sh --dry-run      # show what it would do, change nothing
./uninstall.sh              # remove those, keeping your settings
```

Everything goes under `~/.local`, and running it again is safe. Two things
are not installed automatically: the [udev rule](#the-udev-rule), which needs
root, and the [KWin rule](#kwin-and-the-window) that removes the titlebar.

The installer leaves `peripheral-battery-monitor` alone; the two can run side
by side. To switch over:

```
rm ~/.config/autostart/peripheral-battery-monitor.desktop   # stop it at login
pkill -f peripheral-battery.py                              # stop it now
./install.sh --autostart                                    # start hayami at login
```

### On Windows

From a checkout, in PowerShell. The build needs Go and an x86_64 mingw gcc
(`winget install --id BrechtSanders.WinLibs.POSIX.UCRT -e`); the script uses a
gcc on `PATH`, or finds the one winget installed.

```
.\scripts\install_windows.ps1               # both programs and a Start menu shortcut
.\scripts\install_windows.ps1 -Autostart    # and start the panel when you log in
.\scripts\install_windows.ps1 -WithSensors  # and LibreHardwareMonitor, for the CPU temperature
.\scripts\install_windows.ps1 -WithNetwork  # and the network helper, for bandwidth by program
.\scripts\install_windows.ps1 -DryRun       # show what it would do, change nothing
.\scripts\uninstall_windows.ps1             # remove those, keeping your settings
```

Everything is per user, under `%LOCALAPPDATA%\Programs\hayami`: no
administrator rights, no registry writes, no `PATH` changes. The two
exceptions are opt-in and each asks Windows for an administrator once:
`-WithSensors` and `-WithNetwork`. The programs
carry hayami's icon and version, which the Start menu and a file's Properties
show. Installing over a running panel works: Windows renames the running copy
to `<name>.old`, it keeps running until restarted, and the next install
removes it.

**An installer.** A release carries
`hayami-<version>-windows-amd64-installer.exe`: one program that holds both
panels and needs no toolchain to run, built with
[fynstall](https://github.com/ushineko/fynstall) (spec 059). Double-click it
for the wizard. It is a program with a window, so it shows no console, and on
a terminal it prints but asks nothing; `…-cli-installer.exe` beside it is the
same installer for a terminal, with no wizard. CI builds both on every run
and keeps them as the `hayami-windows-installers` artifact. To build them
here:

```
go install github.com/ushineko/fynstall/cmd/fynstall@v0.2.4   # the version go.mod requires
.\scripts\installer_windows.ps1 -Windowed -WithCliOnly
dist\hayami-<version>-windows-amd64-installer.exe                  # the wizard
dist\hayami-<version>-windows-amd64-cli-installer.exe --dry-run    # list every change, make none
```

It installs to the same directory, adds the Start menu shortcut and an entry
in Settings > Apps, starts the panel at login, and puts both programs on
`PATH`. When it is done it starts the panel, so an upgrade brings back the
panel it stopped: clear "Launch now" on the last page, or pass
`--launch=false`, to leave it stopped. Its Sensors page checks for PawnIO
and the sensor helper, says what it found, and offers to install them; the
offer is never taken for you.
The uninstaller, in the install directory and in Settings > Apps, stops the
panel, removes what the install added, and keeps your settings. Remove a
copy the script installed first
(`.\scripts\uninstall_windows.ps1`): the two do not know of each other.

## Running it

```
hayami                                    # the desktop panel
hayami --preferences                      # its preferences window
hayami --preferences=about                # opened on one page
hayami-tui                                # the terminal panel
hayami-tui --sections usage --arrangement row
hayami-tui --once                         # one frame, for a prompt or status line
hayami-tui readings                       # the readings as JSON, no display needed
hayami-tui doctor                         # what each section found, and why not
hayami-tui detail cooler/cpu              # what is behind a reading: programs by processor
hayami-tui detail bandwidth --json        # ... by network use, as JSON
hayami-tui network-helper                 # whether the network helper is installed
hayami-tui arrangements                   # the values --arrangement takes
hayami-tui serve                          # the service, in the foreground
hayami-tui api status                     # whether the service is installed and running
hayami-tui api get sections/cooler        # one of its answers, as JSON
```

`--sections` and `--arrangement` apply to that run only and never write to the
settings file, so a terminal pane can show one section in a row while the
desktop panel shows all four. `hayami-tui --sections usage --arrangement row`
is what replaces `claude-usage-widget-windows`'s `--tui` and `--line` panes.
The desktop panel takes neither flag; it follows its settings.

On Linux, move the panel as any frameless window (Alt-drag on KDE). On
Windows, drag it from anywhere on it, and it opens where you left it.
Right-click it for Preferences, Opacity and Quit.

Every way hayami runs, the panels, the one-shot commands, the service and the
helpers, with what starts each and which account it runs as, is in
[ARCHITECTURE.md](https://github.com/ushineko/hayami/blob/main/ARCHITECTURE.md).

### The service

Other programs of your account, a status bar, a script or another panel, can
read what the panel reads from a service: `hayami-tui serve` answers with the
readings and what is behind each one, as JSON over a socket
only your account can open, under a published contract
([api/openapi.yaml](https://github.com/ushineko/hayami/blob/main/api/openapi.yaml)).
It reads a section only while a program asks for it, and needs no
administrator to run.

It is set up by default:

- **Linux.** The installer's Service page writes a systemd user socket and
  service, `hayami-api`. The first program to connect to
  `$XDG_RUNTIME_DIR/hayami/api.sock` starts it, and it stops after five
  minutes with nobody reading. Clear the page's box (`--api=no`) to leave it
  out; running the installer again with the box cleared, or uninstalling,
  removes it.
- **Windows.** The same page registers a per-user service, `hayami-api`,
  that Windows starts as each account that signs in, on the pipe
  `\\.\pipe\hayami-api-<SID>`. Its program is a copy in Program Files, so
  registering or updating it asks for an administrator once.
- **macOS.** A launchd agent of your own, `io.ushineko.hayami.api`, started
  by the first connection: `hayami-tui api-service install` sets it up and
  `hayami-tui api-service remove` removes it, until the installer is built
  for macOS.
- **Anywhere else**, or without a service manager, run `hayami-tui serve`
  in the foreground.

The same readings come as messages over a WebSocket, `/v1/ws`, for a program
that would rather hold one connection than read an event stream.

It can also listen on `127.0.0.1:47930`, for programs that cannot open a
socket, such as a Herdr panel. Any account on the computer can reach a local
port, so there it serves the WebSocket alone, and each connection begins with
a challenge both sides answer with a token from `api-tcp.json` in your
settings, which only your account can read. The token itself never crosses
the connection. The installer's Port page sets it up with the service, on by
default; `hayami-tui api-service tcp` moves it, gives it a new token or
removes it.

`hayami-tui api` is its reference client: `status`, `get`, `watch` for a
stream (`--ws` over the WebSocket), and `check`, which holds every answer to
the contract; `--tcp` uses the port.
[docs/api.md](https://github.com/ushineko/hayami/blob/main/docs/api.md)
describes what it serves.

## Preferences and settings

The preferences window has four pages:

- **Sections**: which sections show, their order (the panel follows at once),
  the arrangement, which network interfaces the bandwidth section watches,
  and whether every peripheral goes on one line, so the panel grows wider
  instead of taller past two devices (the window's; a pane wraps).
- **Window**: the panel's fonts and text size, how opaque its cards are, the
  KWin rule on Linux, the side the detail drawer opens on, the edge it is
  docked to on Plasma, and on Windows whether it hides for a full-screen app.
- **Appearance**: the preferences window's own colour scheme, fonts and scale.
- **About**: the version, where files live, and this README.

The terminal panel reads the same settings and picks up a change within two
seconds.

Settings live in `~/.config/hayami/settings.yaml` on Linux and
`%APPDATA%\hayami\settings.yaml` on Windows. A setting that belongs to one
section is kept under that section's name:

```yaml
hayami:
    sections:
        - peripherals
        - bandwidth
        - cooler
        - usage
    arrangement: stack
    sectionSettings:
        bandwidth:
            interfaces:
                - eno2
            vpnCheckSeconds: 120
            vpns:
                - name: office-gateway-udp
                  label: Office
                  checks:
                      - type: ping
                        target: 10.0.0.1
                      - type: dns
                        target: intranet.example.com
                        prefix: "10."
        cooler:
            lhm: http://127.0.0.1:8085/data.json
```

Files from before 0.9.0, with `interfaces` and `lhm` directly under `hayami:`,
are still read, and both shapes are written.

No interface is watched until you choose one. The preferences list the real
interfaces first and keep virtual ones (container bridges, loopback, tunnels)
behind "Show every interface".

The last reading of each section is kept in `sections.json`, under
`~/.cache/hayami` on Linux and `%LOCALAPPDATA%\hayami` on Windows, so a panel
that has just started shows what it last knew, dimmed, until a live reading
arrives. Readings older than a day are ignored, and deleting the file is safe.

The usage cache is shared with the Python tools: `~/.cache/claude-usage-widget`
on Linux, `%LOCALAPPDATA%\claude-usage-widget\cache` on Windows.

## Platform notes

### Windows

- **The window needs no rule.** It has no titlebar, stays on top and is
  translucent on its own. It snaps to screen edges when dragged. If no monitor
  covers the place it was left, it opens where Windows puts it.
- **It hides for a full-screen app.** While the window in front covers the
  whole of the panel's monitor (a browser in full screen, a game in borderless
  full screen) the panel hides, and it comes back without taking the focus. A
  maximised window does not count, nor does a full-screen app on another
  monitor. Turn it off in Preferences, Window.
- **Peripherals** read through Windows' own HID driver, with no vendor
  software and no administrator rights. Confirmed on Windows: Logitech HID++
  devices, the Razer Basilisk Ultimate on its dongle and its cable, and the
  AULA F75 through its receiver. SteelSeries devices and a Logitech Unifying
  keyboard such as the K800 are expected to work and are not yet confirmed.
  A Bluetooth headset paired to Windows is read at the battery level Windows
  shows for it (confirmed: a Bose QC35); it is listed while it is connected.
  AirPods' per-ear levels are read on Linux only, and a headset paired
  through a USB Bluetooth transmitter such as the UGREEN BT701 reports
  neither battery nor connection.
- **Hardware**: the processor's load and name come from the system, and the
  graphics card's temperature, load and name from D3DKMT and the `GPU Engine`
  counters, Task Manager's sources, for any vendor. The load is the busiest
  engine, as Task Manager shows it, so it reads lower than `nvidia-smi`. The
  NZXT Kraken is read on Linux only.
- **Network** offers the interfaces Network Connections shows; loopback,
  the `Local Area Connection*` adapters and IPv6 transition tunnels are behind
  "Show every interface".

#### The processor's temperature: the sensor helper

Windows gives a processor's temperature only to a kernel driver. hayami's
sensor helper reads it through [PawnIO](https://pawnio.eu/), the signed
driver LibreHardwareMonitor also uses, so LibreHardwareMonitor is not
needed (spec 103). It is optional; without it, or LibreHardwareMonitor, the
processor's row shows the load only, and the hover note and `doctor` say
why.

The installer's Sensors page sets both up. From a terminal,
`hayami-tui sensor-helper install --with-pawnio` does the same: it installs
PawnIO with winget (`namazso.PawnIO`) where it is missing, as you, then the
helper as an administrator. Windows asks for an administrator for each. Use
PawnIO 2.1.0 or later.

The helper is a Windows service, `hayami-sensors`. It runs as LocalSystem,
because PawnIO serves only SYSTEM and administrators, and only while a panel
reads the temperature. It copies hayami-tui and two signed PawnIO modules
(`AMDFamily17.bin`, `IntelMSR.bin`, from PawnIO.Modules 0.2.12, LGPL-2.1) to
`%ProgramFiles%\hayami`, loads a module only if it is the copy hayami
carries, calls only its read functions, and serves the temperature down a
pipe only your account can open. `hayami-tui sensor-helper remove` removes
it, and uninstalling hayami does too; PawnIO stays.

#### The processor's temperature: LibreHardwareMonitor

The panel asks the sensor helper first and LibreHardwareMonitor after it, so
a desk set up for LibreHardwareMonitor keeps working.
[LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor)
reads it through PawnIO too, and serves its readings from a small web
server; hayami reads `http://127.0.0.1:8085/data.json`.

`install_windows.ps1 -WithSensors` installs and configures it, skipping any
step already done, and then checks that a temperature is served. Windows asks
for administrator rights once. It runs LibreHardwareMonitor from a copy in
`%ProgramFiles%\LibreHardwareMonitor`, not from where winget puts it: the
startup task runs it with administrator rights at every logon and no prompt,
and winget's folder, under `%LOCALAPPDATA%`, is one any program you run can
change. Running the script again after winget updates it refreshes the copy.
To do the same by hand:

1. `winget install --id LibreHardwareMonitor.LibreHardwareMonitor -e`, then,
   as administrator, copy its folder (under
   `%LOCALAPPDATA%\Microsoft\WinGet\Packages`) to
   `%ProgramFiles%\LibreHardwareMonitor`.
2. Run that copy as administrator and accept the PawnIO driver it offers on
   first start. Do every step below in that copy.
3. **Options > Remote Web Server > Run**, port 8085, no authentication
   (hayami sends no password).
4. **Options > Minimize On Close**, **Start Minimized** and **Minimize To
   Tray**. Without Minimize On Close, closing its window quits it and the
   temperature goes with it.
5. **Options > Run On Windows Startup**, which starts it at logon with
   administrator rights and no UAC prompt. It registers the copy it is run
   from, which is why that copy belongs in Program Files.

The script changes only these settings, and keeps the original file as
`LibreHardwareMonitor.config.bak-hayami`. `uninstall_windows.ps1` leaves
LibreHardwareMonitor in place and prints the commands that remove it. For
another port, set `sectionSettings.cooler.lhm` in the settings file.

**Keep port 8085 blocked in Windows Firewall.** LibreHardwareMonitor's web
server listens on every network interface, whatever address it is given, and
the same server accepts requests that change fan settings. Windows Firewall
blocks inbound connections by default; add no rule that allows this port.
hayami only reads `data.json`.

#### Wi-Fi details and location access

Since Windows 11 24H2 the WLAN service describes the connection only to
desktop apps allowed location access, because the access point's address can
locate the machine. To see signal, band, channel and link rate, turn on
Settings, Privacy & security, Location, "Let desktop apps access your
location". Without it the Wi-Fi row shows what it can, and the hover note and
`doctor` say why the rest is blank.

#### The network helper

The drawer behind the bandwidth card lists programs by network rate. Windows
gives that only to an administrator: the kernel's network provider is open to
SYSTEM, Local Service and Administrators, and membership of Performance Log
Users does not change it (measured on Windows 11). hayami does not run as an
administrator, so the list comes from a helper. It is optional. Without it
the drawer says "needs hayami's helper" and the rest of the panel is as it
is.

The installer's Network page offers it, `--network=yes` asks for it on the
command line, and from a checkout it is `install_windows.ps1 -WithNetwork` or
`hayami-tui network-helper install`. Windows asks for an administrator once.
What that does:

- copies `hayami-tui.exe` to `%ProgramFiles%\hayami\hayami-network.exe`,
  where only an administrator can change it;
- registers the service `hayami-network` to run that copy as Local Service,
  which is not an administrator, started on demand;
- lets your account, and no other, start the service and read its pipe.

The service runs only while a panel shows the list: opening the drawer starts
it, and it stops itself about fifteen seconds after the drawer closes. It
sends process IDs and byte counts down a pipe and reads nothing back.

```
hayami-tui network-helper          # installed or not, which version, running or not
hayami-tui network-helper install  # install it, or put this version in its place
hayami-tui network-helper remove   # stop it, unregister it, remove its program
```

Uninstalling hayami removes it, and asks for an administrator to. An upgrade
leaves it in place and working; the installer's Network page offers to bring
it up to the new version. It serves one account: installing it from a second
account on the same computer moves it to that account.

### Linux

#### The Linux network helper

Linux keeps no byte counters for a UDP socket, and the TCP counters hayami
reads are lost when a connection closes between two readings; seeing either,
or another account's programs, takes a privileged program. The helper is
that program, and it is optional. Without it the list is TCP only, as
above.

It counts packets with eBPF as they reach or leave each socket, by the
process using the socket and the two ends, and the packets the machine
forwards, by the two interfaces. It needs Linux 6.4 or later, with BTF
(`/sys/kernel/btf/vmlinux`, on by default on most distributions).

```
sudo hayami-tui network-helper install --allow $USER
```

The installer's **Network** page offers it, as on Windows: tick the box
and your desktop asks for an administrator once, through polkit. From a
terminal, `hayami-tui network-helper install` asks the same way, and with
sudo, as above, it asks nothing. `install.sh --with-network` prints the
line; hayami never runs sudo itself. What it does:

- copies `hayami-tui` to `/usr/lib/hayami/hayami-network`, where only root can
  change it;
- writes `hayami-network.socket` and `hayami-network.service` to
  `/etc/systemd/system` and starts the socket, `/run/hayami-network.sock`,
  which only your account may open;
- the service runs that copy as an account systemd makes for the run, with
  the three capabilities loading eBPF programs needs (`CAP_BPF`,
  `CAP_NET_ADMIN`, `CAP_PERFMON`) and none of root's others.

The service starts when a panel opens the list and exits about fifteen
seconds after the drawer closes; the programs are attached only while it
runs. It sends process IDs, the two ends of each connection and byte counts
down the socket and reads nothing back. Any account can already see the
connections with `ss`; what is new to yours is the byte counts and which
program of another account's holds each one.

```
hayami-tui network-helper                       # installed or not, which version, running or not
sudo hayami-tui network-helper install --allow $USER   # install it, or put this version in its place
sudo hayami-tui network-helper remove           # stop it, remove its units and its program
```

An upgrade leaves it working; run the install line again to bring it up to
the new version. Uninstalling hayami leaves it, and says the line that
removes it.

#### The udev rule

hayami opens the receivers, headset base stations and cooler on your desk
itself, as you. A device node is yours to open only when a udev rule grants
it to the logged-in user; without one, the card says the device is *not
permitted*. `packaging/60-sanshoku.rules` is that rule, matched by vendor:
Logitech, SteelSeries, Razer, NZXT and the AULA F75's receiver. Bluetooth
needs no rule.

`install.sh` and the installer both copy it to `/etc/udev/rules.d` when they
can, and otherwise print the commands. From a checkout or the tarball:

```
sudo install -m644 packaging/60-sanshoku.rules /etc/udev/rules.d/60-sanshoku.rules
sudo udevadm control --reload
```

The installer, where it may not write there, leaves a copy in
`~/.local/share/hayami/share/` and prints the same two commands with that
path. Then replug the device, or reboot.
`hayami-tui doctor` names any device it may not open. `uninstall.sh` and the
uninstaller remove the rule they installed, or print the commands to, and
leave a rule of the same name that is not their copy.

#### KWin and the window

hayami draws its own translucency: the gaps between cards are not painted,
and the cards fade to the opacity you set. Only the compositor can remove the
titlebar, so on KDE Plasma hayami installs a KWin rule when you ask, from
Preferences, Window, or with `hayami window install` (`hayami window status`
and `hayami window remove` check and undo it). Without the rule the panel has
a titlebar. KWin already places an active full-screen window over the panel,
so the Windows hide-for-full-screen option is not needed there.

The detail drawer needs KWin for three things a Wayland program cannot do
itself: learn how much room is beside the panel, grow sideways without moving
the cards, and give the keyboard back to the window you were in. hayami loads small KWin scripts for
these while it runs and unloads them when it stops. Without KWin the drawer
opens on the right and the panel keeps the keyboard after a click.

#### VPNs and the keepalive helper

A VPN you choose in preferences, on the Sections page, from NetworkManager's and
OpenVPN3's lists, gets a line on the Network card while it is not down; one that is
down is connected from the drawer. While a tunnel is up, its rates and totals sit
under that line and join the trend, and the totals count from when its interface was
created. The VPN lines are held to one tunnel's height, and past that the wheel
over them scrolls them; in the terminal panel the wheel does the same, and with the
Network card chosen the arrows scroll them before moving to the next card. A check is a ping or a
DNS lookup, sent only while the tunnel is up. The Network drawer's `VPN` view plots
each tunnel, and connects, disconnects and bounces it; a disconnect and a bounce take
two presses. All of this works with nothing else installed, and nothing acts on a VPN
unless you press something.

The keepalive helper is what keeps a tunnel working with no panel open. It is optional:
a service of your own account that needs no administrator.

```bash
hayami-tui vpn-keepalive install    # or the installer's VPN page, or --keepalive=yes
hayami-tui vpn-keepalive status     # doctor says the same
hayami-tui vpn-keepalive remove     # an uninstall does this too
```

It starts with your desktop session, comes back from a crash, and stays stopped if you
stop it. It does nothing to a VPN until you tick **Keep this VPN working** for it in
preferences. For a VPN that is ticked:

- A failed check bounces the tunnel. A pass resets the count. **While a tunnel is down,
  traffic leaves outside it,** and a bounce that will not reconnect stays that way until it
  does; you get a notification. Whoever can block the VPN's traffic can cause this, so
  where that matters, use a kill switch or leave this off.
- A third failure in a row disconnects it and leaves it down until you press
  **Re-enable keepalive** in the drawer. A check target that has gone away looks like a
  tunnel that has, so aim checks at something reliable. One unanswered ping is one
  failure; the default limit is 5 s.
- A tunnel that drops is re-dialled, waiting from 30 s up to 10 minutes between tries,
  and an outage never disables it. The first failed re-dial sends a notification. **Re-dial
  it when it drops** turns this off for one VPN, and a drop is then only notified on.
- A VPN it has not seen up since it started is left alone. It never opens a new tunnel.
- **Disconnect in the drawer stays down** until you press Connect, and this survives a
  restart. A tunnel taken down any other way, with `nmcli` for one, looks like a drop and
  is re-dialled within seconds.
- An OpenVPN3 tunnel gets a notification and nothing else, because reconnecting it can need
  you at its sign-in page. Reconnect it from the drawer.
- **Something else reconnects it**, ticked for a VPN of either system, is for one that a
  system service runs and brings back by itself, as openvpn3's `openvpn3-session@` unit does
  with `Restart=always` for a profile that signs in with a certificate. hayami then never
  starts it. The first two failed checks in a row close the tunnel, and the service brings it
  back; traffic leaves outside it until then. A third leaves it up, tells you, and closes
  nothing more until a check passes. You are told of a drop, and again if it is not back
  after 5 minutes. The drawer offers only Bounce, which closes it and waits for the service.
  Your account has to be allowed to close the session: for one a service started as root,
  that is openvpn3's `transfer-owner-session`.

The helper runs the checks while it runs, and the panels read what it found. A hidden
Network section does not stop it.

#### Coming from vpn-toggle

hayami does what `vpn-toggle` did, at its defaults, apart from OpenVPN3 above and the
geolocation check, which is left out because it asked a third party. **Do not run both
over one VPN:** two monitors bounce each other's tunnel, and `doctor` warns if they
are both running.

1. Stop it: `systemctl --user disable --now vpn-toggle`.
2. In preferences, take the offer to import its VPNs and checks, which says what it left
   out. Tick **Keep this VPN working** for each one it should look after.
3. Install the helper, as above, and read `hayami-tui doctor`.
4. Once that has run for a while, uninstall it with its own `uninstall.sh`, which removes
   its program, launcher, autostart entry and service, and asks about its settings.

hayami only reads `~/.config/vpn-toggle`, for the import, and never changes it. Whatever
you leave there, its settings, logs and metrics, stays until you remove it, and does
nothing once the program has gone.

#### Not yet confirmed on Linux

Recent work was tested on Windows. On Linux, these have not yet been checked
on hardware: the AULA F75, and the Wi-Fi row through nl80211.

## Architecture

Two programs share one core. `cmd/hayami` is the desktop panel (Fyne) and
`cmd/hayami-tui` the terminal panel (Bubble Tea, built without cgo).
`internal/core` produces each reading as plain data with no toolkit,
`internal/view` describes a section, and each panel only arranges it. Devices
are read through [sanshoku](https://github.com/ushineko/sanshoku). The window
is a glance window from [fynedesygn](https://github.com/ushineko/fynedesygn).
The layers, the rules a change is held to, and where to add a device, reading
or section are in
[docs/architecture.md](https://github.com/ushineko/hayami/blob/main/docs/architecture.md).
How it runs, as panels, commands, the service and the helpers, is in
[ARCHITECTURE.md](https://github.com/ushineko/hayami/blob/main/ARCHITECTURE.md).

## Development

```
make setup          # install the pinned linter
make test           # tests with the race detector
make lint
make build          # both panels
make vuln           # govulncheck, before every tagged release
make screenshots    # the gallery above, from live readings
                    # (KDE/Wayland, kdotool, spectacle, alacritty, python3 with Pillow)

tools/screenshot.sh --what prefs:about        # one screenshot
tools/watch-ci.sh --pr 123                    # wait for a PR's CI; exits 1 naming the failing tests
tools/watch-ci.sh --ref v1.2.3                # the same for a tag's release build
tools/shot-tui.sh out.png 150 6 ./hayami-tui --sections usage
                                              # a terminal pane (KDE/Wayland)
```

On Windows, run `scripts\winres.ps1` before `go build`: it generates the icon
and version resources (`cmd/*/rsrc_windows_amd64.syso`), which are not
committed. The installer and CI run it.

This README is also the About page in the preferences window, so links to
other documents are full URLs.

## Credits

The device protocols were learned first from other open-source projects, and
the program is built on other people's libraries;
[docs/credits.md](https://github.com/ushineko/hayami/blob/main/docs/credits.md)
lists them with their licences.

## Licence

MIT. See
[LICENSE](https://github.com/ushineko/hayami/blob/main/LICENSE).

## Changelog

### 0.29.1 (2026-12-30)

- **Fixed**: a panel set to dock could start floating, without a word, when the
  compositor was slow to say whether it could dock. The panel now waits up to 5
  seconds, and says on stderr when it floats instead (#496, spec 129).
- **Fixed**: the panel could crash as it quit, losing settings not yet written
  and the restart that a change to Dock asks for (#496, spec 129).
- **Fixed**: a docked panel could come back longer than its screen. A drawer that
  opened as the strip was being measured was counted twice (#496, spec 129).
- **Added**: a docked panel writes the length of its strip to stderr when it
  changes (#496, spec 129).

### 0.29.0 (2026-12-29)

- **Added**: a VPN can be marked **Something else reconnects it** in
  preferences, for one a system service runs, such as an OpenVPN3 profile
  that signs in with a certificate. The keepalive helper then closes a tunnel
  that fails its check and leaves the reconnecting to the service, where it
  could only notify before; it leaves the tunnel up at the third failure in
  a row. The drawer offers Bounce alone, and no longer starts a session that
  competes with the service's (#493, spec 128).

### 0.28.1 (2026-12-29)

- **Fixed**: GitLab activity was refused when `glab` is signed in through the
  browser (OAuth, as with single sign-on) rather than with a personal access
  token. hayami now sends either kind the way GitLab takes both, and asks
  `glab` for the token through its credential helper, which renews one that
  has run out (#490, spec 127).

### 0.28.0 (2026-12-28)

- **Google Antigravity usage** beside Claude Code and Codex (#487, spec 126).
  When `agy` is on `PATH`, hayami reads `agy usage --json` behind the shared
  usage cache's two-minute gate (`usage-antigravity.json`), using `agy`'s own
  Google sign-in and reading no credential. `AG gemini` is shown by default;
  Antigravity's third-party model pool (`AG 3p`, Claude and GPT models run
  through `agy`) is off by default and can be switched on under
  `sectionSettings.usage.antigravityThirdParty` or in Preferences, Sections,
  updating the panel live from the existing cache.

### 0.27.0 (2026-12-26)

- **Kill all** ends every process of a name (#483, spec 125). A program is
  often several processes that are siblings under a launcher, not
  descendants of the one drilled into, so Kill left most of a browser
  running. The new button is beside Kill on a process's page, and on the
  page of a name in the cooler's and the bandwidth breakdown's lists. Its
  first press reads the process table and asks "Kill N?"; the second ends
  those processes and what each started, TERM then KILL (on Windows, close
  then end). The panel's own process and the terminal or session it was
  started from are never included.

### 0.26.8 (2026-12-24)

- **Fixed**: on macOS the usage section no longer says "needs a login" while
  Claude Code is signed in (#478, spec 124). With both Claude Code's Keychain
  item and a `~/.claude/.credentials.json` beside it, hayami read the file,
  which Claude Code no longer refreshes. It now reads the Keychain item when
  it can. When the Keychain is locked, as over ssh, it reads the file without
  refreshing it.

### 0.26.7 (2026-12-24)

- **Fixed**: reading a Razer Mouse Dock Pro's battery no longer resets the
  dock (#473). sanshoku asked the dock's keyboard interface as well as its
  control interface, and a request to the keyboard interface dropped the dock
  off USB about three times a minute. sanshoku 0.8.1 asks only the control
  interface.

### 0.26.6 (2026-12-21)

- **Fixed**: pressing a mouse button past the eighth over the panel no longer
  quits it (#470). GLFW, which the window is drawn through, numbers eight
  buttons and asserted that a button was one of them before dropping the
  rest, so a mouse with more aborted the panel. The GLFW fork hayami builds
  with now drops such a button, and on Wayland one numbered below the left
  button too.

### 0.26.5 (2026-12-19)

- **Fixed**: a drawer's plot no longer stays blank until the panel restarts
  (#467). Hidden for a minute, behind another list or in a drawer too short
  for its summary, a plot came back with its space kept and nothing drawn in
  it: Fyne had dropped its renderer, and the new one drew at no size.
  fynedesygn 0.1.130 draws a plot, a meter's bar and a heat strip at their own
  size.

### 0.26.4 (2026-12-19)

- **Fixed**: a Razer mouse no longer goes missing from the panel while hotaru
  draws lighting to it. A Razer device keeps one reply, and hotaru's frames
  took the battery's. sanshoku 0.8.0 holds the lock Razer programs share
  around each request and its reply, and asks again for a reply that is not
  its own; hotaru needs the same sanshoku for the lock to help
  (ushineko/sanshoku#126).
- **Fixed**: `doctor` prints each of a section's errors on a line of its own.
  Two errors from one poll were run together into one line.

### 0.26.3 (2026-12-12)

- **Fixed**: on Windows the sensor helper no longer leaves the PCI bus's lock
  held, which made LibreHardwareMonitor and every other program that reads
  the bus wait and time out. sanshoku 0.7.0 releases the lock from the thread
  that took it (#370).

### 0.26.2 (2026-12-10)

- **Fixed**: on Linux with NVIDIA's driver, the desktop panel no longer grows
  by some 2.5 MB an hour. An array in the driver's `libnvidia-eglcore` grows by
  about 48 bytes a frame and is never trimmed, so the panel sets
  `__GL_4718a5=0` for itself, a key users found that stops it. NVIDIA does not
  document the key, and what else it changes is not known; set it yourself, to
  `1` for instance, to keep the driver's default (spec 123, #452).

### 0.26.1 (2026-12-08)

- **Fixed**: on Linux with NVIDIA's driver under Wayland, the desktop panel no
  longer grows by some 15 MB an hour. egl-wayland2 1.0.2 and earlier keep a
  buffer-release event for every frame drawn under explicit sync (fixed upstream
  in NVIDIA/egl-wayland2#56, not yet released), so the panel turns explicit sync
  off for itself while one of those is installed. Setting
  `__NV_DISABLE_EXPLICIT_SYNC` yourself, to `0` or `1`, still decides
  (spec 122, #449).

### 0.26.0 (2026-12-03)

- **Added**: the panel docks to an edge of the screen on Windows too, with the
  same Dock and Gap on the Window page of Preferences. Maximized windows fit
  beside it and make room as it grows, its details fill the edge, and it hides
  for a full-screen app without giving up its strip. It moves to the main screen
  while its own is off, and back when that returns (spec 121, #436).

### 0.25.0 (2026-12-02)

- **Added**: the detail drawers can open above or below the cards, in a
  column, for a panel down a side of the screen: Above or below by the room,
  Below or Above, on the Window page of Preferences. The column is as wide
  as its widest drawer, each drawer a fixed height held to the room, Fill
  reaches the top or bottom of the screen, and the cards stay where they are
  (spec 120, #435).
- **Added**: on KDE Plasma the panel docks to the left, right, top or bottom
  edge of the screen: Dock and Gap, on the Window page of Preferences.
  Maximized windows fit beside it and make room as it grows, and its details
  fill the edge. The panel builds on a fork of GLFW for it, which can make the
  window a layer surface (spec 121, #436).
- **Added**: the panel comes back with the drawers it had, in their order,
  filled or tucked if it was. It opened closed before (spec 121, #436).
- **Fixed**: a reading that arrived as the panel quit could crash it before its
  settings were saved.
- **Changed**: `make vuln`'s second scan reads upstream GLFW as well as
  upstream Fyne, since both are replaced by forks.
- **Changed**: the panel builds on the Fyne fork's `v2.9.0-ushineko.7`, a
  newer Fyne base with fixes for fonts kept after a theme change, widgets
  held for a minute after they leave the window, fallback fonts parsed before
  any text needs them, and the image decoder's advisories. An image with
  fewer pixels than its size is no longer handed to GL. The panel's own
  memory falls from about 180 MB to about 104 MB (spec 119, #431).
- **Fixed**: `make vuln`'s second scan, of upstream Fyne, reads the working
  tree as the first does; it read only what was staged, so a `go.mod` change
  not yet staged was scanned at the old version (#432).

### 0.24.1 (2026-11-27)

- **Fixed**: on Windows the TCP port is served as soon as its key is written,
  by the installer or `hayami-tui api-service tcp`, instead of from the next
  sign-in (spec 117, #423).
- **Fixed**: a WebSocket whose client has sent nothing for 90 s is closed, so a
  Herdr mod reload no longer leaves its old connection open with its sections
  still polled. A client resends its subscription to stay; `hayami-tui api
  watch` does it every 30 s. Contract 1.2 (spec 118, #424).

### 0.24.0 (2026-11-27)

- **Added**: the service's readings over a WebSocket, `/v1/ws`: the event
  stream's sections and details as messages, and a subscription changed
  without reconnecting (spec 116, #418).
- **Added**: the service also listens on `127.0.0.1:47930`, for programs that
  can open a TCP connection but not a socket, such as a Herdr panel. It serves
  the WebSocket alone, behind a challenge both sides answer with a token from
  `api-tcp.json` in your settings, which only your account can read; the token
  never crosses the connection, so a program that took the port first learns
  nothing. The installer's new Port page sets it up with the service, on by
  default; `hayami-tui api-service tcp` moves it, gives it a new token or
  removes it, and `hayami-tui api --tcp watch` and `check` read through it.
  Contract 1.1 (spec 115, #417).
- **Note**: to go back to an older version, remove the port first
  (`hayami-tui api-service tcp --remove`, or the installer with
  `--apitcp=no`). An older installer leaves the port's socket unit, and an
  older service handed that port would serve it without these checks.

### 0.23.2 (2026-11-26)

- **Fixed**: the Development drawer's GitHub strip and day pages list your
  own private repositories' commits again. GitHub's contribution list leaves
  every private repository out, so they are read from each repository's
  default branch (spec 114, #411).
- **Docs**: `ARCHITECTURE.md` maps every way hayami runs (the panels, the
  one-shot commands, the service and the helpers) with what starts each and
  as which account; the README describes the service and how it is set up on
  each system; `SECURITY.md`'s scope follows the threat model's boundaries.

### 0.23.1 (2026-11-25)

- **Added**: the service runs on macOS, as a launchd agent of your own that
  starts when a program connects to its socket in your temporary directory.
  Until the installer is built for macOS, `hayami-tui api-service install`
  sets it up and `hayami-tui api-service remove` removes it (spec 113, #396).
- **Fixed**: the terminal panel builds for macOS without cgo again (the Fyne
  fork's scroller had no fallback there).
- **Fixed**: on a machine with no VPN system (macOS, or a Linux without one),
  the service's bandwidth section read as an error: asking for the VPN rows
  dereferenced a VPN section that was never made.

### 0.23.0 (2026-11-25)

- **Added**: the service runs on Windows, as a per-user service Windows
  starts as each account that signs in, on the pipe
  `\\.\pipe\hayami-api-<SID>` only that account can open. The installer's
  Service page sets it up by default, asking for an administrator once; it
  runs a copy of `hayami-tui` in Program Files, which an upgrade updates.
  The reference client checks which account serves the pipe before it
  writes (spec 113, #396).
- **Added**: `hayami-tui serve`, a service that gives other programs of the
  same account the readings, their details and drills as JSON over a local
  socket, under a published contract (`api/openapi.yaml`): names whole,
  numbers in their units, times as times. Linux, run by hand for now; the
  installer, Windows and macOS follow (spec 113, #396).
- **Added**: `hayami-tui api`, the service's reference client: `address`,
  `status`, `get`, `watch`, `check` (walks every section, detail and drill
  and holds each response to the contract) and `load` (many clients and
  streams at once, at low priority) (spec 113, #396).
- **Added**: the installer's Service page sets up the service on Linux, as a
  systemd user socket that starts it when a program connects; on by default
  on a first install, kept by an upgrade, removed by clearing the box or by
  uninstalling. `hayami-tui api status` says whether it is installed and
  running. `docs/api.md` describes what it serves (spec 113, #396).
- **Changed**: a detail is read once, as plain values, and the window and
  the terminal draw it from them (spec 113, #400).

### 0.22.1 (2026-11-22)

- **Fixed**: a change's description and title fill the drawer's width
  instead of a fixed 36 characters, and flow again when the drawer is made
  wider; the terminal flows them to its columns (spec 112, #393).

### 0.22.0 (2026-11-22)

- **Fixed**: GitHub's day pages list every pull request, review and issue,
  not the first hundred of each, and the repositories created; a day counts
  what it lists, and the "private contributions not listed" line, which was
  an organisation's work this sign-in cannot see, is gone (spec 109, #386).
- **Fixed**: connecting a VPN no longer pushes the cards under the Network
  card down: the VPN lines are held to one tunnel's height and a second
  tunnel scrolls in it (spec 110, #388).
- **Added**: a change on a Development day's page opens its details. A
  pull or merge request's page is its state, times, branches, lines added
  and removed, files, commits, checks, reviews, labels, comments,
  description, and its commits and files; an issue's is its state, times,
  labels and description; a push or a repository's line lists the commits
  made that day. Read on the click and kept for the refresh interval; the
  same lines in Recent open the same pages (spec 111, #390).

### 0.21.1 (2026-11-22)

- **Changed**: the clock is drawn larger, at the sub-heading size, and its
  date stops short of the tuck button instead of running under it (spec 108,
  #383).
- **Changed**: three tests that fail by timing on the Windows runner are
  skipped there until fixed (#376, #380, #381); the preferences tests give
  each window a settings file of its own, so they no longer write your
  preferences-window settings or share one file (#379); `tools/watch-ci.sh`
  watches a PR's or a tag's CI and says which test failed.

### 0.21.0 (2026-11-21)

- **Added**: on Windows, the processor's temperature without
  LibreHardwareMonitor. `hayami-tui sensor-helper install` installs a small
  service, `hayami-sensors`, that reads it through PawnIO as LocalSystem,
  only while a panel reads it, and serves it down a pipe only your account
  can open. It loads one of two signed PawnIO modules hayami carries, pinned
  by hash, and only reads. The panel asks it first and LibreHardwareMonitor
  after it. PawnIO itself is installed with winget (spec 103, #365).
- **Changed**: the installer's Sensors page offers PawnIO and the sensor
  helper instead of LibreHardwareMonitor;
  `sensor-helper install --with-pawnio` does the same from a terminal.
  `install_windows.ps1 -WithSensors` still sets up LibreHardwareMonitor
  (spec 104, #367).
- **Changed**: sanshoku 0.6.0.
- **Changed**: the Network card shows only the VPNs that are not down; one
  that is down is in the drawer, where it is connected. The VPN lines are
  held to three tunnels' height and scroll past that, with the wheel in both
  panels and with the arrows in the terminal panel; the card's plot stays
  where it was. The terminal panel now reads the mouse, so selecting text in
  it takes Shift (spec 105, #371).
- **Added**: the Development drawer says what was done lately. Under the
  GitHub and GitLab strips, **Recent** lists the latest days across both,
  newest first, each day's repositories and what was done in them, filling
  the room left and never making the drawer scroll; **Repositories** is the
  fortnight's three busiest, a bar each. Both come from the forges' last
  reads, with no new request, and `readings` and `doctor` leave them out. The
  drawer's part names and day headings are bold, and a day's lines are
  indented (spec 107, #374).
- **Changed**: fynedesygn 0.1.125.
- **Added**: a clock. A section of its own, on by default at the top: the
  time to the second at the left and the date at the right, as the card's
  heading, with nothing under it. A settings file from before it gets it at
  the top once; hide it or move it in Preferences like any section and it
  stays where you put it (spec 106, #372).

### 0.20.0 (2026-11-19)

- **Added**: the AI Usage card is now **Development** (its key is still
  `usage`). Its drawer can show two weeks of your GitHub and GitLab
  activity, a day per cell coloured against the busiest day; a click on a
  day opens what happened that day by repository, and a click on a forge's
  heading reads it again. Each part is switched on or off in Preferences,
  the forges are off until switched on, and they are read every 10 minutes
  (or as set) and only while the drawer shows them. GitHub uses `gh`'s
  sign-in; GitLab a key from `~/.secrets.env` (`GITLAB_TOKEN`,
  `GITLAB_HOST`) or `glab`'s, or ones given in Preferences. The accounts'
  plan, spend and week by use move to each account's own page
  (spec 102, #360).
- **Fixed**: the bidirectional format characters (right-to-left overrides,
  isolates and marks) are taken out of text from outside with the control
  characters, so a name or title cannot reorder its line in a terminal
  (#361).

### 0.19.0 (2026-11-19)

- **Fixed**: on macOS the usage section read "out of date" and never
  refreshed. Recent Claude Code keeps the default account's credentials in the
  login Keychain, not `~/.claude/.credentials.json`; hayami now reads them —
  and writes a refreshed token back — from the Keychain item
  `Claude Code-credentials` when the file is absent (#357, spec 101).
- **Fixed**: on Plasma, once a second hayami panel had quit (a checkout's
  build, a screenshot run), opening a drawer moved the cards by half the
  drawer's width, and the panel stopped remembering where it was put,
  until it was restarted. A second panel now leaves the panel's KWin
  scripts loaded, and the panel loads its edge hold at each opening and
  puts its position watch back when it has gone (#355, spec 100).

### 0.18.1 (2026-11-19)

- **Fixed**: the usage drawer of an account on a budget, which reports a
  spend and no limits, draws the spend as a bar with its amount and when it
  resets, as the card does. It was a line, and the drawer had no bar at all.
- **Fixed**: a process whose name the kernel cut at fifteen characters is
  listed by its program's whole name, taken from its command line and cut to
  the drawer's column: `qemu-system-x86_64`, not `qemu-system-x86`. Only the
  program's file name is read, never its arguments.

### 0.18.0 (2026-11-17)

- **Added**: the Hardware card says how long the machine has been up
  (spec 099, #348). An Uptime row under Speeds, `3d 04h 12m`, from
  `/proc/uptime` on Linux and GetTickCount64 on Windows, in both panels.
- **Added**: the terminal panel has the drawer, read-only (spec 098, #346).
  Tab chooses a card and Enter opens what is behind it: the lists with their
  columns, the CPU, GPU, Memory and IO summaries, a program's processes and
  the usage breakdown, as the window draws them. The lists' keys, the filter,
  a marked line to drill into, space to pause and Esc to go back work as they
  do in the window. Wide, the drawer stands beside the cards; narrow, it
  takes the pane.
- **Changed**: a row of cells in the terminal draws an idle cell as the
  lowest block and not a space, so an idle machine's cores and disks are
  seen.

### 0.17.0 (2026-11-15)

- **Changed**: the CPU, GPU and Memory drawers open wide enough for their
  columns, without filling, where the screen has the room; other drawers are
  the width they were (spec 093, #335; fynedesygn spec 082).
- **Added**: the Memory drawer sums up the machine over its list: the memory
  used of the total, with a bar, what is available, the cache, and the swap
  or the page file in use of its size. It is drawn where the drawer keeps
  ten lines of the list under it, and `detail cooler/memory` prints it
  (spec 094, #333).
- **Added**: the CPU drawer sums up the processor over its list: the load
  with a bar and a plot of the last five minutes, a cell per core coloured
  by its load, the clock, the load average (the processor queue on
  Windows), and the processes and threads. Drawn by the Memory summary's
  rule; `detail cooler/cpu` prints it, a character per core (spec 095,
  #333; fynedesygn spec 083).
- **Added**: the GPU drawer sums up the card over its list: its memory used
  of its total with a bar, its graphics and memory clocks, and the power it
  draws of its limit. An NVIDIA card is read through nvidia-smi, while the
  GPU list is shown; an AMD card on Linux through its driver's files, which
  have been tested on the kernel's documented layout and not yet on a card.
  Other cards show the lines empty (spec 096, #333).
- **Added**: IO, a fourth hardware drawer (spec 097, #340). The Hardware
  card has an IO row with the disks' read and write rates; the switch is
  CPU GPU Mem IO (key `i`). The list is each program's reads and writes,
  as iotop's DISK READ and DISK WRITE, with what this account cannot see as
  "other" on Linux and every transfer, files, network and devices, on
  Windows. Its summary is the rates with a plot, a cell per disk by how busy
  it is, the IO pressure (the disk queue on Windows) and the swap.

- **Added**: filled, the CPU, GPU and Memory drawers show more columns per
  program: how many processes share the name, the list's other figures, and
  the share of all memory, as many as the width fits; `detail` prints them
  all (spec 092, #332).

### 0.15.0 (2026-11-14)

- **Added**: Fill. When the drawers reach the edge of the screen's room, the
  outermost offers Fill, which widens every open drawer to the same width
  until the panel reaches the screen's edge, a padding pixel or two making up
  what does not divide (spec 090, #327).
- **Added**: the panel tucks into a small square with hayami's icon at its
  corner, from a button that appears over the cards, and comes back where it
  was with a click; nothing is read while it is tucked (spec 091, #328).

### 0.14.2 (2026-11-14)

- **Fixed**: a Claude login the server refused left the usage section showing
  old figures with nothing saying why (spec 089, #325). The account now says
  "needs a login" on its card; any other failed refresh is in the hover
  note and `doctor`; a window that has reset since the reading is no longer
  drawn at its old figure; a refused refresh token is not sent again until a
  sign-in replaces it, and a 429 from the token endpoint is waited out.

### 0.14.1 (2026-11-14)

- **Fixed**: on Windows the panel moved a pixel to the left each time several
  drawers on the left closed at once, and the saved place followed it (#323).
  fynedesygn 0.1.118 (fynedesygn #238).

### 0.14.0 (2026-11-14)

- **Added**: several drawers at once (spec 088, #320). Shift-click a card to
  open its detail beside the drawers already out, or to close its own; on the
  cooler card each Shift-click opens the next of its lists. Shift-click a
  choice in a drawer's switch to open it beside. A plain click with several
  out closes them all. The row stops where the screen does, and the outermost
  takes the next detail. Each drawer has its own reading, pause, drill and
  filter. fynedesygn 0.1.117.
- **Fixed**: a drawer on the right moved the cards left by half its width on
  Plasma 6.8, which keeps a window's centre as it grows. The panel now holds
  its left edge for drawers on the right, as it holds the right edge for
  drawers on the left (fynedesygn #236).

### 0.13.1 (2026-11-06)

- **Fixed**: in the terminal's usage row, a Codex limit on the bar shows its amounts
  (`720/1200 (60%)`), and a window that resets within a day says hours left
  (`5h 100% (2h left)`) rather than `<1d` (spec 087, #316).

### 0.13.0 (2026-11-05)

- **Added**: a VPN that is up shows its rates and totals under its line on the Network
  card, in the columns of the other interfaces, and joins the trend. `readings` gives
  them too. A tunnel coming up or going down changes the card's height (spec 086, #312).
- **Changed**: the VPN drawer's latency plot drifts between checks, as the cards' plots
  do, and a failure that has left its window leaves the plot (spec 086, #312).

### 0.12.1 (2026-11-04)

- **Changed**: the Network card reads as a table. An interface's totals sit in the
  columns of its rates, without arrows of their own, and a VPN's state, latency and
  time sit in the same columns.

### 0.12.0 (2026-11-04)

- **Added**: a VPN can have a line on the Network card, with its state and how
  long it has been connected. Linux only, read from NetworkManager and OpenVPN3
  over the system bus. It is chosen in preferences, on the Sections page, or under
  `sectionSettings.bandwidth.vpns`; nothing changes on a machine that names none
  (spec 085, #298).
- **Added**: the drawer's VPN view connects, disconnects and bounces a chosen VPN, on
  Linux. Disconnect and bounce take two presses. An OpenVPN3 profile's sign-in page opens
  in the browser. The terminal panel only reads (spec 085, #298).
- **Added**: preferences offers once to import vpn-toggle's VPNs and checks, and leaves
  its files alone. A geolocation check is not imported, and the import says so.
- **Added**: a keepalive helper for a VPN switched on for it in preferences, installed
  only when asked, from the installer's new VPN page or with `hayami-tui vpn-keepalive
  install`, as a service of your own account with no administrator: a failed check bounces the tunnel, three in a row disconnect it
  until you re-enable it from the drawer, and a tunnel that drops is re-dialled with a
  growing wait. A VPN you disconnect in the drawer stays down; one taken down with `nmcli`
  looks like a drop. An OpenVPN3 tunnel only gets a notification, since it needs you at
  its sign-in page. An upgrade restarts it, an uninstall removes it, and `doctor` says
  where it stands. Linux only. The README says how to move from vpn-toggle (spec 085, #298).
- **Added**: a VPN can have health checks, a ping or a DNS lookup, made natively by
  one process however many panels are running. Its row shows the latency, or `fail`
  beside `up` for a tunnel that is on and not answering. The Network drawer gains a
  `VPN` view with each tunnel's plot, statistics, address, gateway and routes.

### 0.11.18 (2026-11-04)

- **Changed**: three cards have new names: Bandwidth is now Network, Cooler is
  Hardware and Usage is AI Usage. Settings files and `--sections` keep the old
  keys (`bandwidth`, `cooler`, `usage`).

### 0.11.17 (2026-11-03)

- **Changed**: the desktop panel builds against a fork of Fyne, tag
  `v2.8.3-ushineko.4`, on the commit fynedesygn 0.1.113 pins, as the sibling
  projects do. On Linux a window is no longer stalled by a resize on NVIDIA,
  and a theme override no longer keeps fonts or what it covered. Text now
  comes from Fyne's glyph atlas, so its edges differ slightly from 0.11.16's;
  the fork keeps a translucent panel's alpha under them (spec 084, #293).

### 0.11.16 (2026-11-03)

- **Fixed**: an Ultra account is "CC ultra" when the account record describes
  another account. A store saying "max" whose usage reading has a seven-day
  window and no five-hour one is called Ultra; a record that vouches for the
  store and names its plan still decides (spec 083, #288).

### 0.11.15 (2026-11-03)

- **Security**: CI rebuilds the network helper's eBPF object from its source
  with pinned tools, and fails if it is not the one committed (spec 081, #276).
  `vmlinux.h` is committed, since the object depends on it. The object's bytes
  change for this, in its type information only; the program is the same.

### 0.11.14 (2026-11-01)

- **Security**: a release is built apart from what publishes it. The build
  jobs run no tests, read no cache and can write nothing; the job that signs
  and publishes runs no code from the repository or its modules. A release
  without a suffix must be a commit on `main` (spec 079, #268).
- **Security**: the pin check parses the workflows and is part of the required
  tests, a tracked object or `.syso` file fails the build, and Dependabot waits
  a week before proposing a version (spec 080, #270, #271, #272). The README's
  attestation command checks the workflow and the tag as well (#269).
- **Security**: every file a release publishes carries build provenance,
  checked with `gh attestation verify` as Installing says (spec 075, #242).
  The workflows' Actions are pinned by commit and kept current by Dependabot,
  each job has only the permissions it needs, and every pull request is
  scanned for secrets.
- **Security**: the udev rule matches each device itself, not a parent
  device, so a device plugged into a Logitech, Razer, SteelSeries or NZXT hub
  or dock is no longer opened to the person at the desk; the NZXT rule gave
  raw USB access to anything behind an NZXT hub (#245, sanshoku 0.1.18).
  Copy the rule into `/etc/udev/rules.d` again (`install.sh` and the
  installer do, where they may).
- **Security**: on Windows, the steps that run as an administrator no
  longer trust paths the user can write (#244). The network helper's program
  goes into Program Files as Windows names it, whatever `%ProgramFiles%`
  says, and is copied from a file held open from the start of the install,
  so it cannot be swapped part-way; the LibreHardwareMonitor set-up carries
  its settings code in its command instead of running a script from a
  temporary directory. Setting up LibreHardwareMonitor also works from a
  remote session, where `%USERDOMAIN%` named the wrong account.
- **Fix**: an upgrade no longer installs the network helper, or sets up
  LibreHardwareMonitor, again because an earlier install was told to. Both
  are now decided at each install, so an unattended `--yes` upgrade asks for
  no administrator (#259, fynstall 0.2.6).

### 0.11.13 (2026-11-01)

- **Security**: what the terminal pane, `doctor` and `detail` write has its
  control characters taken out, so a process, device, peer or provider can no
  longer send the terminal an escape sequence (spec 076, #249). An error's
  text in `doctor` and the readings JSON writes your home directory as `~`
  (#246). The HTTP client follows no redirect, so none can carry a token
  elsewhere (#250), and a server's Retry-After is honoured for an hour at
  most, including one another program wrote into the shared cache (#247).
- **Fix**: refreshing the Claude token works again. Its endpoint moved, and
  the old address redirected to a page that does not exist, so every refresh
  failed (#256).
- **Fix**: refreshing the Claude token no longer overwrites what Claude Code
  wrote to its credential file during the refresh. The file is read again
  just before it is written; if Claude Code refreshed meanwhile, its tokens
  stand (spec 077, #248).
- **Added**: on Linux the installer's Network page offers the network
  helper, as it does on Windows; ticking it asks for an administrator once
  through polkit (spec 078, #257). Without polkit's `pkexec`, the install
  log says the sudo line instead. `hayami-tui network-helper install` asks
  through polkit too.

### 0.11.12 (2026-11-01)

- **Security**: on Windows, the LibreHardwareMonitor startup task that
  `install_windows.ps1 -WithSensors` and the installer's Sensors page set up
  runs a copy in `%ProgramFiles%\LibreHardwareMonitor`, not winget's copy
  under `%LOCALAPPDATA%`. The task runs it with administrator rights at every
  logon and no prompt, and any program running as the user could replace
  winget's copy
  ([GHSA-32hh-7v39-jrjg](https://github.com/ushineko/hayami/security/advisories/GHSA-32hh-7v39-jrjg)).
  Run the installer's Sensors page or `install_windows.ps1 -WithSensors`
  again to move an existing set-up; it stops the old copy and moves the task.

### 0.11.11 (2026-10-31)

- **Security**: on Windows, the panel reads the network helper's pipe only
  when the process serving it is the helper's own service, and opens it
  anonymously. While the helper was stopped, any local account could take
  the pipe's name, feed the panel invented rates, keep the helper from
  starting, and, through a regression in 0.11.10, grow the panel's memory
  without bound
  ([GHSA-94c3-mf55-vv8v](https://github.com/ushineko/hayami/security/advisories/GHSA-94c3-mf55-vv8v)).
  What the panel keeps of a helper's lines is now bounded on both systems,
  and the helper's error text reaches a terminal without control characters.

### 0.11.10 (2026-10-31)

- **Added**: on Linux, an opt-in network helper counts the network by process
  for every protocol, every account and connections too short for two
  readings (spec 072, #238). It is a systemd service, started by its socket,
  that counts packets with eBPF and runs as a dynamic user with the three
  capabilities that takes. `sudo hayami-tui network-helper install --allow
  $USER` installs it; Linux 6.4 or later.
- **Added**: with the helper, the Peers breakdown lists traffic forwarded for
  another interface (a virtual machine, a container, an exit node) by that
  interface, marks a tunnel daemon "(tunnel)" because its bytes are the
  tunnel interface's over again, and calls what is left "headers /
  multicast" in place of "unmeasured".

### 0.11.9 (2026-10-31)

- **Added**: "Every device on one line" on the Sections page of the
  preferences. With it on, the peripherals card puts every device on one line
  and the panel grows wider instead of taller; off, the default, it wraps as
  before. The window's alone, in stack and grid; row is still one device per
  line, and a terminal pane wraps to its width (spec 071, #236). Needs
  fynedesygn 0.1.108's `CellGrid.SetOneLine`.
- **Fixed**: an Ultra account is called "CC ultra" with a U badge, not "CC
  max" with an M. Its credential store still says "max"; the plan's name is
  read from Claude Code's account record, and only when the record's tier is
  the store's. The cache file keeps its shared name (#234).

### 0.11.8 (2026-10-29)

- **Changed**: the peripherals card draws a cell per device and no "no
  device" cell for an empty slot, so three devices are three cells rather
  than four with a blank one on its own line. The card grows and shrinks as
  devices come and go; an empty desk is still one dim "no mouse" cell
  (spec 070, #231).

### 0.11.7 (2026-10-28)

- **Added**: on Linux, a peripheral whose battery only the kernel reads is a
  cell: an 8BitDo pad in its Switch (Bluetooth) mode, which BlueZ has no
  battery for, drawn as the band the kernel gives (sanshoku 0.1.17,
  ushineko/sanshoku#62). A device another driver reads as well, such as a
  DualSense, is still one cell, that driver's: the kernel's reader is asked
  last and leaves out what the others listed, whatever name the kernel gives
  the device.
- **Fixed**: a second device of a kind that reports a band and no level is in
  the card's "Also connected" note by its band, not as "0 %".

### 0.11.6 (2026-10-22)

- **Fixed**: the installer upgrades an install whose links in `~/.local/bin`
  replaced an earlier copy (fynstall 0.2.5, ushineko/fynstall#56). The
  installers up to 0.11.5 stopped over such an install with
  "`~/.local/bin/hayami` resolves to ..., outside the directory it belongs
  in", and the only way past was to run the old uninstaller first. An
  installer built by this version upgrades such an install, including one an
  older installer made.

### 0.11.5 (2026-10-22)

- "Bandwidth by peer" draws the Procs / Peers switch, so the process list
  can be reached again by a click, and "Bandwidth by process" no longer
  draws a Back button that led to the peers (#226).
- A build from a working tree says so: `make build`, `install.sh` and
  `install_windows.ps1` stamp `0.11.5-1a2b3c4-dev` unless HEAD is exactly on
  the version's tag with nothing modified, as hotaru does. A release still
  says `0.11.5`, and the version Explorer shows is always the plain number.

### 0.11.4 (2026-10-22)

- The usage card's lower line drops `limit:` and `left`, so the panel can be
  narrower. Once the five hours or the week is used up, a Codex Business
  account's bar shows its individual limit, the bucket then being spent
  (#224).
- sanshoku 0.1.15. Its Logitech driver no longer reports a read whose
  device would not say which it was as a device called "Logitech"
  (sanshoku #54). The udev rule gains the AULA F75 on its cable
  (`258a:010c`), from sanshoku 0.1.14; run `install.sh` again, or copy
  `packaging/60-sanshoku.rules` into `/etc/udev/rules.d`, to pick it up.

### 0.11.3 (2026-10-20)

- **Fixed**: installing the window rule no longer deletes the user's other
  window rules on Plasma 6.8 (#221). The rule was written over whatever rule
  KWin kept first, with a list KWin 6.8 read as the only rule to keep, so
  every other rule in `kwinrulesrc` was deleted, ototo's included, and
  ototo's install did the same to hayami's: the panel got its titlebar back.
  Fixed in fynedesygn 0.1.107, which hayami now builds against.
- **Fixed**: a device heard in one poll is no longer remembered (spec 067,
  #218). The panel kept every device it read as a quiet device for a week,
  so one bad read of a G502 X PLUS, reported as "Logitech" at 0 %, held a
  slot of its own and grew the Peripherals card from two cells to four. A
  device is now drawn as soon as it answers, and kept once it has answered
  in two polls; heard once and gone, it is dropped and not written down.

### 0.11.2 (2026-10-19)

- **Fixed**: the cooler's CPU, GPU and memory lists carry the navigation
  they were given. They shipped with no pause button and no light under the
  pointer, so nothing said a row could be clicked and they looked exactly as
  they had before: the drawer asked the open list whether it was a page
  reached from somewhere, instead of asking the section whether its rows led
  anywhere.

### 0.11.1 (2026-10-19)

- **Fixed**: the bandwidth card's drawer has a switch again, so the Peers
  list can be reached. 0.11.0 shipped it unreachable: a switch is drawn
  only over the lists that carry a label, the process list had none, and
  the panel showed that list with no way to leave it.

### 0.11.0 (2026-10-19)

- The bandwidth drawer can say who a process is talking to (spec 065,
  [#210](https://github.com/ushineko/hayami/issues/210)). A second list,
  "Peers", breaks the network down by interface, then process, then the far
  end of each connection, naming peers by their PTR records and marking the
  ones that are clients of ours rather than destinations we chose. The
  traffic the list does not account for is a row with a figure on it rather
  than only a percentage: it runs between a tenth and a half of an
  interface depending on what is running, because the counters are TCP only
  and the kernel keeps none for a UDP socket at any privilege.
- A row leads to what is behind it (specs 065 and 066,
  [#210](https://github.com/ushineko/hayami/issues/210),
  [#211](https://github.com/ushineko/hayami/issues/211)). A name opens the
  processes behind it -- a browser is forty and the list says one -- and a
  process opens its own page: parent, state, threads, sockets, children,
  and the offer to end it. The bandwidth breakdown also opens a peer, for
  the connections to it. The cooler's CPU, GPU and memory lists have the
  same navigation, one level shallower.
- The open list can be stopped while it is read, and the row under the
  pointer lights. Pause belongs to the detail and not to the panel, so the
  cards behind the drawer keep running.
- A process can be ended from its page, behind two presses. On Linux that
  is SIGTERM to the process and everything it started, then SIGKILL to
  whatever is still there; on Windows the program's windows are asked to
  close and TerminateProcess ends what is left. The tree and not the
  process alone, because ending a parent leaves its children running and
  reparented, which looks like nothing having happened. The outcome is said
  with counts, since part of a tree can be refused.
- The page about a process and its Kill work on Windows (spec 065
  R30-R32), reading the process table and the socket owner tables with no
  helper and no administrator.
- **Fixed**: Kill did nothing on a page reached from the cooler's lists, on
  every platform. It read the page's ID as a bandwidth one and gave up.
- **Fixed**: a drill-down is drawn whole and scrolls, instead of being cut
  to the drawer's height from the end. Beside a short card the page about a
  process kept only "now" and "pid" and silently dropped parent, state,
  threads, sockets and children -- the answers it was opened for.
- **Fixed**: the back button, the pause and the breadcrumbs use a glyph the
  panel's face can actually draw, asked of the face rather than picked by
  eye. The triangles drew as missing-glyph boxes on Windows, and neither
  the bundled face nor Adwaita Sans had them at all: a Linux desk drew them
  only because the platform substituted another font. fynedesygn 0.1.106.

### 0.10.6 (2026-10-17)

- A drawer on the left opens and closes with the cards in place again on
  Plasma 6.8 ([#207](https://github.com/ushineko/hayami/issues/207)). KWin
  6.8 keeps a window's centre when the window widens itself, and the script
  that holds the panel's right edge stood aside whenever the window had
  moved, so the cards slid by half the drawer's width. fynedesygn 0.1.104.

### 0.10.5 (2026-10-16)

- The bandwidth and cooler plots move between polls instead of jumping a
  step when one lands (spec 064,
  [#204](https://github.com/ushineko/hayami/issues/204)). Each drifts left at
  a constant speed over its own section's interval, 2 s and 5 s, and its
  scale blends rather than snaps when a peak arrives or leaves; a trend that
  is filling grows from the right edge instead of re-spacing every point.
  The plot runs up to one poll behind the figures above it, which update at
  once. It costs about one percentage point of a core while the panel is on
  screen. fynedesygn 0.1.103.

### 0.10.4 (2026-10-13)

- A Linux installer (spec 063,
  [#201](https://github.com/ushineko/hayami/issues/201)). A release carries
  `hayami-<version>-linux-amd64-installer`, with a wizard, and
  `…-cli-installer` for a terminal, built by fynstall from the config the
  Windows installers are built from. One program installs both panels under
  `~/.local/share/hayami` with the launcher entry, the icon and the start at
  login, and its uninstaller takes them away and keeps the settings. The
  udev rule is copied to `/etc/udev/rules.d` where that is yours to write
  and is otherwise two commands the installer prints. An install over a
  running panel stops it before it starts the new one. The tarball and
  `install.sh` stay.
- **Fix**: the installer's wizard opens. 0.10.3 made starting the panel the
  default, and the wizard of an installer built with fynstall 0.2.3 from
  such a config stopped before its window, on Windows as on Linux
  (ushineko/fynstall#51). The command-line installer was not affected.
  fynstall 0.2.4 has the fix.

### 0.10.3 (2026-10-13)

- **Fix**: the Windows installer starts the panel when it is done, also on
  the command line. An upgrade stops the running panel, and one run with
  `--yes` left it stopped until somebody started it by hand. The wizard's
  "Launch now" now starts ticked, `--yes` starts the panel, and
  `--launch=false` is how to say no. The fix is the installer framework's
  (fynstall 0.2.3).

### 0.10.2 (2026-10-13)

- **Change**: a click anywhere on a card opens its drawer, and a second click
  anywhere on it closes it (spec 062, #197). The row or the meter under the
  pointer no longer chooses what is shown.
- **New**: the cooler's drawer has a switch between its lists, CPU, GPU and
  Mem, by a click or by `c`, `g` and `m`. The card opens next on the list it
  last showed.
- **Change**: the usage card's drawer shows every account at once, with a
  rule between accounts, and scrolls inside the drawer when they are taller
  than the cards. `hayami-tui detail usage` prints every account;
  `hayami-tui detail "usage/<account>"` prints one, as before.
- **Fix**: on Plasma, closing the drawer no longer flashes the panel
  sideways. The fix is the design system's (fynedesygn 0.1.101).
- **Fix**: the panel is remembered where its cards are, whatever the drawer
  is doing. A panel whose drawer was on the left could be saved at the
  drawer's corner and come back a drawer's width to the left: the compositor
  puts the window back to its open width for a moment after a close, and its
  reports of where the window is arrived out of order. The place saved is
  now worked out from the width the compositor reports, from the newest
  report, once the window has stood still. A panel dragged with its drawer
  out is remembered at once, and not at the next close. Linux only; on
  Windows a move with the drawer out is still remembered at the close.

### 0.10.1 (2026-10-13)

- **New**: on Windows the bandwidth card's list of programs works without
  running the panel as an administrator (spec 061, #194). An opt-in network
  helper reads it: a service that runs as Local Service, only while the list
  is open, and hands the panel process IDs and byte counts. The installer's
  Network page offers it, as do `--network=yes`,
  `install_windows.ps1 -WithNetwork` and `hayami-tui network-helper install`.
  Windows asks for an administrator once. Uninstalling hayami removes it.
- **Change**: without the helper the list says "needs hayami's helper", where
  it said "needs an administrator". Membership of Performance Log Users does
  not give the list, as 0.10.0 said it did.

### 0.10.0 (2026-10-13)

- **New**: a drawer of detail beside the panel (spec 060, #191). A click on a
  card opens it: programs by processor time, by memory, by use of the
  graphics card and by network rate, and an account's limits behind its usage
  meter. Press `f` in a list to filter it. Nothing is read until the drawer
  is open. Preferences, Window chooses the side.
- **New**: the cooler card has a memory row, the share and the amount in use.
- **New**: `hayami-tui detail <section>[/<id>]` prints a detail once, as text
  or with `--json`. `readings` and `doctor` list each section's details.
- The network list is partial: TCP only on Linux, and on Windows only where
  event tracing is allowed, which is an administrator's. The drawer says
  which.

### 0.9.11 (2026-10-12)

- **Fixed**: the installer run as an administrator opens its wizard. Started
  with "Run as administrator" it showed nothing and exited. It now opens,
  and starts the panel from its last page as you, not as an administrator
  (fynstall 0.2.1).

- **Security**: CI and a release are built with the newest patch release of
  Go 1.27, looked up on each run. Releases up to 0.9.10 were built with Go
  1.26.0, whose standard library has known vulnerabilities in `net/http`,
  `crypto/tls` and `crypto/x509` that hayami's code reaches; `govulncheck`
  finds none with 1.27.2. A build on a desk uses the desk's Go.

### 0.9.10 (2026-10-11)

- **New**: an installer for Windows, built with
  [fynstall](https://github.com/ushineko/fynstall) (spec 059, #187): one
  program that holds both panels, with a wizard, a command line, an entry in
  Settings > Apps and an uninstaller. Its Sensors page checks for
  LibreHardwareMonitor and offers to set it up. `scripts\installer_windows.ps1`
  builds it, CI builds it on every run, and a release carries it and its
  command-line-only twin. The one with the wizard is a program with a
  window, so no console shows before it. `install_windows.ps1` takes
  `-SensorsOnly` and `-BuildOnly` for it.

### 0.9.9 (2026-10-10)

- **Change**: a peripheral's cell draws its name without the words every
  device on the card shares: "DualSense Wireless Controller" is "DualSense",
  "Basilisk Ultimate Dongle" is "Basilisk Ultimate" (spec 057, #183). With
  four cells two across, those names were cut with an ellipsis. The full name
  is in the card's hover note and in `doctor`.
- **Fix**: a device that is charging and gives no level keeps its cell on the
  peripherals card, with a dash where the number goes and "Charging" under it
  (spec 058, #184). An AULA F75 on its receiver gives no level while its cable
  is in, and plugging it in took the keyboard off the card.

### 0.9.8 (2026-10-09)

- **Change**: the peripherals card has a cell per kind of device, up to four,
  two across: the mouse, the headphones, the keyboard and a game controller,
  always in that order (spec 056, #180). It used to have two, and gave the
  second to whichever device had changed last, so on a desk with four devices
  a different one was there from one glance to the next. A kind keeps its
  cell while the panel remembers a device of it, which is a week (spec 032),
  so a controller switched off stays on the card, dim. A second device of a
  kind is in the card's hover note.
- **New**: the DualSense's battery, over USB or Bluetooth, through sanshoku
  0.1.12's Sony driver (sanshoku spec 017). Over Bluetooth it reads the
  report Steam reads, and asks the controller for it the way Steam does;
  until the controller reconnects, a game that reads it as a generic
  DirectInput gamepad without Steam may not see its input.

- **New**: Bluetooth headsets are read on Windows, at the battery level
  Windows itself shows: sanshoku 0.1.11 reads it from the Bluetooth stack's
  device properties (sanshoku spec 016). Confirmed on a Bose QC35.
- **Docs**: the LibreHardwareMonitor steps write their menu paths with `>`.
  The arrow they used is not in the window's bundled font and drew with a
  missing-glyph mark in About; a test now fails on any README character the
  font it is drawn in lacks.
- **Fix**: the sections table in About no longer breaks its labels ("Sectio
  n"): fynedesygn 0.1.96 keeps a table column at least as wide as its
  longest word.

### 0.9.7 (2026-10-08)

- **Fix**: the udev rule (`packaging/60-sanshoku.rules`) lets the logged-in user
  open the AULA F75's receiver on Linux. hayami's copy of sanshoku's rule had
  fallen behind, so the keyboard would have read as not permitted; a test now
  holds the copy to the rule in the sanshoku version hayami requires.

- **Docs**: the README is checked against the code and rewritten for a first
  reader (#174): Windows is described as reading every section but the
  Kraken, the settings example shows the per-section shape, a Bandwidth claim
  with no code behind it is gone, and links to other documents are full URLs
  so they open from the About page.
- **Fix**: the About page's links and screenshots work (spec 055, #177). A
  Contents entry scrolls the page to its heading, wherever on the entry it is
  clicked; a web link opens in the browser; the gallery is embedded and shown
  instead of its alt text. The summary says Linux and Windows. Needs
  fynedesygn 0.1.93.

### 0.9.6 (2026-10-08)

- **Fix**: a usage reading older than five minutes no longer adds a "read …
  ago" line above the meters, which moved the panel each time it came and
  went and in a one-line pane was all there was to see (spec 054, #172). The
  section is marked stale instead: the terminal draws it dim, and the age is
  in the window's hover note and in `doctor`.

### 0.9.5 (2026-10-08)

- **Fix**: on Windows the programs carry hayami's icon and version, so the
  Start menu entry, the shortcuts and a file's Properties show them; they were
  blank (spec 053, #163). `scripts/winres.ps1` draws the icon from the
  panel's SVG and runs go-winres v0.3.3 with `go run` before the build; the
  installer and CI run it, and the shortcuts point at the executable's icon.
- **Fix**: a section moved in the preferences moves on the panel at once
  (spec 052, #158), with nothing rebuilt and one resize at most (fynedesygn
  0.1.90). The terminal panel follows the settings too: the sections, their
  order and the arrangement, looked at every two seconds, except a value given
  on its command line. A section the settings hide is no longer polled in
  either panel, and one ticked on is polled at once.

### 0.9.4 (2026-10-08)

- **Add**: the panel hides while a full-screen app is in front on its monitor,
  on Windows (spec 051, #167): a browser in full screen or a game in windowed
  or borderless full screen, decided by the window covering the whole monitor
  (fynedesygn 0.1.89). It comes back, in place and without the focus, on
  returning to the desktop. On by default, with a checkbox in Preferences,
  Window. Linux is unchanged: KWin already covers the panel with an active
  full-screen window.

### 0.9.3 (2026-10-08)

- **Fix**: the panel no longer sticks to a screen edge when dragged on
  Windows: it snaps from inside, lets go as soon as the pointer is past the
  snap distance, and goes with the pointer when pushed past an edge
  (fynedesygn 0.1.88).

### 0.9.2 (2026-10-08)

- **Change**: the panel snaps to the screen's edges when dragged on Windows
  (fynedesygn 0.1.87, its spec 058).

- **Fix**: one mouse on the peripherals card. The mouse slot shows a mouse that
  is answering before one that is remembered, and every other mouse is named
  in the note instead of taking the other slot: a mouse read through its
  dongle and then charging on its cable showed twice (spec 050, #162). With
  sanshoku v0.1.10 the Basilisk Ultimate on its cable is a mouse.

### 0.9.1 (2026-10-08)

- **Fix**: the panel starts from the Start menu, a desktop shortcut and the
  `-Autostart` login shortcut on Windows. cobra took any program Explorer
  starts for a console tool someone double-clicked: it printed a note, waited
  five seconds and exited, and a windowed program has nowhere to show the note,
  so a click gave an hourglass and then nothing (#159).

### 0.9.0 (2026-10-08)

The desk on Windows: the processor, the graphics card, Wi-Fi and the
peripherals read there, the processor's temperature through
LibreHardwareMonitor (`install_windows.ps1 -WithSensors`), and the window
draws all three arrangements. Inside, the architecture review's four phases
(docs/architecture.md). On upgrading: settings are read in the old shape and
written in both; the readings cache is discarded once (one blank first
frame); and `hayami-tui readings` gives the cooler as a list of probes.

- **Fix**: an answer from LibreHardwareMonitor that declares itself over the
  8 MiB cap is refused before any of it is read, rather than read up to the
  cap first; the request's timeout is its client's (#151). The test of the
  cap no longer races the one-second timeout under a loaded test run.
- **Add**: the window draws the row arrangement (spec 049), with fynedesygn
  v0.1.86's `glance.Lines`: one line per reading, no card headings, no plots,
  and no second line under a reading, as the terminal draws it. It used to
  stack, and the preferences marked row "terminal only". The parity test now
  draws the window in each arrangement.
- **Change**: each section's settings are its own (spec 046). The settings
  file keeps them under `sectionSettings`, by section: the bandwidth
  section's interfaces, the cooler's LibreHardwareMonitor address. A file
  from an earlier version is read as before, and a save writes the old
  fields too, so an earlier version reading the same file still finds them.
  A section that needs a setting declares it in one place; the panel, the
  terminal and the preferences read it from there.
- **Change (internal)**: the parity test compares what the two shells draw
  (spec 047). Every label, value, detail line, cell and meter a section holds
  must be on the window's card and in the terminal's rendering in stack, grid
  and row; the few differences are an allow-list with reasons (the row
  arrangement's single line per reading and its usage-widget spelling). It
  replaces a test that checked each section key built a source under that
  key. The window still stacks `row`, now waiting on fynedesygn#170.
- **Change**: the usage providers are a table (spec 045). `usage` names each
  provider once, with its cache name, display name, shorthand and decoder, and
  the panel's table says how its accounts are found and fetched; the branches
  on Codex and Claude are gone. Nothing the section shows changes, held by a
  pinned file written before the change, and the cache's names are untouched.
- **Change**: the peripherals' vendors come from sanshoku's drivers (spec 048,
  sanshoku v0.1.9). Each driver describes itself -- its name, what it finds,
  whether a silent device is listed, the systems it reads on -- and a
  receiver's presence is a capability of its own, so hayami imports no driver
  package and a device added to sanshoku needs no change here. On an empty
  Linux card the Bluetooth line now comes before AULA's, in sanshoku's order.
- **Change**: the cooler is a list of probes (spec 044). A reading is
  whatever parts the machine has -- a processor, a graphics card, a coolant,
  a fan and a pump -- each with an ID and its values present or not, and the
  card draws them in the order and colours a table of roles gives. A second
  graphics card would be a second row with no new code. The window matches a
  poll's rows to the card's by ID: a row arriving goes in above the plot, one
  leaving is removed, and a value changing moves nothing. This replaces four
  hidden spare rows per card, a fifth of which went under the plot. Requires
  fynedesygn v0.1.85. The `readings` JSON gives the cooler as `probes`. The
  last-readings cache gains a version, so the first start after upgrading
  draws one blank frame before the first poll.
- **Change**: the cooler's sources are chains, and a platform is one table
  (spec 043). `core.Chain` asks providers in order and records what it
  tried; the processor's temperature and the graphics card are chains, and
  the reason for a gap names every route from that record. `core.Host`,
  declared per platform, carries the chains, the load, name, network and Wi-Fi
  readers, the advice for a device that would not open and the Bluetooth
  drivers; the panel takes it through `Env` and has no platform files left. On
  Windows the card is no longer looked for under `/sys`; on Linux the account
  of a card with no temperature now names AMD's busy file among the routes
  tried. A system that is neither Linux nor Windows reports its absences
  instead of reading Linux paths.
- **Fix**: `install_windows.ps1` installs over a panel or terminal pane that is
  running. Windows will not overwrite a running program but will rename it,
  so the running copy moves aside to `<name>.old`, keeps running the old
  version until restarted, and is removed by the next install. It failed
  whenever either was open. `uninstall_windows.ps1` says which one is running.
- **Change**: `install_windows.ps1 -WithSensors` sets LibreHardwareMonitor up
  the same way on every machine (spec 042): its settings (web server, port,
  no password, start minimized, closing the window hides it rather than
  quitting it), its startup task at logon with administrator rights, and a
  start through that task, each only if not done already, in one elevated
  step; then it checks that a processor temperature arrives. Closing its
  window used to quit it. `doctor` now tells a LibreHardwareMonitor closed
  with its startup task in place from one that is not set to start.
- **Docs**: `docs/architecture.md`, the layers and the rules a change is held
  to (device knowledge in sanshoku, tables over switches, one section registry,
  sensor providers in chains, platform files in core, typed absences, threshold
  bands), where each kind of addition goes, and which of those mechanisms are
  in place and which are planned.
- **Change**: every reading's colour thresholds are a table (spec 039):
  `view.Bands`, one ascending list per reading, in place of six hand-written
  ladders (rates, coolant, battery, a battery's band, quota, the Wi-Fi
  bars). Nothing draws differently; a test pins each status at and around
  every threshold.
- **Change**: a reason for a missing reading is told by the source that knows
  it (spec 040). Core returns a typed absence, one helper turns it into the
  line the panel draws, and whether a line stays on a full card is decided by
  a flag, not by its wording. What every reason says is unchanged, held by a
  pinned file written before the change.
- **Add**: a Wi-Fi interface's link (spec 037). Its row leads with the signal
  in the battery's four bars, by RSSI, and a line under its totals gives the
  strength, band, channel and link rate; the tip has the generation, Windows'
  percentage and both rates. Read from nl80211 on Linux (mdlayher/wifi, with
  `/proc/net/wireless` behind it) and from the WLAN service on Windows. The
  SSID and BSSID are never read. A desk of wired interfaces asks once and
  never again.
- **Add**: the processor and the graphics card on Windows (spec 034). The
  processor's load from GetSystemTimes and its name from the registry; the
  card's temperature, load and name from D3DKMT and the `GPU Engine`
  counters, with `nvidia-smi` only as the fallback.
- **Change**: a processor with a load and no temperature is a row of its
  own, its temperature column left empty at its width. It was no row at all,
  which on Windows was every machine.
- **Add**: the processor's temperature on Windows from LibreHardwareMonitor
  (spec 036), read from its web server's `data.json` by label. Where it is
  missing, the reason says which of the setup steps is. The address is the
  `lhm` setting. `install_windows.ps1 -WithSensors` installs and starts
  LibreHardwareMonitor, on request only.
- **Add**: peripherals on Windows (spec 035), with sanshoku v0.1.8, which
  reads HID devices there. Logitech, Razer and SteelSeries are asked; the
  Bluetooth drivers are not, since they read Linux services. A device
  Windows will not open says another program may hold it, not "install the
  udev rule".
- **Add**: the AULA F75's battery through its 2.4 GHz receiver, on both
  platforms (sanshoku spec 013).
- **Fix**: the tests take the desk away on Windows too. They emptied the
  hidraw tree, which on Windows is not where devices are listed, so with
  sanshoku v0.1.8 the suite would have asked the real mouse and keyboard.
- **Change (internal)**: one registry for the sections (spec 038). What a
  section is called and drawn with is one list in `view`, and how its source
  is built one table in `panel`; the settings' defaults, `--sections`, the
  preferences, the window's icons and the parity test all read them, where a
  section's key used to be written out in seven places. Sources are built
  from one `panel.Env` rather than a growing argument list. The preferences
  list the sections by their titles rather than their settings keys.

### 0.8.6 (2026-10-01)

- **Add**: Windows (spec 033). Both panels build and run there; usage and
  bandwidth read, and the device sections find nothing yet.
  `scripts\install_windows.ps1` and `uninstall_windows.ps1` install for the
  current user. The panel is dragged from anywhere on it and remembers where
  it was put. With sanshoku v0.1.7 and fynedesygn v0.1.81,
  which carry their Windows fixes.
- **Fix**: the tests are sandboxed on Windows. They took the home, cache and
  settings directories away by their Unix names only, so on Windows they read
  the real usage cache and would have found the real credential store.
  `internal/testenv` sets every name either platform reads.
- **Change**: the cache of last readings is under `%LOCALAPPDATA%` where
  that is set, as the usage cache already was. Linux is unchanged.
- **Chore**: `.gitattributes` pins LF, and CRLF for the PowerShell scripts;
  a Windows checkout had failed the byte-for-byte README and desktop-entry
  tests.

### 0.8.5 (2026-10-01)

- **New**: a restart remembers the peripherals. The devices the panel has
  heard are kept in `~/.cache/hayami/peripherals.json`, so a restarted panel
  with the mouse asleep or the headphones off draws them dim at their last
  level, as a panel that kept running does, rather than "nothing paired". A
  device not heard for seven days is forgotten (spec 032, #113).

- **Feature**: a bandwidth rate is coloured by its size, the down and the up
  apart: the info colour from 1 MiB/s, amber from 10 MiB/s, and the strongest
  accent (magenta, bold in the terminal) from 100 MiB/s. Below 1 MiB/s a rate
  is drawn as before, and no rate is ever red: a download is not a fault. The
  totals stay uncoloured (spec 031, fynedesygn 051).

- **Feature**: the cooler's rows are named for their hardware -- "i9-14900K",
  "RTX 4090", "Kraken Elite V2" -- instead of CPU, GPU and Coolant. The
  processor's model comes from `/proc/cpuinfo`, the card's from `nvidia-smi`
  (one more column in the query already made) or from the PCI ID database,
  the cooler's from its own identity. Names are shortened to the model and cut
  at fifteen characters, in a label column of fixed width so a name never
  changes the card's size; the full name is in the window's tooltip and in
  `hayami doctor`. A name that cannot be read leaves the old label (spec 031,
  issue #112).

### 0.8.4 (2026-10-01)

- **Fix**: the peripherals tooltip no longer appears, or stays, when the
  pointer is not on the panel. Leaving the panel straight from a card left the
  tooltip's timer running, so it appeared a second later with the pointer
  elsewhere and stayed until the pointer came back (fynedesygn v0.1.79,
  fynedesygn #156).

- **Fix**: the peripherals tooltip keeps live and offline devices apart. It
  listed every device without a slot under "Also connected:", so an offline
  pair of earbuds read "Also connected: … 71 %  Offline". Offline devices are
  now under their own heading, at the level they last reported.

- **Fix**: sanshoku v0.1.6. The Apex's battery reads while lighting frames
  stream to it through its receiver; before, one poll in five to one in two
  came back empty while an effect ran (sanshoku #31). Reads through the
  receiver are also 300 ms faster.

### 0.8.3 (2026-09-30)

- **Fix**: the position watched and restored is the panel's, not the
  preferences window's. Both carry the app ID on Wayland, so a drag of the
  preferences window was saved as the panel's position, and the restore
  could place the preferences window when the program was started onto a
  preferences page. The KWin scripts now name the window by its title
  (issue #107, spec 030; fynedesygn spec 050).

### 0.8.2 (2026-09-30)

- **Fix**: the panel goes back where it was. The restore ran after a fixed
  600 ms against whatever window was on screen, and a cold start took 2.15 s
  to put one there; it now loads a script that places the window when the
  compositor adds it. And a panel killed with SIGTERM left its watch script
  loaded, which blocked the next panel's and with it the restore, silently;
  a stale script is unloaded before loading, a signal quits the window
  cleanly, and a failure is printed (issue #106, spec 029; fynedesygn
  spec 049).

### 0.8.1 (2026-09-30)

- **Fix**: the weekly window says how long it has left on its last day
  (`7d: 52 % (<1d left)`) and rounds the days up as the widget does, so
  thirty-six hours is `2d left` rather than `1d left`; and the pane's row
  carries the suffix too (`7d 52% (2d left)`), which spec 019 had left out
  (issue #102, spec 028).
- **Fix**: with no cooler found, the Cooler section's reason is "no supported
  cooler detected" rather than naming one product (issue #104).
- `docs/credits.md`: the projects each protocol was learned from and the
  libraries the program is built on, with their licences.

### 0.8.0 (2026-09-30)

- **Docs**: the README has a gallery (spec 027, issue #97): the desktop panel,
  the pane at 100 columns in its grid and at 160 in rows, and each page of
  the preferences window. `make screenshots` takes the whole set from the
  desk's live readings in one run -- `tools/screenshot.sh`, ported from
  fynedesygn's -- on a throwaway copy of the settings, finding the window it
  started by its id and leaving a running panel alone. A test fails when a
  gallery image is not in the README or the README shows one that is not
  there.
- **Feature**: `hayami --preferences=<page>` opens the preferences window on
  one of its pages (sections, window, appearance, about). A bare
  `--preferences` opens the first, as before; a page it does not have is a
  usage error naming the ones it does.
- **Fix**: the pane's grid lines its columns up when it is coloured. The
  padding between columns counted the colour codes as characters, so a dim
  section title padded short by their length and pulled the next column
  left on its line.
- **Fix**: the pane's grid shares its width among the columns it fills. Four
  sections at 100 columns filled two columns but measured them for three,
  so each was a third of the pane, the rest was empty and an interface name
  was cut to two letters.
- **Fix**: About names the settings file the panel was started with, which
  was the usual place even when `--settings` named another.
- **Change**: a peripheral with a level draws a bar under it, in the level's
  colour (spec 025, issue #95). A band of segments already draws its level
  and has none; nor does a "no device" slot. The window's cell reserves the
  bar's row whether or not a bar is drawn (fynedesygn v0.1.76), so the
  peripherals card is one bar row taller once, at upgrade, and never moves
  after. The pane draws the bar in the meter's glyphs on a fourth line under
  each cell, blank under a band; in `--arrangement row` a ten-character bar
  follows the level when every device's line has room for it.
- **Feature**: the cooler says how busy the processors are, and the graphics
  card's temperature (spec 026, issue #96). The CPU row is load and
  temperature on one line (`12 %  78.0 °C`) and a GPU row beside it the same.
  The load comes from `/proc/stat`; the first poll takes two samples 200 ms
  apart, so `--once`, `doctor` and `readings` say it too. The card is read
  from hwmon (`amdgpu`, `nouveau`) and AMD's `gpu_busy_percent`, and
  otherwise from `nvidia-smi` with a two-second timeout -- the one subprocess
  the panel runs to read hardware, because NVIDIA's driver offers a vendor
  library and not a kernel node. A machine with neither has no GPU row, and
  `doctor` says "no GPU sensor" while still calling the cooler ok. A card
  that misses a poll keeps its row, dimmed, and the rest of the card stays
  live. The card's temperature is a third trace on the sparkline, averaged
  as the processor's is; in the window the processor's trace stays blue, the
  card's is violet, and the coolant keeps its band colour.
- **Change**: `doctor` no longer calls a section "partial" for a reason
  that is kept off the card; it still lists it.


### 0.7.2 (2026-09-30)

- **Change**: every usage meter's label leads with its provider (spec 024,
  issue #93): `CC` for Claude Code, `CX` for Codex. A Claude account keeps its
  name and badge after it (`CC max M 5h`, `CC work E spend`); the Codex
  account's "Codex" becomes `CX` rather than being said twice. Both shells.
  The window's meter label column is 18 px wider to hold it. The cache's
  filenames are unchanged.

### 0.7.1 (2026-09-30)
- **Fix**: a headset switched on after the panel started is read. Since spec
  020 the panel holds each device open across polls, and the SteelSeries
  base station's replies to every program's questions queued on that handle
  faster than one read a poll consumed them, so the reading stayed at what
  was true when the handle was opened (sanshoku v0.1.4, its #24).
- **Change**: the peripherals card always draws two cells, so it no longer
  reflows when a device goes away (spec 022, #89). A device seen once is
  remembered for the session, dim with its last level, rather than forgotten
  after ten minutes; a slot with no device behind it says "no device" (or "no
  mouse" on a desk with nothing on it) instead of being hidden. The right
  slot goes to the device whose state changed most recently, connecting or
  disconnecting: a headset switched off keeps the slot until another device
  connects after it.
- **Change**: `make lint` keeps its cache under the checkout, so git worktrees
  stop reporting findings against each other's deleted files.

- **Fix**: a Codex Business limit in the window's stats row says its amounts
  as the pane does (spec 023, issue #90): `limit: 300.5 / 1200 (60 %)` rather
  than `limit: 60 %`. The amounts are the compact form the pane prints; a
  window without amounts is unchanged, and the bar's own window still says
  its amounts once, at the right of the row.

### 0.7.0 (2026-09-30)

- **Feature**: the bandwidth section plots its trend, as the cooler does
  (spec 021). Each interface's down and up rates over the last two minutes
  are a line each, all against one scale -- zero to the greatest rate in the
  window -- so an idle interface is a flat line beside a busy one rather than
  looking just as busy. The pane draws a labelled line per interface per
  direction; the window draws one plot, an interface's two lines in one
  colour with the up line fainter. Requires fynedesygn v0.1.75.

### 0.6.1 (2026-09-30)

- **Fix**: the panel snaps back to the smallest size its content needs after
  a font, text size or theme change. Fyne's own growth of the window to a
  wider face was being remembered as a width the user had dragged, so a
  narrower face afterwards kept the wide window until Alt+F3 reclaimed the
  space. A width dragged after the change is still kept
  (fynedesygn v0.1.73, spec 046; #85).
- **Fix**: a device is labelled by its product, not its vendor and product:
  "Arctis Nova Pro Wireless", "K800", "Basilisk Ultimate Dongle". The vendor
  word made the Arctis truncate as a card title. The renamed devices are
  forgotten and re-learned once on the first poll after this build
  (sanshoku v0.1.3, spec 009; #83).

### 0.6.0 (2026-09-30)

- **Change (breaking)**: the peripherals and cooler sections read their
  devices through [sanshoku](https://github.com/ushineko/sanshoku) v0.1.2, and
  `liquidctl` and `headsetcontrol` are no longer used (spec 020, #81). The
  Kraken is read over `hidraw` directly, beside hotaru's service; the Arctis
  Nova Pro Wireless through its base station, and switched off it keeps its
  last level as it did. Its label is now the kernel's name, "SteelSeries
  Arctis Nova Pro Wireless". **Headsets other than the Arctis are no longer
  read**: headsetcontrol knew many, and each gets a sanshoku driver when there
  is one on a desk to measure. `HAYAMI_LIQUIDCTL_MATCH` is gone with liquidctl.
- **Add**: a device the user may not open says so -- "*name* is not
  permitted" -- and names the udev rule, which liquidctl's and OpenRazer's
  packages used to install. `install.sh` installs `60-sanshoku.rules` where it
  may, and prints the two commands that do where it may not.
- **Change**: devices are opened once and held across polls, closed when they
  are unplugged, rather than opened on every poll, so the drivers keep what
  they learned. A Unifying receiver's paired devices are asked at their own
  index: on the machine with one, `hayami-tui readings` took 0.8 s with its
  devices asleep, where the old reader's poll took 19 s.
- **Change**: "no liquidctl" is "no cooler", and "liquidctl failed" is "the
  cooler would not answer". The "headsetcontrol ..." reasons are gone.
- **Add**: a Razer or SteelSeries device that is found and answers nothing --
  a mouse asleep in its dock -- says "a Razer device answered nothing" rather
  than nothing at all. A Logitech receiver's quiet count no longer counts a
  paired device twice when it also has a node of its own.

- **Change**: the desktop panel collects garbage at `GOGC=50` rather than Go's
  default of 100, unless `GOGC` is set. Most of its live heap is parsed fonts
  that stay, so the default's headroom was memory held for nothing; resident
  size measured 12–21 MB lower for no measurable CPU. The fonts themselves are
  #79's larger half and are Fyne's to fix.
- **Fix**: a device the panel cannot read no longer takes a line of a card
  that is already drawing two devices; it stays in `doctor` and the hover
  note. When it is drawn it is a row -- the name, then `unsupported` -- rather
  than a sentence as wide as the panel (#77).
- **Fix**: the usage pane (`--arrangement row`) says what the usage widget's
  `--tui` says, laid out the same way: `12%  ·  7d 40%` after the bar,
  `$used / $limit (25%)` for a budget, `individual used/limit (60%)` for a
  Codex Business limit, and `resets 2h 30m` / `resets Oct 1` at the right edge
  with a gap before it. The row used to draw only the bar's own window, so the
  seven-day figure, the dollar amounts and the individual limit never reached
  a pane. Each figure is coloured for itself (#75).
- **Change**: a quota is amber from 50 % and red past 80 %, the widget's
  bands, in both panels. They were 80 % / 95 %, so the same figure was two
  colours in the two programs. A spend is coloured by the severity the
  provider reports rather than by its percentage.

### 0.5.1 (2026-09-29)

- **Fix**: the processor temperature reads on AMD. The sensor was one constant
  naming `coretemp`, which is Intel's driver, so a Ryzen read nothing at all
  and the section reported no sensor. An ordered list now: Intel's package
  temperature, then AMD's `Tdie`, then `Tctl`, then `zenpower`. The reason
  names every sensor looked for rather than only the last one tried.

### 0.5.0 (2026-09-29)

- **Add**: Logitech devices from before HID++ 2.0 are read. A keyboard of that
  generation has no features at all and answers a 2.0 request with "invalid
  sub-id"; its battery is a 1.0 register instead. Only getters are sent.
- **Add**: a battery that reports a band rather than a percentage is drawn as
  four segments filled to the band, which is how such a device's own indicator
  shows it. The number is not invented: a device saying "good" does not mean
  75 %.
- **Fix**: a Logitech receiver that is present is no longer reported as absent.
  The two HID++ error spaces overlap and were read with one table, so a
  keyboard saying it does not speak 2.0 was taken for a device with no fuel
  gauge, and an index that did not answer for a failed connection. Five
  situations now say five things: no receiver; nothing paired; nothing awake; a
  device from an older generation; and a device that is drawing.
- **Change**: an index that did not answer is counted and never named. A
  pairing table outlives the hardware in it -- a receiver carries slots for
  devices that were never on this desk -- and the same code means an empty slot
  and a sleeping device, so a name would be an invention.
- **Fix**: the Razer Basilisk Ultimate's dongle is known to the kind table, so
  it sorts as a mouse rather than as "other".

### 0.4.0 (2026-09-29)

- **Add**: a section that cannot be drawn says why instead of disappearing. An
  absent card and absent hardware used to look identical, so there was no way
  to tell a machine with no liquid cooler from a build failing to read one. A
  reason sits where the reading would have been, dim, with the detail on hover.
- **Add**: `hayami doctor` and `hayami-tui doctor`, reporting every section this
  build knows -- including the ones the settings turn off -- as ok, partial,
  absent, silent or off. It carries no token, no credential and no path inside
  a credential store, so it is the output to paste into an issue.
- **Add**: Razer batteries, read through a Mouse Dock's RF relay. The mouse
  never enumerates -- the dock is the receiver -- so OpenRazer sees only an
  accessory with no battery at all. The transaction ID is found by trying the
  list OpenRazer uses and remembered per device, because it differs per model.
- **Add**: SteelSeries batteries. There is no published protocol for the Apex
  Pro TKL Wireless; the command turned out to be the one rivalcfg carries in
  its mouse profiles, with the wireless flag its dongle variants use.
- **Change**: a device is written to only if this build knows its battery
  protocol by product ID. Finding a node by vendor and usage page is broad
  enough to match devices that speak something else entirely, and a command
  with an empty payload is indistinguishable from "set this to zero" for
  anything that takes one. A device found and left alone is named on the panel.
- **Fix**: a battery level could be drawn as a device's name. A panel showed a
  peripheral called "Q" beside the mouse it had been read from -- 81 is
  `chr('Q')`. Requests now carry a per-process software ID, avoiding solaar's,
  and a name must arrive whole and be printable end to end.
- **Fix**: `readings` reports every source instead of returning on the first
  one that fails, so the command for debugging a machine with no display works
  on the machines that need it.
- **Fix**: the installed launcher entry names the binary by its full path. A
  bare `Exec` resolves against the session's PATH, which does not carry
  `~/.local/bin` on every machine -- so the entry launched the panel on one and
  did nothing at all, with no error, on the next.
- **Fix**: liquidctl exiting 1 with "no device matches" is a machine without a
  cooler, not a failure. It used to drop the whole cooler section, processor
  temperature included.
- **Fix**: a cached usage payload of JSON `null` is no payload. It decoded to
  zero windows and no error, and a named account that had never fetched
  displaced the one with a live reading.

### 0.3.5 (2026-09-29)

- **Add**: releases. Pushing a `v*` tag builds a linux-amd64 tarball carrying
  both panels, the installer and what the installer puts on the system, and
  publishes it with this changelog entry as the notes. The tags up to this one
  were tags and nothing else -- there was no release job and no Release behind
  any of them.
- **Change**: `install.sh` uses the binaries beside it when there are any, so
  a release tarball installs on a machine with no Go, no C toolchain and no
  OpenGL headers. From a checkout it builds as before.

### 0.3.4 (2026-09-29)

- **Change**: a peripheral's battery level is bold. It is already the largest
  thing in its cell; weight says the same thing from further away, which is
  the distance the panel is actually read from. The device name above it and
  the state below it stay regular, so the three pieces of a cell read in the
  order they matter (fynedesygn #139).

### 0.3.3 (2026-09-29)

- **Fix**: the settings are written when the panel closes. Nothing called
  anything on the way out, so a change made in the last moments -- the
  position the compositor reports as the window goes away is the one that
  matters -- was in memory with a write scheduled a second later, and the
  process does not last a second. It reached disk only when the panel had been
  left alone for longer than that, which is most of the time and is why it was
  not obvious (fynedesygn #137).

### 0.3.2 (2026-09-29)

- **Change**: the peripherals section draws two devices and no more: the mouse
  on the left, and on the right whatever is live, most recently switched on
  first. A cell per device was honest and it made the card breathe -- connect
  a second pair of headphones and the card grew a third wider, everything
  beside it moved, and the panel the eye had learned was a different panel. A
  battery is glanced at, and a glance wants the number to be where it was last
  time more than it wants every number at once. When nothing else is live the
  right slot keeps the device that went quiet last, so the card is the same
  width with the headphones on the desk as on the head.
- **Add**: the devices there was no slot for are named when the pointer rests
  on the card, with their level and state. Detail, not the reading: a panel is
  read by somebody who is not hovering (fynedesygn #136).

### 0.3.1 (2026-09-29)

- **Fix**: the grid layout works. It shipped in 0.2.0 and had never once run:
  the design system's panel replaced the cards' layout with a stack whenever
  it restyled, which every panel does at startup when its theme is applied,
  and it handed a width the user had dragged back on the next reading -- so a
  panel set to Grid drew one column, and a window dragged wider snapped back a
  second later. Both are fixed in fynedesygn 0.1.67 (fynedesygn #133).

### 0.3.0 (2026-09-29)

- **Add**: the panel opens where you left it. A Wayland client can neither
  place itself nor read where it is -- both belong to the compositor -- so
  this goes through a KWin script that stays loaded and reports the window's
  position when it changes. Kept beside the other settings and put back at
  the next start (spec 015, #47).
- **Add**: each section carries an icon before its title. A panel of four
  cards was four words, and the icon is what the eye lands on when it is
  scanning for one of them (fynedesygn #127).
- **Fix**: the desktop panel builds with `migrated_fynedo` and takes the
  desktop's cursor. Without the tag, Fyne works out which goroutine it is on
  by taking a stack traceback at every `Canvas.Refresh` -- profiled elsewhere
  at 52 % of a process's CPU during a window drag. Without the cursor theme,
  a Wayland window shows the default pointer rather than the one every other
  window is using, because the GLFW Wayland backend has no `cursor-shape-v1`
  (fynedesygn quirks 31 and 15).
- **Fix**: the panel's labels are measured in the panel's own font. A text
  measures in the *application's* font unless told otherwise, while the
  painter draws it in the panel's -- so with a panel font of Adwaita Sans
  against an application default, "CPU" drew as "CPL" and "tailscale0" lost
  its last character. Fixed upstream in fynedesygn (#131).

### 0.2.0 (2026-09-29)

- **Add**: an About screen, with the README itself under the facts rather than
  a shortened restatement that would drift from it.
- **Add**: the panel honours the grid arrangement. It had three layout choices
  in its preferences and ignored all of them: the setting was read only by the
  terminal panel, and the screen's own caption admitted it. A window wide
  enough for two columns now draws two (fynedesygn #124). `row` remains the
  terminal's, because there is nothing for a window to do with it.
- **Fix**: the interface chooser is readable. It listed every interface the
  kernel reports -- seventy-seven on the machine this was written for, of
  which seventy-three were the veth pairs and bridges a container runtime
  leaves behind. The real ones come first, the churn is behind "Show every
  interface", and anything already watched is always listed. It no longer has
  a screen of its own: one section's setting belongs beside that section,
  under Sections.
- **Fix**: the Window screen's font choosers line up. They are the same
  chooser the Appearance screen uses and always were, but the rows around them
  were hand-rolled, so each label took its own width and the controls started
  at a different place on each line. It is a form now, as Appearance is.

- **Add**: hayami installs. `install.sh` builds from the checkout and puts the
  two programs, a launcher entry and an icon under `~/.local`; `--autostart`
  also starts the panel at login, and `uninstall.sh` removes exactly those.
  There was no installer, no desktop entry and no icon at all, so the panel
  had to be run from its checkout by hand -- which is not a glance panel. The
  desktop entry's basename has to match the app ID or a Wayland compositor
  cannot find the icon, and the file says so (spec 014, #44).

- **Add**: the panel opens showing what it last knew. Every section'"'"'s reading
  is kept in `${XDG_CACHE_HOME}/hayami/sections.json` and restored at startup,
  drawn dim until a live reading replaces it, and ignored beyond a day. A
  section was blank until its first poll landed, and where that poll missed it
  stayed blank for a whole interval -- a wireless mouse that has been still
  answers nothing about one poll in fourteen, so it was the ordinary case. The
  cards are built from the restored shape too, which is the fault behind #40
  addressed at its source rather than padded around (spec 013, #42).

- **Fix**: the panel is invisible between its cards again, not filled. The
  design system asks for a framebuffer with an alpha channel and got one, but
  Fyne clears every window from the *application* theme's background and that
  had stopped being transparent, so the alpha was granted and immediately
  filled in. Opening the preferences window put it back a second way, by
  setting the app's theme as it was built. Fixed upstream -- fynedesygn
  v0.1.61, its spec 045 and its #118 -- and the preferences window stays solid,
  which is the half that has to keep working.

- **Fix**: the preferences window is solid again. The design system asks GLFW
  for a transparent framebuffer so the panel can be see-through, and a GLFW
  hint is sticky global state: it was never put back, so every window the
  program opened afterwards was born transparent too. Opening the preferences
  from the panel drew it, and the font chooser it opens, with the desktop
  legible straight through them. Fixed upstream -- fynedesygn v0.1.60, its spec
  044 and its #114 -- and the panel is still translucent, which is the half
  that had to keep working.
- **Fix**: the usage bar is the window that bites today. It was the window
  furthest along, which sounds like the same thing and is not: an account a
  tenth of the way through five hours and three quarters of the way through a
  week put the week on the bar, and read down a panel of three accounts it gave
  three bars about three different windows — seven days, a monthly spend, a
  Business limit. It is the shortest window an account has, and the providers
  now carry each window's own duration because a name is not a length
  (spec 012, #34).
- **Fix**: the cooler keeps what it knew, and plots the processor. liquidctl
  was opening every HID device on a bus with a documented history of
  contention, so a poll came back empty several times an hour — and a poll that
  failed replaced the reading, so the coolant row went away and the panel
  changed height, at random. It is narrowed with `--match` now, and a failed
  poll keeps its last values dimmed. The plot carries the processor as a
  trailing mean over a minute beside the coolant, each scaled to its own range.
- **Fix**: the peripherals section says what is on the desk now. A device this
  panel has never had a level from — a headset switched off with its receiver
  still in — drew a cell that was a name, a dash and a word saying there was
  nothing to say, and, being sorted by name, drew it in front of the mouse. It
  has no cell now. A device that gave a level and has gone quiet still keeps
  one, dim, under "Offline", which is what the monitor does and what a wireless
  mouse needs: one poll in fourteen comes back empty when the mouse has been
  still. The cells are ordered by what the device is rather than by its name,
  so the mouse is first (spec 012, #34).
- **Fix**: a peripheral is a cell rather than a line. The section drew one
  label-and-value row per device and argued that the monitor's blocks were an
  artefact of a narrow panel; put side by side with that program it was wrong,
  and for a battery the number is the reading and the name is only which one.
  The state is said under every cell now, not only under a battery that is
  charging. Needed `glance.Cell` and `glance.CellGrid`, which is fynedesygn
  v0.1.56 (its spec 040, its #106).
- **Fix**: the panel opens at the size of its readings. It was 298 px wide at
  every start while its widest card measured 218, and dragging it narrower did
  not survive a restart: a resizable panel would not pull its window below the
  window's current width, and before the first layout that width is Fyne's
  guess rather than anyone's choice. The device cells reach the right-hand edge
  now too — a grid with room for three and two devices in it left the last
  third empty — and a card re-measures its title when the text size changes,
  which is what had titles reading "Peripheral" and "Bandwidtl" after a move
  from 8 pt to 9. **219 px** (fynedesygn v0.1.59, its spec 043, its #112 and
  its quirk 39).
- **Fix**: the panel's face stops at the panel, dialogs included. The two
  windows had it the wrong way round: the panel owned the application's theme,
  on the reasoning that a card is a canvas object a subtree override cannot
  reach. True, and the wrong conclusion — because a dialog, a dropdown and the
  context menu are *overlays*, added to the canvas's overlay stack rather than
  to any window's content, so nothing can override them and they wear the
  application's theme whatever it is. Opening the font chooser from the
  preferences window drew a see-through list of font names at eight points.
  The panel carries its own theme now and the application's is left to the
  window that has overlays (fynedesygn v0.1.58, its spec 042, its #110 and its
  quirk 38).
- **Fix**: a preferences section keeps the window's own face. Opening the
  window looked right and clicking any section in it switched that section to
  the panel's font and the panel's transparency, which is how it was reported.
  A window that owns its appearance keeps it in a subtree override, sections
  are built when they are first shown, and a subtree installed after an
  override was built is not covered by it — so every section but the opening
  one drew in the application's theme, which under that option is deliberately
  the panel's. Fixed in the design system, which is fynedesygn v0.1.57 (its
  spec 041, its #108, and its quirk 37).
- **Fix**: the preferences window is not faded. The card opacity was being
  applied to the theme that window draws itself in, so its every button and
  separator was drawn at ninety-five per cent over a framebuffer the panel had
  already asked GLFW to make transparent, and the desktop showed through the
  controls. The reasoning behind it was sound while that window owned the
  application's theme and stopped being sound the moment it took its own; the
  fade belongs to the cards, and the cards are the panel's.
- **Fix**: the panel's face stays in the panel. The preferences window is meant
  to keep the appearance on its own screen and drew at the panel's size
  instead — 8 pt against 12, or 20 against 12, always the panel's. The shell
  asks for a theme every time it lays itself out, the hook answered by telling
  the panel, the panel set the application's theme, and that rebuilds every
  window and takes the subtree override with it. So the separation was undone
  by the act of building the window that wanted it.

- The panel has its own faces and size, chosen with the design system's own
  font choosers: an interface family, a monospace family and a size, all
  separate from the preferences window's. The panel owns the application's
  theme, because its cards are canvas objects that cannot be themed per
  subtree, and the preferences window draws in its own appearance instead
  (#33).
- **Fix**: the meters drew their labels in whatever size the application had
  when they were built. A card restyles its title and its rows; a meter goes in
  as a plain canvas object and has to be told, so the usage section ignored the
  panel's size while every other section followed it.

- The panel has a text size of its own, separate from the preferences window's.
  A Fyne theme is application-wide, so the two shared one — and they are read at
  different distances: a panel from across a desk, a settings window at arm's
  length. The panel carries a theme of its own over its own subtree, taking the
  scheme and the faces from Appearance and departing from it in the one respect
  that was asked for. It goes down to 8 pt (#33).
- The navigation's shape is the user's: icons and labels, icons alone or no
  navigation at all, down the left or across the top. The shell draws the
  control and binds the shortcut for whichever shapes a program lists, and this
  one lists them all — four sections is few enough that icons alone are
  legible.
- The preferences window has no Refresh button. It rebuilt the current screen,
  and every screen here holds settings and saves as it is changed, so there was
  nothing to re-fetch and the button visibly did nothing.

- **Fix**: closing the preferences window no longer closes the program. The
  design system marked every shell window as the application's master, and
  closing a master window exits the application — so dismissing the
  preferences took the panel with it. It is a secondary window now, and its
  close button puts it away rather than destroying it, because a closed Fyne
  window cannot be shown again and the panel's menu offers it every time (#33).

- **Fix**: the frameless toggle takes effect on the panel in front of you. KWin
  applies a window rule to the windows it creates *afterwards* and leaves the
  ones already on screen alone, so turning it on changed a file and nothing
  visible — a control that appeared to do nothing. It now also asks KWin to set
  the property on the running window (#33).
- Turning it **off** still waits for the next start, and the interface says so
  rather than claiming otherwise: a window that has lost its titlebar cannot be
  given one back while it is open.

- **Fix**: the preferences window keeps its titlebar. The KWin rule matched the
  app ID, and every window in the program carries the same one. It matches the
  panel's title as well now — and takes out any rule an older version wrote,
  because a remove keyed on the new match could not see one written under the
  old key, which left two rules installed and made the toggle look dead (#33).
- **Fix**: the text size reaches the Usage section. A card restyles its title
  and its rows; a meter goes in as a plain canvas object, so the card cannot
  know it has a restyle of its own. Usage was the only section made of meters,
  which is why it was the only one that did not follow.
- **Fix**: the cooler draws its trend in the window, as it has in a pane since
  spec 006. The parity test could not see this one: it compares which sections
  each shell draws, not what they draw in them.
- **Fix**: the network card is half the height. Four lines per interface became
  two — the name and both rates on one line, both totals under them, as the
  program this replaces draws them.
- **Fix**: the window no longer keeps its high-water mark. Nothing re-measured
  it when a card's contents shrank, so a row that went away left a band of
  panel background below the last card — eighteen pixels of it — that never
  closed again.

- The panel draws in the appearance you chose. It hard-coded its scheme and
  its face, so the Appearance screen in the preferences changed the
  preferences window and nothing else — a font chooser with no effect on the
  panel sitting beside it. Scheme, interface font, monospace font and text
  size now reach the panel, as they are changed, without a restart (#32).

- The window manager can resize the panel. It was fixed to its content, which
  told the window manager it would not take a resize at all — so a frameless
  panel's own Resize menu item was greyed out and there was no way to ask for a
  wider one. It still cannot be made *narrower* than its readings, which is
  Fyne's floor and is why the panel had to stop being wide in the first place
  (#30).

- **Fix**: the panel fits its corner. It was 655 px wide and 268 px without its
  usage section, so one section was more than doubling the width of the whole
  window: every figure went in one caption, and a caption sets the width of the
  meter, the panel and the window. The figures are spread across columns now,
  as the program this replaces spreads them — the window the bar is about in
  the caption, the others under it, the amounts opposite them, the reset in a
  column of its own. **340 px** (spec 011, #28).
- Nothing is lost by it. A pane still draws one line per meter with every
  figure in reading order, and a window whose reset is not the one counting
  down still says how long it has left.

- **Fix**: the panel is a glance window at last. It has had a titlebar and no
  opacity since spec 001, and the menu's own doc comment has been describing an
  opacity item nobody had built (spec 010, #26).
- The translucency is the toolkit's own: GLFW grants a framebuffer with an
  alpha channel and the window's background is drawn clear, so the desktop
  shows through the space between cards **on any desktop**, with no compositor
  involved. The cards are faded separately, to a percentage the user sets, so
  the readings stay legible over whatever is behind them.
- The titlebar is the one thing only the compositor can take away, so that —
  and always-on-top beside it — is all the KWin rule carries. Installing it is
  something the user asks for: it writes into `~/.config/kwinrulesrc`, which
  holds every window rule on the machine.
- `hayami window install`, `remove` and `status` do the same from a shell,
  because a panel with no titlebar and no controls of its own should not be
  undoable only from System Settings.

- **Fix**: `hayami-tui --once` drew only whichever section polled first. It
  batches a poll per section and quit on the first answer, so the frame held
  whichever won the race — and with the default sections that was bandwidth
  answering "nothing yet", which made `--once` print nothing at all. It waits
  for every section now, bounded, because a prompt that hangs is worse than a
  prompt missing a reading (#21).

- Preferences, in a window rather than a menu. A fynedesygn shell window —
  Sections, Bandwidth, Appearance — opened from a panel menu of three items,
  which is the difference from the program this replaces: its own menu is six
  nested submenus and is a settings dialog wearing a menu's clothes. Which
  sections are drawn, in what order, in which arrangement, and which
  interfaces the bandwidth section watches, all saved as they are changed. The
  interfaces are listed from the kernel's own table, so nobody has to know
  that a virtual network is called `wg0` to be able to watch it (spec 007,
  #17).
- `hayami --preferences` opens that window as well as the panel, for a desktop
  entry's second action and for a panel somewhere a person cannot right-click.

- A cooler section: the processor's temperature from hwmon **by label**, and
  the coolant, pump and fan from `liquidctl`. The approach is hotaru's — read
  by label, never by hwmon index, because the numbers move between boots — and
  it means no daemon is needed for what the kernel already has. liquidctl
  reports every device it can see, so the cooler is chosen as the one that
  reports a *liquid* temperature: a power supply's case temperature under a
  heading that says coolant would be the wrong number under the right label.
  The coolant is coloured by the hardware's own bands and the processor is not
  coloured at all, because a high boost temperature is normal and a colour
  that is always on is not a signal (spec 006, #15).
- `view.Sparkline` plots a series as one line of block runes, so a pane gets
  the trend the window has had all along. Scaled to the series' own range,
  with a floor under it so a steady reading is drawn steady rather than
  amplified into noise.

- Both panels are cobra command trees, as the other ushineko programs are.
  `hayami-tui readings` and `hayami-tui arrangements` are subcommands where
  `--readings` was a flag, both binaries answer `--version`, and a misuse of
  the command line exits 2 rather than 1, so a script can tell it from a
  command that ran and failed.

- A meter's name is three columns rather than one string — the account, its
  plan letter and the window its bar is about — so the badges line up under
  each other down a pane instead of landing wherever the name before them
  ended. The name is drawn white: it says which account and which window, and
  a reader who cannot tell two lines apart has no use for either.
- A window whose reset is not the one in the countdown column says how long it
  has left, as the monitor does: `7d: 21 % (3d left)`. One reset goes in the
  column and it is the soonest, so the weekly window would otherwise say
  nothing about when it turns over — and that is the one worth planning
  around.

- **Fix**: a pane's bar is a rule rather than a slab. `█` on `░` was a band of
  colour the width of the pane, next to which the numbers — the actual reading
  — looked like a caption. It is `━` on `─` now, which is the weight the
  program this replaces draws. Heavy against light rather than one glyph in two
  colours, so the bar still says something in a pipe and under `NO_COLOR`,
  which rich's own bar does not.

- A pane has colour and columns. `view.Render` takes a painter — a function
  from text and a verdict to text — so the terminal can colour through lipgloss
  while `internal/view` stays free of any toolkit and the window keeps
  colouring through the design system's own widgets. In `row` the line is four
  columns: the label, a bar taking what is left, the figures ranged left and
  the reset hard right. A meter's label names the window its bar is about, and
  a section's title is no longer repeated on every line (spec 005, #10).
- `tools/shot-tui.sh` photographs a terminal program in a real terminal of a
  known size. It found the bug above: `lipgloss.ColorProfile()` answers 0 in a
  terminal that plainly has colour, and gating on it had switched colour off
  everywhere while every headless test passed.

- hayami fetches its own usage. Credential stores are found by the convention
  the `claude-max` and `claude-work` wrappers establish, an expired token is
  refreshed and **written back** to Claude Code's own store, and Codex is asked
  through its app-server with the reply reshaped into what the shared cache
  holds. A machine that never ran the Python tools now shows its usage.
- The usage section is denser: one meter per account rather than one per
  window, with the bar showing the window nearest its limit and the caption
  carrying the rest. A plan badge beside the name, and a date rather than a
  countdown for a window that resets more than a day away (spec 004, #8).

- The usage section. `hayami-tui --sections usage` shows what the shared cache
  holds — every Claude profile, its five-hour and seven-day windows or its
  spend, and Codex with its allowance windows and individual limit — as meters
  with a bar, a percentage and a countdown. `view.Meter` draws in all three
  arrangements and stretches to the pane in `row`, which is what replaces the
  widget's own terminal modes. Nothing is fetched yet: the section shows what
  the Python tools keep fresh (spec 003, #6).

- hayami joins the usage cache the Python tools already share, rather than
  keeping one of its own: the same directory, filenames, gate, non-blocking
  lock and the rule that a failed fetch never clobbers good data. The payload
  stays opaque, so a field this build has never heard of survives a write. A
  test runs the Python's own slug function and compares, and another reads the
  real cache files on the machine and skips where there are none (spec 002,
  #4).

- The repository, its conventions and its Makefile.
- A panel with one section in it. `internal/core` reads `/proc/net/dev`,
  `internal/view` describes a section and lays it out as a stack, a grid or a
  row, `internal/config` holds the choice in YAML, and both panels arrange the
  same sections: `hayami` as a glance window and `hayami-tui` on Bubble Tea,
  the second building without cgo. `--sections` and `--arrangement` override
  the settings for one run, `--readings` prints the numbers as JSON and
  `--once` draws a single frame (spec 001, #1).
