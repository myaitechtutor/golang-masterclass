package main

import "fmt"

func main() {
	status := "paid"
	switch status {
	case "pending":
		fmt.Println("Await payment")
	case "paid":
		fmt.Println("Prepare shipment")
	default:
		fmt.Println("Unknown status")
	}
	role := "editor"
	switch role {
	case "admin", "editor":
		fmt.Println("Can edit")
	case "viewer":
		fmt.Println("Read only")
	default:
		fmt.Println("Denied")
	}
	score := 95
	switch {
	case score >= 90:
		fmt.Println("Excellent")
	case score >= 60:
		fmt.Println("Pass")
	default:
		fmt.Println("Improve")
	}
	price, quantity := 250, 4
	switch total := price * quantity; {
	case total >= 1000:
		fmt.Println("Discount eligible")
	default:
		fmt.Println("Regular price")
	}
	switch code := 404; code {
	case 200, 201:
		fmt.Println("Success")
	case 401, 403:
		fmt.Println("Access problem")
	case 404:
		fmt.Println("Not found")
	default:
		fmt.Println("Other response")
	}
	switch 1 {
	case 1:
		fmt.Println("First")
		fallthrough
	case 2:
		fmt.Println("Second")
	}
	var value any = 42
	switch v := value.(type) {
	case int:
		fmt.Println(v + 1)
	case string:
		fmt.Println(v)
	default:
		fmt.Println("Other type")
	}
}
