from pathlib import Path
import subprocess,json,io,re,datetime
p=Path('/tmp/r67-integration-gates');root='/tmp/wt-coder-r67-integration-20261126';r=json.loads((p/'occupancy-refs.json').read_text());ids=sorted({x[0] for x in r['all']});status=subprocess.run(['git','cat-file','--batch-check'],cwd=root,input='\n'.join(ids)+'\n',text=True,capture_output=True,check=True).stdout.splitlines();available={l.split()[0] for l in status if not l.endswith(' missing')};recent={x[0] for x in r['recent']};assert recent<=available,'recent objects unavailable'
paths=['VERSION','internal/version/version.go','tools/sessionhelper/sessionhelper/__init__.py'];queries=[(sha,path) for sha in sorted(available) for path in paths];data=('\n'.join(sha+':'+f for sha,f in queries)+'\n').encode();out=subprocess.run(['git','cat-file','--batch'],cwd=root,input=data,capture_output=True,check=True).stdout;stream=io.BytesIO(out);values={sha:{} for sha in available};hits=[]
for sha,path in queries:
 header=stream.readline().decode().rstrip('\n')
 if header.endswith(' missing'):values[sha][path]=None;continue
 oid,kind,size=header.split();body=stream.read(int(size)).decode('utf-8','replace');assert stream.read(1)==b'\n'
 if path=='VERSION':v=body.strip()
 else:
  pattern=r'^\s*(?:const\s+)?Version\s*=\s*"([0-9.]+)"' if path.endswith('.go') else r'^__version__\s*=\s*[\x22\x27]([0-9.]+)'
  m=re.search(pattern,body,re.M);v=m.group(1) if m else None
 values[sha][path]=v
 if v=='0.2.3.49':hits.append({'sha':sha,'path':path,'refs':[x[1] for x in r['all'] if x[0]==sha]})
result={'utc':datetime.datetime.now(datetime.timezone.utc).isoformat(),'target':'0.2.3.49','remote_ref_names':len(r['all']),'unique_heads':len(ids),'available_head_trees_scanned':len(available),'recent_release_refs':len(r['recent']),'recent_unique_heads':len(recent),'recent_coverage_complete':True,'unfetched_historical_heads':len(set(ids)-available),'hits':hits,'scope_note':'全部远端ref名称及可取树；20261123起/发布相关99引用均已取全。未声称抓取所有历史分支树。','values':values,'recent_refs':r['recent']};(p/'VERSION-OCCUPANCY.json').write_text(json.dumps(result,ensure_ascii=False,indent=2)+'\n');print(json.dumps({k:v for k,v in result.items() if k not in ('values','recent_refs')},ensure_ascii=False));assert not hits,'version already occupied'
