package main

import ("testing";"strings")
func TestDecode(t *testing.T){e,err:=decode(strings.NewReader(`{"id":1,"name":"Asha"}`));if err!=nil||e.ID!=1||e.Name!="Asha"{t.Fatal(e,err)};if _,err:=decode(strings.NewReader(`{"unknown":1}`));err==nil{t.Fatal("expected unknown field error")}}
