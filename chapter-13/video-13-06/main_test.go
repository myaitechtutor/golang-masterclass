package main

import "testing"
func TestConfig(t *testing.T){t.Setenv("APP_ENV","staging");if v,e:=config(nil);v!="staging"||e!=nil{t.Fatal(v,e)};if v,e:=config([]string{"-env=production"});v!="production"||e!=nil{t.Fatal(v,e)}}
