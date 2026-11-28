package oci
import("archive/tar";"bytes";"compress/gzip";"testing";"os";"path/filepath")
func makeLayer(t *testing.T,entries []struct{name string;kind byte;data,link string})[]byte{
 t.Helper();var b bytes.Buffer;gz:=gzip.NewWriter(&b);tw:=tar.NewWriter(gz)
 for _,e:=range entries{h:=&tar.Header{Name:e.name,Mode:0644,Typeflag:e.kind,Linkname:e.link,Size:int64(len(e.data))};if e.kind==tar.TypeDir{h.Mode=0755};if err:=tw.WriteHeader(h);err!=nil{t.Fatal(err)};if e.data!=""{if _,err:=tw.Write([]byte(e.data));err!=nil{t.Fatal(err)}}}
 if err:=tw.Close();err!=nil{t.Fatal(err)};if err:=gz.Close();err!=nil{t.Fatal(err)};return b.Bytes()
}
func TestUnpackLayerWritesRegularFile(t *testing.T){
 root:=t.TempDir();layer:=makeLayer(t,[]struct{name string;kind byte;data,link string}{{"etc/demo",tar.TypeReg,"hello",""}})
 if err:=UnpackLayer(bytes.NewReader(layer),root,UnpackLimits{MaxEntries:20,MaxBytes:1024});err!=nil{t.Fatal(err)}
 b,err:=os.ReadFile(filepath.Join(root,"etc","demo"));if err!=nil{t.Fatal(err)};if string(b)!="hello"{t.Fatalf("got %q",b)}
}
func TestUnpackRejectsTraversal(t *testing.T){
 layer:=makeLayer(t,[]struct{name string;kind byte;data,link string}{{"../outside",tar.TypeReg,"bad",""}})
 if err:=UnpackLayer(bytes.NewReader(layer),t.TempDir(),UnpackLimits{MaxEntries:20,MaxBytes:1024});err==nil{t.Fatal("expected traversal rejection")}
}
func TestUnpackRejectsEscapingSymlink(t *testing.T){
 layer:=makeLayer(t,[]struct{name string;kind byte;data,link string}{{"escape",tar.TypeSymlink,"","../../outside"}})
 if err:=UnpackLayer(bytes.NewReader(layer),t.TempDir(),UnpackLimits{MaxEntries:20,MaxBytes:1024});err==nil{t.Fatal("expected symlink rejection")}
}
func TestUnpackHonorsByteLimit(t *testing.T){
 layer:=makeLayer(t,[]struct{name string;kind byte;data,link string}{{"large",tar.TypeReg,"123456",""}})
 if err:=UnpackLayer(bytes.NewReader(layer),t.TempDir(),UnpackLimits{MaxEntries:20,MaxBytes:3});err==nil{t.Fatal("expected size limit")}
}
