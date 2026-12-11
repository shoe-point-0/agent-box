# ADR 0012: Separate physical exports from service grants

- Status: Proposed
- Date: 2026-12-11
- Scope: mount projection, runtime consumers and retained snapshot compatibility

## Context

A service permission row is not a physical export. Two services can legitimately request different access to one source; exporting that source twice is invalid. Aggregating container permissions instead would widen authority.

## Decision

Derive one deterministic physical view and a per-service view from validated immutable Plan grants. Export a source writable only if at least one grant on that source is writable. Never copy that aggregated bit into service permissions. Contradictions, overlapping roots and duplicate observations remain errors. Filesystem identity proofs remain mandatory and are not supplied by lexical projection.

Preserve existing single-mode snapshot representation, including unused service annotations and ordering. Keep all service grants in Plan digest input. Compare retained runtime specifications with the same projection used for generation. Require a fresh Box for changed physical exports or mixed grants; do not reinterpret retained state in place.

## Alternatives considered

- Refuse all mixed modes: safe but does not implement separate service access.
- Export duplicate sources: rejected by the runtime and ambiguous to verifiers.
- Make every service writable: violates least privilege.
- Change the wire schema immediately: unnecessary for a derived view; reconsider if compatibility fixtures disprove this.

## Consequences

Physical and container observations must be compared with different expectations. Path recording must coalesce only legitimate service grants, never arbitrary artifact collisions. Old binaries must not operate new mixed Boxes. Platform qualification and real read-only enforcement remain separate gates; this decision supplies no live Linux or Darwin evidence.

## Evidence

Generic unit tests cover projection, per-service Compose rendering/policy, path evidence, mixed removal snapshots and independent mount observations. Historical single-mode golden fixtures remain unchanged. See [feature verification](../features/physical-export-projection.md).

## Revisit triggers

Revisit before supporting in-place mixed grant transitions, changing the Plan schema, or accepting any runtime whose physical mount semantics cannot enforce the projected view. A legacy snapshot incompatibility blocks deployment until explicitly resolved.
