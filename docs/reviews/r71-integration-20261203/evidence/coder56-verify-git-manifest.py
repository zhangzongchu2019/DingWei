import sys,subprocess,hashlib,io,json
repo,root=sys.argv[1:3];tip=subprocess.check_output(['git','rev-parse','HEAD'],cwd=repo,text=True).strip();manifest=subprocess.check_output(['git','show',tip+':'+root+'/SHA256SUMS'],cwd=repo,text=True);rows=[x.split('  ',1) for x in manifest.splitlines()];assert all(len(x)==2 and len(x[0])==64 and not x[1].startswith('/') and '..' not in x[1].split('/') for x in rows)
queries=''.join(tip+':'+root+'/'+p+'\n' for _,p in rows).encode();raw=io.BytesIO(subprocess.check_output(['git','cat-file','--batch'],cwd=repo,input=queries))
for expected,path in rows:
 h=raw.readline().decode().split();assert len(h)==3 and h[1]=='blob',(path,h);b=raw.read(int(h[2]));assert raw.read(1)==b'\n';assert hashlib.sha256(b).hexdigest()==expected,path
assert not raw.read();print(json.dumps({'commit':tip,'root':root,'verified':len(rows),'failed':0,'method':'committed Git blobs via cat-file batch; no working-tree substitution'}))
