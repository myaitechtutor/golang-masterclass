package main

import "fmt"

func main() {
	a := [5]int{10, 20, 30, 40, 50}
	s := a[1:4]
	fmt.Println("view:", s, "len:", len(s), "cap:", cap(s))
	fmt.Println("reslice:", s[1:3], s[:4])
	s[0] = 99
	fmt.Println("array:", a)
	left, right := a[:3], a[2:]
	left[2] = 77
	fmt.Println("overlap:", right[0])
	x := []int{10, 20, 30}
	y := x
	y[0] = 99
	fmt.Println("assignment:", x)
	var n []int
	e := []int{}
	fmt.Println("nil:", n == nil, e == nil)
	stock := [5]int{12, 18, 25, 9, 30}
	window := stock[1:4]
	window[1] -= 5
	fmt.Println("inventory:", stock)
	q := [4]int{5, 10, 15, 20}
	v := q[1:3]
	v[1] = 99
	fmt.Println("quiz:", q, len(v), cap(v))
}
