# View file tree B — P2-R2 implementation handoff

This is the implementation response to coder56's FAIL report, not self-acceptance, deployment, a main merge, or production authorization. The baseline is `381493deda68599919726211dc1aa722a95848bb`; the fixed product/test SOURCE is `e4f4ea97e5cb57fab39d140e837cd82e1646f682`.

## Fixes

- **F-TBP2-01:** every preview opening owns an `AbortController`; closing aborts a pending original-file fetch, clears queued work for the old instance, and prevents late writes. Image fetches use one page-global queue with two network slots, not two workers per instance. Already issued image requests become page-owned work: closing detaches them from the old instance but their slots are not released until they settle. This is intentional—the reviewer's fixture keeps server work in flight for two seconds even after client abort, so releasing slots at abort would overrun the real server limit. Queued/not-yet-started work is cancelled immediately.
- **F-TBP2-02:** PNG inspection recognizes `acTL`; the reviewer's exact 195-byte two-frame APNG is marked animated. The Hub returns `animated:true` without `data_url`, so the existing download-only placeholder/link path is used.
- **F-TBP2-03:** GIF inspection checks every image descriptor's left/top/width/height, the 4096/pixel limits, and logical-canvas bounds before inline data is returned. Tests include the reviewer's 1×1 canvas plus 9000×1 frame, an out-of-canvas origin, and an oversized second frame.
- **F-TBP2-04:** the opaque preview iframe lives in an inert template and is mounted only on demand; closing removes it. Rendering replaces the frame rather than racing a new srcdoc navigation against its initial load. Sandbox tokens and CSP are unchanged; there is still no `allow-same-origin`, and the PWA frame-safety implementation was not changed or given an exception.

The two PWA harness diffs only permit the already runner-registered `PW_WEBKIT_EXECUTABLE` local wrapper. They do not change assertions or product behavior.

## Direct review-probe results

- Reviewer's original two-second delay, five close/reopen rounds at 80 ms: actual maximum in-flight **2** in both Chromium and WebKit.
- Real production Go Console/login handlers plus real renderer iframe: **12/12 in each engine**. Real unsent draft and changed unknown filter still block activation; clean/restored states permit it.
- Preview regression in both engines: initial iframe count 0, close removal, pending-fetch abort, late-response isolation, page-global concurrency, image budgets, APNG/animation placeholder, closed image set, dangerous schemes, and scriptless sandbox all pass.
- Targeted system-Chromium `renderer_cli_view` passes G1–G13, including the frozen G9 pixel gate. The separate full bundled-Chromium runner retains its G12 red, as detailed below.
- All five actual-source removal mutations are red on their named business assertions; see `raw/knives/SUMMARY.txt` and individual patches/logs.

## Gate results

Raw logs and numeric rc files are authoritative; failed attempts are retained rather than rewritten.

| Gate | Result |
|---|---|
| Standard build | Three complete attempts rc1 on the known baseline `test_claude_stream_json_user_frame_boundary_counts_zero_one_two`; attempts 2–3 also had unrelated helper errors (including `test_cost_native_result`); all raw failures are retained. No helper file differs from main (`raw/helper-baseline-zero-diff.log`). Earlier clean-main red (`view-file-tree-b-p1-20261203/raw/checkpoint/baseline/codex-guide-staging-baseline.log`) and fixed-test control (`.../ruling-supplement/def-guide/def-guide-scratch-codex-full-profile.log`) are retained; no test was changed to hide this. **Not claimed green.** |
| Six-package PG strict | rc0 for all six complete packages; **1869 top-level PASS, 3183 including-subtests PASS, 24 top-level SKIP / 42 including subtests, 0 FAIL**. Names and reasons: `PG-SKIPS.txt`; raw: `raw/pg-six.log` |
| OpenSpec 1.16.0 strict | rc0; **88 passed, 0 failed** |
| Targeted panel/preview/PWA/cross-instance, both engines | rc0; raw logs under `raw/targeted/` |
| Full registered browser runner | All **96 suites finished**; **86 rc0, 10 nonzero, aggregate rc3**. Required panel/preview/PWA legs are all rc0 in this run. Nonzero list and reasons: `raw/browser-summary.txt`, complete receipt/log preserved. WebKit HTTPS/TLS limitation is explicit; no full-green claim. |
