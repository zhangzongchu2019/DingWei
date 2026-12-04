from pathlib import Path
import subprocess,json,hashlib,lzma,concurrent.futures,re,datetime,gzip
E=Path('/data/ai-dev-data/local-run-artifacts/coder56solzzc/p2bc-system-dependency-audit-20261204');S=Path('/data/ai-dev-data/c56-p2bc-dependency-audit');D=Path('/tmp/wt-coder56-delivery-backlog-p2bc-20261203/docs/reviews/helper-progress-close-r2-followup-20261204/evidence');base='https://archive.ubuntu.com/ubuntu';jobs=[('dists/'+suite+'/InRelease',suite+'-InRelease')for suite in ['noble','noble-updates','noble-security']]+[('dists/'+suite+'/'+component+'/binary-amd64/Packages.xz',suite+'-'+component+'-Packages.xz')for suite in ['noble','noble-updates']for component in ['main','universe']]
def get(pair):
 rel,name=pair;cmd=['curl','--fail','--location','--retry','1','--connect-timeout','15','--max-time','100','--silent','--show-error','--dump-header',str(E/(name+'.headers')),base+'/'+rel,'-o',str(S/name)];start=datetime.datetime.now(datetime.timezone.utc).isoformat();r=subprocess.run(cmd,text=True,capture_output=True);(E/(name+'.download.stderr')).write_text(r.stderr);return {'relative_url':rel,'url':base+'/'+rel,'file':name,'rc':r.returncode,'start':start,'end':datetime.datetime.now(datetime.timezone.utc).isoformat()}
with concurrent.futures.ThreadPoolExecutor(max_workers=4)as pool:results=list(pool.map(get,jobs))
(E/'metadata-download-results.json').write_text(json.dumps(results,indent=2));assert all(x['rc']==0 for x in results),results
fingerprints={};release={}
for suite in ['noble','noble-updates','noble-security']:
 p=S/(suite+'-InRelease');r=subprocess.run(['gpgv','--homedir',str(S/'gpg-home'),'--keyring','/usr/share/keyrings/ubuntu-archive-keyring.gpg','--status-fd','1',str(p)],text=True,capture_output=True);(E/(suite+'-gpgv.stdout')).write_text(r.stdout);(E/(suite+'-gpgv.stderr')).write_text(r.stderr);assert r.returncode==0,r.stderr;fingerprints[suite]=[l.split()[2] for l in r.stdout.splitlines() if l.startswith('[GNUPG:] VALIDSIG ')];assert fingerprints[suite];(E/(suite+'-InRelease')).write_bytes(p.read_bytes());release[suite]=p.read_text()
origins={}
for n in ['webkit-apt-install.log.gz','webkit-flite-install.log.gz']:
 for l in gzip.decompress((D/n).read_bytes()).decode().splitlines():
  m=re.match(r'^Get:\d+ (https://\S+) (\S+) \S+ (\S+) (\S+) (\S+) \[',l)
  if m:origins[m[3]]={'base_url':m[1],'suite_component':m[2],'architecture':m[4],'version':m[5],'original_get_line':l}
changes=json.loads((D/'installed-library-changes.json').read_text())['changes'];assert len(changes)==57 and set(origins)=={x['package'] for x in changes},(len(origins),len(changes));paragraphs={};indexproof=[]
for suite in ['noble','noble-updates']:
 for component in ['main','universe']:
  name=suite+'-'+component+'-Packages.xz';p=S/name;data=p.read_bytes();sha=hashlib.sha256(data).hexdigest();rel=component+'/binary-amd64/Packages.xz';matches=[l.split() for l in release[suite].split('SHA256:\n',1)[1].splitlines() if l.strip().endswith(' '+rel)];assert len(matches)==1;assert matches[0][0]==sha and int(matches[0][1])==len(data)
  indexproof.append({'url':base+'/dists/'+suite+'/'+rel,'sha256':sha,'bytes':len(data),'InRelease':suite+'-InRelease','signer_fingerprints':fingerprints[suite]})
  wanted={p:o for p,o in origins.items()if o['suite_component']==suite+'/'+component}
  for paragraph in lzma.decompress(data).decode().split('\n\n'):
   fields={l.split(': ',1)[0]:l.split(': ',1)[1] for l in paragraph.splitlines() if ': ' in l and not l.startswith(' ')}
   if fields.get('Package') in wanted and fields.get('Version')==wanted[fields['Package']]['version']:
    key=fields['Package'];paragraphs[key]=fields;(E/(key+'.package-index.stanza')).write_text(paragraph+'\n\n')
assert set(paragraphs)==set(origins), sorted(set(origins)-set(paragraphs))
rows=[]
for c in changes:
 o=origins[c['package']];f=paragraphs[c['package']];suite=o['suite_component'].split('/')[0];rows.append({**c,'change':'new' if c['before'] is None else 'updated','source_url':o['base_url']+'/'+f['Filename'],'deb_sha256_from_signed_index':f['SHA256'],'suite_component':o['suite_component'],'architecture':o['architecture'],'original_get_line':o['original_get_line'],'current_metadata_signer_fingerprints':fingerprints[suite],'origin_evidence':'historical apt Get line gives exact suite/name/version; filename and SHA resolved in currently revalidated signed index','historical_exact_InRelease_preserved':False})
(E/'packages-full-source-register.json').write_text(json.dumps(rows,ensure_ascii=False,indent=2));(E/'signed-index-proof.json').write_text(json.dumps({'verified_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'fingerprints':fingerprints,'indexes':indexproof,'qualification':'installation-time isolated indexes were removed with scratch at09:31; these are current independently reverified metadata, not retroactively labelled historical saved signatures'},indent=2));print('REGISTER_OK',len(rows),'new',sum(x['change']=='new'for x in rows),'updated',sum(x['change']=='updated'for x in rows),fingerprints,flush=True)
