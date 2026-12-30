# 127 — GitLab with glab signed in through the browser

**Issue**: #490

## Status: COMPLETE

## Executive Summary

With glab signed in through the browser (OAuth), the Development drawer's
GitLab part was refused by the host. hayami now sends the token as a bearer
token, which GitLab takes for a personal access token and an OAuth one alike,
and asks glab for it through `glab auth credential-helper`, which renews an
access token that has run out.

A reviewer should look first at `glabToken` and `renews` in
`internal/forge/creds.go`, then at `bearer` in `internal/forge/change.go`.

## Context

Spec 102 (R10) took glab's token from `glab config get token` and sent it in
`PRIVATE-TOKEN`. Both suit a personal access token only:

- GitLab refuses an OAuth token in `PRIVATE-TOKEN` with a 401.
- `config get token` prints the stored token without looking at its expiry
  (glab 1.140.0). An OAuth access token lasts two hours.

## Requirements

- R1 Every GitLab request carries its token as `Authorization: Bearer`,
  wherever the token was found.
- R2 glab's token for a host is what `glab auth credential-helper` answers for
  a repository on that host, taken only when the answer is a success that
  names that host over https. Otherwise it is `glab config get token --host`,
  as before: for a glab without the command, and for a host whose API is under
  another name. The order of spec 102 R10 is unchanged.
- R3 The helper is given 30 seconds and is not ended with the reading that
  asked. GitLab spends the old refresh token as it answers, so a glab ended
  before it saves the new one has lost the login.
- R4 One process asks glab for a token one at a time. Two renewals at once
  present the same single-use refresh token, and the one refused may clear
  the login the other saved.
- R5 A CI job token is never used: its variables are taken out of glab's
  environment, and the helper's answer is taken only for a `pat` or `oauth2`
  token.

## Acceptance Criteria

- [x] AC1 Both GitLab readers send a bearer token (`gitlabServer`,
  `gitlabChange`).
- [x] AC2 The helper's token is used before the config's
  (`TestGlabsRenewedTokenIsUsed`).
- [x] AC3 An error, another host, plain http, no token or an older glab's
  text falls back to the config's token
  (`TestAnUnusableHelperAnswerFallsBack`).
- [x] AC4 A renewal outlives the reading that asked; another tool does not
  (`TestARenewalOutlivesItsReading`).
- [x] AC6 Readings at once ask glab one after the other
  (`TestGlabIsAskedOneAtATime`).
- [x] AC7 A job token is neither passed to glab nor taken from it
  (`TestGlabIsNotGivenTheEnvironmentsToken`,
  `TestAnUnusableHelperAnswerFallsBack`).
- [x] AC5 Against a real GitLab, with glab signed in through the browser, a
  fortnight is read (`TestLiveForges`, `HAYAMI_DEV_E2E=1`). The same test
  fails on 0.28.0 with "the forge refused the credential".

## Threat model delta

B3: the header, and the command glab is asked with. The token still goes only
to the host it was found for. B5: one more fixed `glab` command, which may
make a request to that host to renew the login. `docs/threat-model.md` is
updated in both places.

## Risks & Assumptions

- `glab auth credential-helper` is hidden from glab's help. If it goes or
  changes its answer, R2's fallback applies, and an OAuth login works for two
  hours after each renewal by glab.
- Two hayami processes, or hayami and a person's own glab, can still renew at
  the same moment. glab handles most such races itself; a narrow one remains
  in glab 1.140.0 with a keyring, and ends in signing in again.
- A renewal the host stalls past 30 seconds is ended, which may lose the
  login, as a dropped connection does for any glab.
- A login glab cannot renew reads as a refused key, as before.
- Rollback is reverting the commit; nothing stored changes.

## E2E Test Plan

- On a desk with glab signed in through the browser: run AC5, then read the
  installed panel's Development drawer.
- Renewal: once the access token is within five minutes of running out, read
  again; `oauth2_expiry_date` in glab's config moves on and the reading
  succeeds.
