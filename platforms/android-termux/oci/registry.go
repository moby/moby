package oci

import (
 "context"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "os"
  "regexp"
 "strings"
 "time"
)

type PullOptions struct {
 Client *http.Client
 BaseURL string
 PlatformOS string
 PlatformArchitecture string
 Username string
 Password string
 AllowHTTP bool
 MaxBlobBytes int64
 MaxTotalBytes int64
}
type PullResult struct {
 Reference string
 Manifest Descriptor
 Config Descriptor
 Layers []Descriptor
 Platform string
}
type Registry struct { layout *Layout; opts PullOptions; client *http.Client; base string }
var bearerRE=regexp.MustCompile(`(?i)^Bearer\s+(.+)$`)
var authParamRE=regexp.MustCompile(`([a-zA-Z_]+)="([^"]*)"`)
func NewRegistry(l *Layout,opts PullOptions)(*Registry,error){
 if l==nil{return nil,errors.New("OCI layout is required")}
 if opts.PlatformOS==""{opts.PlatformOS="linux"};if opts.PlatformArchitecture==""{opts.PlatformArchitecture="arm64"}
 if opts.MaxBlobBytes<=0{opts.MaxBlobBytes=2<<30};if opts.MaxTotalBytes<=0{opts.MaxTotalBytes=6<<30}
 client:=opts.Client;if client==nil{client=&http.Client{Timeout:3*time.Minute}}
 return &Registry{layout:l,opts:opts,client:client},nil
}
func (r *Registry) registryBase(ref Reference)(string,error){
 base:=r.opts.BaseURL;if base==""{base="https://"+ref.Registry}
 u,err:=url.Parse(base);if err!=nil{return "",err}
 if u.Host==""||u.User!=nil{return "",errors.New("invalid registry base URL")}
 if u.Scheme!="https"&&!(u.Scheme=="http"&&r.opts.AllowHTTP){return "",errors.New("registry must use HTTPS")}
 return strings.TrimRight(base,"/"),nil
}
func (r *Registry) authRequest(ctx context.Context,target string,accept string)(*http.Response,error){
 do:=func(token string)(*http.Response,error){
  req,err:=http.NewRequestWithContext(ctx,http.MethodGet,target,nil);if err!=nil{return nil,err}
  if accept!=""{req.Header.Set("Accept",accept)}
  if token!=""{req.Header.Set("Authorization","Bearer "+token)}
  return r.client.Do(req)
 }
 resp,err:=do("");if err!=nil{return nil,err};if resp.StatusCode!=http.StatusUnauthorized{return resp,nil}
 challenge:=resp.Header.Get("WWW-Authenticate");_ = resp.Body.Close()
 match:=bearerRE.FindStringSubmatch(challenge);if len(match)!=2{return nil,fmt.Errorf("registry authentication required: %s",challenge)}
 params:=map[string]string{};for _,p:=range authParamRE.FindAllStringSubmatch(match[1],-1){params[strings.ToLower(p[1])]=p[2]}
 realm:=params["realm"];if realm==""{return nil,errors.New("registry Bearer challenge has no realm")}
 tokenURL,err:=url.Parse(realm);if err!=nil{return nil,err}
 if tokenURL.Scheme!="https"&&!(tokenURL.Scheme=="http"&&r.opts.AllowHTTP){return nil,errors.New("refusing insecure token realm")}
 q:=tokenURL.Query();if params["service"]!=""{q.Set("service",params["service"])};if params["scope"]!=""{q.Set("scope",params["scope"])};tokenURL.RawQuery=q.Encode()
 tokenReq,err:=http.NewRequestWithContext(ctx,http.MethodGet,tokenURL.String(),nil);if err!=nil{return nil,err}
 if r.opts.Username!=""{tokenReq.SetBasicAuth(r.opts.Username,r.opts.Password)}
 tokenResp,err:=r.client.Do(tokenReq);if err!=nil{return nil,err};defer tokenResp.Body.Close()
 if tokenResp.StatusCode!=200{return nil,fmt.Errorf("registry token request returned HTTP %d",tokenResp.StatusCode)}
 var tokenData map[string]any
 if err=json.NewDecoder(io.LimitReader(tokenResp.Body,1<<20)).Decode(&tokenData);err!=nil{return nil,err}
 token,_:=tokenData["token"].(string);if token==""{token,_=tokenData["access_token"].(string)}
 if token==""{return nil,errors.New("registry token response contained no token")}
 return do(token)
}
func escapedRepo(repo string)string{parts:=strings.Split(repo,"/");for i,p:=range parts{parts[i]=url.PathEscape(p)};return strings.Join(parts,"/")}
func (r *Registry) getManifest(ctx context.Context,base,repo,reference string)([]byte,string,string,error){
 target:=base+"/v2/"+escapedRepo(repo)+"/manifests/"+url.PathEscape(reference)
 accept:="application/vnd.oci.image.index.v1+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.docker.distribution.manifest.v2+json"
 resp,err:=r.authRequest(ctx,target,accept);if err!=nil{return nil,"","",err};defer resp.Body.Close()
 if resp.StatusCode!=200{return nil,"","",fmt.Errorf("manifest request returned HTTP %d",resp.StatusCode)}
 body,err:=io.ReadAll(io.LimitReader(resp.Body,4<<20+1));if err!=nil{return nil,"","",err};if len(body)>4<<20{return nil,"","",errors.New("manifest exceeds 4 MiB limit")}
 digest:=resp.Header.Get("Docker-Content-Digest");sum:=sha256.Sum256(body);computed:="sha256:"+hex.EncodeToString(sum[:])
 if digest!=""&&digest!=computed{return nil,"","",errors.New("registry manifest digest header mismatch")}
 return body,resp.Header.Get("Content-Type"),computed,nil
}
func descriptorFrom(v any)(Descriptor,error){
 var d Descriptor;m,ok:=v.(map[string]any);if !ok{return d,errors.New("invalid OCI descriptor")}
 d.MediaType,_=m["mediaType"].(string);d.Digest,_=m["digest"].(string);n,ok:=m["size"].(float64);if !ok||n<0{return d,errors.New("invalid OCI descriptor size")};d.Size=int64(n)
 if d.MediaType==""||d.Digest==""{return d,errors.New("OCI descriptor missing mediaType or digest")}
 if _,err:=(&Layout{Root:"."}).blobPath(d.Digest);err!=nil{return d,err};return d,nil
}
func (r *Registry) downloadBlob(ctx context.Context,base,repo string,d Descriptor)(Descriptor,error){
 target:=base+"/v2/"+escapedRepo(repo)+"/blobs/"+url.PathEscape(d.Digest)
 resp,err:=r.authRequest(ctx,target,"");if err!=nil{return d,err};defer resp.Body.Close()
 if resp.StatusCode!=200{return d,fmt.Errorf("blob %s returned HTTP %d",d.Digest,resp.StatusCode)}
 if resp.ContentLength>r.opts.MaxBlobBytes{return d,fmt.Errorf("blob %s exceeds configured size limit",d.Digest)}
 limited:=io.LimitReader(resp.Body,r.opts.MaxBlobBytes+1)
 got,err:=r.layout.PutBlob(limited,d.Digest);if err!=nil{return d,err}
 if got.Size>r.opts.MaxBlobBytes{p,_:=r.layout.blobPath(got.Digest);_ = removeFile(p);return d,errors.New("blob exceeds configured size limit")}
 if got.Size!=d.Size{return d,fmt.Errorf("blob size mismatch for %s: expected %d got %d",d.Digest,d.Size,got.Size)}
 got.MediaType=d.MediaType;return got,nil
}
func removeFile(p string)error{return os.Remove(p)}
func (r *Registry) Pull(ctx context.Context,image string)(PullResult,error){
 var result PullResult
 ref,err:=ParseReference(image);if err!=nil{return result,err}
 base,err:=r.registryBase(ref);if err!=nil{return result,err}
 reference:=ref.Tag;if ref.Digest!=""{reference=ref.Digest}
 body,media,digest,err:=r.getManifest(ctx,base,ref.Repository,reference);if err!=nil{return result,err}
 var doc map[string]any;if err=json.Unmarshal(body,&doc);err!=nil{return result,err}
 if doc["schemaVersion"]!=float64(2){return result,errors.New("unsupported image manifest schema")}
 topDesc:=Descriptor{MediaType:media,Digest:digest,Size:int64(len(body))}
 topStored,err:=r.layout.PutBlob(strings.NewReader(string(body)),digest);if err!=nil{return result,err};topStored.MediaType=media
 if manifests,ok:=doc["manifests"].([]any);ok{
  var selected Descriptor;found:=false
  for _,raw:=range manifests{
   m,ok:=raw.(map[string]any);if !ok{continue};platform,_:=m["platform"].(map[string]any);if platform==nil{continue}
   osName,_:=platform["os"].(string);arch,_:=platform["architecture"].(string)
   if osName==r.opts.PlatformOS&&arch==r.opts.PlatformArchitecture{selected,err=descriptorFrom(raw);if err!=nil{return result,err};found=true;break}
  }
  if !found{return result,fmt.Errorf("image index has no %s/%s manifest",r.opts.PlatformOS,r.opts.PlatformArchitecture)}
  body,media,digest,err=r.getManifest(ctx,base,ref.Repository,selected.Digest);if err!=nil{return result,err}
  if digest!=selected.Digest{return result,errors.New("platform manifest digest mismatch")}
  if int64(len(body))!=selected.Size{return result,errors.New("platform manifest size mismatch")}
  doc=map[string]any{};if err=json.Unmarshal(body,&doc);err!=nil{return result,err}
  topDesc=Descriptor{MediaType:media,Digest:digest,Size:int64(len(body))}
  topStored,err=r.layout.PutBlob(strings.NewReader(string(body)),digest);if err!=nil{return result,err};topStored.MediaType=media
 }
 _=topDesc
 config,err:=descriptorFrom(doc["config"]);if err!=nil{return result,err}
 rawLayers,ok:=doc["layers"].([]any);if !ok{return result,errors.New("manifest has no layers array")}
 descriptors:=make([]Descriptor,0,len(rawLayers)+1);descriptors=append(descriptors,config)
 for _,raw:=range rawLayers{d,err:=descriptorFrom(raw);if err!=nil{return result,err};descriptors=append(descriptors,d)}
 var total int64
 for _,d:=range descriptors{
  if d.Size>r.opts.MaxTotalBytes-total{return result,errors.New("image exceeds configured total download limit")}
  got,err:=r.downloadBlob(ctx,base,ref.Repository,d);if err!=nil{return result,err};total+=got.Size
  if d.Digest==config.Digest{result.Config=got}else{result.Layers=append(result.Layers,got)}
 }
 if err=r.layout.AddManifest(topStored);err!=nil{return result,err}
 result.Reference=ref.String();result.Manifest=topStored;result.Platform=r.opts.PlatformOS+"/"+r.opts.PlatformArchitecture
 return result,nil
}
