package oci
import("errors";"fmt";"regexp";"strings")
type Reference struct{Registry,Repository,Tag,Digest string}
var componentRE=regexp.MustCompile("^[a-z0-9]+(?:[._-][a-z0-9]+)*$")
var digestRE=regexp.MustCompile("^sha256:[a-f0-9]{64}$")
func ParseReference(input string)(Reference,error){
 var out Reference;s:=strings.TrimSpace(input)
 if s==""||strings.ContainsAny(s," \t\r\n"){return out,errors.New("invalid empty or whitespace image reference")}
 if strings.Contains(s,"://"){return out,errors.New("image reference must not contain URL scheme")}
 if at:=strings.LastIndex(s,"@");at>=0{out.Digest=s[at+1:];s=s[:at];if !digestRE.MatchString(out.Digest){return out,fmt.Errorf("invalid digest %q",out.Digest)}}
 slash:=strings.LastIndex(s,"/");colon:=strings.LastIndex(s,":")
 if colon>slash{out.Tag=s[colon+1:];s=s[:colon];if out.Tag==""{return out,errors.New("empty tag")}}
 parts:=strings.Split(s,"/")
 if strings.Contains(parts[0],".")||strings.Contains(parts[0],":")||parts[0]=="localhost"{out.Registry=parts[0];parts=parts[1:]}else{out.Registry="registry-1.docker.io"}
 if len(parts)==0{return out,errors.New("missing repository")}
 if out.Registry=="registry-1.docker.io"&&len(parts)==1{parts=append([]string{"library"},parts...)}
 for _,p:=range parts{if p==""||!componentRE.MatchString(p){return out,fmt.Errorf("invalid repository component %q",p)}}
 out.Repository=strings.Join(parts,"/")
 if out.Tag==""&&out.Digest==""{out.Tag="latest"}
 if out.Tag!=""&&(len(out.Tag)>128||strings.ContainsAny(out.Tag," /:@")){return out,errors.New("invalid tag")}
 return out,nil
}
func(r Reference)String()string{s:=r.Registry+"/"+r.Repository;if r.Tag!=""{s+=":"+r.Tag};if r.Digest!=""{s+="@"+r.Digest};return s}
