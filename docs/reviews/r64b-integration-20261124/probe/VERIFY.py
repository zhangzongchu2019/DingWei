#!/usr/bin/env python3
"""Read-only verification of the integration delivery and recorded evidence."""
from pathlib import Path
import hashlib,json,subprocess
D=Path(__file__).resolve().parents[1]
R=D.parents[2]
git=lambda *a: subprocess.check_output(["git",*a],cwd=R).decode().strip()
E=D/"evidence"
source=json.loads((E/"FINAL-SOURCE-AUDIT.json").read_text())["source"]
merges=json.loads((E/"MERGES.json").read_text())
for row in merges:
    assert git("show","-s","--format=%P",row["commit"]).split()==row["parents"],row
    subprocess.run(["git","merge-base","--is-ancestor",row["commit"],"HEAD"],cwd=R,check=True)
assert all(json.loads((E/"FINAL-SOURCE-AUDIT.json").read_text())["checks"].values())
for f in ["go.json","helper.json","strict.json","migration.json","browser.json"]:
    assert json.loads((E/f).read_text())["rc"]==0,f
receipt=(E/"browser.receipt").read_text().splitlines()
suites=[s for s in receipt if s.startswith("suite.") and ".rc=" in s]
assert len(suites)==68 and all(s.endswith("=0") for s in suites),suites
assert "suite.console_pwa_webkit.rc=0" in suites and "suite.console_pwa_real_webkit.rc=0" in suites
for row in json.loads((E/"WEBKIT-MOBILE-HOTFIX.json").read_text()):assert row["rc"]==0,row
for row in json.loads((E/"PWA-COMPAT-KNIFE.json").read_text()):assert row["rc"]==1 and row["replacement_count"]==1 and row["original_red_sentence_found"],row
for n in ["chromium","webkit"]:assert json.loads((E/("pwa-compat-final-"+n+".json")).read_text())["rc"]==0
for name in ["fresh-fresh","fresh-repeat","upgrade-upgrade","upgrade-repeat"]:
    x=json.loads((E/(name+".json")).read_text());assert x["sqlite_count"]==83 and x["pg_count"]==23 and x["both_fields_roundtrip"],name
x=json.loads((E/"upgrade-baseline.json").read_text());assert x["sqlite_count"]==81 and x["pg_count"]==21
count=0
for line in (D/"SHA256SUMS").read_text().splitlines():
    sha,name=line.split("  ",1);p=D/name
    assert p.is_file() and hashlib.sha256(p.read_bytes()).hexdigest()==sha,name
    count+=1
assert "PENDING" not in (D/"REPORT.md").read_text()
print("VERIFY rc0 files="+str(count)+" source="+source+" merges=5 browser=68 migration=fresh+upgrade")
