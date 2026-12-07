package main
import("context";"encoding/json";"net/http";"sort";"testing";"github.com/zhangzongchu2019/dingwei/internal/identity")
func TestL05FrozenMainRouteTable(t *testing.T){
 tables:=map[string][]string{}
 for _,n3:=range []bool{false,true}{
  h:=newplatHub(t);r:=&routeRecorder{mux:http.NewServeMux()};name:="legacy"
  if n3{name="N3";if err:=wireNewPlatform(context.Background(),r,h,newPlatformConfig{publicOrigin:"https://console.invalid"},identity.NewMemStore(),nil);err!=nil{t.Fatal(err)}}
  registerConsoleRoutes(r,h,n3);sort.Strings(r.patterns);tables[name]=r.patterns
 }
 b,err:=json.Marshal(tables);if err!=nil{t.Fatal(err)};t.Log("L05_MAIN_ROUTE_TABLE="+string(b))
}
