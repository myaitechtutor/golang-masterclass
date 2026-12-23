package main

import "fmt"
func steal(victim *[]int)[]int{n:=len(*victim)/2;if n==0{return nil};start:=len(*victim)-n;stolen:=append([]int(nil),(*victim)[start:]...);*victim=(*victim)[:start];return stolen}
func main(){busy:=[]int{1,2,3,4};idle:=steal(&busy);fmt.Println("busy",busy,"idle",idle)}
