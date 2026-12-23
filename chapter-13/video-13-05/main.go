package main

import("fmt";"encoding/json";"io";"strings")
type Employee struct{ID int `json:"id"`;Name string `json:"name"`}
func decode(r io.Reader)(Employee,error){var e Employee;d:=json.NewDecoder(r);d.DisallowUnknownFields();if err:=d.Decode(&e);err!=nil{return e,err};var extra any;if err:=d.Decode(&extra);err!=io.EOF{return e,fmt.Errorf("expected one JSON value")};return e,nil}
func main(){e,err:=decode(strings.NewReader(`{"id":1,"name":"Asha"}`));if err!=nil{fmt.Println(err);return};b,err:=json.Marshal(e);fmt.Println(string(b),err)}
