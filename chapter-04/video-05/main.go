package main

import "fmt"

func main() {
	employees := map[int]string{101: "Asha", 102: "Ravi"}
	employees[103] = "Neha"
	fmt.Println(employees[102])
	employees[102] = "Rahul"
	fmt.Println(employees[102], len(employees))
	scores := map[string]int{"Asha": 0}
	score, ok := scores["Ravi"]
	fmt.Println(score, ok)
	var nilMap map[string]int
	fmt.Println(nilMap == nil, nilMap["pen"])
	a := map[string]int{"pen": 5}
	b := a
	b["pen"] = 9
	fmt.Println(a["pen"])
	counts := make(map[string]int)
	counts["pen"]++
	counts["pen"]++
	fmt.Println(counts["pen"])
	stock := map[string]int{"pen": 10}
	stock["book"] = 20
	stock["pen"] += 5
	stock["pen"] -= 3
	fmt.Println(stock["pen"])
	m := map[string]int{"A": 5}
	m["A"] += 2
	m["B"] = 4
	fmt.Println(m["A"], m["C"], len(m))
}
