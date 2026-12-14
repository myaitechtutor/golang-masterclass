package main

import (
	"example.com/shop/pricing"
	"fmt"
	text "strings"
)

func main() {
	fmt.Println("Hello Go")
	fmt.Println(text.ToUpper("go"))
	subtotal := pricing.Total(250, 5)
	fmt.Println(subtotal, pricing.Final(subtotal))
}
