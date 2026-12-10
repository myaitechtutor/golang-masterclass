package main

import "fmt"

func check() bool { fmt.Println("check called"); return true }
func main() {
	age := 18
	fmt.Println("Equality:", age == 18, age != 18)
	fmt.Println("Boundary:", age > 18, age >= 18)
	fmt.Println("Strings:", "Go" == "go", "apple" < "banana")
	inStock, paid := true, false
	fmt.Println("Order:", inStock && paid)
	fmt.Println("OR:", false || true, "NOT:", !false)
	fmt.Println("Short circuit AND:", false && check())
	fmt.Println("Short circuit OR:", true || check())
	fmt.Println("Evaluated:", true && check())
	total, count := 20, 0
	fmt.Println("Safe division:", count != 0 && total/count > 2)
	active, admin, owner := true, false, true
	fmt.Println("Access:", active && (admin || owner))
	fmt.Println("Quiz:", age >= 18 && false)
}
