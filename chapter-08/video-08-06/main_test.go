package main

import ("testing"; "io")
type tracked struct{closed bool}
func(r *tracked)Read(p []byte)(int,error){return 0,io.EOF}
func(r *tracked)Close()error{r.closed=true;return nil}
func TestCleanup(t *testing.T){r:=&tracked{};_,e:=readAndClose(r);if e!=nil||!r.closed{t.Fatal(e,r.closed)}}
