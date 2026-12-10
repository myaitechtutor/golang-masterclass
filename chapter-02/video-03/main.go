package main

import "fmt"

func main() {
	var stock int
	var title string
	var available bool
	var n uint8 = 255
	n++
	a, b := 0.1, 0.2
	z := 3 + 4i
	var id int64 = 101
	var salaryPaise int64 = 70000000
	fmt.Printf("Zero values: %d %q %t\n", stock, title, available)
	fmt.Println("Overflow:", n)
	fmt.Printf("Float sum: %.17f\n", a+b)
	fmt.Println("Complex:", z)
	fmt.Println("Employee:", id, salaryPaise)
}
