# 128 — a VPN that something else reconnects

**Issue**: #493

## Status: COMPLETE

## Executive Summary

A VPN can be marked as reconnected by something else, such as a system service. hayami
then closes one that fails its check, twice at most until a check passes, and never starts
one, from the helper or the drawer. A reviewer should look first at `away`,
`failedElsewhere` and `CloseDone` in `internal/keepalive/engine.go`, then at
`CloseForReturn` in `internal/core/vpn.go`.

## Context

Spec 085 R25 has the keepalive helper only notify on an OpenVPN3 tunnel, because
every OpenVPN3 connection then in use needed a person at a sign-in page. That is not
true of every profile. One that signs in with a certificate can be run by a system
service, such as the `openvpn3-session@` unit the openvpn3 package ships, which starts
a new session whenever the old one ends.

For such a VPN, hayami is wrong in three ways:

- **A tunnel that is up and not working stays that way.** The service acts when the
  session ends, and may not see a session that is connected with nothing answering
  behind it. hayami's check sees that and only notifies.
- **The notifications are wrong.** "It needs you to reconnect it" is said of a tunnel
  its service brings back by itself.
- **The drawer's presses work against the service.** Connect and Bounce close the
  service's session and start one of hayami's own, which the service then competes
  with. Disconnect is undone by the service.

hayami cannot tell which profiles these are, so the person says so.

## Requirements

- R1 **The setting.** `reconnectedElsewhere` on a VPN's settings, off by default, says
  that something else brings this VPN back. It applies to a VPN of either system. In
  preferences it is a switch in the VPN's keepalive group, "Something else reconnects
  it". While it is on, "Re-dial it when it drops" is disabled and its saved value kept.
- R2 **hayami never starts a tunnel for such a VPN,** from the helper or from a press.
  It only closes one, and whatever reconnects it does the rest.
- R3 **A failed check closes the tunnel,** for a VPN with keepalive on. This is the
  bounce of spec 085 R23 without its connect, and is stored in the history as a bounce.
  The checks wait for the new tunnel and its grace period, which counts from its being
  read up: OpenVPN3 dates a session from its making, seconds before it is connected.
- R4 **The limit.** The first and second failures in a row close the tunnel. The third
  does not: the tunnel is left up, one notification says that it is still failing its
  check and has been left up, and nothing more is closed until a check passes. The VPN
  is not disabled, and its checks go on. A pass resets the count. A disconnect at the
  threshold, as spec 085 R23 has it, would be undone by the service, and a VPN disabled
  would no longer be checked.
- R5 **A drop.** A drop hayami did not cause sends one notification: "NAME dropped.
  Waiting for its service to reconnect it." One hayami caused goes to the journal only.
- R6 **An outage that lasts.** A tunnel not back up 5 minutes after it was first read
  anything but up sends one notification that it is still down, and that traffic may be leaving
  outside the tunnel. This holds whoever closed it. A reading of "connecting" does not
  restart the 5 minutes, since a service whose attempts are refused passes through it.
- R7 **A close that fails** is written to the journal and sends one notification for
  that run of failures. It counts towards R4's limit.
- R8 **The drawer.** For such a VPN that is up, the one press offered is Bounce, which
  takes two presses as now, closes the tunnel, and waits up to the 60 s of spec 085
  R20a to see a new one up. When that runs out, it says the service has not reconnected
  it yet. Connect and Disconnect are not offered: starting and stopping the VPN for
  good belongs to its service. This holds with keepalive off and with no helper running.
- R9 A VPN without the setting behaves as it does now, on both systems.
- R10 The texts that say an OpenVPN3 tunnel is only notified on also name this
  exception: the preferences warning, `vpn-keepalive --help`, the README, and the
  comment on `VPNBackend.Unattended`.

## Acceptance Criteria

- [x] AC1 The setting is saved from preferences, defaults to off, survives a round trip,
  and disables the re-dial switch without changing its saved value. `TestAVPNIsMarkedAsReconnectedElsewhere`.
- [x] AC2 In an engine test, a failed check on a marked VPN asks for a close, and never
  for a bounce or a re-dial, on either system.
  `TestAVPNReconnectedElsewhereIsClosedTwiceThenLeftUp`.
- [x] AC3 In an engine test, failures one and two close and the third only notifies;
  failures four and later do nothing; a pass, then a failure, closes again. The VPN is
  never disabled. The same test.
- [x] AC4 In an engine test, a drop notifies once, a drop hayami caused does not, and an
  outage past 5 minutes notifies once, including one with "connecting" readings in it.
  `TestADropOfAVPNReconnectedElsewhereIsOnlySaid`, `TestACloseByHayamiIsNotSaidAsADrop`,
  `TestAnOutageItsServiceDoesNotEndIsSaid`.
- [x] AC5 Against a fake backend, each close calls the backend's disconnect once,
  and its connect is never called. A close that fails is logged and notified once.
  `TestTheHelperClosesATunnelItsServiceReconnects`, `TestACloseTheSystemRefusesIsSaidOnce`.
- [x] AC6 The drawer offers only Bounce for a marked VPN that is up, and no press for one
  that is down. A press on Bounce makes no connect call. `TestAVPNReconnectedElsewhereOffersOnlyABounce`,
  `TestAPressNeverStartsAVPNReconnectedElsewhere`.
- [x] AC7 The existing engine and drawer tests for unmarked VPNs pass unchanged. No existing test was edited.
- [x] AC8 **Real downstream:** on a real OpenVPN3 session run by a systemd unit, a check
  made to fail has the helper close the session, the unit starts a new one, and the next
  check passes. One session of the profile exists afterwards, and the unit was not
  restarted by hand. "Findings".
