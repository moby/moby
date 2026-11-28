package oci
import("bufio";"io")
func newBufferedReader(r io.Reader)(*bufio.Reader,error){return bufio.NewReaderSize(r,32),nil}
func isGzip(r *bufio.Reader)bool{b,err:=r.Peek(2);return err==nil&&b[0]==0x1f&&b[1]==0x8b}
