import json, hashlib, sys

def split_after(b, sep=b'\n'):
    parts=[]; start=0
    while True:
        i=b.find(sep,start)
        if i<0:
            parts.append(b[start:]); break
        parts.append(b[start:i+len(sep)]); start=i+len(sep)
    return parts

def make_chunks(text_bytes, max_bytes=16384):
    chunks=[]; buf=b''; fenced=False
    def flush():
        nonlocal buf
        if buf==b'': return
        digest=hashlib.sha256(buf).hexdigest()
        chunks.append({'ordinal':len(chunks),'digest':digest,'text':buf})
        buf=b''
    for line in split_after(text_bytes):
        trim=line.strip()
        if trim.startswith(b'```') or trim.startswith(b'~~~'):
            fenced = not fenced
        if not fenced and line.startswith(b'#'):
            n=0
            while n<len(line) and line[n:n+1]==b'#': n+=1
            if n<=6 and n<len(line) and line[n:n+1]==b' ':
                flush()
        while len(line)>0:
            space=max_bytes-len(buf)
            if space==0:
                flush(); space=max_bytes
            n=len(line)
            if n>space:
                n=space
                while n>0 and (line[n] & 0xC0)==0x80: n-=1
            if n==0:
                flush(); continue
            buf+=line[:n]; line=line[n:]
            if len(buf)==max_bytes: flush()
    flush()
    return chunks

def chunk_id(ent,repo,ref,commit,policy,path,ordinal,digest):
    key=json.dumps([ent,repo,ref,commit,policy,path,ordinal,digest],separators=(',',':'),ensure_ascii=False).encode()
    return hashlib.sha256(key).hexdigest()

if __name__=='__main__':
    root=sys.argv[1]
    corpus=json.load(open(f'{root}/internal/kbpocdemo/fixtures/corpus.json'))
    answers=json.load(open(f'{root}/internal/kbpocdemo/fixtures/answers.json'))
    pins=answers['pins']
    ent='fixture-enterprise'; repo='k3-fixture-repo'
    ok=0; fail=0; results=[]
    for q in answers['questions']:
        for e in q.get('expected',[]):
            ref=e['ref']; path=e['path']; commit=e['commit']
            doc=corpus.get(ref,{}).get(path)
            if doc is None:
                print('MISSING DOC',q['id'],ref,path); fail+=1; continue
            chunks=make_chunks(doc.encode())
            match=None
            for c in chunks:
                v2=chunk_id(ent,repo,ref,commit,'kb-poc-path-v2',path,c['ordinal'],c['digest'])
                if v2==e['chunk']:
                    match=c; break
            if match is None:
                print('V2 SELFCHECK FAIL',q['id'],ref,path,'expected',e['chunk'][:16],'computed',[chunk_id(ent,repo,ref,commit,'kb-poc-path-v2',path,c['ordinal'],c['digest'])[:16] for c in chunks])
                fail+=1
            else:
                v3=chunk_id(ent,repo,ref,commit,'kb-poc-path-v3',path,match['ordinal'],match['digest'])
                results.append({'id':q['id'],'ref':ref,'commit':commit,'path':path,'ordinal':match['ordinal'],'digest':match['digest'],'v2':e['chunk'],'v3':v3})
                ok+=1
    print(f'SELFCHECK ok={ok} fail={fail}')
    json.dump(results,open('/tmp/qw-r72-merge6/derived-v3.json','w'),indent=1)
