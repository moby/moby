package oci

import (
 "archive/tar"
 "compress/gzip"
 "errors"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "strings"
)

type UnpackLimits struct { MaxEntries int; MaxBytes int64 }
func safeLayerPath(root,name string)(string,error){
 if name==""||strings.ContainsRune(name,0)||filepath.IsAbs(name){return "",errors.New("unsafe absolute or empty layer path")}
 clean:=filepath.Clean(filepath.FromSlash(name))
 if clean=="."||clean==".."||strings.HasPrefix(clean,".."+string(os.PathSeparator)){return "",fmt.Errorf("layer path escapes root: %q",name)}
 target:=filepath.Join(root,clean);rel,err:=filepath.Rel(root,target);if err!=nil||rel==".."||strings.HasPrefix(rel,".."+string(os.PathSeparator)){return "",fmt.Errorf("layer path escapes root: %q",name)}
 return target,nil
}
func noSymlinkParents(root,target string,includeTarget bool)error{
 rel,err:=filepath.Rel(root,target);if err!=nil{return err}
 parts:=strings.Split(rel,string(os.PathSeparator));cur:=root
 limit:=len(parts);if !includeTarget{limit--}
 for i:=0;i<limit;i++{cur=filepath.Join(cur,parts[i]);st,err:=os.Lstat(cur);if os.IsNotExist(err){continue};if err!=nil{return err};if st.Mode()&os.ModeSymlink!=0{return fmt.Errorf("refusing to traverse symlink %s",cur)};if i<limit-1&&!st.IsDir(){return fmt.Errorf("non-directory parent %s",cur)}}
 return nil
}
func removeLayerPath(root,name string)error{
 p,err:=safeLayerPath(root,name);if err!=nil{return err};if err=noSymlinkParents(root,p,false);err!=nil{return err}
 err=os.RemoveAll(p);if os.IsNotExist(err){return nil};return err
}
// UnpackLayer applies a gzip-compressed or plain OCI tar layer to root.
// It intentionally rejects device nodes, FIFOs, absolute symlinks, escaping
// symlinks, and hardlinks to non-regular files. Resource limits are mandatory.
func UnpackLayer(src io.Reader,root string,limits UnpackLimits)error{
 if limits.MaxEntries<=0||limits.MaxBytes<=0{return errors.New("positive extraction limits are required")}
 abs,err:=filepath.Abs(root);if err!=nil{return err};if err=os.MkdirAll(abs,0700);err!=nil{return err}
 // Detect gzip through a buffered reader without consuming archive bytes.
 br,err:=newBufferedReader(src);if err!=nil{return err}
 var reader io.Reader=br
 if isGzip(br){gz,err:=gzip.NewReader(br);if err!=nil{return err};defer gz.Close();reader=gz}
 tr:=tar.NewReader(reader);entries:=0;var total int64
 for{
  h,err:=tr.Next();if err==io.EOF{break};if err!=nil{return err}
  entries++;if entries>limits.MaxEntries{return errors.New("layer entry limit exceeded")}
  name:=strings.TrimPrefix(h.Name,"./")
  base:=filepath.Base(name)
  if strings.HasPrefix(base,".wh."){
   dir:=filepath.ToSlash(filepath.Dir(name));if dir=="."{dir=""}
   if base==".wh..wh..opq"{
    p:=abs
    if dir!=""{p,err=safeLayerPath(abs,dir);if err!=nil{return err}}
    if err=noSymlinkParents(abs,p,true);err!=nil{return err}
    children,err:=os.ReadDir(p);if os.IsNotExist(err){continue};if err!=nil{return err}
    for _,child:=range children{if err=removeLayerPath(abs,filepath.ToSlash(filepath.Join(dir,child.Name())));err!=nil{return err}}
   }else if strings.HasPrefix(base,".wh."){victim:=strings.TrimPrefix(base,".wh.");if err=removeLayerPath(abs,filepath.ToSlash(filepath.Join(dir,victim)));err!=nil{return err}}
   continue
  }
  dst,err:=safeLayerPath(abs,name);if err!=nil{return err}
  if err=noSymlinkParents(abs,dst,false);err!=nil{return err}
  switch h.Typeflag{
  case tar.TypeDir:
   if err=noSymlinkParents(abs,dst,true);err!=nil{return err}
   if err=os.MkdirAll(dst,os.FileMode(h.Mode)&0755);err!=nil{return err}
  case tar.TypeReg,tar.TypeRegA:
   if h.Size<0{return errors.New("negative file size")};if h.Size>limits.MaxBytes-total{return errors.New("layer byte limit exceeded")};total+=h.Size
   if err=os.MkdirAll(filepath.Dir(dst),0700);err!=nil{return err}
   if err=noSymlinkParents(abs,dst,false);err!=nil{return err}
   if err=os.RemoveAll(dst);err!=nil{return err}
   f,err:=os.OpenFile(dst,os.O_CREATE|os.O_EXCL|os.O_WRONLY,os.FileMode(h.Mode)&0755);if err!=nil{return err}
   n,copyErr:=io.CopyN(f,tr,h.Size);closeErr:=f.Close();if copyErr!=nil{return copyErr};if closeErr!=nil{return closeErr};if n!=h.Size{return io.ErrUnexpectedEOF}
  case tar.TypeSymlink:
   if filepath.IsAbs(h.Linkname){return errors.New("absolute symlink in layer rejected")}
   resolved:=filepath.Clean(filepath.Join(filepath.Dir(dst),filepath.FromSlash(h.Linkname)))
   rel,err:=filepath.Rel(abs,resolved);if err!=nil||rel==".."||strings.HasPrefix(rel,".."+string(os.PathSeparator)){return errors.New("escaping symlink in layer rejected")}
   if err=os.MkdirAll(filepath.Dir(dst),0700);err!=nil{return err};if err=os.RemoveAll(dst);err!=nil{return err};if err=os.Symlink(h.Linkname,dst);err!=nil{return err}
  case tar.TypeLink:
   target,err:=safeLayerPath(abs,h.Linkname);if err!=nil{return err};if err=noSymlinkParents(abs,target,true);err!=nil{return err}
   st,err:=os.Lstat(target);if err!=nil{return err};if !st.Mode().IsRegular(){return errors.New("hardlink target is not a regular file")}
   if err=os.MkdirAll(filepath.Dir(dst),0700);err!=nil{return err};if err=os.Link(target,dst);err!=nil{return err}
  default:
   return fmt.Errorf("unsupported tar entry type %d",h.Typeflag)
  }
 }
 return nil
}
