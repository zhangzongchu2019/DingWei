# O-TREEB-FLOOD-PERF fixed plan (written before readings)

- main anchor: `1d5941bc690182d7c54250833e665229f9614cb5`; candidate SOURCE: `d4c2bd630f9ac8e24cab411cd9c494cf949a4cb3` (product `91a8787094b704d331ee16678a893998458a0651`; d4c2 only updates the independent Markdown M-I2 mutation anchor and leaves renderer bytes unchanged).
- Use the candidate's `view-service/renderer-flood-stress-regression.js`, candidate console Go fixture, Node/Playwright/Chromium and default workload for every run. Only `RENDERER_OVERRIDE` selects the main or candidate renderer byte stream.
- Order, without selecting rounds: `main-1 → candidate-1 → main-2 → candidate-2 → main-3 → candidate-3`.
- Keep RATE=6000 (the suite's >=5000/s assertion), SOFT_CAP=20000, MARGIN=100, late-order workload and every assertion unchanged. `STRESS_READINGS` only chooses the output path.
- Record UTC, per-second loadavg, raw rc/log/readings, script/renderer SHA and browser version. Run no other long gate concurrently.
- A continued ~9% or worse candidate slowdown is reported as O-TREEB-FLOOD-PERF, not dismissed as noise and not repaired by rebasing the gate. Pair readings do not replace the full registered runner's `renderer_flood_stress` result.
