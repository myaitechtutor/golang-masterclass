package main

import "fmt"

var company = "Demo Labs"

func main() {
	var name string = "Pavana"
	age := 35
	var active = true
	age = 36
	fmt.Println(name, age, active)
	var count int
	fmt.Println("Zero:", count)
	age, city := 37, "Bengaluru"
	fmt.Println(age, city)
	if true {
		age := 40
		fmt.Println("Inner:", age)
	}
	fmt.Println("Outer:", age)
	fmt.Println(company)
}