- [x] AC9 On the same VPN, a check target that never answers causes exactly two closes
  and then leaves the tunnel up. "Findings".
- [x] AC10 On the same VPN, Bounce in the drawer brings it back, seen on a real window. "Findings".
- [x] AC11 R10's texts are updated, with an Unreleased changelog line.

## Findings

On a Linux desk on 2026-12-29, on a real certificate-only OpenVPN3 profile run by
`openvpn3-session@`, with a check every 20 s and a grace of 5 s.

- **A failed check recovers (AC8).** Closed at 22:09:17; the unit made a new session, up
  at 22:09:53, and the next check passed at 22:10:02. One session was listed. The unit's
  restart counter went up by one, so systemd had restarted it.
- **The limit holds (AC9).** With a prefix that cannot match: closed at 22:10:23 and
  22:11:09, left up with one notification at 22:11:56, and three more failed checks did
  nothing.
- **Bounce (AC10).** The built panel on a virtual X display, pressed with real pointer
  events: Bounce was the only press offered, it asked, closed the tunnel, and the row's
  "bouncing" cleared once the service had it back, 34 s later. Read from captures.
- **The grace period was too short.** The first run checked a new tunnel 2 s after it
  connected, because the grace counted from when the session was made. R3 now counts it
  from when the tunnel is read up.
- **`RestartSteps` in the unit makes each outage longer than the last.** systemd does not
  reset its restart count when the unit comes up, so the wait grew from 30 s to 55 s
  across two good reconnects. A unit for this wants a flat `RestartSec`.
- **Not run on the desk:** steps 4 and 5 of the plan below, a drop from outside and a
  5-minute outage. The engine's tests cover both.

## Threat model delta

**B5** (what hayami does outside itself). The helper gains one action: closing an
OpenVPN3 session, for a VPN a person marked and switched keepalive on for.
`docs/threat-model.md` says it never acts on one, and is updated in the same PR.

- Whoever can block the check's traffic can cause two closes in a row, and more after
  each pass. Until the service reconnects, traffic leaves outside the tunnel. This is
  the exposure spec 085 accepted for a bounce, lasting as long as the service waits.
- It ends with the tunnel up, where spec 085's threshold ends with it down.
- No new privilege, bus name or method: the session manager decides whether this
  account may close the session.

B1, B2, B3 and B7 are not touched, so no adversarial review is required.

## Risks & Assumptions

- **Assumed: this account may close the service's session.** A service running as root
  owns its session unless the profile hands it over (`transfer-owner-session`). Where it
  does not, R7 applies. AC8 tests the case that works; the README states the need.
- **Assumed: the service starts a new session when one is closed from outside.** One
  that does not leaves the VPN down after a failed check. R6 reports it, and the switch's
  text says what it relies on.
- **The service's wait is the outage.** A unit with `RestartSec=30` is down for about
  35 s at each close. hayami does not shorten it.
- **A check can run before the service has finished setting up,** for one that sets DNS
  after connecting. It would fail and cause a second close. The grace period is the
  remedy; AC8 records whether the default is enough.
- **A setting marked wrongly,** on a VPN nothing reconnects, turns a failed check into
  an outage that lasts until a person acts. It is off by default, and R6 reports it.
- **Rollback:** turn the switch off, or revert the commit. An older version ignores the
  extra settings key and goes back to notifying. Nothing stored is migrated.

## E2E Test Plan

On a Linux desk with a certificate-only OpenVPN3 profile run by `openvpn3-session@`
with `Restart=always`, keepalive on and the new switch on:

1. Point the DNS check at a prefix that cannot match, and put the right one back after
   the first close. Expect one close in the helper's journal, a new session from the
   unit, and a passing check (AC8).
2. Leave the wrong prefix in place. Expect two closes, one notification, and the tunnel
   still up after two more check intervals (AC9).
3. Put the prefix back. Expect a pass, and the count reset.
4. Close the session with `openvpn3 session-manage`. Expect the R5 notification and a
   reconnect with no action by hayami.
5. Stop the unit for more than 5 minutes. Expect the R6 notification once. Start it.
6. Press Bounce in the drawer, with a screenshot (AC10).

### Prod visibility

Not applicable: a desktop program with no production deployment. The helper's journal
(`journalctl --user -u hayami-vpn-keepalive`) and the drawer's history show it on a desk.

## Alternatives Considered

- Marking the OpenVPN3 backend `Unattended`: rejected because it applies to every
  profile, including those that need a sign-in page, and hayami would then start sessions
  that compete with the service's.
- Restarting the systemd unit from the helper: rejected because a system unit needs an
  administrator or a polkit rule, and hayami would have to know each VPN's unit.
- Detecting the service, or a certificate-only profile: rejected because neither says
  that something will reconnect the tunnel.

## Technical Notes

- Engine: a `Close` kind and a `CloseDone`, and a field on `keepalive.Options`. A close
  under way counts as busy. `internal/keepalive/engine.go`.
- Helper: `act` and `finished` in `internal/panel/keepalive.go`. The point's `Bounce` is
  set for a close too.
- Drawer: `vpnControls` in `internal/view/vpndetail.go`, and `ControlVPN` in
  `internal/panel/bandwidth.go`, which must not reach the backend's connect.
- The service's API already serves `keepalive` and `bounces`; the contract does not change.
