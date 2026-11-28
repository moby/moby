package main

import (
 "context"
 "encoding/json"
 "flag"
 "log"
 "os"
 "strings"

 "github.com/moby/moby/v2/platforms/android-termux/oci"
)

func main() {
 image:=flag.String("image","","OCI image reference to pull")
 layoutDir:=flag.String("layout","./oci-images","OCI layout storage directory")
 platform:=flag.String("platform","linux/arm64","target OS/architecture")
 maxBlob:=flag.Int64("max-blob-bytes",2<<30,"maximum size of one downloaded blob")
 maxTotal:=flag.Int64("max-total-bytes",6<<30,"maximum total download size")
 flag.Parse()
 if *image=="" { log.Fatal("-image is required") }
 parts:=strings.SplitN(*platform,"/",2);if len(parts)!=2||parts[0]==""||parts[1]==""{log.Fatal("platform must be OS/ARCH")}
 layout,err:=oci.OpenLayout(*layoutDir);if err!=nil{log.Fatal(err)}
 reg,err:=oci.NewRegistry(layout,oci.PullOptions{PlatformOS:parts[0],PlatformArchitecture:parts[1],Username:os.Getenv("TME_REGISTRY_USERNAME"),Password:os.Getenv("TME_REGISTRY_PASSWORD"),MaxBlobBytes:*maxBlob,MaxTotalBytes:*maxTotal})
 if err!=nil{log.Fatal(err)}
 result,err:=reg.Pull(context.Background(),*image);if err!=nil{log.Fatal(err)}
 if err=layout.Validate();err!=nil{log.Fatal(err)}
 _=json.NewEncoder(os.Stdout).Encode(result)
}
