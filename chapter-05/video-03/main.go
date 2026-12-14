package main

import "fmt"

func add(a, b int) int { return a + b }
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}
func inspect(nums ...int) {
	fmt.Printf("%T\n", nums)
	fmt.Println(nums)
	fmt.Println("nil:", nums == nil, "length:", len(nums))
}
func bill(label string, prices ...int) { fmt.Println(label, sum(prices...)) }
func change(nums ...int) {
	if len(nums) != 0 {
		nums[0] = 99
	}
}
func stats(nums ...int) (int, int) { return len(nums), sum(nums...) }
func checkout(prices ...int) (int, int) {
	subtotal := sum(prices...)
	discount := 0
	if subtotal >= 1000 {
		discount = subtotal / 10
	}
	return subtotal, subtotal - discount
}
func main() {
	fmt.Println(add(10, 20))
	fmt.Println(sum(10), sum(10, 20), sum(10, 20, 30))
	inspect(10, 20, 30)
	fmt.Println(sum())
	inspect()
	bill("Cart", 100, 200)
	prices := []int{100, 200, 50}
	fmt.Println(sum(prices...))
	a := []int{10, 20}
	change(a...)
	fmt.Println(a)
	fmt.Println(stats(10, 20, 30))
	fmt.Println("Total", 350, true)
	fmt.Printf("%s: %d\n", "Total", 350)
	fmt.Println(checkout(500, 400, 300))
	fmt.Println(sum([]int{5, 10, 15}...))
}
