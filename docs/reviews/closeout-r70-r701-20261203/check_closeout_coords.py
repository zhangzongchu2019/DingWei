#!/usr/bin/env python3
"""Supplement canonical checker with all closeout coordinates, including docs/ops."""
import json,subprocess,re
from pathlib import Path
p=Path(__file__).with_name("RECONCILIATION.json")
d=json.loads(p.read_text());missing=[]
for c in d["coordinates"]:
 ok=bool(re.fullmatch(r"[0-9a-f]{40}",c["commit"])) and subprocess.run(["git","cat-file","-e",c["commit"]+":"+c["path"]],capture_output=True).returncode==0
 print(("OK " if ok else "MISSING ")+c["commit"]+":"+c["path"])
 if not ok:missing.append(c)
print("SUMMARY checked=%d missing=%d"%(len(d["coordinates"]),len(missing)))
raise SystemExit(bool(missing))
