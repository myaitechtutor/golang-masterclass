package main

import ("fmt"; "errors")
func divide(a,b int)(int,error){if b==0{return 0,errors.New("division by zero")};return a/b,nil}
func main(){v,err:=divide(10,0);if err!=nil{fmt.Println(err);return};fmt.Println(v)}
