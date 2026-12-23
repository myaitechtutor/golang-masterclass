package main

import("fmt";"reflect";"encoding/json")
type Employee struct{ID int `json:"id"`;Name string `json:"name"`}
func jsonTag(v any,field string)(string,bool){t:=reflect.TypeOf(v);if t==nil{return "",false};if t.Kind()==reflect.Pointer{t=t.Elem()};if t.Kind()!=reflect.Struct{return "",false};f,ok:=t.FieldByName(field);if !ok{return "",false};return f.Tag.Lookup("json")}
func main(){e:=Employee{1,"Asha"};fmt.Println(jsonTag(e,"Name"));b,err:=json.Marshal(e);if err!=nil{fmt.Println(err);return};fmt.Println(string(b))}
