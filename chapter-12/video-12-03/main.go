package main

import "fmt"
type Set[T comparable] map[T]struct{}
func(s Set[T])Add(v T){s[v]=struct{}{}}
func(s Set[T])Contains(v T)bool{_,ok:=s[v];return ok}
func main(){s:=make(Set[string]);s.Add("Go");s.Add("Go");fmt.Println(s.Contains("Go"),len(s))}
