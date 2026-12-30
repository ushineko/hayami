# hayami's threat model

This is what hayami defends, against whom, and how: the guide a change at
one of its boundaries is held to, as `docs/architecture.md` is for its
structure (spec 073). A defence named here points at the file that makes
it, so a reader can check it is still there. A finding not yet fixed is not
written here; it is a private advisory until the release that fixes it.

## Stance

- **The panel runs as the person at the desk and asks for nothing more.**
  It never runs elevated and never asks to. A reading that needs a right
  the panel lacks comes from a helper: the network helper, or on Windows
  the sensor helper for the processor's temperature (spec 103).
- **A privileged component does one thing, for one account, while it is
  read.** The network helpers count network traffic, and the sensor helper
  reads the processor's temperature, and each serves it to the account it
  was installed for; they read nothing a panel sends; they run only while a
  panel reads them.
- **hayami never becomes root on Linux.** A step that needs root is a line
  the person runs with sudo, printed and never executed for them.
- **Credentials are the tools' own.** hayami reads the Claude and Codex
  tokens from their stores and never copies, logs or prints them.
- **What hayami shows about other accounts is said.** The network by
  process for every account is the helper's, installed by choice, with
  what it exposes stated where it is offered.

## Boundaries

| Boundary | What is at stake | Status |
|---|---|---|
| B1 Privileged helpers | Becoming Local Service, LocalSystem (the sensor helper, spec 103) or a process with kernel capabilities; other accounts' traffic | Assessed 2026-10-31; its finding fixed in 0.11.11 |
| B2 Installing, upgrading, removing | Code running as root, SYSTEM or an administrator | Assessed 2026-10-31; its findings fixed (the advisory in 0.11.12, #244 and #245 since) |
| B3 Credentials | The Claude and Codex tokens; the shared usage cache; the GitHub and GitLab keys (spec 102); the service's TCP token (spec 115) | Assessed 2026-10-31; its findings fixed in 0.11.13 |
| B4 What hayami parses | The panel's availability; the helper's input | Fuzzed (spec 074); sanshoku's decoders open |
| B5 What hayami does outside itself | Ending the wrong process; code run in the compositor | Modelled |
| B6 What hayami shows and prints | Names, addresses and figures reaching someone they should not | Modelled |
| B7 Supply chain and releases | A tampered binary installed with administrator or root rights | Pinned Actions, provenance, secret scanning (spec 075) |

**Accepted.** The opt-in LibreHardwareMonitor install runs `winget` with no
version pinned (`scripts/install_windows.ps1`), and
that program runs as administrator and loads a kernel driver. Winget checks an
installer against its manifest's hash by its own documentation, not verified
here. A pin would hold people on a version after its fixes, so hayami does not
pin it (#269). The installer's Sensors page installs PawnIO the same way,
`winget install namazso.PawnIO` with no version pinned (spec 104), for the
same reason. winget runs as the person, never from the elevated step: it is
found on their PATH, which they can write (`InstallPawnIO` in
`internal/sensorhelper/service_windows.go`).

---

## B1 Privileged helpers

**Assets.** The rights the helpers hold: on Windows, Local Service and the
kernel network provider's events, and for the sensor helper LocalSystem and
PawnIO's driver; on Linux, `CAP_BPF`, `CAP_NET_ADMIN` and
`CAP_PERFMON`, and programs attached to every socket on the machine and to
the forward hook. The traffic of every account. The panel's availability,
which reads what the helper sends.

**Attackers.** Another local account. Malware running as the installed
user, after more than that user has. A helper that sends something hostile,
from the panel's side.

**Assumptions.**

- Only an administrator or root can write `%ProgramFiles%`, `/usr/lib`,
  `/etc/systemd/system` and `/run`.
- The kernel vouches for the peer of a Unix socket (`SO_PEERCRED`) and for
  the account a named pipe's access list names.
- systemd hands the socket only to the service it starts.

**Defences.**

- The program the service runs is a copy the user cannot write:
  `copyProgram` into `/usr/lib/hayami` (`internal/nethelper/service_linux.go`);
  the copy into Program Files (`internal/nethelper/service_windows.go`).
- One account may read: on Linux the socket is that account's, mode `0600`
  (`SocketUnit`), and each peer's credentials are checked again
  (`accept`, `peerUID` in `internal/nethelper/server_linux.go`); on Windows
  the pipe's access list names the account (`Run` in
  `internal/nethelper/service_windows.go`) and remote clients are refused
  (`PIPE_REJECT_REMOTE_CLIENTS` in `server_windows.go`).
- One way: neither server reads from a reader (`serve` in both server
  files).
- The sensor helper (spec 103) runs as LocalSystem because PawnIO's device
  opens for SYSTEM and administrators only; it is its own service so the
  network helper keeps Local Service. Its program and its two PawnIO modules
  are copies in Program Files; it loads a module only when the file's bytes
  equal the copy hayami-tui carries (`checkModules` in
  `internal/sensorhelper/service_windows.go`); it calls only the modules'
  read functions, on the thermal register and the two thermal MSRs
  (sanshoku's `cpu` package). Its pipe is one-way, opens for SYSTEM,
  administrators and the installed account, and refuses remote clients, as
  the network helper's (`Run`; `nethelper.Server`). The panel checks the
  process serving the pipe as it does the network helper's
  (`newSensorHelper` in `internal/core/sensorhelper_windows.go`).
- Least rights on Linux: a dynamic user with three capabilities and the
  hardening in `ServiceUnit` (`systemd-analyze security`: 1.9, spec 072).
- Counting only: every BPF program returns "pass" and the netfilter one
  `NF_ACCEPT` (`internal/netcount/bpf/netcount.bpf.c`); nothing is pinned,
  so a helper that dies leaves nothing attached (`Counter.Close`,
  `internal/netcount/netcount_linux.go`).
- Runs only while read, and lets the programs go when the last reader
  leaves (`serve`; `TestTheServerCountsOnlyWhileSomebodyReads`).
- The Windows panel reads the pipe only when the process serving it is the
  one the service manager started for `hayami-network`, and opens it
  anonymously, so a program that took the pipe's name while the helper
  was stopped is refused and cannot impersonate the panel
  (`serverIsTheService`, `openPipe` in `internal/core/nethelper_windows.go`;
  `TestAPipeHeldByAnotherProgramIsRefused`,
  `TestTheServerCannotImpersonateThePanel`). GHSA-94c3-mf55-vv8v, fixed in
  0.11.11.
- The panel bounds what it reads: a line is at most 16 MiB, a stream keeps
  only its own version's fields, each table is capped at the helper's own
  size between readings, long strings are dropped, and the helper's error
  text loses its control characters (`helperStream`, `printable` in
  `internal/core/nethelper.go`). A protocol it does not know is refused by
  name. The sensor helper's lines are bounded the same way, and a reading
  outside -40 to 150 °C is not kept (`sensorStream` in
  `internal/core/sensorhelper.go`).

**Accepted.**

- The installed account sees every account's connections, their byte
  counts and which program holds them (Linux), or process IDs and byte
  counts (Windows). Installing the helper is agreeing to that, and the
  README says so.
- A program holding the Windows pipe's name can still keep the helper from
  starting while it holds it; the panel says which process that is.
- Likewise the service's pipe (spec 113): pipe names are one namespace for the
  machine, so another account can make `\\.\pipe\hayami-api-<SID>` before the
  account signs in, and that account's instance then refuses to start; Windows
  tries twice more and leaves it stopped until the next sign-in. It reads
  nothing: the client asks who serves the pipe before it writes, and `api
  status` says the service is not running.
- PawnIO is one maintainer's signed driver, and loads any module its key
  ever signed; the newest signed driver (2.2.0) predates hardening fixes
  made in August 2026, which matter to a caller already elevated. A review
  on 2026-11-20 found no published vulnerability and no malware or
  blocklist report. hayami does not install PawnIO; the person does.
- Any account can keep the processor's temperature from an AMD desk: the
  `Global\Access_PCI` mutex the readers share by convention is anybody's to
  create with a hostile access list, or to hold. The sensor helper waits two
  seconds, misses that reading, and stops after 30 misses in a row
  (`missLimit` in `internal/sensorhelper/service_windows.go`); nothing it
  shows can be changed this way. LibreHardwareMonitor takes the same mutex.
- The sensor helper runs all of `hayami-tui` as LocalSystem, as the network
  helper runs it as Local Service: every module linked into it, the Fyne
  fork's `init` included, runs with those rights.

**Open findings.** None of its own since 0.11.11 (GHSA-94c3-mf55-vv8v,
published). B2's #244 covers how the Windows helper's program is copied
into place. The Linux helper held against every path tried; see "Checked".

## B2 Installing, upgrading and removing

**Assets.** The administrator, SYSTEM or root rights an install step runs
with, and the files it leaves that later run with them.

**Attackers.** A local user or malware running as the installing user,
planting files, links or directories before an elevated step, or racing
it. Whoever sets the environment or working directory of that step.

**Assumptions.** A person who runs the sudo line or accepts the
administrator prompt means to install hayami's helper from the binary they
name.

**Defences.**

- Linux installs per user into `~/.local`. It asks for root only for the
  network helper, only when the person ticks the Network page's box or runs
  `network-helper install`, through polkit's prompt, and only through
  root's setuid `pkexec` (`trustedPkexec`, `RunElevated` in
  `internal/nethelper/service_linux.go`; spec 078). Without `pkexec` the
  install log says the sudo line. The udev rule is printed, never asked for
  (`install.sh`, `installer/rule_linux.go`).
- An upgrade does not carry the installer's actions: `sensors` and
  `network` are fynstall `once` parameters, so a choice made at one install
  is never made again, and no administrator asked for, unless the person
  makes it again (`fynstall.yaml`; #259, fynstall spec 009).
- The VPN keepalive helper is a user service, written and removed as the user with no
  elevation, only when the person ticks the installer's page or runs `vpn-keepalive
  install` (`internal/keepalive/service.go`, spec 085). `keepalive` is a `once` parameter
  too; an upgrade restarts a helper already there and installs none. The unit has one
  argument from outside it, the program's path: it must be absolute with no control
  character, quote or backslash, so a path cannot add a line to the unit. A file at the
  unit's path that does not start with hayami's mark is neither replaced nor removed. The
  unit is written with a rename, so a link at the path is replaced and not followed, with
  mode `0600`.
- The service other programs read (spec 113) is a user socket and service written the
  same way and held to the same rules (`internal/api/unit`): as the user, no elevation,
  the program's path the one argument from outside, hayami's mark on each file, written
  with a rename. Unlike the helpers it is set up by default on a first install; its
  `api` parameter is `auto` and `once`, so an upgrade under `--yes` keeps one that is
  there, restarted on the new program, and never gives back one that was removed:
  fynstall's install half cannot tell an upgrade, so `auto` reads a marker the
  installer writes in the install directory when it first decides, which an
  uninstall removes. A removal stops each unit only if it is hayami's, and takes
  `sockets.target.wants`' link to the socket even when the manager cannot be asked. The
  socket is `0600` in a `0700` directory, and `RemoveOnStop` takes its file when it
  stops, so a removal leaves no socket behind. The tarball's scripts restart it and
  remove it by the same mark, and set none up.
- On Windows the service is a per-user service template, `hayami-api`, which Windows
  instantiates as every account that signs in (spec 113 R6). Its program is therefore a
  copy of `hayami-tui.exe` in Program Files, `hayami\hayami-api.exe` under the known
  folder (not `%ProgramFiles%`), which only an administrator can change: the install
  under `%LOCALAPPDATA%` is the person's to write, and a template running it would run
  one account's file as the next account to sign in. The copy is taken from a handle
  held shut against writes and renames (`nethelper.CopyToProgramFiles`, #244), and
  registering it and updating it on an upgrade are one elevated step, the installed
  `hayami-tui`'s own `api-service install`, which the installer runs after one UAC
  prompt, a `--yes` upgrade's included; refused, the old copy keeps serving and the
  installer says so. An update changes only the template's program; its type, account
  and recovery actions are set once, when it is registered. A removal stops and deletes
  each instance before the template, which would otherwise leave them registered, then
  removes the copy. An instance for an account that has never run hayami stops at once
  without serving.
- On macOS the service is a launchd agent of the person's own (spec 113 R7), written to
  `~/Library/LaunchAgents` and loaded into `gui/<uid>`, as the person, no
  administrator. Its plist is written by hayami's writer: every value escaped as XML
  text, the tags its own, so a path cannot add a key; the program's path must be
  absolute with no control character; and a file at the plist's path without hayami's
  mark is neither replaced nor removed (`internal/api/unit/unit_darwin.go`). The agent
  runs `hayami-tui` from wherever the person put it, as the person, whenever any of
  their programs connects, with nobody watching; so the install refuses a program, or
  a directory it is in, that another account owns or that group or others can write
  (`onlyTheirs`), and the file that runs is the person's or root's alone.
  launchd holds the socket at `0600` in a `0700` directory under the per-user
  `$TMPDIR`, and the service checks each peer's account (`LOCAL_PEERCRED`). A removal
  takes the agent out of launchd, then its file and its socket. Until fynstall builds a
  macOS installer it is set up with `hayami-tui api-service install`, run as the person.
- The Linux helper is removed by its own root-owned copy in
  `/usr/lib/hayami`, not by elevating the user's `hayami-tui`
  (`nethelper.RemoveFromCopy`, `removeNetwork` in `installer/network.go`).
- The helper's copy is written as `.new` in a root-owned directory and
  renamed into place (`copyProgram`, `internal/nethelper/service_linux.go`).
- On Windows the helper's program goes into Program Files as the known
  folder names it, not as `%ProgramFiles%` says, and is copied from a handle
  the install opens first, which no other process may rename or replace
  while it is held (`Dir`, `openSelf`, `internal/nethelper/service_windows.go`;
  #244).
- The elevated PowerShell step carries `lhm_settings.ps1`'s text in its
  command rather than running the file, which is in a directory the user can
  write (`Install-Sensors`, `scripts/install_windows.ps1`; #244).
- The udev rule grants the logged-in user (`uaccess`) the devices hayami
  reads, matched by vendor on the device itself and never on a parent, so
  nothing plugged into one of those vendors' hubs or docks is opened up
  (`packaging/60-sanshoku.rules`, sanshoku 0.1.18; #245).
- An uninstall removes the udev rule only when it is the copy the install
  wrote (`uninstall.sh`, `installer/rule_linux.go`).
- The LibreHardwareMonitor startup task, which runs with the user's full
  administrator token at every logon, runs a copy in Program Files that
  only an administrator can change, not winget's copy under
  `%LOCALAPPDATA%`; the folder is the known folder, not `%ProgramFiles%`
  from the environment (`Install-Sensors`, `scripts/install_windows.ps1`;
  `TestTheStartupTaskRunsACopyOnlyAnAdministratorCanChange`).
  GHSA-32hh-7v39-jrjg, fixed in 0.11.12.

**Accepted.** Installing the Linux helper elevates the installed
`hayami-tui`, which the user can write, through `pkexec` or `sudo`; code
already running as the user could replace it before the prompt. polkit's
prompt names the program, and the person who approves it is trusted to
mean it.

**Open findings.** None from the first assessment: #244 and #245 are fixed.
Its advisory is fixed in 0.11.12 (GHSA-32hh-7v39-jrjg). The Linux install
paths held in the first assessment, and the polkit route in its own review
(spec 078); see "Checked".

## B3 Credentials

**Assets.** The Claude and Codex OAuth tokens and refresh tokens; the
usage cache, which other programs read and write; since spec 102, gh's
GitHub token and a GitLab key, from `~/.secrets.env`, glab's config or the
settings file.

**Attackers.** Malware running as the user; another program writing the
cache; another account; anyone who sees hayami's output; a network attacker
or a hostile API response.

**Assumptions.** The tools' own stores protect the tokens at rest; the
providers' APIs are reached over TLS.

**Defences.**

- Responses are bounded: `io.LimitReader` on the usage and refresh
  responses (`internal/claude/fetch.go`, `internal/claude/refresh.go`) and
  a ten-second timeout.
- One upstream read per freshness window, under a non-blocking `flock`
  (`internal/usage/lock_unix.go`), shared with the Python tools.
- The HTTP client follows no redirect, so none can carry a token elsewhere
  (`refuseRedirects`, `internal/panel/http.go`; spec 076).
- A server's Retry-After is honoured for an hour at most, and a gate another
  program wrote into the shared cache holds for at most an hour past the
  file's writing (`MaxRetryAfter`, `internal/claude/fetch.go`; `bound`,
  `internal/usage/entry.go`; spec 076).
- A refresh reads Claude Code's credential file again just before writing
  it, leaves it alone if Claude Code refreshed meanwhile, and keeps every key
  written meanwhile (`writeBack`, `internal/claude/refresh.go`; spec 077).
- A refresh token the endpoint refused (401, 403, or 400 `invalid_grant`) is
  not sent again by the process; only its SHA-256 is kept, in memory. A
  refusal's error code reaches the panel only as printable ASCII of at most
  64 characters, and the rest of the body never does. A 429 from the token
  endpoint is waited out under the same one-hour cap (`refused`, `errorCode`,
  `internal/claude/refresh.go`; spec 089). A 403 is not remembered, since a
  proxy or a challenge page answers one too; a refusal of a token Claude
  Code spent meanwhile takes the store's new tokens (`refusal`).
- A refusal is recorded in the shared cache as `login_refused_at`, a time
  and nothing else, so every viewer says "needs a login" (`Cached`,
  `internal/usage/cached.go`; spec 089).
- On macOS the store is the one Claude Code uses (`DefaultStore`,
  `internal/claude/store.go`; spec 124). Claude Code's Keychain item comes
  first when its secret can be read; the secret that check reads is dropped
  at once. A file planted beside a readable item is not read. When the item
  is there but cannot be read (a locked Keychain, as over ssh), the file
  beside it is read and never refreshed (`NoRefresh`). `Refresh` refuses such
  a store, and a token of its that the server rejects is reported as the
  locked Keychain, not as a refused login (`ErrKeychainLocked`,
  `internal/panel/fetch.go`). So a process that cannot reach the Keychain
  neither spends a token Claude Code may hold nor has every viewer say "needs
  a login" for a login that is fine.

- Antigravity usage (spec 126) reads no credential: hayami runs `agy usage
  --json`, which uses `agy`'s own Google sign-in, and caches only normalised
  quota groups, percentages and reset times in `usage-antigravity.json`
  (`0600`) behind the same non-blocking `flock` and two-minute gate.
  `conversation_id`, plain-text `response`, token counts and prose descriptions
  are stripped before writing (`Normalise`, `internal/antigravity/normalise.go`).
- The forges' keys (spec 102) are found only when a person has switched a
  forge on, and held for one reading (`internal/forge/creds.go`). gh and
  glab are asked with fixed arguments and a five-second timeout, and their
  standard error is dropped, since a tool that fails may print what it was
  given. `glab auth credential-helper`, which may renew an OAuth login, has
  thirty seconds and is not ended with the reading that asked, since a glab
  ended before it saves the new refresh token has lost the login (`renews`;
  spec 127). Its answer is used only when it names, over https, the host
  asked about, and is a person's token and not a CI job's (`helperToken`).
  One process asks glab one at a time (`renewing`), since two renewals at
  once can clear the login. GitLab's token goes as `Authorization:
  Bearer`. `~/.secrets.env` is parsed, never run, and of its lines only
  `GITLAB_TOKEN`, `GLAB_TOKEN` and `GITLAB_HOST` are kept. A key found goes
  only to the host it was found with: the secrets file's only to its
  `GITLAB_HOST`, glab's only to the host glab keeps it for, and glab is run
  without the token variables it would otherwise answer for any host from
  (`glabEnv`). A host typed into Preferences is taken on Enter or Apply, never
  at each key, since a host half typed is another host. Every request goes
  through `forge.NewClient`: HTTPS only, no redirect followed, each response
  read to 4 MiB and refused past it, fifteen seconds a request. A key is in
  no error, reason or log line; a failure from either forge is reported
  without its URL or the proxy's, which name hosts, and GitHub's own error
  message is not carried (`hostless`, `internal/forge/gitlab.go`).

**Accepted.** A key typed into Preferences is kept in the settings file,
which is written `0600` (fynedesygn's `settings`) and is the same account's
as `~/.secrets.env`; nothing prints the configuration. The GitLab host is
a setting too, so a process of the same account that rewrites the settings
can send the GitLab key to a host of its choosing; it can already read
`~/.secrets.env` and glab's config, where the key is.

**Accepted.** A write by Claude Code between hayami's second read and its
rename can still be lost: milliseconds, where it was a network round trip.
Closing it would mean taking Claude Code's undocumented lock.

**Accepted (spec 124).** On macOS both stores are the account's own and are
called `max`, so they share one cache entry:

- **A failed fetch moves the shared gate.** A process that read the file in
  place of a locked Keychain and failed still moves the gate, so other
  viewers wait for it, behind the figures they had.
- **Choosing the store can wait.** It reads the Keychain secret on each poll,
  and on a locked Keychain in a desktop session that read can wait up to 30 s
  and ask to unlock it.
- **A spent Keychain item next to a live file reads as "needs a login"** for a
  process that can read the Keychain. Claude Code in a desktop session would
  choose the same store.
- **A planted file that is read.** A same-account program that plants a file
  while the Keychain is locked has it read. It could already write either
  store and the cache.

**Open findings.** None from the first assessment: #246–#250 and #248 were
fixed in 0.11.13 (specs 076, 077), as was #256 (the token endpoint had
moved, and every refresh failed). No path gave another account anything or
put a token into output; see "Checked". #479, from the review of spec 124 and
older than it: a refresh whose Keychain write-back fails, because the
Keychain locked during the request, drops the rotated token, and Claude Code
is logged out.

**The service (spec 113).** `hayami-tui serve` is a long-running process
holding the usage reader and its OAuth refresh, as the panel does; what is
new is that its responses leave the process, to any program of the account.
Every response is built from the contract's types (`internal/api/contract`),
which have no field a token, a key or a credential's path could go in, and
an error or an absence's detail passes `safetext.WithoutHome`. A test serves
every section, every detail and the details below them over real sources,
with a credential file and forge and API keys in the environment, and finds
none of them in any response (`TestNothingSecretLeaves`).

**The service's TCP port (spec 115).** A new credential: the token that lets
a program use the loopback port, in `api-tcp.json` in the settings directory
(`internal/api/tcpkey`). It is kept by the file's permission alone, as the
Claude token is: `0600` and this account's, refused if it is a link, another
account's, or readable by the group or others (`openPrivate`,
`file_unix.go`); on Windows an access list granting the account only, with
nothing inherited, checked entry by entry on the file opened
(`file_windows.go`, run on the Windows VM). A file the service may not trust
means no port, and the socket serves regardless. The token never crosses a
connection: the port's WebSocket begins with a mutual challenge-response,
each side's proof an HMAC keyed with the token over the other side's nonce,
so a program that took the port first is sent nothing it can use, and the
reference client refuses it (`DialTCPWS`, `ErrImpostor`;
`TestTheClientRefusesAnImpostor`, falsified). Proofs are compared in constant
time. The token is never logged, printed or put in an error: `api status`
names the file, and a test captures the service's log across refused
sessions, refused keys and a replaced token and finds neither token
(`TestTheServiceListensOnItsKeysPortOnLoopbackAlone`,
`TestWithoutAGoodKeyThereIsNoPortAndTheSocketServes`). A replaced token ends
the sessions the old one let in within two seconds, on every system
(`followKey`; falsified). It is written as the person, never by an elevated
step, which on Windows may be another account. Anything running as the
account can read it, as it can read the account's other credentials; root
and administrators can read anything.

## B4 What hayami parses

**Assets.** The panel's availability; for the helper protocol, the
boundary between a privileged process and the panel.

**Attackers.** Whoever controls a source: a program answering on
LibreHardwareMonitor's port, a process writing the usage cache, a device
sending reports, a helper sending lines, a provider's API.

**Defences.**

- LibreHardwareMonitor's tree is read with a size bound and a timeout
  (`lhmMaxBody`, `LHMTimeout` in `internal/core/lhm.go`), and only ever with
  GET: the same server takes requests that set fan speeds.
- `/proc/net/dev` lines that do not parse are skipped (`ParseNetDev`,
  `internal/core/netdev.go`); `sock_diag` replies are length-checked before
  each field (`parseInetDiag`, `internal/core/netprocs_linux.go`).
- The helper's lines are bounded (B1).
- The page files' answer from `NtQuerySystemInformation` is walked from its
  bytes, each entry and offset checked against the buffer, and a figure that
  does not add up is an absence (`pageFiles`, `internal/core/pagefile.go`;
  spec 094). `/proc/meminfo`'s cache and swap lines come through the parser
  that already read its memory lines.
- The processor table from `NtQuerySystemInformation` is walked from its
  bytes and checked whole (`ParseProcessorTimes`); `/proc/loadavg` and the
  cpufreq files are single numbers, and a core number in `/proc/stat` is
  bounded (`maxCores`), so no file sizes an allocation
  (`internal/core/processor.go`; spec 095).
- The GPU summary's nvidia-smi answer is parsed field by field, a field
  that is not a number being that part absent (`ParseSMICard`); an AMD
  card's files are single numbers and labels read by name under its device
  (`AMDCard`, `internal/core/card.go`; spec 096).
- The IO readers parse `/proc/<pid>/io`, `/proc/diskstats`, `/proc/vmstat`
  and `/proc/pressure/io` line by line, a field that is not a number being
  absent (`ParseProcIO`, `ParseDiskStats`, `ParseVMStatSwap`,
  `ParsePressure`, `internal/core/disks.go`; spec 097). A process's io is
  read only where the kernel's ptrace check lets this account, so hayami
  learns nothing of another's IO but what the disks' totals already say.
  Disk names are not drawn: the strip's cells are unlabelled.
- `/proc/uptime` is its first field, a number that is not finite and
  non-negative being an error rather than a zero (`ParseUptime`, fuzzed,
  `internal/core/uptime.go`; spec 099). Windows' is GetTickCount64, which
  takes no input.
- The VPN health store is bounded, 0600, read to a size limit and tolerates a cut
  line (`loadVPNPoints`, `internal/panel/vpnhealth.go`). `/proc/net/route` lines that
  do not parse are skipped (`ParseRouteTable`, fuzzed).
- VPN state comes from the system bus, whose names only the bus's own policy
  lets a service own. Each property is taken as its expected type or as blank
  (`variant`, `internal/core/vpn_linux.go`), a connection's name is free text and
  passes the printable filter on its way out. No poll starts a daemon that is not
  running, and no call asks for a secret. Listing what can be chosen may start
  OpenVPN3's configuration manager, when a person has opened the preferences (spec 085).
- vpn-toggle's settings are read once, on an offer a person answers: bounded,
  parsed as another program's data and fuzzed, never written (`ParseVPNToggle`,
  `internal/config/vpnimport.go`). They could aim a check at a host, which the person
  sees in the list before it runs, and they name no secret.

**Accepted.** LibreHardwareMonitor's address can be set to another URL in
the settings, which are the user's own; hayami then fetches that URL.

- Every parser of what hayami does not control is fuzzed, in CI on every PR
  and by hand before a release (`make fuzz`; spec 074): `/proc/net/dev`
  (`FuzzParseNetDev`), the helper's stream in both versions, with its
  bounds checked as a property (`FuzzHelperStream`), `sock_diag` replies
  (`FuzzParseInetDiag`), LibreHardwareMonitor's tree and values
  (`FuzzLHMTree`, `FuzzParseLHMValue`), the Claude, Codex and Antigravity
  payloads and breakdowns (`FuzzClaudePayload`, `FuzzCodexPayload`,
  `FuzzAntigravityPayload`), the shared cache file (`FuzzCacheFile`), Codex's
  and Antigravity's replies (`FuzzNormalise` in `internal/codex` and
  `internal/antigravity`), the page files' answer (`FuzzPageFiles`), the
  processor table (`FuzzParseProcessorTimes`), the card's answer
  (`FuzzParseSMICard`), the disks and a process's IO (`FuzzParseDiskStats`,
  `FuzzParseProcIO`, `FuzzParsePressure`), the
  load average (`FuzzParseLoadAvg`) and the settings file (`FuzzSettingsFile`).

- The forges' answers (spec 102) are read to `forge.MaxBody` and decoded into
  typed structs: GitHub's GraphQL answer by `encoding/json`, GitLab's events
  by client-go. A count is only ever added up and a date compared as text;
  titles, branch and repository names are the attacker's text (anyone can
  open an issue on a public repository) and reach a screen only through
  `safetext.Printable`, applied where the panel takes them and again to
  every part of a detail as it is drawn (`Detail.printable`). A reading keeps
  at most 10 pages, 5,000 items and 200 project lookups, whatever a host
  sends; GitHub's lists are paged too, at most 10 requests a reading
  however many pages a host says are left (spec 109), the person's
  private repositories' histories among them (spec 114). A day is counted
  from its items, and an item counting less than one is dropped, so no
  answer makes a day negative.
- A change's page (spec 111) decodes a pull request, an issue, a merge
  request and its approvals, commits and diffs into typed values, each
  response read to `forge.MaxBody`, at most 100 commits, 100 files and three
  pages of diffs, every text cleaned before it is drawn. The repository path
  it reads by comes from a reading's answer and goes into a request's path
  with the key, so it is checked first: segments of letters, digits, dots,
  dashes and underscores, none of them only dots (`validRef`); a number must
  be positive. client-go's issue decoder panics on an answer without an id;
  a forge's reading runs in a goroutine of its own, so a panic there would
  end the panel: it is the reading's error instead (`guarded`,
  `internal/panel/devchange.go`; `GitLabReader.ReadChange`). Fuzzed: `FuzzGitHubResponse`, `FuzzGitLabEvent`, and
  the secrets file's lines, `FuzzParseLine` (`internal/forge/fuzz_test.go`).

**The service's requests (spec 113).** New input: HTTP requests on the
service's socket, from programs of the same account only (the socket's mode
and a peer check, `internal/api/listen_linux.go`) but not trusted to be well
formed. Go's `net/http` parses them, with a 5 s limit on the headers, 16 KiB
of them, no body accepted, only `GET`, and at most 64 connections and 16
streams; over a limit the answer is 503, and a connection over it is answered
by at most sixteen goroutines at once and closed past that. A panic while
serving a request, or while reading a section or a detail, is that one's
error and the service keeps running. A detail's ID is matched against what
the section offers (`panel.Offers`) before anything reads it. A stream keeps
only the latest event for each thing it names, so a client that stops
reading cannot grow it, and is ended after 30 s unread. Fuzzed: `FuzzRequest`,
any path and query through the router and the ID decoding, answered with a
documented status and never a 500 (`internal/api/fuzz_test.go`).

**The reference client's input (spec 113 R29).** `hayami-tui api` parses
what answers on the socket, and does not take it to be the service: a
response is read to at most 16 MiB, a stream's line and event to the same,
and each is decoded strictly against the contract types (every field present,
none the contract lacks, null only where it has it, enums and dates checked),
so a malformed answer is an error naming the field, never a zero value
(`internal/api/client/strict.go`, `events.go`; `TestAStreamsLineIsBounded`).

**Not yet known.** The HID decoders are sanshoku's and are not fuzzed
(ushineko/sanshoku#67).

## B5 What hayami does outside itself

**Assets.** Other processes; the compositor; the device nodes the udev
rule opens.

**Attackers.** A process that can make a name, a PID or a path mean
something else between hayami reading it and acting on it.

**Defences.**

- Reading a Razer battery takes the lock other programs share for that
  device (sanshoku 0.8.0, its spec 049), for one request and its reply. On
  Windows that is OpenRGB's `Global\RazerLinkReadWriteGuardMutex`, which
  sanshoku creates, if nobody has, with an access list that lets every
  account wait on it, so hotaru's service and the panel can share it. Any
  account can therefore hold it, or create it first with a hostile list:
  the read waits 250 ms and is a silent reading, and a mutex it cannot open
  is read without the lock. On Linux it is an `flock` on the hidraw node,
  which only an account that can open the node can take. Either way the
  worst is a missing battery reading; nothing hayami shows can be changed
  this way.
- Ending processes signals PIDs the person drilled into, TERM before KILL,
  behind two presses, and counts what was refused rather than claiming
  (`endAll`, `internal/gui/kill_unix.go`; `internal/gui/kill_windows.go`).
  The kernel refuses another account's processes.
- Kill all (spec 125) signals the processes of a name, found in the process
  table at its first press, so a program can join the set by taking the
  name. It can only do so as this account, which could already end the
  panel's processes, and the confirm shows the count before anything is
  sent. Another account's processes of the name are refused and counted.
  The panel's own process and its ancestors are never in the set
  (`core.ProcNamed`), so the terminal or session it runs in is not ended
  with it. The set ended is the one counted, not a second reading.
- The KWin script is written to a new file with mode `0600` before KWin is
  told its path (`writeScript`, `internal/desktop/script.go`). The scripts
  that stay loaded, the position watch and the hold scripts (an edge for the
  drawers, a corner while the panel is tucked, spec 091), act only on the
  window whose class and title are the panel's, with both quoted into the
  script, and only move or resize it. A panel unloads them when it quits
  only if no other process holds the panel's bus name `io.ushineko.hayami`
  (spec 100), so a process of the same account that took the name first
  keeps a quitting panel from tidying up: the scripts stay loaded and still
  act only on the panel's window. Such a process can already load and
  unload KWin scripts itself, so nothing is gained by it.
- Docked to an edge (spec 121), the panel changes the area the compositor
  maximizes other programs' windows into, on its own screen and only while Dock
  is on. It asks for that with the compositor's own protocol, a layer surface
  whose reserved strip is the panel's own size, and the compositor takes the
  strip back when the connection ends, a killed panel's included. Whether the
  compositor can do it is read from its socket in the session's runtime
  directory, with a time limit, and a malformed answer is an error
  (`internal/desktop/dock_linux.go`). To change Dock the panel replaces its
  own process with the program it was started from, with its own arguments and
  environment (`startAgain`, `internal/gui/dock.go`). On Windows the window is an
  AppBar (fynedesygn's `glance/dock_windows.go`): the shell keeps the strip and
  takes it back when the window or the process goes. The messages it answers can
  be posted by any program of the session that may already move the window, and
  only make it ask the shell for its strip again. The screen it is docked on is
  kept in the settings as the display's device path, which names the monitor's
  model and connector and leaves the machine no more than the rest of them do.
- VPN health checks send one ICMP echo and look up one name per check, at the
  interval chosen, only for a tunnel that is connected and only to a target in the
  settings (`internal/core/vpncheck_linux.go`, spec 085). A settings file aiming a
  check at a host makes this machine probe it, and nothing more; the settings are the
  user's own. Nothing is sent to a third party. No program is run.
- A press changes a VPN only through NetworkManager's and OpenVPN3's own calls on the
  system bus, so polkit and the session manager decide what is allowed, and a refusal is
  reported (`internal/core/vpn_linux.go`, spec 085). Disconnect and bounce take two
  presses. hayami registers no secret agent and sees no VPN secret. Control is in the
  desktop panel only.
- The keepalive helper acts unasked, and only as the user, through the same calls, so
  polkit decides for it too. It acts only on a VPN switched on for it in the settings,
  and re-dials only a tunnel it has seen connected (`internal/keepalive/engine.go`, spec
  085). It only notifies on an OpenVPN3 session, unless the person marked the VPN as
  reconnected by something else: it then closes one that fails its check, on either
  system, at most twice until a check passes, and never starts one (spec 128). The
  session manager decides whether this account may close it. The first failure to
  bring a tunnel back in an outage is notified on. The state file a press writes is in
  the user's own state directory, as are the settings. A connection NetworkManager
  refuses to show this account is another account's, whatever it is called, and is not
  read as this person's tunnel (`nmVPNs.started`, `internal/core/vpn_linux.go`). A
  notification's body is escaped for a server that reads it as markup (`notifyBody`).
- An OpenVPN3 sign-in address comes from the session manager and goes to the browser only
  if it is `https` with a host (`SignInURL`, `internal/core/vpn.go`). It is not logged,
  printed, drawn or carried in an error, since such an address can hold a one-time token.
- The Development drawer reads two network destinations, `api.github.com`
  and the GitLab host the settings or `~/.secrets.env` name, only while a
  drawer shows a forge a person switched on (they are off by default, #360),
  at most once per refresh interval or per click on the forge's heading
  (`forges`, `internal/panel/development.go`; spec 102); a reading is up to
  10 requests to each (spec 109); a later GitHub request may name one of
  the person's own private repositories from the first answer, to read its
  next page of commits (spec 114). A change's page (spec 111) is read on a
  click and kept for the refresh interval: one or two requests to GitHub,
  up to six to GitLab for a merge request or one per push of the day. It runs `gh auth
  token`, `glab auth credential-helper` (which may ask the GitLab host to
  renew glab's login, spec 127) and `glab config get token` for a key, from the user's `PATH`, as
  the user, with constant arguments and a timeout, never through a shell.
- hayami runs `agy usage --json` (`internal/antigravity/antigravity.go`, spec
  126) when `agy` is on the user's `PATH`, as the user, with constant
  arguments, a 15-second timeout, process-group isolation and `WaitDelay`
  teardown, a 1 MiB bounded stdout collector that cancels on overflow, no
  shell, and null stderr. `agy` contacts Google's Antigravity service on its
  own login; hayami reads no Antigravity credential. `usage.Antigravity` and
  `usage.AntigravityBreakdown` enforce the same group/bucket/ID bounds and
  sanitisation when decoding `usage-antigravity.json` directly from the shared
  cache.
- hayami runs one program to read: `nvidia-smi`, with a timeout
  (`internal/core/processors.go`, `internal/core/gpuprocs.go`,
  `internal/core/card.go`), found on the user's `PATH`, as the user, with
  constant arguments. The GPU drawer's summary runs it once more per drawer
  poll while the GPU list is shown (spec 096).

**Accepted.** A PID can be reused between the drill and the press; the
window between them is a person's reaction time, and the signal is the
user's own to send.

Whoever is on the network path can make the keepalive helper take a tunnel down: a
blocked transport fails a check, and the bounce's disconnect removes the routes that were
holding traffic in a black hole, so blocking the handshake then has it in the clear. Passing
handshakes and dropping the rest three times disables the VPN until a person re-enables it.
This is what vpn-toggle does and what the operator chose to keep. The person is told, the
switch and the README say so, and the helper is off unless asked for. A kill switch is
outside this program. The bound on it, and the alternative of not disconnecting until the
server answers, are in #305. A VPN marked as reconnected by something else is closed by the
first two failures and left up by the third, so each close exposes it for as long as its
service takes to reconnect (spec 128).

## B6 What hayami shows and prints

**Assets.** Host names and addresses of peers; process and account names;
usage figures; the machine's devices and interfaces.

**Attackers.** Anyone who sees the screen or a shared terminal, or reads a
bug report someone pasted `doctor` or `readings --json` into.

**Defences.**

- Network names (SSID, BSSID) are never read (`docs/architecture.md`,
  rule 9).
- A VPN's address, gateway and routes are read only for the drawer and `detail`.
  They are not on the card, in `readings` or in `doctor`, which is what gets pasted
  into a bug report (`DetailInfo.OnRequest`, spec 085).
- A process list's columns (a count, a share, a byte count; spec 092) are
  numbers hayami formats; the name is still the one process-supplied text
  on a line, and no process attribute beyond those of spec 060 is read.
  They pass through `safetext.Printable` with the rest of the line.
- A process's name is the kernel's, cut at fifteen characters, and on Linux
  a name at that length is completed from the command line: the file name of
  its first word, and only when it begins with the kernel's name
  (`core.FullProcName`). The arguments are never taken, including from a
  program that rewrote its command line as one string.
- `tools/screenshot.sh` runs the panel from a throwaway copy of the
  settings, so no path of the user's is shown.
- Tokens are never printed (B3).
- The Development drawer shows repository names without their owner or group,
  which is a user name, and the titles of a person's own pull requests,
  merge requests and issues; the GitLab host is never drawn. A day's page is
  a drill, not a listed detail, so `readings` and `doctor` never carry a
  repository name or a title; the overview's strips are counts (spec 102).
  The overview's Recent and Repositories parts (spec 107) name repositories
  and titles too, and are marked personal: the drawer and `detail` draw them,
  and `readings` and `doctor`, whose output is what gets pasted into a bug
  report, leave them out (`Detail.Listed`).
  A change's page (spec 111) draws a change's description, its commits'
  titles and its files' paths; it is a drill, never listed, so `readings`
  and `doctor` never print it, and its ID is a hash, not a repository's
  name.
  A repository named for its owner (a profile, a Pages site) is shown as
  "profile" or "pages". `tools/screenshot.sh` leaves the GitLab host and
  the keys out of its copy of the settings.
- What the pane, `doctor` and `detail` write has its control characters
  taken out, in the one place every section passes on its way out, before
  the pane adds colours of its own (`safetext.Printable`;
  `view.Painter.paint`, `view.Detail.Text`, `line` in
  `internal/cli/doctor.go`; spec 076).
- An error's text in `doctor` and the readings JSON writes the user's home
  as `~`, matched only as a whole path (`safetext.WithoutHome`; spec 076).

**Accepted.** The panel shows what it reads, to whoever sees the screen.
Peer host names come from reverse DNS and are names on the network the
desk is on.

**Accepted.** JSON output passes C1 characters as UTF-8, as
`encoding/json` does: JSON is for programs.

- The bidirectional format characters (embeddings, overrides, isolates,
  marks) are taken out with the control characters (`unsafe`,
  `internal/safetext/safetext.go`; #361): a title someone else wrote could
  otherwise reorder its line in a terminal that does bidi.

**The service (spec 113).** The readings and every detail, the on-request
ones included (a VPN's addresses, spec 085 R9; the Development drawer's
activity, spec 107), are served whole to any program the account runs:
`hayami-tui detail` gives the same account the same facts today, cut; the
service gives them continuously, whole, and needs no terminal. A peer's host
name is served whole where the shells shorten it. No other account reaches
them: the socket is `0600` in a `0700` directory and a connection whose peer
is another account is closed without a word. On Windows the pipe's access
list grants the account alone, it is made as the pipe's first instance so a
name taken first is a refusal to start, it takes no client from another
machine, and the reference client asks which process serves a pipe and that
process's account before it writes, opening it anonymously, so a pipe someone
else made under the name is refused (`Dial`, `internal/api/client`;
`TestAPipeOfAnotherAccountIsRefused`, run on the Windows VM with SYSTEM as
the other account). A browser reaches nothing: a request carrying `Origin` is refused, on the
socket and on the port. Every string is
cleaned of control and bidirectional characters (`internal/api/text.go`), and
one past 4 KiB is cut and the response marked `truncated`, so a hostile
device name cannot make a response unbounded. Everything `hayami-tui api`
prints, and its errors, which can carry a key the socket's peer chose, is
cleaned again before it reaches the terminal, whoever answered (`run` and
`cleanLines`, `internal/cli/api.go`; `TestTheAPICommandsPrintOnlyPrintableText`).

**The service's TCP port (spec 115).** Where it is set up, on by default, the
same readings are served on `127.0.0.1:<port>`, which every account and every
local process can reach, and which a program of another account can take
before the service does (before sign-in, or after the last sign-out). So the
port serves the WebSocket alone, and nothing is sent on it before a client
has proved, over the service's nonce, that it holds the token (B3); a wrong
or late answer is closed with 4401 and told nothing
(`TestAClientThatCannotProveItIsClosed`, falsified). Any other path is 404. A
request whose `Host` is not the port's own name is 403, which a page that
rebinds a name of its own to 127.0.0.1 cannot get past (`TCPHandler`,
`internal/api/tcp.go`; `TestTheWebSocketWantsItsOwnNameAndNoBrowser`), and a
browser's upgrade is refused for its `Origin`. The port is on 127.0.0.1 and
the key's port alone: one made on any other address, or handed over by
systemd or launchd on another address or port, is closed (`loopbackOnly`;
`TestTheServiceListensOnItsKeysPortOnLoopbackAlone`, falsified by listening
on every address). A WebSocket client that sends nothing for 90 s is closed, so a connection
held open by a client that is gone, or a program idling on a place, keeps no
stream's place or lease for ever (spec 118). It has its own limit of 16
connections and closes what it
refuses, so connections to it from another account never take the socket's
places (`TestThePortsConnectionsDoNotTakeTheSockets`, falsified); its
WebSockets count against the streams. On Windows it is bound with
`SO_EXCLUSIVEADDRUSE`.

**Not yet known.** The rest of `doctor` and the JSON outputs has not been
audited for identifiers other than the home path.

## B7 Supply chain and releases

**Assets.** The binaries and installers people run with administrator or
root rights. The two signed PawnIO modules hayami-tui carries for the
sensor helper (spec 103), which run in PawnIO's kernel driver.

**Attackers.** A compromised Go module, GitHub Action or maintainer
account.

**Defences.**

- `make vuln` (govulncheck) before every tagged release. It scans twice while
  Fyne and GLFW are replaced by forks: govulncheck asks about a replaced module
  by the fork's path and their advisories are under their own, so the second scan
  drops both `replace` lines (specs 084 and 121). That reads upstream's source at
  the forks' bases, not the forks' own commits. Both scans read the working tree,
  staged or not (#432). govulncheck reads Go: GLFW's C library, upstream's or the
  fork's, is seen by neither scan.
- The PawnIO modules are PawnIO.Modules 0.2.12's, committed unchanged with
  their licence, and pinned by SHA-256 (`TestTheModulesAreTheReleasesOwn` in
  `internal/sensorhelper/modules`). A change to either is a change of what
  runs in the kernel, made on purpose. PawnIO checks their signature before
  it loads them.
- SHA256SUMS on every release.
- Build provenance on every file a release publishes
  (`actions/attest-build-provenance`, spec 075). The README's `gh attestation
  verify` names the repository, `build.yml` and the tag, so it says this
  repository's release workflow built the file from that tag. It does not
  check the file's name: a genuine file of another version under an
  installer's name fails only on the tag.
- Every Action is pinned by full commit SHA, or digest for `docker://`, and
  `tests/structure/actions_pinned_test.go` parses the workflows and fails one
  that is not, in the required tests. Dependabot proposes the next commit, and
  the Go modules, weekly, a week after a version appears. The linter's
  checksums file is pinned in the `Makefile`.
- Each job declares its own `permissions` and the workflows' default is
  none. Only the release job writes contents, and only it may mint an
  OIDC token and write attestations; Scorecard writes security events.
- What a release publishes is built apart from what publishes it (spec
  079). `build-linux` and `build-windows` run no tests, read no cache, keep
  no token and can write nothing. The `release` job runs no code from the
  repository or its modules. `tests/structure/release_workflow_test.go`
  holds the workflow to this.
- A release without a suffix must be a commit on `main`; the `release` job
  checks. This catches a tag pushed from the wrong place, not a stolen token
  (see "Not yet known").
- gitleaks scans every PR's commits and `main`; its allow-list
  (`.gitleaks.toml`) is by pattern and path, never by turning a rule off.
- The committed BPF object is tied to its source by
  `TestTheObjectWasBuiltFromThisSource` (`internal/netcount/netcount_test.go`);
  the PR template asks about a changed object, and CI warns on a PR that
  changes the object without its source.
- `tools/bpf.sh check`, a CI job on every PR and on `main`, rebuilds the BPF
  object from its source and fails if it differs by a byte (spec 081). It builds
  in a Go image pinned by digest; LLVM and libbpf are pinned by hash, `bpf2go` by
  version, and `vmlinux.h` is committed.
- `make check-no-binaries` fails on any tracked compiled file, by type and by
  name (`.o`, `.a`, `.so`, `.syso`), with `netcount_bpfel.o` the one exception.
- OpenSSF Scorecard runs weekly and on `main`, and publishes its result.
- Repository settings: `sha_pinning_required` makes GitHub refuse an Action not
  pinned by SHA; immutable releases are on; a ruleset stops a `v*` tag moving or
  being deleted, with no bypass, and another lets only an administrator create
  one; the secrets and BPF checks are required on `main`; Dependabot alerts and
  security updates are on (specs 079, 080).

- Spec 102 added `github.com/google/go-github/v93` and
  `gitlab.com/gitlab-org/api/client-go`, which bring
  `github.com/google/go-querystring`, `github.com/hashicorp/go-cleanhttp`,
  `github.com/hashicorp/go-retryablehttp`, `golang.org/x/oauth2` and
  `golang.org/x/time`. They are in both binaries, including the
  privileged helper's copy of `hayami-tui`, as every module is; `make vuln`
  covers them, and no advisory was open against them when they were added.

**Not yet known.** The BPF comparison is about the object, not the process that
loads it: Go code in the helper can replace the bytes before loading them, and any
module linked into it runs with its capabilities. A payload for that need not look
like a binary: an XOR'd or base64 file passes `check-no-binaries`, and a recipe in
the `Makefile` can add `-overlay`. A PR can change the script, the job, the tests or
`generate.go` along with the object, so a change to `.github/`, `tools/`, the
`Makefile`, `generate.go` or those tests in such a PR is the thing to look for; there
is one maintainer and no second pair of eyes to require. A `vmlinux.h` can only hold
types, but its values are not checked: `IPPROTO_TCP = 200` builds and passes, and
gives wrong counts. A diff there from a kernel bump is the place to hide that.
Some inputs sit unpinned behind pinned Actions: Scorecard's container is a
mutable tag, the test jobs' `setup-go` reads its manifest from a branch, and
`gitleaks-action` downloads its binary with no checksum check found. Those run
apart from the release. The build jobs take Go from go.dev with no checksum,
because a hash in the repository would give up the newest patch on each run, so
a tampered Go download would be built with and signed. A pin's commit is not
checked to belong to the repository it names: a fork's commit resolves through
the parent's name, so a reviewer reading a changed pin is the check.
The PawnIO modules' pin is one test in the same repository: a PR can change
`internal/sensorhelper/modules/*.bin` and `modules_test.go` together, and no
job compares them with PawnIO.Modules' release. PawnIO's signature check
limits a swap to modules its author signed, older faulty ones included. Such
a PR is the thing to look for.
**Accepted.** The panel builds Fyne from a fork, `github.com/ushineko/fyne`,
through one `replace` to a tag (specs 084 and 119). `go.sum` and the checksum database
hold that tag's contents, so moving the tag fails the build, and new code needs
a new tag and a reviewed change to `go.mod`. The fork reaches more than the
panel: `hayami-tui` links its packages through `fynedesygn/theme`, so their
`init` runs in `sudo hayami-tui network-helper install` and in the helpers,
the sensor helper as LocalSystem (spec 103), as upstream Fyne's did. The fork is a further repository to protect: it has no
ruleset and no immutable releases, like fynedesygn and sanshoku, which the same
account publishes. Its base is an untagged `develop` commit, 622 past v2.8.2
and not reviewed here, and moving it by hand skips Dependabot's week. Nothing
proposes the fork's updates, since Dependabot does not follow a `replace`, so an
upstream fix reaches hayami when someone moves the fork. The `replace` goes at
the first tagged Fyne release that carries its fixes.

GLFW is a second fork, `github.com/ushineko/glfw`, taken the same way (spec 121)
and held the same way by `go.sum` and the checksum database. It is C, compiled
into the desktop panel, which runs as the person. Nothing of it is linked into
`hayami-tui`, so none runs in a helper or as root. It is upstream's version that
Fyne requires with one change, in the Wayland window code, and the code
`wayland-scanner` generates for one protocol. An advisory against GLFW's C code
has to be read by a person, as before the fork. It has no ruleset either, and
Dependabot does not follow it.

**Not yet known.** Builds are not reproducible, so provenance says which
workflow built a file, not that the same source always builds the same
file. Provenance proves where a file came from, not that its code is sound.
The attestation names the `release` job, which signs what the build jobs
hand it: a module linked into the panel still ships its code, and is signed
with it. The release takes each artifact by the ID its job reported, so
another job cannot swap one; a build job can still tamper with its own.
A maintainer account that can push a tag can still publish a release: no
rule limits which commit a tag names, and the tag's own workflow runs, so a
tag on a commit from before spec 079 runs the workflow as it was then, without
these separations, and signs as the same `build.yml`. An admin's token can also
put a commit directly on `main`, since `enforce_admins` is off (it has to be:
one maintainer cannot review their own PR). A tag with a suffix skips the `main`
check and can be promoted afterwards with `gh release edit`; its file names and
tag keep the suffix. Immutable releases cover only releases published since they
were turned on, on 2026-11-01: that token can still replace the files of an
earlier one. The tag rulesets stop a mistake or a lesser token, not this account:
it is the administrator who may create a tag and may edit a ruleset or turn a
setting off. Whether a token without the `workflow` scope can push a new commit
on an old base was not tested.

**The service's contract checker (spec 113).** A test dependency,
`github.com/santhosh-tekuri/jsonschema/v6` v6.0.3 (Apache-2.0), checks every
response a test gets against `api/openapi.yaml`. It is linked into no
binary: `go.mod` lists it, and only `internal/api`'s tests import it. The
OpenAPI Initiative's schema for a 3.1 document is vendored as a test fixture
(`internal/api/testdata/openapi`, Apache-2.0, its source and SHA-256 beside
it) to check the contract is one. The reference client that ships in
`hayami-tui` checks responses with the standard library and the contract
types' tags, so the checker stays out of the binary.

**The service's pipe on Windows (spec 113).** `github.com/Microsoft/go-winio`
v0.6.4 (MIT), Microsoft's, makes the service's pipe with its access list
(`winio.ListenPipe`). It ships, in `hayami-tui.exe` on Windows only, chosen by
the operator on 2026-11-24 over a listener written on `x/sys`. The reference
client does not import it: its dial is on `x/sys` alone, as any client's can be.

---

## Keeping it true

### The gate

A spec that touches a boundary above carries a section "Threat model
delta": which boundary, what changed for the attacker, and the section of
this document updated in the same PR. "No boundary touched" is an answer
and is given. The PR template asks it.

### Adversarial review

For a PR that touches B1, B2, B3 or B7:

1. **A reviewer is given the changed code and the boundary's attacker** from
   this document, and not the author's reasoning, the spec's Risks section
   or this document's Defences. The review is not to be anchored on what
   the author believes is defended.
2. **The reviewer is asked for exploit paths**: preconditions, steps and
   what the attacker gains, each step with the line of code it depends on.
   A worry without a path is not a finding. The reviewer also lists what
   was tried and found not to work.
3. **A second, separate pass tries to refute each path** against the code.
   A path that survives is a finding; one refuted is added to "Checked"
   below with what stops it, so the next review does not try it again.
4. **A finding is filed, labelled `security`.** One an attacker can use
   across a boundary (another account, an elevation, a privilege the
   helper holds) is a private advisory until the release that fixes it;
   the rest are public issues. Once fixed, each gets a regression test
   that fails when the fix is broken.

This runs alongside Ralph's per-change security pass, which stays.

### Red-team exercises

Each release cycle that ships a change to B1, B2 or B7, and at least once a
quarter otherwise: one boundary, a fresh checkout, a virtual machine, and
the goal of a working proof of concept.

| Date | Boundary | Tried | Found |
|---|---|---|---|
| 2026-10-31 | B1, B2, B3 | The first assessment (spec 073 R7): one reviewer per boundary given the code and the attacker, then a separate refutation pass for each. Read-only, no proof of concept on a machine. | Two private advisories (Windows), the B1 one fixed in 0.11.11 (GHSA-94c3-mf55-vv8v) and the B2 one in 0.11.12 (GHSA-32hh-7v39-jrjg); #244–#250. The Linux helper and install paths held. |
| 2026-10-31 | B1 | Tests on Windows 11 (build 26200) of the fix for GHSA-94c3-mf55-vv8v: a squatted pipe, and a server impersonating the panel. | The assessment's impersonation claim did not hold: Windows lets a pipe server impersonate only after reading from the pipe, and the panel never writes. Recorded under "Checked". |
| 2026-11-01 | B3, B6 | Review of specs 076 and 077 (one reviewer, findings checked against the code). | Poll errors bypassing the home redaction; substring matches in it; the shared cache bypassing the Retry-After cap; a failed re-read losing refreshed tokens; and, from its question about redirects, the token endpoint having moved (#256). All fixed before 0.11.13. |
| 2026-11-01 | B2 | Review of spec 078, the Linux installer's polkit route (one reviewer). | No path to root beyond what `sudo` on the same file gave. The uninstaller elevating the user's `hayami-tui` instead of the helper's own copy, and `pkexec` taken from the PATH as found; both fixed before 0.11.13. Installing 0.11.13 then found #259. |
| 2026-11-01 | B7 | The adversarial review of #264 (spec 075): one reviewer given the code and the attackers, then a separate refutation pass. Read-only on GitHub; experiments on a desk and against published releases. | Nothing refuted outright. #268–#272, and the tag limit under B7's "Not yet known". Two private advisories, both fixed in 0.11.14: GHSA-g9rj-2f3c-8cv4 (the Go cache) and GHSA-j38w-g54m-r8mh (the release build's rights). |
| 2026-11-01 | B7 | The adversarial review of specs 079 and 080 before they were pushed: one reviewer, then a refutation pass. Read-only; local experiments. | A tag named `origin/main` passing the `main` check; artifacts taken by name; a re-run able to publish a partial draft; gaps in both structure tests and the binary check. All fixed before merge. Limits recorded under B7's "Not yet known". |
| 2026-11-03 | B7 | The adversarial review of spec 084 (the Fyne fork, #293): one reviewer given the change and the attackers, then a separate refutation pass. Read-only. | No way found to change what builds without a reviewed `go.mod` change. `make vuln` went blind to Fyne under the `replace`: fixed before merge with a second scan. The fork reaching the privileged paths and skipping the cooldown held, both accepted in the section above. |
| 2026-11-14 | B3 | The adversarial review of spec 089 (a dead login, #325): one reviewer given the code and the attackers, then a separate refutation pass. Read-only. | Five paths, none across a boundary. Fixed before merge: a future `fetched_at` clearing the remembered failure; a 403 remembered as a refusal; a token Claude Code spent meanwhile read as a dead login; an error code carrying a sentence. Accepted: a cache writer hiding the line, as it could already hide every figure. |
| 2026-11-03 | B3 | The adversarial review of spec 083 (the plan read from the usage reading, #288): one reviewer given the code and the attackers, then a separate refutation pass. Read-only. | No exploit path: a label and a badge are all it gives a writer of the cache, who already sets every number beside them. A caption collision with a cache-only account fixed before merge; the drawer asking for a stale caption filed as #289. |
| 2026-11-19 | B3, B4, B6, B7 | The adversarial review of spec 102 (the forges, #360): one reviewer given the change and the attackers, then a separate refutation pass. Read-only; overlay tests on a desk. | Nothing refuted. Fixed before merge: titles reaching the terminal drawer with escapes (parts were not cleaned); the secrets file's GitLab key lent to whichever host was found, and a host saved half typed; GitHub failures naming a proxy's host; a host able to fill memory; the host in screenshots; repositories named for their owner. #361 (bidi characters, older than the change) filed and fixed in the same PR. |
| 2026-11-22 | B3, B4, B5, B6 | The adversarial review of spec 111 (change pages, #390): one reviewer given the change and three attackers (a hostile GitLab host, a public repository's contributors, a crafted detail ID), then a refutation pass against the code. | Fixed before merge: a host answering longer lists than asked, or a huge title or label list, building a widget a line in the drawer (pages kept to 100 commits and files, 20 labels, 64 KiB of description, six lines of title; the view built once a reading); a day of pushes asking once a push (once a head, ten at most); a short hash cut inside a character. Refuted as a fix: salting the page key, which `hayami-tui detail <id>` needs stable across processes; the comment that claimed it hid names now says it only keeps them out of plain sight. Checked: no key sent off its forge, no path or query injection, no uncleaned text, no panic, `-race` clean. |
| 2026-11-20 | B1, B2, B7 | The adversarial review of spec 103 (the sensor helper, #365): one reviewer given the change and the attackers, then a separate refutation pass. Read-only. A separate review of PawnIO itself (published issues, signing, the site). | No path to LocalSystem or the kernel; no regression in the network helper. Fixed before merge: a held PCI mutex stopping the helper (now a missed reading); PawnIO's library able to load its own imports from the machine's PATH (now System32 only); the server's wake-up open allowing impersonation (now anonymous). Accepted above: the mutex convention, the whole program as LocalSystem, the modules' pin being one test. |
| 2026-11-25 | B3, B4, B6, B7 | The adversarial review of spec 113's service, its first part (the contract, the server, `serve` on Linux, #396): one reviewer given the change and six attackers (another account, a same-account program after a credential, a browser, a hostile string's author, a client exhausting the service, someone racing the socket's directory), then each finding held against a test written to show it. Read-only. | Nothing crossed an account boundary. Fixed before merge, each pinned by a test (`internal/api/review_test.go`, `listen_linux_test.go`): made-up drill IDs each starting a poller and never let go (now 32 at once a section, 16 a stream, and let go when unread); the write deadline shorter than a first read's wait; `--listen` following a link to chmod its target; a NaN answered as an empty 200; an error's text not cleaned. Filed: #401, a usage reading's decimal places unbounded (older than the change). |
| 2026-11-25 | B2, B4, B6, B7 | The adversarial review of spec 113's service on macOS (the socket, `LOCAL_PEERCRED`, launchd's socket taken over through a libSystem trampoline, the agent and its plist writer, `api-service` on macOS, the Fyne fork's bump; 5a): one reviewer given the change and the attackers (another account, a same-account program, someone planting in `$TMPDIR` or `~/Library/LaunchAgents`, a hostile program path, the supply chain), finding and refuting in one pass. Read-only. | Nothing crossed an account boundary. Fixed before merge, each pinned by a test: the agent would run its program from a place another account could write, with nobody watching, and this document said otherwise (now refused, `TestAProgramOthersCanChangeIsRefused`, falsified); the socket's directory was not checked for its owner, as `Listen` checks it (now it is). Checked: below. |
| 2026-11-25 | B1, B2, B6, B7 | The adversarial review of spec 113's service on Windows (the pipe, `serve` under the service manager, the client's dial, the per-user template and its copy in Program Files, `api-service`, the installer page and scripts, go-winio; phase 4): one reviewer given the change and the attackers (another account, a same-account program without administrator rights, a pipe squatter, someone writing the install directory during the elevated step, the upgrade and uninstall paths, the supply chain), finding and refuting in one pass, then its one open question tested on the Windows VM. Read-only. | Nothing crossed an account boundary. The open question, whether an administrator's instance runs with the full token, was tested: it runs with the limited one, Medium integrity, as its desktop does. Fixed before merge, each pinned by a test: `api status` read a pipe someone else made as the service running (now it dials with the owner check); an update that failed after stopping the instances left the account without its service until the next sign-in (now they start again on the copy there; `TestAFailedUpdateLeavesTheServiceRunning`, falsified). Accepted: another account taking the pipe's name first keeps the service down (above). Checked: below. |
| 2026-11-25 | B2, B4, B6 | The adversarial review of spec 113's units and installer page (`internal/api/unit`, the Service page, `install.sh` and `uninstall.sh`; 3c): one reviewer given the change and the attackers (another account, a same-account program or a unit planted in `~/.config/systemd/user`, the program's path, the upgrade and uninstall paths, systemd's hand-over), finding and refuting in one pass. Read-only. | Nothing crossed an account boundary. Fixed before merge, each pinned by a test: a removal that found the service hayami's and the socket someone else's still disabled that socket (now each unit is stopped only when it is hayami's); a removal with no manager to ask left `sockets.target.wants`' link to the socket pointing at nothing (now removed where it is a link to hayami's socket). Checked: below. |
| 2026-11-25 | B4, B6, B7 | The adversarial review of spec 113's reference client (`internal/api/client`, `hayami-tui api`, the vendored OpenAPI schema; 3b): one reviewer given the change and the attackers (whatever answers on the socket, a hostile string's author, the supply chain), finding and refuting in one pass. Read-only. | Nothing crossed an account boundary: the only peer is the same account, or a path the person names. Fixed before merge, each pinned by a test: text from the socket reaching the terminal uncleaned through `status`, `load`'s report, `watch --json` and error messages (now cleaned once, for every subcommand); an embedded struct's fields read by the wrong index in `check` (it held only while two structs had as many fields); a response cap of 64 MiB, several times that once decoded (now 16 MiB); no deadline on `get` and `check` (now 1 m and 15 m, `--timeout`); a stream reconnecting without a pause; a negative `--streams` panicking. Checked: below. |
| 2026-11-27 | B3, B6, B7 | The adversarial review of spec 115's TCP port (the key file and its checks, the listener and its activation on each system, the units, `api-service tcp`, the client, the Port page): one reviewer given the change and seven attackers (another account, a browser page, a same-account program without the key, a planted or malformed key, a port squatter, a token leak, Windows' accounts and elevation), then a separate pass that tried to refute each finding, with experiments on the desk. | One finding crossed an account boundary: the client sent its bearer token to whatever held the port, and another account can take a fixed port before the service does. Redesigned before merge: the port serves the WebSocket alone behind a mutual challenge-response, and the token never crosses a connection (`TestTheClientRefusesAnImpostor`). Fixed, each pinned by a test: unauthenticated connections to the port could take the socket's connection places (now the port has its own limit); a replaced token kept working on Windows until sign-in, and on Linux while the service ran (now a changed key ends the old sessions); a handed-over port other than the key's was served; the documented `curl` put the token on a command line; Windows' bind was not exclusive; and the refutation pass found the Linux install restarting the port's socket while the service held it, which failed (now the service is stopped first). |
| 2026-11-03 | B3 | The adversarial review of spec 082 (the remembered plan, #286): one reviewer given the code and the attackers, then a separate refutation pass. Read-only. | Two paths, both refuted: neither gives an attacker anything the files hayami already reads did not. One part held as a bug without an attacker, a profile named like the plan sharing its caption; fixed before merge. |
| 2026-12-01 | B7 | The adversarial review of spec 119 (the Fyne fork on a newer base, #431): one reviewer given the change, the fork's twelve commits and the upstream base's move, and the attackers (someone pushing to the fork or to upstream Fyne, the author of a font or image the panel reads), then a separate refutation pass against the code. Read-only; the scans repeated on the desk. | Nothing crossed a boundary. `make vuln`'s second scan copies the git index, so before a change is staged it scans the base `main` requires, not the new one: reproduced, and filed (#432). A hand-built RGBA image whose pixels are fewer than its bounds reaches the GL upload without a copy, as it already could at its drawn size: out of hayami's reach, which shows no raster image, and noted for the fork. Refuted: the sweep destroying a renderer still drawn (below). |
| 2026-12-01 | B7 | The adversarial review of the fix for #432 (`make vuln`'s second scan): one reviewer given the change, with experiments in a scratch repository, then a refutation pass on the desk. | Nothing crossed a boundary. The first fix, a scratch index built with `git add -A`, kept two faults of #432's kind and added one: a file flagged assume-unchanged was copied at its staged version and the scan passed; one flagged skip-worktree was left out; and every untracked file was written into the repository's objects. Replaced before merge by a copy of the directory that leaves git out, with `GOWORK` off; each case pinned by a probe that fails on #432's behaviour. Refuted: a filter command run by the copy, which needs a git config its writer could use to change the Makefile itself. |
| 2026-12-02 | B5, B7 | The adversarial review of spec 121 (the panel docked to an edge, #436: the GLFW fork, the layer-shell check, the restart, the saved layout, the KWin scripts for an untitled window): one reviewer given the code and five attackers (the forks' and libraries' writers, a same-account program, another account, a hostile compositor, the privileged paths), with a throwaway compositor and a headless KWin, then its one memory-safety finding reproduced apart from it. Read-only. | Nothing crossed a boundary. Fixed before merge: a compositor that closes each layer surface as it is made, as one with no screen left may, ran the fork's handler inside itself until the stack was gone (now the event loop makes the next one, only while there is a screen and at most eight in a row; the same run under ASan and UBSan ends normally). The fix's first form left a frame in between that was never reported done, and the window blank: found on the headless KWin, closed in the GLFW fork and in the Fyne fork. Also fixed, each a fault without an attacker: the Wayland platform asked for after the toolkit had chosen one; the restart keeping it; a failed settings write ending the panel where it should start again; a screen's name or a gap edited by hand stopping the panel or putting it off the screen. Checked: below. |
| 2026-12-29 | B3, B5 | The adversarial review of spec 127 (GitLab with glab signed in through the browser, #490): one reviewer given the change and the attackers, then a refutation pass by the same reviewer against the code and glab's source, with a fake glab. Read-only. | Nothing crossed an account boundary. Fixed before merge, each pinned by a test: two renewals at once able to clear glab's login (now one at a time in a process); a CI job token in the environment sent to a host glab had no login for (now stripped, and its type refused). Accepted: a race with another process's glab, and a renewal stalled past thirty seconds, each ending in signing in again. Checked: below. |
| 2026-12-24 | B3 | The adversarial review of spec 124 (the macOS Keychain before a file beside it, #478): one reviewer given the change and B3's attackers, and asked also for ways to lose a login with no attacker; then a separate pass that tried to refute each path against the code. Read-only. | Nothing crossed a boundary, and none of the three paths was refuted. Fixed before merge: falling back to the file on a locked Keychain refreshed from it, so a process over ssh could be refused for a token Claude Code had spent and have every viewer say "needs a login", or spend one the Keychain still held (now the file is read and never refreshed, `NoRefresh`). Filed: #479, older than the change, a Keychain write-back that fails losing the rotated token. Accepted: above. Checked: below. |

## Checked

Paths that were tried against the code and found not to work, with what
stops each. A review starts by reading these.

### B3, spec 127, 2026-12-29

- The helper answering for another host: its `instance_url` must be https and
  its host equal to the one asked about, so user information or a longer name
  does not pass.
- An argument through the host: it is inside one `https://` value, with no
  shell.
- A repository in the working directory choosing the host: `--repo` comes
  before its remotes, and glab takes no host's keys from a repository's own
  configuration.
- The bearer header through a redirect: `forge.NewClient` follows none.
- hayami ending while glab renews: glab is not ended with it, unless the whole
  process group is killed.

### B3, spec 124, 2026-12-24

- A file planted beside a readable Keychain item: not read, since the item
  comes first.
- The secret leaking through the readability check: it is dropped, and the
  read's error carries the service and the exit status, not `security`'s
  output.
- The read and the write-back using different stores: one `Store` is chosen
  per poll and the refresh writes to the store it read.
- Another account: the login Keychain and the file are this account's, and
  the change opens neither.
- The test hooks for the platform and the Keychain: unexported variables,
  set only by `export_test.go`.
- A hostile token or usage response: handled as before; the change is in
  which store is read.

### B1, 2026-10-31

- Another account connecting to the Linux helper: the socket is the
  installed account's, mode `0600` (`SocketUnit`), and `SO_PEERCRED` admits
  only that account or root even if the mode is loosened (`accept`,
  `peerUID`, `internal/nethelper/server_linux.go`).
- Squatting the Linux socket path: it is in `/run`, which only root writes.
- The hand-run listener's chown race: between listen and chmod the socket
  is root's and `0755`, which nobody else can connect to, and the peer
  check still applies (`listen`, `internal/nethelper/service_linux.go`).
- Spoofed `LISTEN_PID`/`LISTEN_FDS`: the PID must match this process
  (`activated`), sudo resets the environment, and a handed-in listener
  still goes through the peer check.
- Feeding either helper input: the Linux server never reads a connection;
  the Windows pipe is outbound only, refuses remote clients, and gives the
  user read only (`server_windows.go`, `Run` in `service_windows.go`).
- Making the Linux service run attacker code: a fixed root-owned
  `ExecStart`, root-written units, a numeric account (no name lookup), and
  the BPF object embedded in the binary.
- The BPF programs changing packets: every program returns pass or
  `NF_ACCEPT`, reads with `bpf_skb_load_bytes` only, and is attached with
  multi-attach links that do not displace systemd's own filters.
- Starting or stopping the Windows service as the user: start and query
  only (`service_windows.go`).

- Impersonating the panel from the Windows pipe: Windows allows it only
  after the server has read from the pipe, and the panel never writes; it
  also opens anonymously since 0.11.11 (`TestTheServerCannotImpersonateThePanel`,
  with a control client that does give a token).

### B2, 2026-10-31

- The Linux helper's binary or units in a user-writable place: `sysRoot`
  is `/`, and `/usr/lib/hayami` and `/etc/systemd/system` are root's.
- Swapping `~/.local/bin/hayami-tui` after `sudo ... install` on Linux:
  it works, but the person runs sudo on a file they can write, so code as
  that user gains nothing it could not by swapping before.
- Environment influence on the sudo step: `SUDO_UID` is read only as root;
  `systemctl` is found on sudo's `secure_path`.
- The installer's udev write: only when `/etc/udev/rules.d` is already
  writable; `udevadm` runs unprivileged.
- Uninstall deleting more than intended: fixed paths, and the udev rule
  only on a byte-for-byte match (`installer/rule_linux.go`, `uninstall.sh`).
- Reconfiguring the Windows service: the user's access is query, start,
  interrogate and read.
- An unquoted service path, or a DLL planted beside the Go program: paths
  are quoted, and Go loads system DLLs from system32 only.
- Raw block access through the udev rule: `SUBSYSTEM=="usb"` never matches
  a block device.

### B3, 2026-10-31

- A token in error text: errors carry status codes; URLs carry no token.
- Redirecting the API addresses: `UsageURL` and `TokenURL` are constants;
  no environment or setting changes them.
- TLS: the default transport and system roots; no `InsecureSkipVerify`.
- Response size: capped at 1 MiB (`internal/claude/fetch.go`,
  `refresh.go`); Codex lines likewise (`internal/codex/codex.go`).
- File modes: the cache's temporary file is `0600` and renamed into place
  (`internal/usage/entry.go`); the credential file is written `0600` in a
  `0700` directory (`internal/claude/refresh.go`).
- Another account planting files or links: the cache, lock and credential
  directories are all inside the user's home.
- Path traversal through account names: names are sanitised before a path
  is built (`internal/usage/path.go`), and symlinked profile directories
  are skipped (`internal/claude/store.go`).
- A poisoned cache used as a URL or path: the payload is decoded into
  numbers and labels only, and an unreadable cache is no cache.
- Corrupting the credential store with a bad refresh reply: a store that
  does not parse is never written, and an empty token is refused.

### B3, B4, B6, spec 113, 2026-11-25

- **Another account.** The default socket is in `$XDG_RUNTIME_DIR`, made
  `0700` and `0600`; the peer is checked (`SO_PEERCRED`) before a
  connection counts toward the limit, so another account cannot take a
  place. A socket handed over by systemd that is not a Unix socket closes
  every connection.
- **A socket left behind** is removed only once it is looked at without
  following a link and found not answering.
- **A browser** cannot reach a Unix socket, so DNS rebinding does not apply;
  a request with `Origin` is refused, only `GET` is served, and a body is
  refused.
- **Credentials.** A token goes only into an Authorization header; a token
  endpoint's error carries only its status; errors and absences pass
  `WithoutHome`; `TestNothingSecretLeaves` serves every section and detail
  over real sources with a credential file and keys in the environment.
- **Hostile strings.** Every exported string of a response is cleaned,
  through pointers and maps; the contract has no field typed as an interface
  for one to slip past. An event's name is a constant and its data one line
  of JSON, so a string cannot add an event.
- **Forge pages** are read only for items a forge's reading already listed,
  so the service asks a forge nothing more than the panel does.

### B2, B4, B6, B7, spec 113's service on macOS, 2026-11-25

- **Another account and the socket.** The per-user `$TMPDIR` under
  `/var/folders` is the account's, `0700`; the socket is `0600` in a `0700`
  directory; and `LOCAL_PEERCRED` closes a connection from another account
  (`sudo -u nobody` refused on the Mac).
- **Planting in `$TMPDIR/hayami`.** Only the account can write there; a link at
  the directory's place is refused, not followed, and so is one someone else
  owns.
- **A hostile program path in the plist.** Every value is escaped as XML text
  and control characters are refused first; the tags are the writer's own, so
  a path is one `<string>` and cannot add a key (`TestAPathCannotAddAKey`).
- **A file at the plist's path.** `~/Library` is `0700`; without hayami's mark
  a file there is neither replaced nor removed, and a link there is replaced by
  the rename, not written through.
- **The trampoline and `linkname`.** The technique and the `syscall.syscall`
  target `golang.org/x/sys/unix` uses; only libSystem's own
  `launch_activate_socket` and `free` are imported, by absolute path; the
  descriptors past the first are closed and the list freed.
- **The Fyne fork's bump.** `v2.8.3-ushineko.5` differs from `.4` only in the
  build tags of the scroller's two files; go.sum pins it.
- **`getconf` where `TMPDIR` is unset.** An absolute system path with fixed
  arguments; `TMPDIR` is the person's own setting.

### B1, B2, B6, B7, spec 113's service on Windows, 2026-11-25

- **An administrator's instance and its token.** Tested on the Windows VM: the
  instance of an account in Administrators runs with the limited token
  (elevation type limited, integrity Medium, `S-1-16-8192`), as the account's
  `explorer.exe` does, so the usage cache it writes and the `nvidia-smi` it may
  run are the account's own, not an elevated process's.
- **One account's file run as another.** The template's program is a copy in
  Program Files under the known folder, which only an administrator writes; its
  arguments are fixed (`serve`), its path quoted.
- **Reading another account's readings.** The pipe's access list is protected and
  grants the account alone; low-integrity and AppContainer processes are refused;
  a pipe takes no remote client.
- **A squatter receiving or acting with the client's connection.** The client
  opens the pipe anonymously and checks the serving process's account before it
  writes; a process it cannot ask is refused (`TestAPipeOfAnotherAccountIsRefused`,
  with SYSTEM as the squatter, falsified).
- **Swapping `hayami-tui.exe` during the elevated step.** The copy is read from a
  handle held shut against writes and renames (#244); the post-check fails closed.
  A same-account program that swaps the file before the prompt gets an
  administrator only if the person consents, the network helper's accepted case.
- **Removal elevating the user's copy, not the one in Program Files.** A running
  program cannot delete its own file on Windows, so the copy cannot remove itself
  (the network helper's `RemoveFromCopy` is false for the same reason); removal
  needs no new bytes from anyone.
- **Feeding `stopInstances` a service of one's own.** Creating a service needs an
  administrator; interactive users have no start, stop or change rights on the
  template.
- **Program Files' shared `hayami` directory.** Each removal deletes only its own
  files, and the directory only when it is empty.

### B2, B4, B6, spec 113's units and installer page, 2026-11-25

- **Another account and the socket.** `%t` is the account's runtime
  directory, `0700`; the socket is `0600` in a `0700` directory; and the
  socket systemd hands over is wrapped in the same peer check as one the
  service makes (`Activated`, `PeerChecked`, `internal/api/listen_linux.go`),
  so another account's connection is closed unanswered either way.
- **The socket file after an idle exit.** The service does not unlink the
  socket it was handed; systemd keeps listening on it, and removes it when the
  socket unit stops (`RemoveOnStop`).
- **A link at a unit's path.** A unit is written with a rename, which replaces
  a link rather than writing through it; a removal deletes the link, never its
  target.
- **The program's path in `ExecStart`.** A line break, a control character, a
  quote or a backslash is refused and a percent doubled, so the path cannot add
  a line or a specifier to the unit.
- **`--yes` giving back a removed service.** `api` is `once`, and `auto` reads
  the installer's own marker, so after the first decision an upgrade leaves
  the service as it found it (`TestARemovedServiceIsNotGivenBackByUpgrades`).
- **Tests and the real manager.** Every install and removal step, the probe
  and the marker are stand-ins in the installer's tests (`guard_test.go`);
  the unit package's tests fake `systemctl` and the units' directory, and
  `systemd-analyze verify` reads files in a test directory; the scripts' tests
  are dry runs over a configuration directory of their own.

### B4, B6, B7, spec 113's reference client, 2026-11-25

- **Supply chain.** `go.mod` and `go.sum` are unchanged; the client imports
  the standard library, the contract types and `golang.org/x/sys` only, and
  a test reads its imports. The vendored OpenAPI schema is read only by a
  test, matches its recorded SHA-256, and the validator fetches no remote
  reference.
- **Redirects and proxies.** The client's transport dials the socket for
  every request and has no proxy, so no answer sends it anywhere else.
- **A malformed answer.** Duplicate keys resolve the same way in both
  decoding passes; a key differing only in case is refused before
  `encoding/json`'s case-insensitive match; numbers out of range, fractions
  in whole numbers, bad times and dates are refused; nesting is bounded by
  the contract types and by `encoding/json`.
- **A panic in `watch`.** A section or detail event always carries its
  reading; anything else is an error before it is used.

### B3, B6, B7, spec 115's TCP port, 2026-11-27

- Reading the key on Linux and macOS: opened with `O_NOFOLLOW`, then the
  file opened is checked (regular, this account's, no group or other bits),
  so there is no window between the look and the read; a key another account
  planted is refused for its owner.
- Writing the key: a file beside it made `0600` (on Windows given its access
  list before a byte is written), synced, and renamed into place; a key that
  was refused is never reused, its token replaced.
- A hostile key: the address must be `127.0.0.1` and a canonical port, the
  token 32 bytes, the file at most 4 KiB, and no error repeats its content; the
  unit and the plist take the port as a number, so nothing can be written into
  them through it.
- Another account binding the port while the service listens: refused on
  Linux whatever socket options it asks (tried with `SO_REUSEADDR` and
  `SO_REUSEPORT`); on Windows by its enhanced socket security, and by
  `SO_EXCLUSIVEADDRUSE`. Taking the port first remains possible; the
  challenge-response makes it worthless.
- A browser page: DNS rebinding meets the `Host` check, a cross-site request
  carrying a credential needs a preflight, which is `OPTIONS` and refused, a
  WebSocket from a page carries `Origin` and is refused, and nothing on the
  port answers before the challenge is met.
- A relayed challenge: the client's proof binds the service's nonce and its
  own, so a proof taken from one connection opens no other; a program holding
  the port cannot relay to the service, which is not listening there.

### B5, B7, spec 121's docked panel, 2026-12-02

- The GLFW fork's base: upstream's tag `v3.4/glfw/v0.1.0-pre.2` is the same
  commit in the fork, with the fork's commits on top. The layer-shell protocol
  file is wlr-protocols' own, and the code generated from it is byte for byte
  what `wayland-scanner` makes.
- Another version reaching a build: `go.mod` names each commit, `go.sum` holds
  its hash, and the checksum database is on, so a push to a fork or a moved tag
  changes nothing without a `go.mod` change.
- The GLFW fork in `hayami-tui`: no GLFW package is linked into it on Linux or
  Windows, so none runs as root or in a helper.
- JavaScript carried into KWin by the program's file name or a bus name: both
  are quoted into the script, and what Go's quoting and JavaScript's differ on
  gives a wrong string and nothing more.
- A window of the same class with no title: it can skew the room the panel is
  told of, and so its drawers' sizes. Docked, no script moves a window.
- The restart running another program: it runs `os.Executable()`, not a name
  looked up, and who can replace that file could already run code as the person.
- A hostile compositor: the Go reader of the registry bounds each message and
  checks each length before it slices, within half a second in all; the fork
  bounds the output's name and holds sizes to at least one.

### B7, spec 119's Fyne fork move, 2026-12-01

- New code at start: the fork's twelve commits and the upstream base's 143
  add no `init`, process, network or file write; the package variables they
  add start empty, so nothing new runs in `hayami-tui`'s privileged paths.
- The tag: `v2.9.0-ushineko.5` resolves to the same commit locally and on
  GitHub, its hash matches `go.sum`, the checksum database is on, and the
  `replace` names one version, so another tag or a Fyne release needs a
  `go.mod` change.
- Hostile fonts: fallback fonts are now parsed when a rune needs them, from
  the same resources as before, so text an attacker writes only brings forward
  a parse the panel already made at start.
- The sweep destroying a renderer still drawn: an object is registered on a
  canvas only by the walk that follows each renderer's `Objects()`, the same
  walk the sweep makes, so what it drops is no longer drawn. A renderer kept
  past `Destroy` was already possible at the minute's expiry.
- The move to `v2.9.0-ushineko.6`: one commit past `.5`, a check that an RGBA
  image's pixel slice covers its size before GL reads it, and a test. It adds
  no `init`, process, network or file write. The tag resolves to the same
  commit locally and on GitHub, and its hash matches `go.sum`.
- The dependency moves: hayami already requires newer `golang.org/x` modules
  than the fork, so the fork's changes there do not change its build.

### B7, `make vuln`'s second scan (#432), 2026-12-01

- The real index and HEAD: the copy reads the directory and writes only the
  temporary one, so a held `index.lock` or a merge in progress does not change
  what it copies; a file with conflict markers fails to parse, loudly.
- What the copy leaves out: directories whose names start with a dot, which
  Go's `./...` skips in both scans, and the build's `dist/`, `hayami` and
  `hayami-tui`, which hold no Go source. Ignored files elsewhere are copied, as
  the first scan reads them.
- A `go.work` above the temporary directory: `GOWORK=off` for every step of
  the second scan, so no workspace can put the `replace` back.
- Links: none tracked; `cp -R` copies a link as a link, and `./...` does not
  follow a linked directory.

### B3, spec 102, 2026-11-19

- A token through a redirect: `forge.NewClient` returns the last response
  rather than following; go-github attaches its token only to its own API
  origins; client-go's retryablehttp uses hayami's client, so the redirect
  rule holds there too.
- client-go retrying or logging a request: `WithoutRetries`, and its logger
  is nil, so no URL or host is written anywhere.
- Plain HTTP: the transport refuses any scheme but https, and a host typed
  with `http://` has it taken off.
- A token in a URL or an error: both clients send it in a header; `gh` and
  `glab` failures keep only their exit status.
- The secrets file's other secrets: only three names are kept, a line too
  long ends the read, and nothing of the file is echoed.
- An argument injected into `gh` or `glab`: fixed arguments, no shell; a
  host from glab's config is taken by `--host` as its value.
- Escapes through `detail` or JSON: `Text()` cleans each part, JSON escapes
  control characters. The strip's labels and the heading's state are the
  program's own words.
- A malformed answer crashing the panel: pointers are checked, and every
  answer is read to a bound.

### B7, 2026-11-01

- Secrets or write access from a fork or Dependabot PR: `pull_request` only
  with a read-only token; neither workflow uses `pull_request_target` or
  `workflow_run`.
- A PR's artifact reaching the release: `download-artifact` has no `run-id`,
  so it reads the same run only.
- Script injection through a tag or PR value: values reach the shell through
  `env` or `with:`, never expanded inside `run:`.
- `workflow_dispatch` on a branch reaching the release job: its condition
  needs `refs/tags/v`.
- A pin's comment lying about its version: all nine matched their claimed
  tag at this review.
- Swapping a module on the proxy: `go.sum` and the checksum database, with
  no `go.work` or proxy override. At this review there was no `replace`
  either; spec 084 added one, to a tagged module, which `go.sum` and the
  checksum database hold the same way.
- A file changed after attestation: `gh attestation verify` exits 1.
- The gitleaks allow-list's `invented[-_a-z]*` hiding a real leak: gitleaks
  tests it against the secret found, not the line, so a random token
  containing it is negligible.
- The Windows upload placing Linux filenames over release files: its
  patterns match only `*.exe`; it would take a forged artifact.
- `run` steps in test jobs using the runtime token: it is not in their
  environment (runner `ScriptHandler.cs`); reaching it would mean scraping
  runner memory, which was not tried.
- An unreferenced `.syso` running in `hayami-tui`: built without cgo, the
  internal linker drops it (#271 has the desktop panel's case).
- Renaming the BPF object and replacing its content entirely: git reports a
  delete and an add, so the warning fires (#271 has the forms that do not).

- Saving tampered state to the Linux Go cache from `go test -race` or lint: the
  Fuzz job reserves the key first, while it finishes first. Release builds read
  no cache since 0.11.14 either way.
- A PR run poisoning `main` or a release through the cache: PR caches are scoped
  to `refs/pull/N/merge`.
- One tag's cache reaching another tag's release: GitHub's scope rules forbid it.
- Fork-forced eviction planting anything: it only forces a miss, and the re-save
  comes from whatever code runs next.

### B7, specs 079 and 080, 2026-11-01

- A branch named `origin/main` shadowing the `main` check: it lands at
  `refs/remotes/origin/origin/main`. A tag does shadow it, so the ref is spelled
  out.
- A test job pre-creating an artifact's name: the builder's upload fails, which
  is a denial of service and no more.
- `permissions: write-all` or `read-all` hiding from the release test: a decode
  error, and the test fails.
- The committed BPF object differing from its source: rebuilt byte-identical.
- Notes dropped by `--notes-file` with `--generate-notes`: GitHub's API puts the
  body before the generated notes.
- `file` missing on the runner: it is in the image's toolset, and the check now
  fails without it.

### B7, spec 081, 2026-11-02

- A tag changing only the BPF object: the release jobs need `bpf-rebuilt`, in the
  tag's own workflow.
- A `//go:generate` in another file, `//go:build ignore` on `generate.go`, `GOFLAGS`
  in the `Makefile`, or a no-op compiler: none passes the comparison.
- `.gitattributes` `text`, `eol` or `ident` on the object: each fails the comparison
  or the status check.
- A shadow `bpf/bpf/` header: `TestVmlinuxHoldsOnlyTypes` holds the directory.
- `BPF_TOOLS` in CI: nothing sets it; on a desk, what is in it is not checked again.
- The container's writable mount: no token, no socket, and no later step in the job.
- The image's multi-architecture digest: an index pins its children.

### B7, spec 084, 2026-11-03

- Moving the fork's tag, or a proxy serving other contents: the tag's hash is in
  `go.sum` and the checksum database, and `go mod verify` passes.
- A CI or Makefile override: no `GOFLAGS`, `GOPROXY` or `GONOSUM*` in either.
- The base not being upstream's: `b655332` is on Fyne's `develop`.
- The fork's four commits doing something else: no network, exec or file writes;
  the only new `unsafe` is `idOf`, for weak keys.

### B2 and B5, spec 085, 2026-11-05

Reviewed with the code and the attackers and not the author's reasoning; each path below
was then checked by a separate pass. Three survived and were fixed before any release
carried them: a failed bounce left traffic outside the tunnel with nothing said
(`TestAFailedRedialBacksOffAndIsVisible`, `TestEachOutageIsSaidOnce`), another account's
same-named VPN read as this person's tunnel
(`TestAnotherAccountsVPNOfTheSameNameIsNotThisPersonsTunnel`; the refusal is by
NetworkManager's documented rule and was not seen from a second real account), and a VPN's
name reached a notification as markup (`TestAVPNsNameCannotBeMarkupInANotification`).
Others were filed: #305 (on the network path), #306 (a hold outlasting a panel) and #307
(a FIFO at a path, same account only).

- Persisting a program another account can replace: the unit names the binary the person
  just ran, and another account's write to that was already a compromise. The exposure is
  that of any autostart entry.
- Adding a line to the unit through the program's path: `execArgument` refuses control
  characters, quotes and backslashes, and escapes a percent.
- A link at the unit's path, on install and on removal: a rename replaces it, `rm -f` removes
  the link, and a planted unit fails the mark.
- Another account reading or locking the state file or locks: `0700` directories and `0600`
  files. A custom `XDG_STATE_HOME` in a shared directory reopens this, and is the person's.
- Another account adding a system-wide profile of the same name for a connect to find: that
  takes an administrator under the default polkit rules.
- A private duplicate chosen by a connect: it is not listed to this account (`eachVPN`).
- Forging a ping or a DNS answer to pass a check: it only keeps a dead tunnel quiet. The
  reply needs the kernel's echo ID and the source address.
- A name in a path or a `systemctl` argument: names are map keys, and those arguments are
  constants.
- A PID or name race: the helper acts on no PID and re-reads bus paths per action.

### B3, spec 089, 2026-11-14

- A future `fetched_at` written into the cache clearing the remembered
  failure on every poll: a reading after `now` is not taken as newer
  (`settle`, `internal/panel/usage.go`).
- A spurious 403 or 401 giving up on a working refresh token for the life of
  the process: a 403 is not remembered; a 401 or `invalid_grant` needs the
  fixed HTTPS token endpoint to say so, and a new refresh token in the store
  is always asked about (`refusal`, `internal/claude/refresh.go`).
- A sentence or a link in a refusal's error code: only `[a-z_]`, 64 at most
  (`printable`).
- `refusal` adopting the store's tokens: they are the store's own, read as
  every fetch reads them, sent only to the fixed usage endpoint, and nothing
  is written.
- The refused set growing: 32 bytes per refused token, one round trip each.
- A cache writer hiding or forcing "needs a login": accepted. It already sets
  every figure and the gate; `login_refused_at` is a time and nothing else,
  and forcing it shows a line telling the person to sign in.

### B3, spec 083, 2026-11-03

- A label selecting a token, store or cache file for writing: fetching is keyed
  on the account's name (`refresh`, `loadClaude`, `internal/panel/usage.go`).
  A caption does choose which cache file the drawer reads, read-only and with
  no token, and a writer of those files already controls them.
- A forged reading or a hostile API response naming the plan: it flips a label
  and a badge between max and ultra, and sets every number beside them already.
- A hostile payload: a wrong type or malformed JSON reads as no sign of a plan
  (`ClaudeWeekOnly`, `internal/usage/payload.go`), and `encoding/json` reports
  excess depth as an error.
- A huge file or a FIFO at the cache path: `usage.Read` is unbounded, and
  `gather` already read the same file; this adds reads, not an exposure.
- A store's name reaching a path: `sanitise` removes separators and dots
  (`internal/usage/path.go`).
- A token reaching the label: `ObservedPlan` is only ever "ultra", and nothing
  new logs, prints or marshals the credentials.

### B3, spec 082, 2026-11-03

Spec 083 removed `claude-plans.json`; these stand as what was checked of it.

- A token in `claude-plans.json`: it holds a store's plan, subscription type
  and tier (`seenPlan`, `internal/panel/plans.go`); the credential store is
  never written from it.
- A planted plan choosing a token, a store or a cache file: all are keyed by
  the store's name, which the plan does not change. It changes a label and a
  badge, as `planDisplayName` in `~/.claude.json` already could, and passing
  the check needs the store's tier, read from the file that holds the tokens.
- A FIFO or `/dev/zero` at the path: the same poll already reads the
  credential stores, `~/.claude.json` and the usage cache unbounded; any of
  them stalls it first.
- A link at the path redirecting the write: `WriteAtomic` renames a new file
  over it (`internal/readings/readings.go`).
- Another account: the file is created `0600` inside the user's cache
  directory.
