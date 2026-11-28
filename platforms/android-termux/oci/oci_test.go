package oci
import("bytes";"crypto/sha256";"encoding/hex";"strings";"testing")
func TestParseReference(t *testing.T){
 cases:=map[string]string{"alpine":"registry-1.docker.io/library/alpine:latest","ubuntu:24.04":"registry-1.docker.io/library/ubuntu:24.04","ghcr.io/acme/service:v2":"ghcr.io/acme/service:v2","localhost:5000/team/app:dev":"localhost:5000/team/app:dev"}
 for in,want:=range cases{r,err:=ParseReference(in);if err!=nil{t.Fatalf("%s: %v",in,err)};if got:=r.String();got!=want{t.Fatalf("%s got %s want %s",in,got,want)}}
}
func TestRejectBadReferences(t *testing.T){for _,s:=range []string{"","bad name","https://host/a:b","repo:","a//b","repo@sha256:123"}{if _,err:=ParseReference(s);err==nil{t.Errorf("accepted %q",s)}}}
func TestLayoutBlobIndex(t *testing.T){
 l,err:=OpenLayout(t.TempDir());if err!=nil{t.Fatal(err)};payload:=[]byte("manifest test");sum:=sha256.Sum256(payload);digest:="sha256:"+hex.EncodeToString(sum[:])
 d,err:=l.PutBlob(bytes.NewReader(payload),digest);if err!=nil{t.Fatal(err)};d.MediaType="application/vnd.oci.image.manifest.v1+json"
 if err=l.AddManifest(d);err!=nil{t.Fatal(err)};if err=l.Validate();err!=nil{t.Fatal(err)}
 f,err:=l.ReadBlob(d.Digest);if err!=nil{t.Fatal(err)};defer f.Close();b:=make([]byte,len(payload));n,err:=f.Read(b);if err!=nil{t.Fatal(err)};if n!=len(payload)||!bytes.Equal(b,payload){t.Fatal("blob mismatch")}
}
func TestWrongDigestRejected(t *testing.T){l,err:=OpenLayout(t.TempDir());if err!=nil{t.Fatal(err)};if _,err=l.PutBlob(strings.NewReader("abc"),"sha256:"+strings.Repeat("0",64));err==nil{t.Fatal("expected mismatch")}}
