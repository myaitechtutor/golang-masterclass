package main

import "fmt"

func main() {
	fmt.Print("Go")
	fmt.Println("Lang")
	fmt.Printf("Name: %s\n", "Alex")
	fmt.Printf("%s: %d\n", "Age", 35)
	fmt.Printf("%.2f | %.0f\n", 19.876, 19.876)
	x := 1000000.0
	fmt.Printf("%e | %g | %.0f\n", x, x, x)
	fmt.Printf("%v %T %t\n", 35, 35, true)
	fmt.Printf("%q %c %U\n", "Go\nLang", 'A', 'A')
	fmt.Printf("%b %o %x %X\n", 42, 42, 42, 42)
	fmt.Printf("|%8s| |%-8s|\n", "Go", "Go")
	fmt.Printf("%04d %+d %d%%\n", 42, 42, 15)
	msg := fmt.Sprintf("Hello, %s!", "Alex")
	fmt.Println(msg)
	fmt.Printf("%-12s %10.2f\n", "Alex", 1250.5)
	fmt.Println(fmt.Sprintf("%04d | %.2f", 7, 3.5))
}
