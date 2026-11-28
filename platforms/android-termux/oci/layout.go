package oci
import("crypto/sha256";"encoding/hex";"encoding/json";"errors";"fmt";"io";"os";"path/filepath";"strings")
const IndexMediaType="application/vnd.oci.image.index.v1+json"
type Descriptor struct{MediaType,Digest string;Size int64}
type Layout struct{Root string}
func OpenLayout(root string)(*Layout,error){
 if root==""{return nil,errors.New("OCI layout path required")}
 abs,err:=filepath.Abs(root);if err!=nil{return nil,err}
 if err=os.MkdirAll(filepath.Join(abs,"blobs","sha256"),0700);err!=nil{return nil,err}
 l:=&Layout{Root:abs}
 marker:=filepath.Join(abs,"oci-layout")
 if _,err=os.Stat(marker);os.IsNotExist(err){if err=os.WriteFile(marker,[]byte("{\"imageLayoutVersion\":\"1.0.0\"}"),0600);err!=nil{return nil,err}}else if err!=nil{return nil,err}
 idx:=filepath.Join(abs,"index.json")
 if _,err=os.Stat(idx);os.IsNotExist(err){b,_:=json.Marshal(map[string]any{"schemaVersion":2,"mediaType":IndexMediaType,"manifests":[]any{}});if err=os.WriteFile(idx,b,0600);err!=nil{return nil,err}}else if err!=nil{return nil,err}
 return l,nil
}
func(l *Layout)blobPath(digest string)(string,error){
 if !strings.HasPrefix(digest,"sha256:"){return "",errors.New("only sha256 digests supported")}
 sum:=strings.TrimPrefix(digest,"sha256:");if len(sum)!=64{return "",errors.New("invalid sha256 digest")}
 if _,err:=hex.DecodeString(sum);err!=nil{return "",err};return filepath.Join(l.Root,"blobs","sha256",sum),nil
}
func(l *Layout)PutBlob(r io.Reader,expected string)(Descriptor,error){
 var d Descriptor
 if expected!=""&&!strings.HasPrefix(expected,"sha256:"){return d,errors.New("only sha256 expected digest supported")}
 tmp,err:=os.CreateTemp(filepath.Join(l.Root,"blobs","sha256"),".incoming-*");if err!=nil{return d,err};name:=tmp.Name();defer os.Remove(name)
 h:=sha256.New();n,err:=io.Copy(io.MultiWriter(tmp,h),r);if err!=nil{_ = tmp.Close();return d,err};if err=tmp.Close();err!=nil{return d,err}
 digest:="sha256:"+hex.EncodeToString(h.Sum(nil));if expected!=""&&digest!=expected{return d,fmt.Errorf("digest mismatch: expected %s got %s",expected,digest)}
 dst,err:=l.blobPath(digest);if err!=nil{return d,err}
 if _,err=os.Stat(dst);os.IsNotExist(err){if err=os.Rename(name,dst);err!=nil{return d,err}}else if err!=nil{return d,err}
 return Descriptor{MediaType:"application/octet-stream",Digest:digest,Size:n},nil
}
func(l *Layout)ReadBlob(digest string)(io.ReadCloser,error){p,err:=l.blobPath(digest);if err!=nil{return nil,err};return os.Open(p)}
func descriptorMap(d Descriptor)map[string]any{return map[string]any{"mediaType":d.MediaType,"digest":d.Digest,"size":d.Size}}
func(l *Layout)AddManifest(d Descriptor)error{
 if !strings.Contains(d.MediaType,"manifest")&&!strings.Contains(d.MediaType,"index"){return errors.New("descriptor is not manifest or index")}
 p,err:=l.blobPath(d.Digest);if err!=nil{return err};st,err:=os.Stat(p);if err!=nil{return err};if st.Size()!=d.Size{return errors.New("descriptor size mismatch")}
 idxPath:=filepath.Join(l.Root,"index.json");b,err:=os.ReadFile(idxPath);if err!=nil{return err};var idx map[string]any
 if err=json.Unmarshal(b,&idx);err!=nil{return err};if idx["schemaVersion"]!=float64(2){return errors.New("unsupported OCI index schema")}
 list,_:=idx["manifests"].([]any);for _,raw:=range list{m,_:=raw.(map[string]any);if m["digest"]==d.Digest{return nil}}
 idx["manifests"]=append(list,descriptorMap(d));out,err:=json.MarshalIndent(idx,"","  ");if err!=nil{return err}
 tmp:=idxPath+".tmp";if err=os.WriteFile(tmp,out,0600);err!=nil{return err};return os.Rename(tmp,idxPath)
}
func(l *Layout)Validate()error{
 b,err:=os.ReadFile(filepath.Join(l.Root,"oci-layout"));if err!=nil{return err};var marker map[string]string;if err=json.Unmarshal(b,&marker);err!=nil{return err};if marker["imageLayoutVersion"]!="1.0.0"{return errors.New("unsupported OCI layout version")}
 b,err=os.ReadFile(filepath.Join(l.Root,"index.json"));if err!=nil{return err};var idx map[string]any;if err=json.Unmarshal(b,&idx);err!=nil{return err};if idx["schemaVersion"]!=float64(2){return errors.New("OCI index schemaVersion must be 2")}
 list,_:=idx["manifests"].([]any);for _,raw:=range list{m,_:=raw.(map[string]any);digest,_:=m["digest"].(string);p,err:=l.blobPath(digest);if err!=nil{return err};st,err:=os.Stat(p);if err!=nil{return err};size,_:=m["size"].(float64);if st.Size()!=int64(size){return fmt.Errorf("size mismatch for %s",digest)}}
 return nil
}
