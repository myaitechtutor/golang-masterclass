package main

import "fmt"
type Number interface{~int|~int64|~float64}
func Sum[T Number](values []T)T{var total T;for _,v:=range values{total+=v};return total}
type Salary int64
func main(){fmt.Println(Sum([]Salary{100,200}));fmt.Println(Sum([]float64{1.5,2.5}))}
