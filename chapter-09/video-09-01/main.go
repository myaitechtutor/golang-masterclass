package main

import("fmt";"sync")
func sumParallel(a,b []int)int{var wg sync.WaitGroup;var x,y int;wg.Add(2);go func(){defer wg.Done();for _,v:=range a{x+=v}}();go func(){defer wg.Done();for _,v:=range b{y+=v}}();wg.Wait();return x+y}
func main(){fmt.Println(sumParallel([]int{1,2},[]int{3,4}))}
