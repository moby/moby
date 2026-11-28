package main

import (
 "flag"
 "log"
 "os"
 "path/filepath"
 "github.com/moby/moby/v2/platforms/android-termux/engine"
)
func main(){
 rootDefault:=filepath.Join(os.Getenv("HOME"),".local","share","termux-engine")
 root:=flag.String("root",rootDefault,"engine state and log directory")
 addr:=flag.String("listen","127.0.0.1:2375","loopback API listen address")
 flag.Parse()
 e,err:=engine.New(engine.Config{Root:*root});if err!=nil{log.Fatal(err)}
 log.Printf("Termux Engine 0.1.0 starting; backend=process isolation=none root=%s listen=%s",*root,*addr)
 log.Fatal(e.Listen(*addr))
}
