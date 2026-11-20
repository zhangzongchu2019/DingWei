# N-4 SQLite interrupt / Rows handling

## Scope and anchors

- Repository branch: `togpt60lunazzc/r63-sqlite-interrupt`
- Base: `origin/main` at `03b248ba2a940ab4137da3ecb035b221c92bf7a0`
- Source pin: `modernc.org/sqlite` v1.34.1, verified against the Go module checksum database; root `go.mod` uses `replace modernc.org/sqlite => ./third_party/modernc-sqlite`.
- Upstream !86: `f8f5a75094dfb936b21b9b0ac59ea08ae8d7b1fb`. Commit `46a39bbaa7579d84d283ffb3f8ce1bf3d6d974ac` is the exact `sqlite.go` interrupt-race hunk port, with no unrelated source changes.
- Upstream !81: `ae43dcd06741c9790fb6bfdd7c13fe2075be4871` for `sqlite.go`; regression test source is upstream commit `eb5b27791b49ce7b1dfd960003b2ea148c383b51`. Commit `b08e750478e739abe05b8e728b75fe7de2af73eb` manually ports only the `sqlite.go` change and applicable `func_test.go` case. The test's `tt.Context()` calls were adapted to `context.Background()` for the pinned Go 1.22.2 toolchain.
- No AUTHORS or CONTRIBUTORS files were copied. `LICENSE` and `SQLITE-LICENSE` are retained beside the source.

## Regression evidence

The test `TestRegisteredFunctions/QueryContext_with_successful_interruption_should_not_leak_unclosed_Rows` was run with `HUB_TEST_PG_STRICT=1 go test -json -run '^TestRegisteredFunctions/QueryContext_with_successful_interruption_should_not_leak_unclosed_Rows$' -count=1 -p 1 -timeout 5m .` from `third_party/modernc-sqlite`.

- With the !81 `Rows.Close` hunk temporarily removed while retaining !86, the test failed at `func_test.go:944` with `interrupted (9)` (red evidence JSONL).
- With the !81 hunk restored, the test passed (green evidence JSONL).
- The mutation was restored before any build or commit; the worktree is clean.

## Build gate

`evidence/builds.txt` records two successful official `./build.sh` runs using Go 1.22.2 and the same committed source. Both ran the canonical `scripts/run-build-tests.sh` gate successfully (helper inventory 97; Claude/Codex profiles each 1299 cases; Python 27 and shell 2; `internal/m8` passed). All four output binaries compare byte-for-byte equal across runs; matching SHA-256 values are listed there.

## Commits

1. `514e95ac350212cd54be482341272ed2dcd03f23` — local pinned SQLite source and replace.
2. `46a39bbaa7579d84d283ffb3f8ce1bf3d6d974ac` — upstream !86 interrupt-race port.
3. `b08e750478e739abe05b8e728b75fe7de2af73eb` — manual !81 Rows handling and regression test port.
4. `c7db0e62ee271236737237b1db2d47a85952d9c2` — boundary scanner excludes this isolated third-party module; its selftest confirms bundled SQLite's internal `sql.Open` does not affect the application boundary count.
