package main

import "fmt"

const MaxRetries = 3
const Limit = 100

type Status int

const (
	Pending Status = iota
	Processing
	Completed
)
const (
	Guest = iota + 1
	Editor
	Admin
)
const (
	Read = 1 << iota
	Write
	Execute
)

func main() {
	var a int = Limit
	var b float64 = Limit
	fmt.Println("Limit:", a, b)
	fmt.Println("Retries:", MaxRetries)
	status := Pending
	fmt.Println("Pending:", status)
	status = Processing
	fmt.Println("Processing:", status)
	status = Completed
	fmt.Println("Completed:", status)
	fmt.Println("Roles:", Guest, Editor, Admin)
	fmt.Println("Flags:", Read, Write, Execute)
}
