package main

import "fmt"

type Product struct{ Stock int }

func updateValue(n int) { n = 100 }
func update(p *int)     { *p = 100 }
func sell(p *Product, qty int) bool {
	if p == nil || qty <= 0 || qty > p.Stock {
		return false
	}
	p.Stock -= qty
	return true
}
func main() {
	score := 80
	p := &score
	fmt.Println(*p)
	*p = 95
	fmt.Println(score)
	q := p
	*q = 20
	fmt.Println(*p, score)
	var missing *int
	fmt.Println(missing == nil)
	if missing != nil {
		fmt.Println(*missing)
	} else {
		fmt.Println("No value")
	}
	fresh := new(int)
	fmt.Println(*fresh)
	*fresh = 42
	fmt.Println(*fresh)
	score = 80
	updateValue(score)
	fmt.Println(score)
	update(&score)
	fmt.Println(score)
	item := Product{Stock: 10}
	fmt.Println(sell(&item, 3), item.Stock)
	fmt.Println(sell(&item, 9), item.Stock)
	n := 5
	a := &n
	b := a
	*b = 12
	fmt.Println(n, *a)
}
