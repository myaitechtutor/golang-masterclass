package main

import (
	"fmt"
	"strconv"
)

func rating(score int) string {
	if score < 0 || score > 100 {
		return "Invalid"
	}
	if score >= 90 {
		return "Excellent"
	} else if score >= 60 {
		return "Pass"
	}
	return "Improve"
}
func canOrder(stock int) bool {
	if stock <= 0 {
		return false
	}
	return true
}
func main() {
	stock := 5
	if stock > 0 {
		fmt.Println("Available")
	} else {
		fmt.Println("Sold out")
	}
	price, quantity := 250, 5
	if total := price * quantity; total >= 1000 {
		fmt.Println("Discount eligible", total)
	}
	employees := map[int]string{101: "Asha"}
	if name, ok := employees[101]; ok {
		fmt.Println(name)
	} else {
		fmt.Println("Not found")
	}
	if age, err := strconv.Atoi("35"); err != nil {
		fmt.Println("Invalid age")
	} else {
		fmt.Println(age)
	}
	for _, score := range []int{-1, 0, 59, 60, 89, 90, 100, 101} {
		fmt.Println(score, rating(score))
	}
	fmt.Println("Can order:", canOrder(stock))
	if n := 8; n > 10 {
		fmt.Println("High")
	} else if n > 5 {
		fmt.Println("Medium")
	} else {
		fmt.Println("Low")
	}
}
