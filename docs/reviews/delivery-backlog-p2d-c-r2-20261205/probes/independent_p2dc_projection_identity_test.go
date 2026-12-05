package m8

import (
 "encoding/json"
 "strings"
 "testing"
 "time"
 "github.com/zhangzongchu2019/dingwei/internal/model"
)

func TestIndependentP2dcSSEMustNotLeakNewStateToRebuiltSource(t *testing.T) {
 for _,tc := range []struct{name,source string}{{"valid",""},{"previous-source-same-address","retired-source-agent"}} {
  t.Run(tc.name,func(t *testing.T){
   e:=newWithdrawEnv(t);id:="dw-dlv_"+strings.Repeat("5",32);nonce:=strings.Repeat("6",32)
   from:=tc.source;if from==""{from=e.sourceID};persistReviewWithdrawal(t,e,id,from,e.targetID,nonce)
   _,events,unsub:=e.h.subscribeSessionEvents(e.source.keyID,e.source.sessionName,"independent-source-projection");defer unsub()
   e.h.handleSessionDeliveryWithdrawAck(e.ctx,e.target,model.Envelope{Meta:map[string]any{"type":"delivery_withdraw_ack_v1","delivery_id":id,"nonce":nonce,"result":"withdrawn"}})
   d,err:=e.h.Repo.GetSessionDelivery(e.ctx,id);if err!=nil||d.State!="withdrawn"{t.Fatalf("P2DC_VALID_TARGET_ACK_CONTROL state=%+v err=%v",d,err)}
   select {
   case raw:=<-events:
    var event map[string]any;if err:=json.Unmarshal([]byte(raw),&event);err!=nil{t.Fatal(err)}
    if tc.source==""{if event["observed_delivery_id"]!=id || event["kind"]!="delivery_update"{t.Fatalf("P2DC_VALID_SOURCE_SSE_CONTROL event=%s",raw)};return}
    for _,field:=range []string{"delivery_state","queue_position","terminal_reason","withdrawn"}{if value,present:=event[field];present{t.Fatalf("P2DC_REBUILT_SOURCE_SSE_MUST_NOT_LEAK field=%s value=%v event=%s",field,value,raw)}}
   case <-time.After(300*time.Millisecond):
    if tc.source==""{t.Fatal("P2DC_VALID_SOURCE_SSE_CONTROL missing event")}
   }
  })
 }
}

func TestIndependentP2dcSSEMustNotLeakNewStateToRebuiltTarget(t *testing.T) {
 e:=newWithdrawEnv(t);id:="dw-dlv_"+strings.Repeat("7",32)
 raw,_:=json.Marshal(model.Envelope{From:sessionAddress(e.source.sessionName,e.source.keyID),Body:"independent synthetic only"})
 d:=model.SessionDelivery{ID:id,KeyID:e.target.keyID,SessionName:e.target.sessionName,Envelope:string(raw),SourceMessageID:"independent-prior-identity",SourceType:"agent_route",SourceAgentID:e.sourceID,TargetAgentID:"retired-target-agent"}
 if err:=e.h.Repo.EnqueueSessionDelivery(e.ctx,d);err!=nil{t.Fatal(err)}
 _,events,unsub:=e.h.subscribeSessionEvents(e.target.keyID,e.target.sessionName,"independent-target-projection");defer unsub()
 // Existing lifecycle publication must not attach newly introduced durable
 // fields to the new identity now occupying the old target address.
 e.h.publishDeliveryUpdateForDelivery(d,"delivered","helper_received","","")
 select {
 case raw:=<-events:
  var event map[string]any;if err:=json.Unmarshal([]byte(raw),&event);err!=nil{t.Fatal(err)}
  for _,field:=range []string{"delivery_state","queue_position","terminal_reason","withdrawn"}{if value,present:=event[field];present{t.Fatalf("P2DC_REBUILT_TARGET_SSE_MUST_NOT_LEAK field=%s value=%v event=%s",field,value,raw)}}
 case <-time.After(300*time.Millisecond):
 }
}
