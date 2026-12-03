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
# Verify every completed task in retained changes and this closeout archive batch.
root=Path.cwd();taskfiles=list((root/"openspec/changes").glob("*/tasks.md"))
for c in d["changes"]:
 if c["archive"]:taskfiles.append(root/"openspec/changes/archive"/("2026-12-03-"+c["change"])/"tasks.md")
lines=0;taskchecks=0
for p in sorted(taskfiles):
 for no,line in enumerate(p.read_text().splitlines(),1):
  if not line.startswith("- [x]"):continue
  lines+=1;coords=re.findall(r"(docs/[A-Za-z0-9._/-]+)\s+@\s+([0-9a-f]{40})",line)
  if not coords:missing.append({"taskfile":str(p.relative_to(root)),"line":no,"error":"no concrete report coordinate"})
  for path,commit in coords:
   taskchecks+=1;ok=subprocess.run(["git","cat-file","-e",commit+":"+path],capture_output=True).returncode==0
   print(("OK task " if ok else "MISSING task ")+str(p.relative_to(root))+":"+str(no)+" "+commit+":"+path)
   if not ok:missing.append({"path":path,"commit":commit})
print("TASK_SUMMARY completed_lines=%d checked=%d"%(lines,taskchecks))
print("SUMMARY checked=%d missing=%d"%(len(d["coordinates"])+taskchecks,len(missing)))
raise SystemExit(bool(missing))
