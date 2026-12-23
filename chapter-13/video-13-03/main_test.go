package main

import ("testing";"os")
func TestSave(t *testing.T){p,e:=save(t.TempDir(),"note.txt","hello");if e!=nil{t.Fatal(e)};b,e:=os.ReadFile(p);if e!=nil||string(b)!="hello"{t.Fatal(string(b),e)}}
