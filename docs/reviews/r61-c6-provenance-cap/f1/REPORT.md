# C-6 F1 follow-up

## Scope and source

This append-only follow-up addresses the provenance sidecar cascade found in the independent review. The original branch history through `fd29347d5` is preserved. The test-only commit is `071b8e21a`; the product fix is `e4a4c83c0`.

A new provenance row is protected during the event eviction transaction. If the selected oldest event is the queued echo that points at that same provenance key, the event and its accounting row are evicted while the protected provenance sidecar remains. Other linked provenance rows retain the existing event-eviction cleanup behavior. Agent and global eviction both pass the protected key through the cascade.

## Regression coverage

- `TestHistoryProvenanceQueuedEchoEvictionPreservesNewProofAcrossRepeatedRemember`: near agent capacity, repeated Remember remains idempotent after its queued echo is evicted; the admitted event consumes the retained proof.
- `TestHistoryProvenanceQueuedEchoEvictionPreservesProofsForConcurrentRemember`: concurrent Remember operations for two agents preserve each new proof while their queued echoes are evicted; admitted events consume each proof.
- Old implementation at test-only commit `071b8e21a`: both tests fail at `F1_PROTECTED_PROVENANCE_ROW_COUNT` (`got=0 want=1`), no compile error or panic; see `evidence/pre-fix-red.log`.
- Mutation: removing the protected key at the agent-cap eviction call makes both new tests fail at the same business assertion; see `evidence/mutation-agent-protection-removed.log`. The mutation worktree was discarded.
- Fixed targeted tests pass; output is in `evidence/fixed-focused-green.log`.

## Gates

All commands used Go 1.22.2 with an empty inherited environment, isolated `HOME=/home/dev`, and embedded PostgreSQL strict mode (`HUB_TEST_PG_STRICT=1`, `HUB_TEST_PG_EMBEDDED=1`, `HUB_TEST_PG_SKIP_OK=0`).

- `scripts/run-build-tests.sh`: rc 0, `BUILD_TESTS_OK helper_profiles=2 python=27 shell=2`; Claude and Codex each 1290/1290, helper inventory 97 (`evidence/run-build-tests.log`).
- `internal/store -count=3 -p 1 -timeout 20m`: rc 0, 254.051s; 1,242 PASS lines, 0 FAIL, 0 `interrupted(9)` (`store-count3.log`).
- `internal/m8 -count=3 -p 1 -timeout 40m`: rc 1, 760.931s. One failure, `TestNewSessionNameNotifiesFeishuOnceAndReconnectFlappingStaySilent`, at `hub_test.go:3746`, `interrupted (9)`; it is within the current Z-3 allowlist. A preceding attempt with the Go default 10-minute timeout ended with `panic: test timed out after 10m0s`; both attempts are retained and are not counted as green rounds.
- Z-3 independent serial `internal/m8 -count=1 -p 1 -timeout 10m` runs: 5/5 rc 0; each had zero failed tests and zero `interrupted(9)`. All five complete raw logs are retained as `m8-z3-run-1.log` through `m8-z3-run-5.log`. This meets the Z-3 criterion of at least three fully green rounds in five.

## Limits

This follow-up changes only `internal/store/session_history.go` and adds the two regression tests. It does not alter Hub delivery behavior or provenance admission failure handling. The report keeps the non-green `-count=3` attempts visible rather than representing the five clean independent Z-3 rounds as if they were the same run.
