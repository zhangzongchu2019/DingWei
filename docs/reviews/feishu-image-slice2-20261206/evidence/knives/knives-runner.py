import hashlib, json, os, subprocess, sys, time

ROOT = "/home/is3/dw-feishu-s2impl"
EV = ROOT + "/docs/reviews/feishu-image-slice2-20261206/evidence/knives"
os.makedirs(EV, exist_ok=True)
H = subprocess.run(["mktemp", "-d", "/tmp/qws2h.XXXX"], capture_output=True, text=True).stdout.strip()
T = subprocess.run(["mktemp", "-d", "/tmp/qws2t.XXXX"], capture_output=True, text=True).stdout.strip()
os.symlink("/home/is3/.embedded-postgres-go", H + "/.embedded-postgres-go") if not os.path.exists(H + "/.embedded-postgres-go") else None
BASEENV = {
    "PATH": "/tmp/qwen-defguide-venv/bin:/usr/local/bin:/usr/bin:/bin",
    "HOME": H, "TMPDIR": T, "GOPATH": "/home/is3/go",
    "GOMODCACHE": "/home/is3/go/pkg/mod", "GOCACHE": "/home/is3/.cache/go-build",
    "GOTOOLCHAIN": "local", "GOFLAGS": "-mod=readonly", "GOPROXY": "off",
    "GOSUMDB": "off", "GOMAXPROCS": "2", "LANG": "C.UTF-8", "TZ": "UTC",
}
PGENV = dict(BASEENV, HUB_TEST_PG_STRICT="1", HUB_TEST_PG_SKIP_OK="0",
             PGTEST_BIN="/tmp/qwen-b1-canon/wrap/pgtest-cache-wrapper.sh")

POST = "internal/m8/feishu_inbound_post.go"
IMG = "internal/m8/feishu_inbound_image.go"
TRANS = "internal/m8/feishu_media_transport.go"
HUB = "internal/m8/hub.go"
MAN = "internal/inboundimage/manifest_v2.go"
IDENT = "internal/identity/feishu_inbound_media.go"

KNIVES = [
 ("k01", IMG, "if h.FeishuInboundPostEnabled && inboundpost.LooksLikePost(msg.Content) {",
  "if false && h.FeishuInboundPostEnabled && inboundpost.LooksLikePost(msg.Content) {",
  "./internal/m8", "TestFeishuPostHappyPathOnceAndReplaySilent", "POST_ACCEPT_ACK_LOST", True),
 ("k02", HUB, "\ttext = normalizeLeadingFullWidthHash(text)\n", "",
  "./internal/m8", "TestParseSelectorFullWidth", "FULLWIDTH_SELECTOR", False),
 ("k03", POST, "body := inboundpost.RenderTemplate(cur.TextContent, placeholders)",
  'body := "〔post〕" + inboundpost.RenderTemplate(cur.TextContent, placeholders)',
  "./internal/m8", "TestFeishuPostFullWidthSelectorRoutes", "FW_SELECTOR_NOT_STRIPPED", True),
 ("k04", POST, "if sk.Position > feishuPostProcessPositions {",
  "if false && sk.Position > feishuPostProcessPositions {",
  "./internal/m8", "TestFeishuPostOverCapPartial", "OC_FIFTH_NOT_OVERCAP", True),
 ("k05", POST, "placeholders[p.Position] = feishuPostFailedPlaceholder(p.Position, p.Reason)",
  'placeholders[p.Position] = ""',
  "./internal/m8", "TestFeishuPostPartialDownloadFailureKeepsText", "PARTIAL_FAILED_PLACEHOLDER_MISSING", True),
 ("k06", POST, 'case "dispatched":\n\t\t\treturn model.PrefixDispatchResult{Matched: true}, true, nil',
  'case "dispatched_disabled":\n\t\t\treturn model.PrefixDispatchResult{Matched: true}, true, nil',
  "./internal/m8", "TestFeishuPostHappyPathOnceAndReplaySilent", "POST_REPLAY_NOT_SILENT", True),
 ("k07", TRANS, 'if part == nil {\n\t\t\tmeta["error"] = "not_authorized"\n\t\t\treturn response\n\t\t}',
  'if part == nil {\n\t\t\tpart = &payload.Parts[0]\n\t\t}',
  "./internal/m8", "TestFeishuPostChunkCrossBindingAssetRefused", "POST_CHUNK_CROSS_PART_NOT_REFUSED", True),
 ("k08", POST, 'proof, ok := feishuImageProof(msg)\n\tif !ok {\n\t\th.feishuImageDenyAudit("feishu_post_proof")\n\t\treturn reply(feishuImageRefuseIdentity)\n\t}',
  'proof, ok := feishuImageProof(msg)\n\tif !ok {\n\t\tproof = &model.FeishuAccountProof{Tenant: "tenant", App: "app", ContentSHA: strings.Repeat("0", 64)}\n\t}',
  "./internal/m8", "TestFeishuPostProofGateRefused", "POST_PROOF_GATE_NOT_ENFORCED", True),
 ("k09", TRANS, "if desc.IsPost {\n\t\tif !negotiatedV2 {",
  "if desc.IsPost {\n\t\tif false && !negotiatedV2 {",
  "./internal/m8", "TestFeishuPostV1SeatTextPreserved", "V1_UNSUPPORTED_PLACEHOLDER_MISSING", True),
 ("k10", TRANS, '\t\t\tenv.Body = body',
  '\t\t\tenv.Body = feishuImageUnsupportedPlaceholder',
  "./internal/m8", "TestFeishuPostV1SeatTextPreserved", "V1_TEXT_LOST", True),
 ("k11", IMG, "if msg.FeishuReply != nil || feishuTextContent(msg.Content) {",
  "if feishuTextContent(msg.Content) {",
  "./internal/m8", "TestFeishuPostReplyChannelPassthrough", "POST_REPLY_INTERCEPTED", True),
 ("k12", IMG, "if h.FeishuInboundPostEnabled && inboundpost.LooksLikePost(msg.Content) {",
  "if inboundpost.LooksLikePost(msg.Content) {",
  "./internal/m8", "TestFeishuPostFlagOffZeroChange", "FLAG_OFF_POST_REFUSE", True),
 ("k13", POST, "if r, ok := cache[sk.ImageKey]; ok {",
  "if r, ok := cache[sk.ImageKey]; ok && false {",
  "./internal/m8", "TestFeishuPostSharedKeySingleDownload", "DUP_DOWNLOAD_COUNT", True),
 ("k14", MAN, 'return bytes.TrimRight(buf.Bytes(), "\\n")', "return buf.Bytes()",
  "./internal/inboundimage", "TestManifestV2CanonicalBytesPinned", "canonical bytes mismatch", False),
 ("k15", IDENT, "ON CONFLICT (bot_channel_id,message_id,image_key) DO NOTHING",
  "ON CONFLICT (bot_channel_id,message_id,image_key) DO UPDATE SET content_sha=EXCLUDED.content_sha, text_content=EXCLUDED.text_content, parts_json=EXCLUDED.parts_json, state='pending'",
  "./internal/m8", "TestFeishuPostReplaySwappedContentFirstWins", "SWAP_REPLAY_NOT_SILENT", True),
 ("k16", POST, "ID: msg.ID, FeishuMsgID: msg.FeishuMsgID,",
  'ID: msg.ID + "-" + randomHex(4), FeishuMsgID: msg.FeishuMsgID + "-" + randomHex(4),',
  "./internal/m8", "TestFeishuPostTextOnlyNoBinding", "TEXT_POST_REPLAY_REDISPATCH", True),
]

