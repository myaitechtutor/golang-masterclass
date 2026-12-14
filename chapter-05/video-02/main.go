package main

import "fmt"

func divide(a, b int) (int, int) { return a / b, a % b }
func student() (string, int)     { return "Mia", 90 }
func lookup(id int) (string, bool) {
	if id == 1 {
		return "Mia", true
	}
	return "", false
}
func safeDivide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("zero divisor")
	}
	return a / b, nil
}
func dimensions() (width, height int) { width = 10; height = 5; return width, height }
func profile() (name string, age int) { name = "Mia"; age = 10; return name, age }
func defaults() (count int, ok bool)  { return }
func total(price int) (amount int)    { amount = price * 2; return amount }
func split(n int) (half, rest int)    { half = n / 2; rest = n - half; return }
func order(price, qty int) (subtotal, discount, final int) {
	subtotal = price * qty
	if subtotal >= 1000 {
		discount = subtotal / 10
	}
	final = subtotal - discount
	return subtotal, discount, final
}
func example() (a, b int) { a = 7; return }
func main() {
	fmt.Println(divide(17, 5))
	fmt.Println(student())
	q, _ := divide(17, 5)
	fmt.Println(q)
	fmt.Println(lookup(2))
	v, err := safeDivide(12, 0)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(v)
	}
	fmt.Println(dimensions())
	fmt.Println(profile())
	fmt.Println(defaults())
	fmt.Println(total(50))
	fmt.Println(split(9))
	fmt.Println(order(250, 5))
	fmt.Println(example())
}
