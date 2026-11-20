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

## S1 source restoration addendum

The omission statement above records the pre-S1 state at `c40e3e10`; it is superseded by the source restoration below.

- Source restoration commit: `88747e21bf690d57b6b4dbff6b74bd70540a801f`; tree `206386595a7fa6ce15ead81a0fb519c0676dd9bf`.
- Restored all 1,252 upstream module paths previously absent from the frozen Git source. Two embed files were already present locally but ignored by Git; they are now tracked. The previously missing AUTHORS, CONTRIBUTORS, testdata, generated C sources, Makefile and builder metadata are included.
- Verification used the Go checksum-verified v1.34.1 module archive and independently fetched upstream Git tag `8406fdaa4d6a65a3d8e27e32891d6307083e4c86`. The recomputed h1 is `h1:u3Yi6M0N8t9yKRDwhXcyp1eS5/ErhPTBggxWFuR6Hfk=`. All 1,323 upstream files are present; 1,321 are byte-identical to the module archive. The only two differences are the already-reviewed `sqlite.go` and `func_test.go` patches. Per-file upstream and local hashes are in `source-restoration/FILES.json`.
- With the restored embed fixtures at the committed source anchor and Go 1.22.2, the exact `TestRegisteredFunctions/QueryContext_with_successful_interruption_should_not_leak_unclosed_Rows` targeted command now compiles and passes: rc 0, leaf PASS, 0.104s. This confirms the previous `embed.db: no matching files found` setup block is gone; it is not a full-package or double-build result.
- The prior frozen-source failure and fixture-only red/green control evidence remain historical evidence and were not rewritten. No SQLite hunk changed in the source restoration commit. Full builds and long package gates remain unopened pending the new freeze-anchor ruling.

### Comparison command and source-note preservation

The existing `UPSTREAM-SOURCE.md` is byte-identical to its `c40e3e10` version (SHA-256 `c6c819858d7b113b29e98864d23d7e7fa470471b785d9b7f3f59aeee72723963`). The root `.gitignore` was not changed, and no `.gitignore` was added under the module directory; ignored official files were force-added to Git.

Exact comparison command:

```text
python3 docs/reviews/r63-sqlite-interrupt/source-restoration/verify-files.py /home/dev/go/pkg/mod/cache/download/modernc.org/sqlite/@v/v1.34.1.zip third_party/modernc-sqlite
```

Output:

```text
upstream_files=1323 byte_identical=1321 approved_patch_differences=2 extra_provenance_files=1
patch_differences=func_test.go,sqlite.go
extra_files=UPSTREAM-SOURCE.md
```

### Clean-clone S1 targeted regression

- Clean clone: `/tmp/n4-s1-clean-clone-6e9f572`, checked out from the pushed branch at `6e9f572d02c68b8c23f49380abbd6db7c75655b4`; tree `db173c207156d4c8590e6f59a0cdede513d61862`; `git status --short` was empty before the test.
- Command, run from `third_party/modernc-sqlite`: `PATH=/tmp/lockvenv/bin:/usr/local/bin:/usr/bin:/bin GOTOOLCHAIN=local HUB_TEST_PG_STRICT=1 go test -json -run '^TestRegisteredFunctions/QueryContext_with_successful_interruption_should_not_leak_unclosed_Rows$' -count=1 -p 1 -timeout 5m .`
- Result: rc 0; target leaf test PASS (1 run, 1 pass, 0 fail, 0 skip); parent `TestRegisteredFunctions` PASS; no `embed.db: no matching files found` or `embed2.db: no matching files found` output. Raw JSONL is `source-restoration/evidence/clean-clone-targeted-regression.jsonl`, SHA-256 `e21abefa04d2f3ed282a471b24d6198cbcb5a044d8851adf73a23d47759e187a`.
- Target leaf event: `{"Time":"2026-11-20T00:23:28.088645744-08:00","Action":"pass","Package":"modernc.org/sqlite","Test":"TestRegisteredFunctions/QueryContext_with_successful_interruption_should_not_leak_unclosed_Rows","Elapsed":0.1}`
