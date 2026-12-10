package main

import (
	"fmt"
	"slices"
)

func main() {
	a := []int{10, 20, 30}
	b := a
	b[0] = 99
	fmt.Println("Assignment:", a, b)
	c := make([]int, len(a))
	n := copy(c, a)
	c[0] = 50
	fmt.Println("Copy:", a, c, n)
	d := make([]int, 0, 3)
	fmt.Println("Zero length copy:", copy(d, a))
	x := []int{10, 20, 30, 40}
	copy(x[1:], x[:3])
	fmt.Println("Overlap:", x)
	stock := []int{10, 20, 30}
	y := append(stock[:2], 99)
	fmt.Println("Shared append:", stock, y)
	stock = []int{10, 20, 30}
	z := append(stock[:2:2], 99)
	fmt.Println("Limited capacity:", stock, z)
	nested := [][]int{{10, 20}, {30}}
	shallow := slices.Clone(nested)
	shallow[0][0] = 99
	fmt.Println("Shallow:", nested)
	deep := make([][]int, len(nested))
	for i, v := range nested {
		deep[i] = slices.Clone(v)
	}
	deep[0][0] = 50
	fmt.Println("Deep:", nested, deep)
	snapshot := slices.Clone(stock)
	stock[0] = 50
	fmt.Println("Snapshot:", snapshot, stock)
}
