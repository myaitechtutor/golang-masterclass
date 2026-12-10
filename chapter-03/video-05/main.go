package main

import "fmt"

func main() {
	for i := 0; i < 3; i++ {
		fmt.Println(i)
	}
	stock := 3
	for stock > 0 {
		stock--
	}
	fmt.Println("Stock:", stock)
	names := []string{"Asha", "Ravi"}
	for i, name := range names {
		fmt.Println(i, name)
	}
	for i, r := range "Aé" {
		fmt.Printf("%d %U\n", i, r)
	}
	for i := range 3 {
		fmt.Println("Repeat:", i)
	}
	for _, name := range names {
		if name == "Ravi" {
			fmt.Println("Found")
			break
		}
	}
	total := 0
	for _, sale := range []int{100, -5, 250} {
		if sale < 0 {
			continue
		}
		total += sale
	}
	fmt.Println("Total:", total)
	for i := 0; i < 5; i++ {
		if i == 2 {
			continue
		}
		if i == 4 {
			break
		}
		fmt.Println(i)
	}
}
