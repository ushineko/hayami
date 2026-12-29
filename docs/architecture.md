# Architecture

How hayami is put together, and the rules a change is held to. It is written
for anyone changing the code, maintainer or contributor, by hand or with an
assistant. A pull request that goes against a rule here should say which rule
and why. Changing a rule starts as a GitHub Discussion, as CONTRIBUTING.md
asks of any change in direction.

Some of the mechanisms below exist and some are being built. Each one carries
its status, and [Status](#status) at the end lists them with their issues.
Where a mechanism is not built yet, follow the rule anyway and use the nearest
existing pattern. Don't invent a third one.

## The shape

hayami reads facts about a desk: device batteries, network rates, processor
and coolant temperatures, coding-agent usage. It shows them in two shells, a
desktop window and a terminal pane. Every reading goes through the same
layers, in one direction:

```
 devices ──► sanshoku ─┐
 OS APIs ──► core ─────┼─► panel (sources) ──► view (sections) ──► gui │ tui │ cli
 web APIs ─► usage ────┘          ▲     │                              ▲
                                  │     └──────► api (contract) ──► other programs
                                config ◄────────────── prefs ──────────┘
```

| Layer | Package | Owns | Never |
|---|---|---|---|
| Devices | [sanshoku](https://github.com/ushineko/sanshoku), a separate module | Every device protocol, every device node (hidraw, Windows HID, BlueZ, L2CAP, hwmon), vendor IDs, report IDs, which devices a driver supports and on which platform | Formats, colours, wording for the panel |
| Readers | `internal/core` | Facts the operating system or another program gives: byte counters, processor load, the graphics card through OS APIs, LibreHardwareMonitor, Wi-Fi link state. Plain Go values, no toolkit | Drawing, status colours, panel wording |
| Usage | `internal/usage`, `internal/claude`, `internal/codex`, `internal/antigravity` | The usage cache shared with the Python tools, OAuth refresh, the providers' APIs | Anything about devices |
| Sources | `internal/panel` | Polling: which readers a section asks, how often, what it remembers between polls (trails, held devices, the last good reading), and turning readings and absences into a `view.Section` | Platform build tags, device protocols, toolkit calls |
| View | `internal/view` | The section vocabulary (`Section`, `Row`, `Cell`, `Meter`, `Trail`, `Reason`, `Status`), fixed-width formatting, thresholds, the text arrangements | Imports from any other hayami package; any toolkit |
| Shells | `internal/gui`, `internal/tui`, `internal/cli` | Arranging sections on a surface: the Fyne window, the Bubble Tea pane, `doctor`, `readings` | Deciding what a section says |
| Service | `internal/api`, `internal/api/contract`, `internal/api/unit` | Serving the sources' readings and raw details to programs of the same account as the contract's JSON (spec 113, `api/openapi.yaml`): the leases that poll a section only while a client reads it, the socket and its peer check, the pipe and its access list, the loopback TCP port and its token (`tcpkey`, spec 115); the systemd user units the installer writes and the Windows per-user service it registers (`unit`) | Deciding what a section says; anything `view` has cut, padded or formatted |
| Reference client | `internal/api/client` | Reading the service as any program would (spec 113 R29): the address rule written again, the contract held by strict decoding (every field present, null only where the contract has it, enums and dates by the contract types' tags), the stream, `api check` and `api load` | Importing anything of hayami's but `internal/api/contract`, or anything outside the standard library but `golang.org/x/sys`; a test reads its imports |
| Settings | `internal/config`, `internal/prefs`, `internal/desktop` | The settings file, the preferences window, window placement and the KWin rule | Reading devices or sensors |

**Dependencies point one way.** A package imports only the layers to its left
in the diagram, plus `view` and `config`. `view` imports nothing from hayami.
Current exceptions: `prefs` asks `core` for the interface list its chooser
shows, `gui` reads `core.BandwidthTrail`, and `cli` passes a `core.Counters`
reader. These are known, and a new one needs a reason in its PR.

## Rules

### 1. Device knowledge lives in sanshoku

A vendor name, a protocol, a report ID, a product ID, a transport detail
(`hidraw.PairedChild`, a Logitech receiver's presence) does not appear in
hayami. Support for a new device is a sanshoku driver, with its entry in
sanshoku's support table and a bench reading from the real device, released.
Then hayami runs `go get`.

hayami's side is nothing. Each sanshoku driver describes itself
(`sanshoku.Description`: its name, what it finds, whether a silent device is
listed, the systems it reads on), and `vendors()`
(`internal/panel/peripherals.go`) builds the list from `all.Drivers()`: the
battery drivers that read on the host's platform, grouped by name. A
receiver's presence is the generic `sanshoku.Presencer`. No driver package is
imported outside the tests (spec 048), and none should be.

### 2. Tables over switches

When behaviour depends on a key, such as a section, vendor, platform, device
kind, threshold, provider or label, the key is a row in a table and the code
reads the table. A `switch` or `if` chain on a string key or a platform is a
sign that a table is missing, and a review will ask for one.

Tables that exist: the fixed-width formatters (`view/format.go`), name
shortening (`view.nameRules`), sanshoku's driver descriptions and support
table (from which the peripherals vendor list is built), threshold bands
(`view.Bands`) and the section registry.

### 3. A section is one registry entry

A section is declared once: its key, title, icon and whether it is on by
default in `view.Sections()` (`internal/view/sections.go`), and its source's
constructor in `panel.Specs()` (`internal/panel/registry.go`), which takes one
`panel.Env` and panics if the two lists disagree. The key lists, the default
settings, the preferences list, `--sections` and the icon lookup all read
them. Adding a section is an entry in each, a glyph in `gui/icons.go`, a source
and a view builder; nothing else spells its key. A setting a section needs is
a `config.Setting` declared in `internal/config/sections.go`, stored under
`sectionSettings.<key>` in the settings file; its builder reads it from
`panel.Env.Settings`, and a widget in the preferences' `sectionPrefs` table
where a person would change it more than once. `Env` gains no field for it.

Every section renders in all three arrangements (stack, grid, row), in both
shells, and a hidden section's source is not polled. What the two shells draw
is compared fact by fact, the window drawn in each arrangement
(`internal/gui/parity_test.go`, specs 047 and 049): in stack and grid every
label, value, detail line, cell and meter a section holds must be on the
window's card and in the terminal's rendering; in row the two must agree,
since what row leaves out (headings, detail lines, stats) is the
arrangement's shape. A difference needs a reason in the test's allow-list.
A new section adds a fixture there.

A section may have **details**: what is behind its readings, for a shell
that can show more when asked (spec 060). A source that has them implements
`panel.Detailer`, and a detail is data, `view.Detail`, built in `view` like a
section. The section names the detail a click anywhere on its card opens
(`Opens`); where a source offers several that a person chooses between, each
says the word and the key it is chosen by (`DetailInfo.Label`, `Key`) and the
window draws them as a switch in the drawer (spec 062). A detail may be made
of details (`Detail.Parts`), for a section that shows everything it has at
once: every account's usage. A detail is read only while a shell shows it,
never on the section's own poll. The window draws one in the design system's drawer, and
several side by side where a Shift-click asks (spec 088); the
terminal draws the same detail in a drawer of text in the pane (spec 098,
`view.RenderDetail`), read-only, and prints one from `hayami-tui detail`. A process in a detail is its
name and nothing else: no command line, path or owner is read.

A detail is read once, as plain values, and drawn from them (spec 113 R14).
A source with details is a `panel.RawDetailer`: `ReadDetail` reads one into a
`panel.RawDetail` -- names whole, figures in their units, times as times --
and `DrawDetail` builds the `view.Detail` from that and reads nothing, so
`PollDetail` is the drawing of one reading. Cutting a name to a drawer's
width, padding a figure and shortening a peer's host name belong to the
drawing; a reading holds the fact, which is what the service serves.

### 4. A sensor source is a provider in a chain

Where a quantity has more than one possible source, the sources are providers
tried in a declared order, per platform. Examples are the processor's
temperature (hwmon, LibreHardwareMonitor), the graphics card (D3DKMT, the
`GPU Engine` counters, hwmon, the AMD busy file, nvidia-smi) and a battery.
The chain merges what each provider gave and records what it tried, so the
reason for a gap is written where the attempt is made, not retold by the
panel.

A provider is `core.Provider[T]` (a name a person reads, and a `Read`), and a
chain is `core.Chain[T]` (`internal/core/chain.go`): providers in order, a
`Merge` that fills what is missing and says when the reading is complete, and
an `Outcome` recording every provider tried and the first account of absence
one gave. Each platform declares its chains in `internal/core/host_tables.go`,
which has no build tag so a test on any system checks every platform's order
and wording. The processor's temperature and the graphics card are chains;
`core.GraphicsReader.Chain` builds the card's from the routes whose fields are
set, so a Windows host never looks under `/sys`. Adding a source is a provider
and a row in its platform's chain; the reason for a gap names it by itself.

What the chains read reaches the view as a list, not a field per part. A
cooler reading is `view.CoolerReading{Probes}` (`internal/view/cooler.go`):
each probe has an ID, a role, a name and its values as `view.Opt`, and
`view.Cooler` draws whatever probes there are, in the order and with the
colours its role table (`coolerRoles`) gives each role. A second graphics card
or a motherboard temperature is another probe from its source, and nothing in
the view changes. Each row carries its probe's ID (`view.Row.ID`), and the
window matches a poll's rows to the card's by it: a row arriving is inserted
above the plot, a row leaving is removed, and a value changing moves nothing
(spec 044).

### 5. Platform code: one file per platform, in core

Platform differences are build-tagged files with the same function signatures:
`x_linux.go`, `x_windows.go`, `x_other.go`. `_other` means *absent*. It returns
nothing, or an error that says so. It never assumes Linux paths. Platform files
live in `core`, plus `desktop` for window management. `panel`, `view` and the
shells contain no build tags and no `runtime.GOOS` checks. They take what the
platform offers from `core`.

What a platform offers is one value, `core.Host`, declared by `core.NewHost`
in `host_linux.go`, `host_windows.go` and `host_other.go`: the processor and
card chains and their accounts of absence, the load and name readers, the
interface and Wi-Fi readers, the advice for a device that would not open, and
its platform name, which the device drivers' descriptions are asked about
(spec 048). `panel` takes it through `panel.Env.Host` (nil is this platform's
own), and a test builds one of its own. A file that
only one platform can have, such as `lhm_other.go` (LibreHardwareMonitor is a
Windows program), uses `!windows` and returns absence.

Outside `core` and `desktop`, `internal/usage/path.go` still chooses the cache
directory by `runtime.GOOS`, and `internal/testenv` does for the device scan.

### 6. Absence is a value, not a sentence

A reading that is missing is normal: the hardware isn't there, a device is
asleep, a driver isn't installed, permission was refused. The code that finds
the gap returns a typed absence (`core.Absence`, `internal/core/absence.go`)
with a code, the text a person reads, its detail, and whether a person can act
on it. One helper, `panel.reason` (`internal/panel/reason.go`), turns any
error into a `view.Reason`. Decisions, such as whether a reason stays on the
card or what advice to give, are made on the code. Comparing reason text is
not allowed.

A reason that is the normal state of a platform, such as no processor
temperature on Windows without LibreHardwareMonitor, is an aside: it shows
on hover and in `doctor`, not as a line on the card.

### 7. Thresholds are bands

A status chosen by value (warn, bad) comes from a `view.Bands` table
(`internal/view/bands.go`): ascending thresholds mapped to statuses. It
doesn't come from comparisons written inline. A new reading with a status
adds a table, not a ladder.

### 8. The glance rules

- **Nothing transient reflows the window.** Every value is formatted to a fixed
  width. Only a section appearing or disappearing, a VPN coming up or going down
  (spec 086), or a peripheral connecting
  or going (a cell per device and none for an empty slot, spec 070), may
  change the window's size.
- **The render thread never blocks.** Readers run off it, take a
  `context.Context`, and honour cancellation and a timeout. A device or sensor
  that hangs costs its own timeout and nothing else.
- **A sleeping device is not a missing one.** A device that has answered
  before and is silent now keeps its last reading, dimmed. A device silent for
  a week is treated as put away (specs 022, 032). A driver reports silence as
  no reading and no error.

### 9. What hayami may run and reach

- **No subprocess reads a device.** The one subprocess that reads one is
  `nvidia-smi`, for an NVIDIA card on Linux, where the driver offers no
  kernel interface. On Windows it is only the fallback behind D3DKMT. The
  others ask a tool for a credential or its own login: `codex` and `agy` for
  their usage, and `gh` and `glab` for a forge's key (spec 102, spec 126),
  each with fixed arguments and a timeout.
- **Network:** the usage providers' APIs, LibreHardwareMonitor's `data.json`
  over loopback, and the forges a person switched on in the Development
  drawer (spec 102): `api.github.com` and the GitLab host they name, read
  only while the drawer shows them, through `forge.NewClient`. A new network
  destination needs a Discussion first; while Discussions are off on this
  repository, its issue is where the decision is recorded (#360).
- **No elevation of its own.** The panel never runs as an administrator and
  never asks to. The one reading Windows keeps for an administrator, the
  network by process, comes from the network helper (`internal/nethelper`,
  spec 061): a service that runs as Local Service, only while a panel reads
  it, whose program is a copy in Program Files and whose pipe is one-way and
  open to one account. It is never installed unasked. A second reading that
  needs a right the panel lacks goes through the same helper, by a spec,
  unless it needs more rights than the helper holds: then it is a second
  service, so the first keeps the least it needs. The processor's
  temperature on Windows is that case (spec 103): PawnIO serves only SYSTEM
  and administrators, so the sensor helper (`internal/sensorhelper`) runs as
  LocalSystem, with the network helper's install, pipe and checks
  (`nethelper.Service`, `nethelper.Server`). On Linux the same helper (spec 072) is a
  systemd service started by its socket, running as a dynamic user with
  `CAP_BPF`, `CAP_NET_ADMIN` and `CAP_PERFMON` and no others, that loads the
  eBPF counter in `internal/netcount` while a panel reads it. Its program is
  a copy under `/usr/lib/hayami` and its socket is open to one account. It is
  installed only when asked: the installer's Network page or `network-helper
  install`, through polkit's prompt (spec 078), or by hand with sudo. hayami
  asks to become root only for an action the person chose, through the
  system's own prompt, and never runs sudo.
- **A socket for programs of the same account.** `hayami-tui serve` (spec
  113) serves the readings as JSON on a Unix socket in the account's runtime
  directory, `0600` in a `0700` directory, each connection's peer checked
  against the account. Where it is set up, on by default, it also listens on
  a loopback TCP port (spec 115) for a client that cannot open a socket,
  serving only the WebSocket there, behind a mutual challenge-response over
  a token from a file only the account can read, and only to a request
  naming the port as its host. Only `GET`; a request carrying
  `Origin` is refused, so a browser reaches nothing. It
  reads what the panel reads and has no right the panel lacks. Installed, it
  is a systemd user socket that starts the service on the first connection;
  the installer writes the units as the person, with no administrator.
- **No kernel driver of its own.** Where the OS needs one, as for the
  processor's temperature on Windows, hayami uses one the person installed:
  PawnIO, through the sensor helper and two signed modules hayami carries
  (spec 103), or LibreHardwareMonitor, which loads PawnIO itself. It
  installs neither unasked.
- **Privacy.** The repository is public. Network names (SSID, BSSID), device
  addresses, serials, hostnames, user names and home paths are not read where
  avoidable, and never stored, logged, shown or committed. Fixtures use
  invented values.

### 10. Seams for tests

A source or reader takes its dependencies as constructor arguments or function
fields defaulted in the constructor (`Cooler.load`,
`GraphicsReader.Native`, `BandwidthSection.read`), or as a small interface. A
test replaces them. It does not reach for real hardware, the real settings
file, the real usage cache or the network. Package-level variables that tests
reassign are not added. `panel.DefaultScan` remains as the fallback when an
`Env` carries no scan, until the commands take an `Env` from their callers.

## Adding things

| To add | Where | Also |
|---|---|---|
| Support for a device | A sanshoku driver and its support-table entry, with a bench reading from the device; a sanshoku release | In hayami: `go get` the release, nothing else |
| A reading from the OS or another program | A reader in `core`, with `_linux`/`_windows`/`_other` files, a field in `core.Host`, and a fake for tests | It appears in `hayami-tui readings` and `doctor` through its section |
| Another source for an existing quantity | A `core.Provider` and a row in its platform's chain in `core/host_tables.go` (rule 4), in priority order | The absence it can report, as a typed absence |
| Another part the cooler reads (a second card, a motherboard sensor) | A `view.Probe` from its source, with an ID unique in the reading; a row in `view.coolerRoles` only for a role the table does not have | No view or window change for a known role |
| A detail behind a reading | `Details`, `PollDetail`, `DetailInterval` and `CloseDetail` on the section's source (`panel.Detailer`), with `ReadDetail` into a kind of `panel.RawDetail` and `DrawDetail` from it (`panel.RawDetailer`, rule 3), a builder in `view` that returns a `view.Detail`, and `Opens` on the section that asks for it; a `Label` and a `Key` on each `DetailInfo` where there is more than one to choose between | It appears in the window's drawer, the terminal's drawer, `hayami-tui detail`, `readings` and `doctor`. It is not polled until shown |
| A section | An entry in `view.Sections()` and `panel.Specs()`, a glyph, a source in `panel`, a builder in `view` | Renders in stack, grid and row in both shells; a hidden section is not polled; a fixture in the parity test. A section on by default is offered once to existing settings files (`config.Offered`), at its place in `view.Sections()` |
| A source polled at a moment, not an interval | `Next` on the source (`panel.Paced`); both shells wait `panel.Wait` | The clock, at the turn of each second (spec 106) |
| A threshold or status | A `view.Bands` table | A test at and around each threshold |
| A setting | A `config.Setting` in `internal/config/sections.go`, read by the section's builder from `Env.Settings` | A `sectionPrefs` widget in `internal/prefs/sections.go`, if a person would change it more than once |
| A usage provider | An entry in `usage`'s provider table (`internal/usage/providers.go`: cache name, display name, shorthand, decoder) and one in the panel's (`usageProviders`: how its accounts are found and fetched), beside its fetch and decode code | Its cache file's suffix is its name, and the default provider has none: the slug is shared with the Python tools |
| A platform | `_<os>.go` files in `core` (and `desktop`), including its `core.NewHost`; every `_other` stays honest | CI builds and tests on it |

## Testing

These rules apply in addition to CONTRIBUTING.md's.

- **Tests encode behaviour.** A refactor that changes no behaviour changes no
  test assertion.
- **Falsify before trusting.** Break the change, watch its test fail, put it
  back. Say in the PR that you did.
- **A claim about what the window looks like is checked on a real window.**
  `tests/window` drives the real binary and reads geometry from the picture
  (`HAYAMI_WINDOW_TEST=1`). Headless widget tests answer a different question.
- **Hardware is read for real once, then faked.** A driver or reader change
  carries a real reading in its PR, and its tests run on fakes.
- **Tests never touch the desk.** `internal/testenv` replaces the home,
  settings, cache and device scan. A test that needs the real usage cache
  reads it and skips when it is absent.

## Status

| Mechanism | Rule | State | Issue |
|---|---|---|---|
| sanshoku as the only device layer | 1 | In place | |
| Drivers describe themselves; hayami derives its vendor list | 1 | In place | #141 |
| Section registry | 3 | In place | #126 |
| Threshold bands | 7 | In place | #127 |
| Typed absences, one reason helper | 6 | In place | #128 |
| One window-test harness, rows found by label | Testing | In place | #129 |
| `Provider`/`Chain` for sensors; one platform table in `core` | 4, 5 | In place | #137 |
| Usage providers as a table | 2 | In place | #145 |
| Cooler reading as a list of probes; rows matched by ID in the window | 4 | In place | #138 |
| Wi-Fi link reading with `Opt` values instead of `Has` flags | 4 | Planned | |
| Settings by section | Adding things | In place | #143 |
| Parity test that compares what the shells draw | 3 | In place | #144 |
| `row` drawn by the window | 3 | In place | #153 |
| Details behind a reading, drawn in the window's drawer | 3 | In place | #191 |
| A detail view in the terminal pane | 3 | Planned | |
| The network helper: a reading that needs a right the panel lacks | 9 | In place | #194 |
| The network helper on Linux: every protocol, by eBPF | 9 | In place | #238 |
| The sensor helper: the processor's temperature on Windows through PawnIO | 9 | In place | #365 |
| VPN systems as a table on the host, read over the system bus | 2, 5 | In place | #298 |
| VPN health checks as a table, one set of probes across panels | 2, 5 | In place | #298 |
| VPN keepalive rules as a pure engine, with a helper to run them | 2 | In place | #298 |
| Forges read headless in `internal/forge`, drawn from plain values | 9 | In place | #360 |
| Sources paced by the moment they want (`panel.Paced`) | Adding things | In place | #372 |
| New default sections offered once to existing settings | Adding things | In place | #372 |
| Details read once as plain values, drawn from them (`panel.RawDetailer`) | 3 | In place | #396 |
| The service other programs read (`internal/api`): contract, leases, Linux socket | 9 | In place | #396 |
| The reference client (`internal/api/client`) and `hayami-tui api` | 9 | In place | #396 |
| The service installed and started by its socket (systemd user units, the installer's Service page) | 9 | In place | #396 |
| The service on Windows (a per-user service running a copy in Program Files, the pipe and its owner check) | 5, 9 | In place | #396 |
| The service on macOS (a launchd agent, the socket handed over without cgo, `LOCAL_PEERCRED`) | 5, 9 | In place, without the installer page | #396 |
| The panel docked to an edge: on Wayland through a fork of GLFW, on Windows as fynedesygn's AppBar (`internal/desktop/dock*.go`, `internal/gui/dock.go`) | 5 | In place | #436 |
| The service on a loopback TCP port, behind a token in a file only the account reads (`internal/api/tcpkey`, the Port page) | 9 | In place | #417 |

**The toolkit is two forks.** The panel builds on `github.com/ushineko/fyne`
(specs 084 and 119) and on `github.com/ushineko/glfw` (spec 121), each through a
`replace` in `go.mod` whose comment says what it carries. The GLFW fork does one
thing: it makes the first window shown a layer surface, when
`GLFW_WAYLAND_LAYER_SHELL` names an edge, so the compositor reserves a strip for
it. `internal/desktop` sets that variable and asks the compositor whether it can
be honoured (`CanDock`), and nothing else in hayami knows how a window is docked.
A window is made docked or floating and cannot change, so the panel starts itself
again when the setting does. The fork is for what a window *is*. How a docked
panel lays its drawers out is fynedesygn's (`glance.Panel.SetStrip`, its spec
090). A change to GLFW's C files reaches a build only as a new version: Go's build
cache does not see an edit to them in place.

On Windows no fork is needed. A window there can be docked once it is made, so
fynedesygn does it (`glance.Window.Dock`, its spec 091), and the panel hands it
the edge, the gap and the screen (`dockWindow`). Changing Dock starts the panel
again there as well, so the two platforms behave alike.

The window draws `row` with the design system's `glance.Lines` (fynedesygn
spec 057; spec 049): no card headings, no plots, and no detail lines under a
reading, as the terminal draws it. A card that is only its heading -- the
clock -- keeps it, since the heading is its reading (spec 106). Two differences remain and are named in the
parity test's allow-list: the terminal spells a usage meter the usage widget's
way in a row (spec 019), and it draws each trend as a named line where the
window's row leaves plots out.
