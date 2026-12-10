package main

import "fmt"

func main() {
	s := make([]int, 2, 4)
	s[0], s[1] = 10, 20
	fmt.Println(s, len(s), cap(s))
	s = append(s, 30)
	fmt.Println(s, len(s), cap(s))
	s = append(s, 40, 50)
	fmt.Println(s, len(s), cap(s))
	var nilSlice []int
	nilSlice = append(nilSlice, 42)
	fmt.Println(nilSlice)
	a := []int{10, 20, 30}
	b := append(a[:2], 99)
	fmt.Println(a, b)
	stock := []int{10, -1, 25, 0, 40}
	valid := make([]int, 0, len(stock))
	for _, n := range stock {
		if n > 0 {
			valid = append(valid, n)
		}
	}
	fmt.Println(valid, len(valid), cap(valid))
}
