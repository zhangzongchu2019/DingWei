from pathlib import Path
import os, subprocess, json
ROOT=Path('/home/is3/work/dingwei-r53-review')
OUT=Path('/tmp/k31-repotree-gates/backend-knives')
OUT.mkdir(parents=True,exist_ok=True)

def replace(path,old,new):
    p=ROOT/path
    s=p.read_text()
    if old not in s:
        raise RuntimeError(f'mutation anchor missing: {path}: {old[:100]}')
    p.write_text(s.replace(old,new,1))

def mutation(name, edits, package, test, expected, pg=False):
    originals={}
    try:
        for path,old,new in edits:
            p=ROOT/path
            if path not in originals: originals[path]=p.read_text()
            replace(path,old,new)
        env=os.environ.copy()
        if pg:
            env.update(HUB_TEST_PG_STRICT='1',HUB_TEST_PG_SKIP_OK='0')
        cmd=['go','test','-count=1',package,'-run',test,'-v']
        r=subprocess.run(cmd,cwd=ROOT,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,timeout=180)
        log=r.stdout
        (OUT/(name+'.log')).write_text(log)
        (OUT/(name+'.rc')).write_text(str(r.returncode)+'\n')
        ok=r.returncode!=0 and expected in log
        print(f'{name}: rc={r.returncode} expected={expected!r} valid_red={ok}',flush=True)
        return {'name':name,'rc':r.returncode,'expected':expected,'valid_red':ok,'command':' '.join(cmd)}
    finally:
        for path,s in originals.items():
            (ROOT/path).write_text(s)

