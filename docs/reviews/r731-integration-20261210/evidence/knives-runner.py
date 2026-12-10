import hashlib, json, os, subprocess, sys, time

ROOT = "/home/is3/dw-r731-integration"
EV = "/tmp/qw-r731-knives"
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
POSTPARSE = "internal/inboundpost/post.go"
MIGSQL = "internal/store/migrate/migrations/0127_feishu_inbound_post.sql"
SQLITE = "internal/store/sqlite.go"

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
 ("k06", POST, 'case "dispatched":\n\t\treturn model.PrefixDispatchResult{Matched: true}, true, nil',
  'case "dispatched_disabled":\n\t\treturn model.PrefixDispatchResult{Matched: true}, true, nil',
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
 ("k15", [(IDENT, '\t\tvar exists bool\n\t\tif e := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM np_feishu_media_binding WHERE bot_channel_id=$1 AND message_id=$2)`, b.BotChannelID, b.MessageID).Scan(&exists); e != nil {\n\t\t\treturn e\n\t\t}\n\t\tif exists {\n\t\t\tcreated = false\n\t\t\treturn nil\n\t\t}\n', ""), (IDENT, 'ON CONFLICT (bot_channel_id,message_id,image_key) DO NOTHING', "ON CONFLICT (bot_channel_id,message_id,image_key) DO UPDATE SET content_sha=EXCLUDED.content_sha, text_content=EXCLUDED.text_content, parts_json=EXCLUDED.parts_json, state='pending'")],
  "./internal/m8", "TestFeishuPostReplaySwappedContentFirstWins", "SWAP_REPLAY_NOT_SILENT", True),
 ("k16", POST, "\tif len(post.Images) == 0 {\n\t\treturn h.dispatchFeishuInboundTextPost(ctx, msg, post, proof, bs, now)\n\t}",
  "\tif len(post.Images) == 0 {\n\t\tbody := post.PureText()\n\t\tmsg2 := model.Message{ID: msg.ID, FeishuMsgID: msg.FeishuMsgID, ChatEntityID: msg.BotChannelID + \":personal:\" + msg.SenderOpenID, BotChannelID: msg.BotChannelID, ChatType: model.ChatPersonal, SenderOpenID: msg.SenderOpenID, IngressProvenance: model.IngressFeishuWSAuthenticated, Content: \"{\\\"text\\\":\\\"\" + body + \"\\\"}\", CreatedAt: msg.CreatedAt}\n\t\tresult, e := h.Dispatch(ctx, msg2, body)\n\t\treturn result, true, e\n\t}",
  "./internal/m8", "TestFeishuPostTextOnlyReplayFirstWins", "TEXT_POST_REPLAY_REDISPATCH", True),
 ("k17", IDENT, '\t\t// Unified (bot,message) first-seen arbitration; any error fails closed.\n\t\tif _, e := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, mediaMessageLockID(b.BotChannelID, b.MessageID)); e != nil {\n\t\t\treturn e\n\t\t}\n\t\tvar exists bool\n\t\tif e := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM np_feishu_media_binding WHERE bot_channel_id=$1 AND message_id=$2)`, b.BotChannelID, b.MessageID).Scan(&exists); e != nil {\n\t\t\treturn e\n\t\t}\n\t\tif exists {\n\t\t\tcreated = false\n\t\t\treturn nil\n\t\t}\n', "",
  "./internal/m8", "TestFeishuPostCrossShapeFirstWins", "ONE_MESSAGE_ONE_FIRST_WIN", True),
 ("k18", IMG, '\tcase "stored":\n\t\tif cur.Kind == "post" {\n\t\t\th.feishuPostDispatch(ctx, bs, *cur)\n\t\t} else {\n\t\t\th.feishuImageDispatch(ctx, bs, *cur)\n\t\t}', '\tcase "stored":\n\t\tif cur.Kind == "post" {\n\t\t\th.feishuPostDownloadAndStore(ctx, bs, *cur)\n\t\t} else {\n\t\t\th.feishuImageDownloadAndStore(ctx, bs, *cur)\n\t\t}',
  "./internal/m8", "TestFeishuPostStoredRecoveryCW1", "STORED_RECOVERY_DOWNLOAD_ZERO", True),
 ("k19", [(POSTPARSE, 'if len(content) > MaxRawBytes {', 'if false && len(content) > MaxRawBytes {'), (POSTPARSE, 'if text.Len() > MaxTextBytes {', 'if false && text.Len() > MaxTextBytes {'), (POSTPARSE, 'if len(p.Template()) > MaxTextBytes {', 'if false && len(p.Template()) > MaxTextBytes {'), (POSTPARSE, 'if len(paragraphs) > MaxParagraphs {', 'if false && len(paragraphs) > MaxParagraphs {'), (POSTPARSE, 'if len(nodes) > MaxNodesPerPara {', 'if false && len(nodes) > MaxNodesPerPara {'), (POSTPARSE, 'if total > MaxTotalNodes {', 'if false && total > MaxTotalNodes {')],
  "./internal/m8", "TestFeishuPostParserLimitsRefuseNoTruncation", "RAW_OVERCAP_NOT_REFUSED", True),
 ("k20", POSTPARSE, '\traw, ok := body["content_v2"]\n\tif ok && isArray(raw) {\n\t\tsource = "content_v2"\n\t} else {', '\traw, ok := body["content"]\n\tif ok && isArray(raw) {\n\t\tsource = "content"\n\t} else {',
  "./internal/m8", "TestFeishuPostContentV2Preferred", "V2_NOT_PREFERRED", True),
 ("k21", POSTPARSE, '\tcase "text", "md":\n\t\treturn str("text"), "", false, nil', '\tcase "text":\n\t\treturn str("text"), "", false, nil\n\tcase "md":\n\t\treturn "", str("text"), true, nil',
  "./internal/m8", "TestFeishuPostMdNoDerivedDownload", "MD_DERIVED_DOWNLOAD_NONZERO", True),
 ("k22", POSTPARSE, '\tdefault:\n\t\treturn "[不支持的内容]", "", false, nil', '\tdefault:\n\t\treturn str("text"), "", false, nil',
  "./internal/m8", "TestFeishuPostUnknownTagClosedSet", "UNKNOWN_TAG_LEAKED", True),
 ("k23", [(POST, 'if msg.ChatType != model.ChatPersonal {\n\t\treturn reply(feishuPostRefuseGroup)\n\t}', 'if false && msg.ChatType != model.ChatPersonal {\n\t\treturn reply(feishuPostRefuseGroup)\n\t}'), (IMG, 'if p == nil || !p.Verified || msg.ChatType != model.ChatPersonal {', 'if p == nil || !p.Verified {')],
  "./internal/m8", "TestFeishuPostGroupZeroDownloadZeroDispatch", "GROUP_POST_DISPATCHED", True),
 ("k24", POST, '\tif h.feishuPostIsControlCommand(ctx, msg, post.PureText()) {\n\t\treturn reply(feishuPostRefuseCommand)\n\t}', '\tif false && h.feishuPostIsControlCommand(ctx, msg, post.PureText()) {\n\t\treturn reply(feishuPostRefuseCommand)\n\t}',
  "./internal/m8", "TestFeishuPostControlZeroDownloadZeroExec", "CONTROL_POST_EXECUTED", True),
 ("k25", MIGSQL, "kind text NOT NULL DEFAULT 'image'", "kind text NOT NULL DEFAULT 'post'",
  "./internal/store/migrate", "TestFeishuPost0127OldRowDefaults", "OLD_ROW_DEFAULT_NOT_IMAGE", True),
 ("k26", IMG, 'return fmt.Sprintf("[飞书图片1，%s，%d×%d，随本条输入提供]", label, cur.Width, cur.Height)', 'return fmt.Sprintf("[飞书图片1， %s，%d×%d，随本条输入提供]", label, cur.Width, cur.Height)',
  "./internal/m8", "TestSlice1SingleImageBytesUnchanged", "SINGLE_IMAGE_BYTES_CHANGED", True),
 ("k27", HUB, '\t\tlog.Printf("session route decision=%s key_id=%s session=%s client_present=%t conn_seq=%d delivery_id=%s source_message_id=%s message_type=%s",\n\t\t\tdecision, keyID, sessionName, c != nil, connSeq, deliveryID, env.ID, feishuJournalMessageType(ctx))',
  '\t\tlog.Printf("session route decision=%s key_id=%s session=%s client_present=%t conn_seq=%d delivery_id=%s source_message_id=%s",\n\t\t\tdecision, keyID, sessionName, c != nil, connSeq, deliveryID, env.ID)',
  "./internal/m8", "TestFeishuJournalRouteDecisionRecordsMessageType", "JOURNAL_MESSAGE_TYPE_MISSING", False),
 ("k28", HUB, '\tif msg.FeishuReply != nil {\n\t\tctx = withFeishuJournalMessageType(ctx, msg.FeishuReply.MessageType)\n\t}\n', "",
  "./internal/m8", "TestFeishuJournalRouteDecisionRecordsMessageType", "JOURNAL_MESSAGE_TYPE_MISSING", False),
 ("k29", POST, '\tctx = withFeishuJournalMessageType(ctx, firstNonEmpty(cur.Kind, "post"))\n', "",
  "./internal/m8", "TestFeishuJournalMediaDispatchRecordsKind", "JOURNAL_POST_MESSAGE_TYPE_MISSING", True),
 ("k30", IMG, '\tctx = withFeishuJournalMessageType(ctx, firstNonEmpty(cur.Kind, "image"))\n', "",
  "./internal/m8", "TestFeishuJournalMediaDispatchRecordsKind", "JOURNAL_IMAGE_MESSAGE_TYPE_MISSING", True),
 ("R3-TEXT-01", SQLITE, '_, err = tx.ExecContext(ctx,\n\t\t`INSERT OR IGNORE INTO message',
  '_, err = tx.ExecContext(ctx,\n\t\t`INSERT OR REPLACE INTO message',
  "./internal/m8", "TestR3ProbeTextFirstPostSecondWSOneshot", "CROSS_SHAPE_SECOND_CLAIM", False),
 ("R3-TEXT-02", SQLITE, 'return model.ControlTask{}, false, err\n\t}\n\tif affected == 0 {',
  'return model.ControlTask{}, false, err\n\t}\n\tif false && affected == 0 {',
  "./internal/m8", "TestR3ProbeReclaimControlGateWS", "RECLAIM_FORWARD_REDISPATCH", False),
 ("R3-TEXT-03", SQLITE, '_, err = tx.ExecContext(ctx,\n\t\t`INSERT OR IGNORE INTO message',
  '_, err = tx.ExecContext(ctx,\n\t\t`INSERT OR REPLACE INTO message',
  "./internal/m8", "TestR3ProbeTextFirstPostSecondNoBindingNoDownload", "CROSS_SHAPE_SECOND_CLAIM", True),
 ("R3-TEXT-04", [(IDENT, "FROM np_feishu_media_binding WHERE state IN ('pending','stored') AND expires_at>$1",
   "FROM np_feishu_media_binding WHERE state IN ('pending','stored','dispatched') AND expires_at>$1"),
  (IMG, '\tcase "pending":\n', '\tcase "pending", "dispatched":\n')],
  "./internal/m8", "TestR3ProbePostFirstTextSecondDeliveryOnce", "POST_FIRST_TEXT_SECOND_DOWNLOAD_CHANGED", True),
 ("R4-MIG-01", MIGSQL, "ALTER TABLE np_feishu_media_binding ADD COLUMN IF NOT EXISTS parts_json text NOT NULL DEFAULT '';",
  "ALTER TABLE np_feishu_media_binding ADD COLUMN IF NOT EXISTS parts_json text NOT NULL DEFAULT '';\nALTER TABLE np_feishu_media_binding ALTER COLUMN state SET DEFAULT 'stored';",
  "./internal/store/migrate", "TestFeishuPost0127OldSchemaUnchanged", "OLD_COLUMN_SCHEMA_CHANGED", True),
 ("R4-MIG-02", MIGSQL, "ALTER TABLE np_feishu_media_binding ADD COLUMN IF NOT EXISTS parts_json text NOT NULL DEFAULT '';",
  "ALTER TABLE np_feishu_media_binding ADD COLUMN IF NOT EXISTS parts_json text NOT NULL DEFAULT '';\nDROP INDEX IF EXISTS np_feishu_media_binding_expiry;",
  "./internal/store/migrate", "TestFeishuPost0127OldSchemaUnchanged", "OLD_INDEX_SCHEMA_CHANGED", True),
]

