package main

import "fmt"
//go:noinline
func local(x int)int{p:=&x;return *p+1}
//go:noinline
func escaping(x int)*int{return &x}
var retained *int
func main(){retained=escaping(41);fmt.Println(local(41),*retained)}
