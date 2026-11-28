package engine

import (
 "encoding/json"
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "testing"
 "time"
)
func TestCreatePersistAndList(t *testing.T){
 root:=t.TempDir();e,err:=New(Config{Root:root});if err!=nil{t.Fatal(err)}
 c,err:=e.Create(CreateRequest{Cmd:[]string{"echo","hello"}},"test-one");if err!=nil{t.Fatal(err)}
 e2,err:=New(Config{Root:root});if err!=nil{t.Fatal(err)}
 got,ok:=e2.Get(c.ID);if !ok||got.Name!="test-one"||got.Status!="created"{t.Fatalf("unexpected restored container: %#v",got)}
}
func TestRejectInvalidCreate(t *testing.T){
 e,err:=New(Config{Root:t.TempDir()});if err!=nil{t.Fatal(err)}
 if _,err=e.Create(CreateRequest{},"");err==nil{t.Fatal("expected missing command error")}
 if _,err=e.Create(CreateRequest{Cmd:[]string{"echo"}},"bad/name");err==nil{t.Fatal("expected invalid name error")}
}
func TestAPIPingVersionAndCreate(t *testing.T){
 e,err:=New(Config{Root:t.TempDir()});if err!=nil{t.Fatal(err)}
 s:=httptest.NewServer(e.Handler());defer s.Close()
 res,err:=http.Get(s.URL+"/_ping");if err!=nil{t.Fatal(err)};res.Body.Close();if res.StatusCode!=200{t.Fatalf("ping: %d",res.StatusCode)}
 res,err=http.Get(s.URL+"/version");if err!=nil{t.Fatal(err)};defer res.Body.Close()
 var v map[string]string;if err=json.NewDecoder(res.Body).Decode(&v);err!=nil{t.Fatal(err)}
 if v["Isolation"]!="none"||v["ExecutionBackend"]!="process"{t.Fatalf("unsafe capability report: %#v",v)}
}
func TestStartAndLogs(t *testing.T){
 e,err:=New(Config{Root:t.TempDir()});if err!=nil{t.Fatal(err)}
 c,err:=e.Create(CreateRequest{Cmd:[]string{"sh","-c","echo TME_TEST_OK"}},"logger");if err!=nil{t.Fatal(err)}
 if err=e.Start(c.ID);err!=nil{t.Fatal(err)}
 deadline:=time.Now().Add(3*time.Second)
 for time.Now().Before(deadline){got,_:=e.Get(c.ID);if got.Status=="exited"||got.Status=="failed"{break};time.Sleep(20*time.Millisecond)}
 got,_:=e.Get(c.ID);if got.Status!="exited"{t.Fatalf("process status: %s error=%s",got.Status,got.Error)}
 b,err:=os.ReadFile(filepath.Join(e.root,"logs",c.ID+".log"));if err!=nil{t.Fatal(err)}
 if string(b)!="TME_TEST_OK\n"{t.Fatalf("unexpected logs: %q",b)}
}
func TestRefusePublicBind(t *testing.T){
 e,err:=New(Config{Root:t.TempDir()});if err!=nil{t.Fatal(err)}
 if err=e.Listen("0.0.0.0:2375");err==nil{t.Fatal("expected non-loopback bind rejection")}
}
