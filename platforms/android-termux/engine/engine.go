package engine

import (
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "sync"
 "time"
)

type Config struct { Root string }
type CreateRequest struct {
 Image string `json:"Image,omitempty"`
 Cmd []string `json:"Cmd,omitempty"`
 Env []string `json:"Env,omitempty"`
 WorkingDir string `json:"WorkingDir,omitempty"`
}
type Container struct {
 ID string `json:"Id"`
 Name string `json:"Names"`
 Image string `json:"Image"`
 Command []string `json:"Command"`
 Env []string `json:"Env,omitempty"`
 WorkingDir string `json:"WorkingDir,omitempty"`
 Status string `json:"Status"`
 Created time.Time `json:"Created"`
 ExitCode *int `json:"ExitCode,omitempty"`
 Error string `json:"Error,omitempty"`
}
type Engine struct { root string; mu sync.Mutex; items map[string]*Container; procs map[string]*exec.Cmd }

func New(cfg Config) (*Engine,error) {
 if cfg.Root=="" { return nil,errors.New("engine root is required") }
 root,err:=filepath.Abs(cfg.Root); if err!=nil{return nil,err}
 for _,d:=range []string{"state","logs"} { if err=os.MkdirAll(filepath.Join(root,d),0700);err!=nil{return nil,err} }
 e:=&Engine{root:root,items:map[string]*Container{},procs:map[string]*exec.Cmd{}}
 if err=e.load();err!=nil{return nil,err};return e,nil
}
func (e *Engine) statePath() string { return filepath.Join(e.root,"state","containers.json") }
func (e *Engine) load() error {
 b,err:=os.ReadFile(e.statePath());if os.IsNotExist(err){return nil};if err!=nil{return err}
 var all []*Container;if err=json.Unmarshal(b,&all);err!=nil{return err}
 for _,c:=range all {if c!=nil {if c.Status=="running"{c.Status="stopped"};e.items[c.ID]=c}}
 return e.saveLocked()
}
func (e *Engine) saveLocked() error {
 all:=make([]*Container,0,len(e.items));for _,c:=range e.items{all=append(all,c)}
 b,err:=json.MarshalIndent(all,"","  ");if err!=nil{return err}
 tmp:=e.statePath()+".tmp";if err=os.WriteFile(tmp,b,0600);err!=nil{return err};return os.Rename(tmp,e.statePath())
}
func validName(s string) bool {if s==""{return true};for _,r:=range s{if !(r>='a'&&r<='z'||r>='A'&&r<='Z'||r>='0'&&r<='9'||strings.ContainsRune("_.-",r)){return false}};return true}
func (e *Engine) Create(req CreateRequest,name string)(*Container,error){
 if len(req.Cmd)==0||strings.TrimSpace(req.Cmd[0])==""{return nil,errors.New("Cmd must contain an executable")}
 if !validName(name){return nil,errors.New("invalid container name")}
 e.mu.Lock();defer e.mu.Unlock()
 for _,c:=range e.items{if name!=""&&c.Name==name{return nil,errors.New("name already exists")}}
 c:=&Container{ID:fmt.Sprintf("%x",time.Now().UnixNano()),Name:name,Image:req.Image,Command:append([]string{},req.Cmd...),Env:append([]string{},req.Env...),WorkingDir:req.WorkingDir,Status:"created",Created:time.Now().UTC()}
 e.items[c.ID]=c;if err:=e.saveLocked();err!=nil{delete(e.items,c.ID);return nil,err};return c,nil
}
func (e *Engine) Start(id string) error {
 e.mu.Lock();c:=e.items[id];if c==nil{e.mu.Unlock();return os.ErrNotExist};if c.Status=="running"{e.mu.Unlock();return nil}
 cmd:=exec.Command(c.Command[0],c.Command[1:]...);cmd.Env=append(os.Environ(),c.Env...);if c.WorkingDir!=""{cmd.Dir=c.WorkingDir}
 log,err:=os.OpenFile(filepath.Join(e.root,"logs",id+".log"),os.O_CREATE|os.O_APPEND|os.O_WRONLY,0600);if err!=nil{e.mu.Unlock();return err};cmd.Stdout,cmd.Stderr=log,log
 if err=cmd.Start();err!=nil{_ = log.Close();c.Status="failed";c.Error=err.Error();_ = e.saveLocked();e.mu.Unlock();return err}
 c.Status="running";c.Error="";e.procs[id]=cmd;_ = e.saveLocked();e.mu.Unlock()
 go func(){err:=cmd.Wait();_ = log.Close();e.mu.Lock();defer e.mu.Unlock();delete(e.procs,id);code:=0;if err!=nil{var ex *exec.ExitError;if errors.As(err,&ex){code=ex.ExitCode()}else{code=-1;c.Error=err.Error()}};c.ExitCode=&code;if code==0{c.Status="exited"}else{c.Status="failed"};_ = e.saveLocked()}()
 return nil
}
func (e *Engine) Stop(id string) error {
 e.mu.Lock()
 cmd:=e.procs[id]
 c:=e.items[id]
 if c==nil { e.mu.Unlock(); return os.ErrNotExist }
 if cmd==nil { e.mu.Unlock(); return nil }
 e.mu.Unlock()
 _=cmd.Process.Signal(os.Interrupt)
 deadline:=time.Now().Add(2*time.Second)
 for time.Now().Before(deadline) {
  e.mu.Lock()
  running:=c.Status=="running"
  e.mu.Unlock()
  if !running { return nil }
  time.Sleep(20*time.Millisecond)
 }
 return cmd.Process.Kill()
}
func (e *Engine) Get(id string)(*Container,bool){
 e.mu.Lock();defer e.mu.Unlock()
 c,ok:=e.items[id]
 if !ok{for k,v:=range e.items{if v.Name==id||(id!=""&&strings.HasPrefix(k,id)){c,ok=v,true;break}}}
 if !ok{return nil,false}
 cp:=*c // copy: the waiter goroutine mutates the stored one under e.mu
 return &cp,true
}
func (e *Engine) List()[]*Container{e.mu.Lock();defer e.mu.Unlock();out:=make([]*Container,0,len(e.items));for _,c:=range e.items{cp:=*c;out=append(out,&cp)};return out}
func (e *Engine) Delete(id string)error{e.mu.Lock();defer e.mu.Unlock();c:=e.items[id];if c==nil{for k,v:=range e.items{if v.Name==id||(id!=""&&strings.HasPrefix(k,id)){id=k;c=v;break}}};if c==nil{return os.ErrNotExist};if c.Status=="running"{return errors.New("container is running")};delete(e.items,id);if err:=e.saveLocked();err!=nil{e.items[id]=c;return err};return nil}
func (e *Engine) Logs(id string)(io.ReadCloser,error){c,ok:=e.Get(id);if !ok{return nil,os.ErrNotExist};return os.Open(filepath.Join(e.root,"logs",c.ID+".log"))}
func (e *Engine) Handler()http.Handler{
 mux:=http.NewServeMux();write:=func(w http.ResponseWriter,s int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(s);_=json.NewEncoder(w).Encode(v)}
 mux.HandleFunc("/_ping",func(w http.ResponseWriter,r *http.Request){w.WriteHeader(200);_,_=io.WriteString(w,"OK")})
 mux.HandleFunc("/version",func(w http.ResponseWriter,r *http.Request){write(w,200,map[string]string{"Version":"0.1.0-termux","ApiVersion":"1.41","Platform":"android/arm64","ExecutionBackend":"process","Isolation":"none"})})
 mux.HandleFunc("/containers/json",func(w http.ResponseWriter,r *http.Request){if r.Method!="GET"{write(w,405,map[string]string{"message":"method not allowed"});return};write(w,200,e.List())})
 mux.HandleFunc("/containers/create",func(w http.ResponseWriter,r *http.Request){if r.Method!="POST"{write(w,405,map[string]string{"message":"method not allowed"});return};var req CreateRequest;if err:=json.NewDecoder(r.Body).Decode(&req);err!=nil{write(w,400,map[string]string{"message":err.Error()});return};c,err:=e.Create(req,r.URL.Query().Get("name"));if err!=nil{write(w,400,map[string]string{"message":err.Error()});return};write(w,201,map[string]string{"Id":c.ID,"Warnings":"[]"})})
 mux.HandleFunc("/containers/",func(w http.ResponseWriter,r *http.Request){p:=strings.Split(strings.Trim(r.URL.Path,"/"),"/");if len(p)<2{write(w,404,map[string]string{"message":"not found"});return};c,ok:=e.Get(p[1]);if !ok{write(w,404,map[string]string{"message":"no such container"});return};a:="";if len(p)>2{a=p[2]};switch a{
 case "start":if r.Method!="POST"{write(w,405,map[string]string{"message":"method not allowed"});return};if err:=e.Start(c.ID);err!=nil{write(w,500,map[string]string{"message":err.Error()});return};w.WriteHeader(204)
 case "stop":if r.Method!="POST"{write(w,405,map[string]string{"message":"method not allowed"});return};if err:=e.Stop(c.ID);err!=nil{write(w,500,map[string]string{"message":err.Error()});return};w.WriteHeader(204)
 case "json":write(w,200,c)
 case "logs":f,err:=e.Logs(c.ID);if err!=nil{write(w,500,map[string]string{"message":err.Error()});return};defer f.Close();w.Header().Set("Content-Type","text/plain; charset=utf-8");_,_=io.Copy(w,f)
 default:if a==""&&r.Method=="DELETE"{if err:=e.Delete(c.ID);err!=nil{write(w,409,map[string]string{"message":err.Error()});return};w.WriteHeader(204);return};write(w,404,map[string]string{"message":"unsupported endpoint"})
 }})
 return mux
}
func (e *Engine) Listen(addr string)error{host,_,err:=net.SplitHostPort(addr);if err!=nil{return err};if host!=""&&host!="127.0.0.1"&&host!="localhost"&&host!="::1"{return errors.New("refusing non-loopback API bind")};return http.ListenAndServe(addr,e.Handler())}
