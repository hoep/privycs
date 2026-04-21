# Phase A Marker Observation — Review Protocol

**Tag deployed:** v0.8.1.141 on 2026-04-21
**Review window:** 2026-05-05 through 2026-05-12 (14-21 days after deploy)
**Next release step:** Phase B enforcement (targeted for v0.8.1.145 or similar)

## What to check

Three log-only markers were added to administrative code paths. Each one represents a tightening rule that Phase B will flip to hard enforcement. Before flipping, the production log must show that no legitimate caller triggers the marker at an unexpected rate.

| Marker | Location | Expected rate | Action if elevated |
|---|---|---|---|
| `WOULD-REJECT[P0-1]` | `logs/gateway.log` — HandleConnectGetGateways on unauth request | ~0 / week | Inspect RemoteAddr + User-Agent — identify caller, decide per case whether to whitelist or block before Phase B |
| `WOULD-REJECT[P1-2]` | `logs/agent.log` — setupOverlayClientRoutingCommand with invalid identifier | ~0 / week | Any hit is concerning — gateway is the only legitimate source of these args |
| `WOULD-500[P1-5]` | `logs/gateway.log` — rows.Err() after enrollment row scans | Few / week OK | A non-zero rate validates that Phase B is worth shipping |

## Quick check commands

Run from project root (`/home/privycs/projects/privycs/`):

```bash
# Counts since Phase A deploy (2026-04-21)
DEPLOY_DATE="2026-04-21"
awk -v d="$DEPLOY_DATE" '$1 >= d && /WOULD-REJECT\[P0-1\]/ {c++} END {print "P0-1:",c+0}' logs/gateway.log
awk -v d="$DEPLOY_DATE" '$1 >= d && /WOULD-REJECT\[P1-2\]/ {c++} END {print "P1-2:",c+0}' logs/agent.log
awk -v d="$DEPLOY_DATE" '$1 >= d && /WOULD-500\[P1-5\]/ {c++} END {print "P1-5:",c+0}' logs/gateway.log

# Or simpler: just grep all-time counts
grep -c 'WOULD-REJECT\[P0-1\]' logs/gateway.log
grep -c 'WOULD-REJECT\[P1-2\]' logs/agent.log
grep -c 'WOULD-500\[P1-5\]' logs/gateway.log

# Sample of recent hits for manual inspection
grep 'WOULD-REJECT\[P0-1\]' logs/gateway.log | tail -20
grep 'WOULD-REJECT\[P1-2\]' logs/agent.log | tail -20
grep 'WOULD-500\[P1-5\]' logs/gateway.log | tail -20
```

A convenience script is committed alongside this doc at `scripts/check_phase_a_markers.sh`.

## Decision criteria for Phase B enforcement

**Green — proceed with Phase B:**
- P0-1 count is zero, OR every hit is from an identified legitimate internal caller that can be updated to send a token
- P1-2 count is zero
- P1-5 count is reasonable (any rate is OK — enforcement is the right outcome regardless)

**Yellow — investigate before Phase B:**
- P0-1 count is non-zero with unknown RemoteAddr / User-Agent patterns — identify the caller first
- P1-2 count is non-zero — trace the command source, find why invalid identifiers are reaching the agent

**Red — extend observation or revise plan:**
- P0-1 shows a pattern that cannot be whitelisted (would break a public integration)
- Any of the markers are hitting so frequently they dominate the log noise — revisit the fix design before flipping

## After review

Update this document with the measured counts and the go/no-go decision. Delete the `project_phase_a_marker_observation.md` memory once Phase B ships. Add a short note to `docs/Production_ready.md` Appendix A so future readers see the Iteration 3 closeout.

## Related

- Commit `06ff9367` — Phase A instrumentation deploy
- `docs/Production_ready.md` Appendix A sections A.2 Iteration 3 and A.3
- `docs/adr/ADR-007-retire-legacy-agent-tokens.md` — parallel track for P0-2
