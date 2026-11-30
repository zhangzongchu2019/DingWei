import json, subprocess, re

MAIN = "80c6e75d778382561274acf9a673c3fdf9ee0bf4"
BASE = "3ee430cfc95f11b1543e060eb227d0e4793241aa"
HEAD = subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip()
ITEMS = [
    ("item1-console-view-startup-guard", "5e8f698ebe32ce7db3c00c7fb149d2945e2deb3c"),
    ("item2-hub-ingress-overflow", "3016715017ba75e3167968d682f5796eb1178a97"),
    ("item3-mcp-auto-recv-frozen", "8eb023bbc9cbb5e68fd4ba1fd1e6abdb985991b2"),
    ("item4-helper-stale-ack", "fc22a00f2e0a019c312cc31ae679471c41f8067f"),
    ("item6-console-hide-dissolved-groups", "8a2742b6aa57b06d2280e6be5fa016e5ae983a75"),
]

def git(*args):
    return subprocess.check_output(["git", *args], text=True)

def changed(a, b):
    return [l for l in git("diff", "--name-only", a, b).splitlines() if l]

def nondocs(files):
    return [f for f in files if not f.startswith("docs/") and not f.startswith("openspec/")]

def patch(a, b, f):
    out = git("diff", a, b, "--", f)
    return "\n".join(l for l in out.splitlines() if not l.startswith("index ") and not l.startswith("@@"))

report = {"main": MAIN, "candidate_base": BASE, "integration_head": HEAD,
          "criterion": "candidate own non-docs patch (base->tip) identical to (main->head) patch, index lines excluded; plus blob equality where main did not evolve the file",
          "items": []}
for name, tip in ITEMS:
    nd = nondocs(changed(BASE, tip))
    entries = []
    for f in nd:
        p_cand = patch(BASE, tip, f)
        p_head = patch(MAIN, HEAD, f)
        try:
            blob_tip = git("rev-parse", f"{tip}:{f}").strip()
            blob_head = git("rev-parse", f"{HEAD}:{f}").strip()
            blob_main = git("rev-parse", f"{MAIN}:{f}").strip()
            blob_base = git("rev-parse", f"{BASE}:{f}").strip()
        except subprocess.CalledProcessError:
            blob_tip = blob_head = blob_main = blob_base = None
        entries.append({
            "file": f,
            "patch_preserved": p_cand == p_head,
            "blob_tip_equals_head": blob_tip == blob_head,
            "main_evolved_file": (blob_main is not None and blob_main != blob_base) if (blob_main and blob_base) else (blob_main is not None or blob_base is not None),
        })
    report["items"].append({"name": name, "tip": tip, "nondocs_files": len(nd),
                            "all_patches_preserved": all(e["patch_preserved"] for e in entries),
                            "files": entries})
print(json.dumps(report, indent=2))
