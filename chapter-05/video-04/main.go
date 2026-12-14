package main

import "fmt"

func greet()                              { fmt.Println("Hello") }
func multiplier(factor int) func(int) int { return func(n int) int { return n * factor } }
func newCounter() func() int              { count := 0; return func() int { count++; return count } }
func discount(rate int) func(int) int     { return func(price int) int { return price - price*rate/100 } }
func main() {
	func() { fmt.Println("Hello Go") }()
	greet()
	add := func(a, b int) int { return a + b }
	fmt.Println(add(3, 4))
	double := func(n int) int { return n * 2 }
	fmt.Println(double(6))
	result := func(n int) int { return n * n }(5)
	fmt.Println(result)
	message := "Hello"
	show := func() { fmt.Println(message) }
	show()
	count := 0
	next := func() int { count++; return count }
	fmt.Println(next())
	count = 10
	inc := func() { count++ }
	inc()
	fmt.Println(count)
	name := "Mia"
	showName := func() { fmt.Println(name) }
	name = "Tara"
	showName()
	times3 := multiplier(3)
	fmt.Println(times3(5))
	counter := newCounter()
	fmt.Println(counter(), counter(), counter())
	a, b := newCounter(), newCounter()
	fmt.Println(a(), a(), b())
	x := 10
	snapshot := x
	read := func() int { return snapshot }
	x = 20
	fmt.Println(read())
	member := discount(10)
	fmt.Println(member(1200))
	a, b = newCounter(), newCounter()
	a()
	a()
	fmt.Println(b())
}
