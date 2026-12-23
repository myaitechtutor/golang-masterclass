package main

import "fmt"
func First[T any](s []T)(T,bool){if len(s)==0{var zero T;return zero,false};return s[0],true}
type Box[T any] struct{Value T}
func main(){fmt.Println(First([]int{42,7}));fmt.Println(Box[string]{Value:"Go"})}
