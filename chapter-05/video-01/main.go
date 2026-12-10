package main

import "fmt"

func add(a, b int) int    { return a + b }
func change(n int)        { n = 99 }
func changeFirst(s []int) { s[0] = 99 }
func total(p, q int) int  { return p * q }
func discount(n int) int {
	if n >= 1000 {
		return n / 10
	}
	return 0
}
func main() {
	fmt.Println("Sum:", add(3, 4))
	x := 10
	change(x)
	fmt.Println("Original:", x)
	a := []int{10, 20}
	changeFirst(a)
	fmt.Println("Slice:", a)
	amount := total(250, 5)
	fmt.Println("Total:", amount, "Discount:", discount(amount), "Net:", amount-discount(amount))
}
