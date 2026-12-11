# Physical exports and service grants

## Scope and dependencies

The generic mount projection separates runtime-host exports from container permissions. It uses existing immutable Plan rows and does not add a state migration. See [ADR 0012](../decisions/0012-physical-export-projection.md).

## Behavior

Each canonical source is exported once, writable if any authorized service writes that source. Container binds retain each service's own mode. An unlisted service gets no bind. Git metadata grants remain independent of worktree grants.

Contradictory service/path grants, duplicate canonical rows, overlapping roots and malformed paths fail closed. Plan compilation coalesces same-mode manifest repetitions as before. Duplicate physical observations and rendered binds remain errors.

## Constraints

This is generic compiler and verifier behavior, not Linux runtime qualification or a live mixed-mode support claim. Existing ownership, ancestor identity, preflight and security policy checks remain required. No host Compose fallback is introduced. Service membership is checked against normalized Compose before apply, not claimed as pre-reservation graph validation.

Changed physical exports or changed mixed grant matrices require a fresh Box. Do not downgrade an existing mixed Box to a binary that does not understand the projection. Keep its matching build and state; rollback must not rewrite retained snapshots or remove user data.

## Verified acceptance criteria

Unit fixtures verify deterministic export order, writer/reader separation, unlisted-service exclusion, contradiction refusal, permission-sensitive Plan digests, single-mode snapshot representation, mixed snapshot round-trip, generated bind permissions, physical path evidence and root-replacement refusal. Filesystem fixtures independently compare physical and container modes and reject forbidden managed-root mounts.

## Implementation details

`internal/mountplan` owns the projection. Plan rows remain digest-bound. Lima construction and reconciliation consume the physical view. Compose consumes service grants and records each physical root once while retaining duplicate-file collision refusal. Filesystem verification checks all managed roots even for services without grants. Removal snapshots use the same runtime projection; old single-mode ordering and annotations are preserved.

## Verification

Run `make check`. Resource-creating Docker tests require `ABOX_TEST_DOCKER=1` and an explicitly owned disposable daemon; the default test run does not authorize use of an ambient shared daemon. Offline Compose normalization may use the installed CLI without creating resources.

## Validation evidence

The projection test first failed to compile because `Project` and `RuntimeExports` did not exist. After implementation, projection, Plan, Compose, filesystem, reconciliation, state and daemon-command package tests passed on Linux. Existing canonical Plan and Compose golden tests passed unchanged. No VM or authenticated workload acceptance is claimed by these unit results.

`make check` passed on Linux: formatting, pinned lint (zero issues), module verification, unit tests, race tests, vet, both binary builds, spike-list smoke and 11 Python automation tests. Resource-creating Docker tests were skipped without opt-in; this is not container runtime evidence. Linux socket fixtures use the existing short canonical temporary-directory helper to avoid test-name-induced Unix socket path overflow.
