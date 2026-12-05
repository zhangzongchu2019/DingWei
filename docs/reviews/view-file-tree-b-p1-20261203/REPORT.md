# View file tree B — P1 review evidence

This is the complete P1 review handoff under the lead's explicit baseline-helper and unavailable-WebKit rulings. It is not self-acceptance, a main merge, deployment, or production authorization.

## Source and scope

- Product checkpoint: `7f62c63fb103d43c42d4886e6f39a58bc357b4f5`.
- Fixed tested tip: `5435ecb0bce28b87de3e7a20003fe54fbd139eb5`.
- Documentation tip before this evidence: `2fa885c070b2035d2029c1f2c5b0e56d8739634a`.
- Main `1d5941bc690182d7c54250833e665229f9614cb5` was merged before handoff (`Already up to date`). Product files did not change after the tested tip.
- T-01/T-02/T-03/T-06 are checked. T-06 explicitly retains the requirement to merge main and rerun the formal helper gate after the DEF-GUIDE repair lands.

## Gate results

| Gate | Result |
|---|---|
| Six-package PG strict | rc0; 1856 top-level PASS, 24 named SKIP, 0 FAIL |
| All-repo Go compile, repotree race, vet | all rc0 |
| Standard `run-build-tests.sh` | **rc1**, recorded unchanged; Claude profile green, Codex has the known baseline guide-staging timeout |
| Clean main baseline control | same case red in the same venv/profile; helper source and runner zero-diff |
| DEF-GUIDE scratch control | one complete Codex profile round, rc0, 1485/1485 (1473+12); only the qwen `0b67f7d1` test file differed |
| Direct system Chromium | PASS, 151.0.7922.108; 10 requests |
| Direct bundled Chromium | PASS, 127.0.6533.17 / Playwright build v1124; 9 requests |
| Direct WebKit | **NOT_RUN**; build v2035 installed but host dependencies are unavailable; no root install-deps |
| Full browser runner after both downloads | **rc3 in WebKit preflight**; no suite started, so receipt rc3 entries are NOT_RUN, not business failures or passes |
| Backend mutation knives | 16/16 red on named business assertions, restored green |
| Chromium mutation knives | 2/2 red on named business assertions, restored green |
| OpenSpec local pinned 1.16.0 | `validate --all --strict --no-interactive` rc0; **88 passed, 0 failed** |

The qwen DEF-GUIDE candidate was subsequently reviewed FAIL upstream. The single green scratch round is only the requested control reading, not proof that the candidate is stable. No repeat rounds were claimed.

## Browser installation record

Playwright remained at `1.45.3`. Its own CLI installed WebKit build `v2035` under `/home/is3/.cache/ms-playwright/webkit-2035`, and Chromium `127.0.6533.17` build `v1124` under `/home/is3/.cache/ms-playwright/chromium-1124`. FFMPEG build `v1009` was also fetched by the installer. The install command returned rc0 after its own CDN retries; raw reset messages remain in the log. WebKit launch reports missing host libraries. No root `install-deps`, apt action, or Playwright upgrade was performed.

## Evidence map

- `raw/checkpoint/`: original fixed-SOURCE logs, six-package strict output, named SKIPs, standard-build failure, clean-main comparison, Go gates, direct browser runs and all mutation knives.
- `raw/ruling-supplement/`: DEF-GUIDE one-file scratch diff, exact replacement hashes, full Codex profile log and first WebKit installation attempt.
- `raw/final-followup/`: dual-browser install, bundled-Chromium pass, post-install full-runner WebKit-preflight receipt, pinned OpenSpec install/version and 88/0 strict log.

No production mirror, real credential, deployment, live-system action, main merge or version promotion was performed.
