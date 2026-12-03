# S-VIEW-FILE-TREE-B-IMPL — P1 checkpoint evidence

SOURCE `5435ecb0bce28b87de3e7a20003fe54fbd139eb5`; main `1d5941bc690182d7c54250833e665229f9614cb5` merged with `Already up to date`.

This is a **checkpoint / blocked handoff, not a complete P1 delivery or acceptance**. T-01/T-02 are checked in the change; T-03/T-06 remain open. No production mirror, credentials, deployment, live-system action, main merge, or version promotion was performed.

## Green gates at SOURCE

- Six-package PG strict (`repotree`, `store`, `store/migrate`, `specread`, `m8`, `cmd/workpulse`): rc0; 1856 top-level PASS, 24 named SKIP, 0 FAIL. Strict mode had `HUB_TEST_PG_STRICT=1`, `HUB_TEST_PG_SKIP_OK=0`, and the locked desktop-integration Python. See `gates/final-5435ecb0-pg-strict.log` and `gates/final-5435ecb0-pg-skips.txt`.
- `go test -run '^$' ./...`, `go test -race -count=1 ./internal/repotree`, and `go vet ./internal/repotree ./cmd/repotree-sync`: all rc0.
- Direct Chromium structural regression: PASS, Chromium 151.0.7922.108, 10 requests. `md-render-core`: 12 PASS.
- Sixteen backend mutation knives: every one was red on its named business assertion; restored SOURCE is green. See `knives/backend/summary.json` and `knives/backend-knives-restored-green.log`.
- Two Chromium knives: `html-entry` red on `entry name must be text, not HTML`; `stale-response` red on `stale old-commit response entered new tree`; restored SOURCE green.

## Open gates / environment blockers

- Standard `PATH=/opt/dingwei/sessionhelper-venv/bin:$PATH scripts/run-build-tests.sh`: rc1. Claude profile passed; Codex profile failed only `test_claude_stream_json_user_frame_boundary_counts_zero_one_two` by timeout. The same isolated test fails on clean main `1d5941bc` with the same venv/profile; helper source and runner comparison is zero-diff. No old helper test was changed or removed. See `baseline/`.
- Direct WebKit: NOT_RUN (launcher rc1), missing `/home/is3/.cache/ms-playwright/webkit-2035/pw_run.sh`. Chromium was not substituted as WebKit.
- Full browser runner: rc3 in preflight before executing any suite because bundled Playwright Chromium is absent. Receipt suite rc3 entries are NOT_RUN, not business failures or passes. `PW_CHANNEL=chrome` only satisfies the separate direct Chromium route.
- `openspec` CLI is unavailable locally; strict OpenSpec validation was NOT_RUN and no CLI was installed.

Awaiting lead ruling on WebKit/runner dependencies and handling of the baseline helper failure.
