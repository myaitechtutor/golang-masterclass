package main

import "fmt"
func generate(values ...int)<-chan int{out:=make(chan int);go func(){defer close(out);for _,v:=range values{out<-v}}();return out}
func square(in <-chan int)<-chan int{out:=make(chan int);go func(){defer close(out);for v:=range in{out<-v*v}}();return out}
func total(values ...int)int{s:=0;for v:=range square(generate(values...)){s+=v};return s}
func main(){fmt.Println(total(1,2,3))}
