package main

import "fmt"

func main() {
	balance := 1000
	balance += 500
	balance -= 200
	fmt.Println("Balance:", balance)
	a, b := 7, 2
	fmt.Println("Division:", a/b, float64(a)/float64(b), -a/b)
	fmt.Println("Remainder:", a%b, -a%b)
	fmt.Println("Boxes and leftovers:", 25/6, 25%6)
	stock := 10
	stock += 5
	stock -= 3
	stock *= 2
	fmt.Println("Stock:", stock)
	n := 25
	n /= 4
	n %= 4
	n++
	n--
	fmt.Println("Compound:", n)
	fmt.Println("Precedence:", 2+3*4, (2+3)*4, 20/5*2)
	price, qty := 25000, 3
	total := price * qty
	total -= 5000
	fmt.Println("Invoice paise:", total)
	n = 17
	n /= 3
	n += 2
	fmt.Println("Quiz:", n)
}
