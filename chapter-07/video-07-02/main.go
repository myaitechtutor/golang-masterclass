package main

import "fmt"

type Counter struct{ Value int }

func (c Counter) Read() int { return c.Value }
func (c *Counter) Inc()     { c.Value++ }

type Reader interface{ Read() int }
type Incrementer interface{ Inc() }

var _ Reader = Counter{}
var _ Reader = (*Counter)(nil)
var _ Incrementer = (*Counter)(nil)

// Counter{} does not implement Incrementer: Inc has a pointer receiver.
func main() { c := Counter{}; var i Incrementer = &c; i.Inc(); var r Reader = c; fmt.Println(r.Read()) }