cases=[
('acl-default-zero',[
 ('internal/repotree/grants.go','if !allowed {','if false {')],
 './internal/repotree','^TestPGGrantDefaultZeroAndDirectLifecycle$','default grant is not zero',True),
('ag-generation-binding',[
 ('internal/repotree/grants.go','ag.generation=g.subject_generation AND ag.dissolved_at IS NULL','ag.dissolved_at IS NULL'),
 ('internal/repotree/grants.go','ag.generation=g.subject_generation AND ag.dissolved_at IS NULL','ag.dissolved_at IS NULL')],
 './internal/repotree','^TestPGGrantAGGenerationMembershipExpiryAndDissolution$','invalid AG still authorizes internal member',True),
('external-seat-ag-binding',[
 ('internal/repotree/grants.go'," AND seat.ag_code=ag.code AND seat.ag_generation=ag.generation",'')],
 './internal/repotree','^TestPGGrantExternalSeatMustMatchCurrentAGGeneration$','seat rebound to another AG retained the old AG grant',True),
('path-traversal',[
 ('internal/repotree/git.go','if part == "" || part == "." || part == ".." {','if part == "" || part == "." {')],
 './internal/repotree','^TestLocalGitPathAndModeBoundaries$','path "../secret" accepted'),
('size-declared-actual',[
 ('internal/repotree/service.go','if int64(len(raw)) != entry.Size {','if false {')],
 './internal/repotree','^TestLocalGitRejectsDeclaredActualSizeMismatch$','size mismatch returned content'),
('nul-binary-gate',[
 ('internal/repotree/service.go','!utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0','!utf8.Valid(raw) || bytes.IndexByte(raw, 0) == -2')],
 './internal/repotree','^TestLocalGitBinaryAndSizeBoundaries$','nul.bin binary gate'),
('cursor-context-binding',[
 ('internal/repotree/cursor.go','p.RepoID != repoID || p.Commit != commit || p.Dir != dir','p.RepoID != repoID || p.Dir != dir')],
 './internal/repotree','^TestCursorBindingIntegrityAndFreshness$','cross-commit cursor accepted'),
('cursor-hmac',[
 ('internal/repotree/cursor.go','if !hmac.Equal(given, mac.Sum(nil)) {','if false {')],
 './internal/repotree','^TestCursorBindingIntegrityAndFreshness$','valid-JSON tampering did not fail at HMAC integrity'),
('cursor-ttl',[
 ('internal/repotree/cursor.go','if now.Unix()-p.Iat > int64(cursorTTL/time.Second) {','if false {')],
 './internal/repotree','^TestCursorBindingIntegrityAndFreshness$','expired cursor accepted'),
('second-authorization',[
 ('internal/repotree/service.go','return s.auth.Authorize(ctx, actor, repoID, s.now())','return nil')],
 './internal/repotree','^TestSlowReadRevocationDropsBytes$','revocation after slow read returned bytes'),
('authorization-before-304',[
 ('internal/m8/console_repotree.go','''	page, err := h.RepoTree.ListDir(r.Context(), actor, q.Get("repo"), q.Get("commit"), q.Get("dir"), q.Get("cursor"), limit)
''','''	if match := strings.TrimSpace(r.Header.Get("If-None-Match")); match != "" && match == repoTreeETag(q.Get("commit"), q.Get("dir"), q.Get("cursor"), limit) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	page, err := h.RepoTree.ListDir(r.Context(), actor, q.Get("repo"), q.Get("commit"), q.Get("dir"), q.Get("cursor"), limit)
''')],
 './internal/m8','^TestRepoTreeHTTPAuthorizationPrecedesConditional304$','revoked conditional request became 304, want 403'),
('pin-active-budget',[
 ('internal/repotree/pin.go','if active >= maxActivePins {','if false {')],
 './internal/repotree','^TestPinConcurrentAndResidualBudgets$','ninth active pin accepted'),
('pin-total-budget',[
 ('internal/repotree/pin.go','if len(pins) >= maxTotalPins {','if false {')],
 './internal/repotree','^TestPinTotalBudgetWithOnlyResidual$','65th residual-only pin accepted'),
('grant-same-origin',[
 ('internal/m8/console_repotree.go','if err != nil || !trustedorigin.AuthorityMatches(origin.Host, r.Host, len(h.TrustedOrigins) > 0) || origin.User != nil || origin.RawQuery != \"\" || origin.Fragment != \"\" || origin.Path != \"\" || (origin.Scheme != \"https\" && origin.Scheme != \"http\") || !h.originAllowed(r.Header.Get(\"Origin\"), h.PublicOrigin == \"\" || r.Header.Get(\"Origin\") == h.PublicOrigin, len(r.Header.Values(\"Origin\"))) || r.Header.Get(\"Sec-Fetch-Site\") == \"cross-site\" || r.Header.Get(\"Content-Type\") != \"application/json\" || r.URL.RawQuery != \"\" {','if origin == nil && err == nil && !trustedorigin.AuthorityMatches("", "", false) {')],
 './internal/m8','^TestRepoTreeGrantMutationRequiresSameOriginJSON$','unsafe mutation reached status 503, want 403'),
('manifest-half-write-barrier',[
 ('internal/repotree/mirror.go','''	return rename(tmpName, path)
}''','''	if err = os.WriteFile(path, nil, mode); err != nil {
		return err
	}
	if err = rename(tmpName, path); err != nil {
		return err
	}
	return os.WriteFile(path, raw, mode)
}''')],
 './internal/repotree','^TestAtomicWriteReaderNeverObservesTruncatedPublication$','reader observed a partial publication'),
('manifest-architecture-writer-reader',[
 ('internal/repotree/git.go','prefix := "refs/dw-staging/" + strconv.FormatUint(gen, 10)','prefix := "refs"'),
 ('internal/repotree/git.go','if !strings.HasPrefix(prefix, "refs/dw-staging/") {','if prefix != "refs/heads" && !strings.HasPrefix(prefix, "refs/dw-staging/") {'),
 ('internal/repotree/mirror.go','''	published, publishedRaw, err := readManifest(filepath.Join(root, "dw-published.json"), repoID)
	if err != nil {
		return snapshot{}, err
	}
''','''	published, publishedRaw, err := readManifest(filepath.Join(root, "dw-published.json"), repoID)
	if err != nil {
		return snapshot{}, err
	}
	liveRefs, liveErr := (LocalGit{}).listRefs(context.Background(), root, "refs/heads")
	if liveErr != nil {
		return snapshot{}, liveErr
	}
	published.Branches = make(map[string]string)
	for _, ref := range liveRefs {
		published.Branches[strings.TrimPrefix(ref.Name, "refs/heads/")] = ref.OID
	}
'''),
 ('internal/repotree/sync_test.go','filepath.Join(f.root, "refs", "dw-staging", strconv.FormatUint(before.Gen+1, 10), "heads")','filepath.Join(f.root, "refs", "heads")')],
 './internal/repotree','^TestSyncPartialFetchNeverPublishesMixedGeneration$','reader observed partially fetched branch'),
]
results=[]
for case in cases:
    results.append(mutation(*case))
(OUT/'summary.json').write_text(json.dumps(results,ensure_ascii=False,indent=2)+'\n')
if not all(x['valid_red'] for x in results):
    raise SystemExit(1)
