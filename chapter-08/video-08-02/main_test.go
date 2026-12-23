package main

import "testing"
func TestValidate(t *testing.T){if validate("",20)!=ErrEmpty{t.Fatal("expected sentinel")};if e:=validate("Asha",-1);e==nil||e.Error()!="invalid age: -1"{t.Fatal(e)};if e:=validate("Asha",20);e!=nil{t.Fatal(e)}}
