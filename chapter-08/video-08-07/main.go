package main

import "fmt"
func boundary(fn func())(err error){defer func(){if p:=recover();p!=nil{err=fmt.Errorf("unexpected panic: %v",p)}}();fn();return nil}
func main(){fmt.Println(boundary(func(){panic("broken invariant")}));fmt.Println(boundary(func(){}))}
