package main

import ("testing";"bytes";"encoding/json")
func TestLogger(t *testing.T){var b bytes.Buffer;l:=logger(&b);l.Info("created","employee_id",42);var v map[string]any;if e:=json.Unmarshal(b.Bytes(),&v);e!=nil{t.Fatal(e)};if v["msg"]!="created"||v["employee_id"]!=float64(42){t.Fatal(v)}}
