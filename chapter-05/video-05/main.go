package main

import "fmt"

type Operation func(int, int) int

func double(n int) int                     { return n * 2 }
func square(n int) int                     { return n * n }
func add(a, b int) int                     { return a + b }
func multiply(a, b int) int                { return a * b }
func apply(n int, f func(int) int) int     { return f(n) }
func calculate(a, b int, op Operation) int { return op(a, b) }
func notify(done func(string))             { done("Order ready") }
func makeMultiplier(k int) func(int) int   { return func(n int) int { return n * k } }
func filter(xs []int, keep func(int) bool) []int {
	out := []int{}
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}
func price(total int, rule func(int) int) int { return rule(total) }
func main() {
	fmt.Println(apply(5, double))
	f := double
	fmt.Println(f(5))
	f = double
	fmt.Println(f(6))
	fmt.Println(f(4))
	f = square
	fmt.Println(f(4))
	var op Operation = add
	fmt.Println(op(3, 4))
	fmt.Println(calculate(8, 2, add))
	fmt.Println(calculate(8, 2, multiply))
	op = multiply
	fmt.Println(calculate(3, 4, op))
	fmt.Println(calculate(8, 2, func(a, b int) int { return a - b }))
	notify(func(s string) { fmt.Println(s) })
	times3, times5 := makeMultiplier(3), makeMultiplier(5)
	fmt.Println(times3(4), times5(4))
	var optional Operation
	if optional != nil {
		fmt.Println(optional(2, 3))
	}
	member := func(n int) int { return n * 90 / 100 }
	fmt.Println(price(1200, member))
	fmt.Println(filter([]int{1, 2, 3, 4}, func(n int) bool { return n%2 == 0 }))
}
