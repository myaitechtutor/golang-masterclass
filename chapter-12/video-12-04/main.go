package main

import "fmt"
type Point struct{X,Y int}
func localSum(x,y int)int{p:=Point{x,y};return p.X+p.Y}
func newPoint(x,y int)*Point{return &Point{x,y}}
func main(){fmt.Println(localSum(2,3));fmt.Println(newPoint(2,3))}
