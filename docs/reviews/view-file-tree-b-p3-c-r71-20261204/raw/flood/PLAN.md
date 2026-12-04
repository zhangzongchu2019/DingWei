# O-TREEB-FLOOD-PERF r71-main fixed plan (written before readings)

- main anchor: `c3423c47eb96ea5a8cce83d4105c3cddf7793b6c`; candidate SOURCE: `9d8c57c66e0fc2320881f75e59dfa50f59ea88e4` (merge of previous P3 tip 91c3cc1b and r71 closeout main).
- Use the candidate's `view-service/renderer-flood-stress-regression.js`, candidate console Go fixture, Node/Playwright/Chromium and default workload for every run. Only `RENDERER_OVERRIDE` selects the main or candidate renderer byte stream.
- Order, without selecting rounds: `main-1 → candidate-1 → main-2 → candidate-2 → main-3 → candidate-3`.
- Keep RATE=6000, SOFT_CAP=20000, MARGIN=100, late-order workload and every assertion unchanged. `STRESS_READINGS` only chooses the output path.
- Record UTC, per-second loadavg, raw rc/log/readings, script/renderer SHA and browser version. Run no other long gate concurrently.
- Follow the leader ruling: run after the other long gates in a lower-load window; record `uptime` immediately before the fixed sequence. If no pair has complete receipt on both sides, O-TREEB-FLOOD-PERF remains open for the r72 integration sample; do not select rounds or rebase thresholds.
- A continued ~9% or worse candidate slowdown is reported as O-TREEB-FLOOD-PERF, not dismissed as noise. Pair readings do not replace the full registered runner's `renderer_flood_stress` result.
