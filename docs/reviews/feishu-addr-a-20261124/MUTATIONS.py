"""对现有文件使用 Go overlay，不修改被审树；每刀检查替换次数与业务红句。"""
from pathlib import Path
import concurrent.futures,datetime,hashlib,json,os,subprocess,sys,time
R=Path(__file__).resolve().parents[3]
G=Path(sys.argv[1]).resolve();G.mkdir(parents=True,exist_ok=True)
E=json.loads(Path(sys.argv[2]).read_text())
A='internal/m8/feishu_return_address.go';F='internal/m8/feishu_reply_route.go';M='internal/m8/amr.go'
# id, path, exact old, new, test selection, required business failure marker
K=[
 ('K01-visible-hook',A,'env.Body = h.feishuReturnBody(msg, target.KeyID, env.Body)','_ = msg','TestFeishuReturnDispatchPaths','FRA-001'),
 ('K02-authenticated-ingress',A,'!trustedViewUnlockIngress(msg.IngressProvenance) ||','false ||','TestFeishuReturnAddressTrustedBody/untrusted','FRA-002'),
 ('K03-native-only',A,'!feishuStickyInProcess() ||','false ||','TestFeishuReturnAddressTrustedBody/FCS-relay','FRA-002'),
 ('K04-private-only',A,'msg.ChatType != model.ChatPersonal ||','false ||','TestFeishuReturnAddressTrustedBody/group','FRA-002'),
 ('K05-raw-text-shape',A,'len(content) != 1 ||','false ||','TestFeishuReturnAddressTrustedBody/extra-forward-fields','FRA-002'),
 ('K06-forward-proof',A,'msg.FeishuReply != nil && msg.FeishuReply.MessageType != "text"','false','TestFeishuReturnAddressTrustedBody/forward-metadata','FRA-002'),
 ('K07-owner-binding',A,'source.KeyID != target.KeyID ||','false ||','TestFeishuReturnAddressTrustedBody/owner-mismatch','FRA-002'),
 ('K08-sender-binding',A,'source.OpenID != msg.SenderOpenID ||','false ||','TestFeishuReturnAddressTrustedBody/spoofed-from','FRA-002'),
 ('K09-bot-binding',A,'source.BotName != h.botName(msg.BotChannelID)','false','TestFeishuReturnAddressTrustedBody/spoofed-bot','FRA-002'),
 ('K10-literal-grammar',A,'len(value) <= 512 && loc != nil && loc[0] == 0 && loc[1] == len(value)','loc != nil','TestFeishuReturnLiteralSyntax','FRA-002'),
 ('K11-header-once',A,'strings.HasPrefix(body, prefix)','false','TestFeishuReturnAddressTrustedBody','FRA-001 address header duplicated'),
 ('K12-atomic-scan',M,'scanLine := amrLiteralScanLine(line)','scanLine := line','TestFeishuReturnAMRLiterals','FRA-004'),
 ('K13-feedback-literal',M,'strings.ContainsAny(amrLiteralScanLine(line), "@#")','strings.ContainsAny(line, "@#")','TestFeishuReturnAMRLiterals/raw','FRA-004 literal produced spurious notice'),
 ('K14-left-boundary',A,'!feishuLiteralBoundary(before)','false && !feishuLiteralBoundary(before)','TestFeishuReturnAMRAmbiguityUnchanged','FRA-005'),
 ('K15-fourth-part',A,"after == '#' ||",'false ||','TestFeishuReturnAMRAmbiguityUnchanged','FRA-005'),
 ('K16-fr1-canonical-body',F,'text = h.feishuReturnBody(msg, AgentKeyID(u.UserIDLC()), text)','text = originalText','TestFeishuReturnFR1CanonicalAndLegacy/new','FRA-003 body representation'),
 ('K17-fr1-hmac-body',F,'Text: text + "\\x00" + r.ContentSHA','Text: originalText + "\\x00" + r.ContentSHA','TestFeishuReturnFR1CanonicalAndLegacy/new','FRA-003 HMAC omits visible body'),
 ('K18-fr1-legacy-replay',F,'hmac.Equal([]byte(old.HMAC), []byte(legacyMAC))','false && hmac.Equal([]byte(old.HMAC), []byte(legacyMAC))','TestFeishuReturnFR1CanonicalAndLegacy/legacy','FRA-003 initial'),
 ('K19-fr1-read-unknown',F,'readErr != nil && !errors.Is(readErr, feishureply.ErrMissing)','false && readErr != nil && !errors.Is(readErr, feishureply.ErrMissing)','TestFeishuReturnFR1ReadFailure','FRA-003 uncertain operation read'),
 ('K20-fr1-stored-hmac',F,'!hmac.Equal([]byte(mac), []byte(o.HMAC))','false && !hmac.Equal([]byte(mac), []byte(o.HMAC))','TestFeishuReturnFR1CanonicalAndLegacy','FRA-003 tampered HMAC accepted'),
]
def run(k):
 name,path,old,new,select,marker=k;d=G/name;d.mkdir(exist_ok=True)
 original=(R/path).read_text();count=original.count(old)
 if count!=1:raise AssertionError((name,'replacement_count',count))
 mutated=original.replace(old,new)
 p=d/'mutated.go';p.write_text(mutated);ov=d/'overlay.json';ov.write_text(json.dumps({'Replace':{str(R/path):str(p)}}))
 cmd=['go','test','-overlay',str(ov),'./internal/m8','-run','^'+select,'-count=1','-timeout=90s','-v'];start=time.time()
 with (d/'run.log').open('w') as f:rc=subprocess.run(cmd,cwd=R,env=E,stdout=f,stderr=subprocess.STDOUT).returncode
 output=(d/'run.log').read_text();business=rc!=0 and marker in output and '--- FAIL:' in output and '[build failed]' not in output
 x={'id':name,'source_file':path,'replacement_count':count,'rc':rc,'test':select,'red_marker':marker,'business_red':business,'seconds':time.time()-start,'mutated_sha256':hashlib.sha256(mutated.encode()).hexdigest()};(d/'result.json').write_text(json.dumps(x,indent=2));print(json.dumps(x),flush=True);return x
def reject_noop():
 try:
  run(('NOOP',A,'FRA_NEVER_PRESENT_KNIFE_TARGET','', 'TestFeishuReturnLiteralSyntax','FRA-002'))
 except AssertionError as exc:
  (G/'NOOP-GUARD.json').write_text(json.dumps({'replacement_count':0,'action':'rejected_before_execution','rc':1,'error':str(exc)})+'\n')
 else:raise AssertionError('empty mutation was not rejected')
if len(sys.argv)>3 and sys.argv[3]=='--noop-only':
 reject_noop();print('NOOP_REJECTED rc1-before-go-test');raise SystemExit(0)
with concurrent.futures.ThreadPoolExecutor(max_workers=2) as ex:results=list(ex.map(run,K))
(G/'MATRIX.json').write_text(json.dumps(results,indent=2)+'\n')
if not all(x['business_red'] for x in results):raise SystemExit(1)
# Explicit no-op self-test: a nonexistent needle must be rejected, never a green knife.
reject_noop()
print('MUTATIONS_BUSINESS_RED',len(results))
