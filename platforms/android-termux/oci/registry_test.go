package oci
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"net/http";"net/http/httptest";"testing")
func blobDescriptor(data []byte,media string)map[string]any{s:=sha256.Sum256(data);return map[string]any{"mediaType":media,"digest":"sha256:"+hex.EncodeToString(s[:]),"size":len(data)}}
func TestRegistryPullsPlatformManifestAndBlobs(t *testing.T){
 config:=[]byte("config bytes");layer:=[]byte("layer bytes")
 cfg:=blobDescriptor(config,"application/vnd.oci.image.config.v1+json");lyr:=blobDescriptor(layer,"application/vnd.oci.image.layer.v1.tar")
 manifest,_:=json.Marshal(map[string]any{"schemaVersion":2,"mediaType":"application/vnd.oci.image.manifest.v1+json","config":cfg,"layers":[]any{lyr}})
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  switch r.URL.Path{
  case "/v2/demo/manifests/latest":w.Header().Set("Content-Type","application/vnd.oci.image.manifest.v1+json");_,_=w.Write(manifest)
  case "/v2/demo/blobs/"+cfg["digest"].(string):_,_=w.Write(config)
  case "/v2/demo/blobs/"+lyr["digest"].(string):_,_=w.Write(layer)
  default:http.NotFound(w,r)
  }
 }));defer server.Close()
 layout,err:=OpenLayout(t.TempDir());if err!=nil{t.Fatal(err)}
 reg,err:=NewRegistry(layout,PullOptions{BaseURL:server.URL,AllowHTTP:true,MaxBlobBytes:1024,MaxTotalBytes:2048});if err!=nil{t.Fatal(err)}
 result,err:=reg.Pull(context.Background(),"localhost:5000/demo:latest");if err!=nil{t.Fatal(err)}
 if len(result.Layers)!=1||result.Config.Digest!=cfg["digest"]{t.Fatalf("unexpected result: %+v",result)}
 if err=layout.Validate();err!=nil{t.Fatal(err)}
}
func TestRegistryRejectsNonTLSByDefault(t *testing.T){
 layout,err:=OpenLayout(t.TempDir());if err!=nil{t.Fatal(err)}
 reg,err:=NewRegistry(layout,PullOptions{BaseURL:"http://127.0.0.1:5000"});if err!=nil{t.Fatal(err)}
 if _,err=reg.Pull(context.Background(),"localhost:5000/demo:latest");err==nil{t.Fatal("expected HTTPS requirement")}
}
var _=fmt.Sprintf
