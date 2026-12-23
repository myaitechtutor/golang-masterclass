package main

import "fmt"

type Failure struct{}

func (*Failure) Error() string { return "failure" }
func bad() error               { var p *Failure; return p }
func good() error              { return nil }
func main()                    { var v any; fmt.Println(v == nil); fmt.Println(bad() == nil); fmt.Println(good() == nil) }
