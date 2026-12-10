package main

import (
	"fmt"
	"strconv"
)

func main() {
	count := 5
	price := 2.5
	fmt.Println("Total:", float64(count)*price)
	x := -3.9
	fmt.Println("Truncated:", int(x))
	n := 300
	fmt.Println("Narrowed:", uint8(n))
	letter := 65
	fmt.Println("Code point:", string(rune(letter)), "Digits:", strconv.Itoa(letter))
	age, err := strconv.Atoi("35")
	if err != nil || age < 0 {
		fmt.Println("Invalid age")
		return
	}
	fmt.Println("Next year:", age+1)
	if _, err := strconv.Atoi("abc"); err != nil {
		fmt.Println("Invalid numeric input")
	}
	f, err := strconv.ParseFloat("19.95", 64)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Formatted:", strconv.FormatFloat(f, 'f', 2, 64))
}
