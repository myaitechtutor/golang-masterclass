package main

import ("fmt"; "io"; "os"; "errors")
func readAndClose(r io.ReadCloser)(data []byte,err error){defer func(){err=errors.Join(err,r.Close())}();return io.ReadAll(r)}
func main(){f,e:=os.Open(os.Args[0]);if e!=nil{fmt.Println(e);return};b,e:=readAndClose(f);fmt.Println("bytes:",len(b),"error:",e)}
