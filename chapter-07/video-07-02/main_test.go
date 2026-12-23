package main

import "testing"

func TestCounter(t *testing.T) {
	c := Counter{}
	var i Incrementer = &c
	i.Inc()
	if c.Read() != 1 {
		t.Fatal(c)
	}
}
