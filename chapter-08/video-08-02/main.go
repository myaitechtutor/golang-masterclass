package main

import ("fmt"; "errors")
var ErrEmpty=errors.New("empty name")
func validate(name string,age int)error{if name==""{return ErrEmpty};if age<0{return fmt.Errorf("invalid age: %d",age)};return nil}
func main(){fmt.Println(validate("",20));fmt.Println(validate("Asha",-1))}
