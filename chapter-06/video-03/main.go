package main

import "fmt"

type Order struct{ Qty int }
type Cart struct{ Items []int }

func change(n int)               { n = 20 }
func double(n int) int           { return n * 2 }
func changePtr(p *int)           { *p = 20 }
func redirect(p *int)            { other := 99; p = &other; _ = p }
func changeOrder(o Order)        { o.Qty = 5 }
func changeOrderPtr(o *Order)    { o.Qty = 5 }
func changeArray(a [2]int)       { a[0] = 99 }
func changeSlice(s []int)        { s[0] = 99 }
func grow(s []int) []int         { return append(s, 3) }
func changeMap(m map[string]int) { m["qty"] = 5 }
func add(o *Order, qty int) bool {
	if o == nil || qty <= 0 {
		return false
	}
	o.Qty += qty
	return true
}
func main() {
	n := 10
	change(n)
	fmt.Println(n)
	fmt.Println(double(n))
	changePtr(&n)
	fmt.Println(n)
	n = 10
	p := &n
	redirect(p)
	fmt.Println(*p)
	o := Order{2}
	changeOrder(o)
	fmt.Println(o.Qty)
	changeOrderPtr(&o)
	fmt.Println(o.Qty)
	a := [2]int{1, 2}
	changeArray(a)
	fmt.Println(a)
	s := []int{1, 2}
	changeSlice(s)
	fmt.Println(s)
	t := grow(s)
	fmt.Println(len(s), len(t))
	m := map[string]int{"qty": 2}
	changeMap(m)
	fmt.Println(m["qty"])
	c := Cart{[]int{1, 2}}
	d := c
	d.Items[0] = 99
	fmt.Println(c.Items)
	o = Order{2}
	fmt.Println(add(&o, 3), o.Qty)
	fmt.Println(add(nil, 3))
	q := p
	*q = 30
	q = nil
	fmt.Println(n, *p)
}
