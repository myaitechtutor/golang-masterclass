package main

import "fmt"

type Product struct{ Stock, UnitPrice int }

func (p Product) Value() int        { return p.Stock * p.UnitPrice }
func (p Product) Preview(n int) int { p.Stock -= n; return p.Stock }
func (p *Product) Sell(n int) bool {
	if p == nil || n <= 0 || n > p.Stock {
		return false
	}
	p.Stock -= n
	return true
}

type Seller interface{ Sell(int) bool }

var _ Seller = (*Product)(nil)

type Basket struct{ Items []int }

func (b Basket) Change() { b.Items[0] = 99 }
func main() {
	p := Product{10, 250}
	fmt.Println(p.Preview(3))
	fmt.Println(p.Stock)
	p.Sell(3)
	fmt.Println(p.Value())
	b := Basket{[]int{1}}
	b.Change()
	fmt.Println("Shared slice:", b.Items)
	q := Product{Stock: 10}
	q.Preview(4)
	q.Sell(2)
	fmt.Println("Quiz:", q.Stock)
}
