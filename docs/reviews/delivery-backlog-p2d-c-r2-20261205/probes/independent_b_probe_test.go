package m8
import("encoding/json";"strings";"testing";"github.com/zhangzongchu2019/dingwei/internal/model")
func TestIndependentOriginalP2dWithdrawRequiresImmutableOriginalIdentities(t *testing.T){
 for _,name:=range []string{"valid","previous-source","previous-target"}{t.Run(name,func(t *testing.T){
  e:=newWithdrawEnv(t);id:="dw-dlv_"+strings.Repeat("a",32);from,to:=e.sourceID,e.targetID
  if name=="previous-source"{from="retired-source-agent"};if name=="previous-target"{to="retired-target-agent"}
  raw,_:=json.Marshal(model.Envelope{From:sessionAddress(e.source.sessionName,e.source.keyID),Body:"synthetic old identity body"})
  if err:=e.h.Repo.EnqueueSessionDelivery(e.ctx,model.SessionDelivery{ID:id,KeyID:e.target.keyID,SessionName:e.target.sessionName,Envelope:string(raw),SourceMessageID:"review-old-identity",SourceType:"agent_route",SourceAgentID:from,TargetAgentID:to});err!=nil{t.Fatal(err)}
  e.h.handleDeliveryWithdrawControl(e.ctx,e.source,withdrawRequest(id,strings.Repeat("b",32)));resp:=e.sourceWS.read(t);d,err:=e.h.Repo.GetSessionDelivery(e.ctx,id);if err!=nil{t.Fatal(err)}
  if name=="valid"{if d.State!="withdrawn"{t.Fatalf("P2D_WITHDRAW_LEGITIMATE_CONTROL state=%s result=%+v",d.State,resp.Meta)};return}
  if d.State!="queued"{t.Fatalf("P2D_WITHDRAW_ORIGINAL_IDENTITIES_MUST_MATCH case=%s state=%s result=%+v",name,d.State,resp.Meta)}
 })}
}
func TestIndependentOriginalP2dOfflineWithdrawalIntentMustPersist(t *testing.T){
 for _,state:=range []string{"sent","delivered"}{t.Run(state,func(t *testing.T){
  e:=newWithdrawEnv(t);id:="dw-dlv_"+strings.Repeat("c",32);e.enqueue(t,id,state)
  e.h.mu.Lock();delete(e.h.sessionClients[e.target.keyID],e.target.sessionName);e.h.mu.Unlock()
  e.h.handleDeliveryWithdrawControl(e.ctx,e.source,withdrawRequest(id,strings.Repeat("d",32)));resp:=e.sourceWS.read(t)
  intents,err:=e.h.Repo.(deliveryWithdrawalRepository).ListSessionDeliveryWithdrawing(e.ctx,e.target.keyID,e.target.sessionName,"",10);d,_:=e.h.Repo.GetSessionDelivery(e.ctx,id)
  if err!=nil||len(intents)!=1||d.State!="withdrawing"{t.Fatalf("P2D_OFFLINE_WITHDRAWAL_INTENT_MUST_PERSIST prior=%s state=%s intents=%+v err=%v result=%+v",state,d.State,intents,err,resp.Meta)}
 })}
}
func TestIndependentOriginalP2dOtherSenderCannotWithdraw(t *testing.T){e:=newWithdrawEnv(t);id:="dw-dlv_"+strings.Repeat("e",32);e.enqueue(t,id,"queued");e.h.handleDeliveryWithdrawControl(e.ctx,e.target,withdrawRequest(id,strings.Repeat("f",32)));resp:=e.targetWS.read(t);d,_:=e.h.Repo.GetSessionDelivery(e.ctx,id);if d.State!="queued"||resp.Meta["result"].(map[string]any)["status"]!="denied"{t.Fatalf("P2D_OTHER_SESSION_WITHDRAW_MUST_BE_DENIED state=%s result=%+v",d.State,resp.Meta)}}