def run_test(pkg, pattern, pg, logfile):
    env = dict(PGENV if pg else BASEENV)
    with open(logfile, "w") as out:
        p = subprocess.run(["/usr/bin/go", "test", pkg, "-run", "^" + pattern + "$",
                            "-count=1", "-p=1", "-timeout", "6m", "-v"],
                           cwd=ROOT, env=env, stdout=out, stderr=subprocess.STDOUT)
    return p.returncode

results = []
only = set(sys.argv[1].split(",")) if len(sys.argv) > 1 else None
metaname = "knives.meta" if only is None else "knives-fix.meta"
meta = open(EV + "/" + metaname, "w")
meta.write(time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()) + "\n")
meta.write(open("/proc/loadavg").read())
meta.flush()
for kid, rel, old, new, pkg, pattern, assertion, pg in KNIVES:
    if only is not None and kid not in only:
        continue
    sites = [(rel, old, new)] if isinstance(rel, str) else rel
    originals = {}
    site_error = False
    for srel, sold, snew in sites:
        path = os.path.join(ROOT, srel)
        if path not in originals:
            blob = open(path, "rb").read()
            originals[path] = (blob, hashlib.sha256(blob).hexdigest())
        text = open(path, "rb").read().decode("utf-8")
        count = text.count(sold)
        if count != 1:
            meta.write(f"{kid} SKIP_MUTATION_SITE {srel} count={count}\n"); meta.flush()
            site_error = True
            break
        open(path, "w").write(text.replace(sold, snew, 1))
    if site_error:
        for path, (blob, _sha) in originals.items():
            open(path, "wb").write(blob)
        results.append((kid, "SITE_ERROR", 0)); continue
    redlog = f"{EV}/{kid}-red.log"
    rc = run_test(pkg, pattern, pg, redlog)
    body = open(redlog).read()
    hit = assertion in body
    restored = True
    for path, (blob, sha) in originals.items():
        open(path, "wb").write(blob)
        restored = restored and hashlib.sha256(open(path, "rb").read()).hexdigest() == sha
    status = "RED_OK" if (rc != 0 and hit and restored) else "PROBLEM"
    meta.write(f"{kid} {status} rc={rc} assertion_hit={hit} restored={restored} target={pattern}\n")
    meta.flush()
    results.append((kid, status, rc))
    if not pg and rc != 0 and hit:
        greenlog = f"{EV}/{kid}-green.log"
        grc = run_test(pkg, pattern, False, greenlog)
        meta.write(f"{kid} GREEN_RESTORED rc={grc}\n"); meta.flush()
meta.write(time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()) + "\n")
meta.write(open("/proc/loadavg").read())
meta.close()
import shutil
shutil.rmtree(H, ignore_errors=True); shutil.rmtree(T, ignore_errors=True)
print(json.dumps(results))