def run_test(pkg, pattern, pg, logfile):
    env = dict(PGENV if pg else BASEENV)
    with open(logfile, "w") as out:
        p = subprocess.run(["/tmp/r65-official-toolchain/golang.org/toolchain@v0.0.1-go1.22.2.linux-amd64/bin/go", "test", pkg, "-run", "^" + pattern + "$",
                            "-count=1", "-p=1", "-timeout", "6m", "-v"],
                           cwd=ROOT, env=env, stdout=out, stderr=subprocess.STDOUT)
    return p.returncode

results = []
only = set(sys.argv[1].split(",")) if len(sys.argv) > 1 else None
metaname = "knives.meta" if only is None else "knives-r3r4.meta"
meta = open(EV + "/" + metaname, "w")
meta.write(time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()) + "\n")
meta.write(open("/proc/loadavg").read())
meta.flush()
for entry in KNIVES:
    kid = entry[0]
    rel = entry[1]
    if isinstance(rel, str):
        sites = [(rel, entry[2], entry[3])]
        pkg, pattern, assertion, pg = entry[4], entry[5], entry[6], entry[7]
    else:
        sites = rel
        pkg, pattern, assertion, pg = entry[2], entry[3], entry[4], entry[5]
    if only is not None and kid not in only:
        continue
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
