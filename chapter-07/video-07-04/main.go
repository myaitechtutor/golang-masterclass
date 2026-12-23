package main

import "fmt"

func describe(v any) string {
	switch x := v.(type) {
	case string:
		return "string: " + x
	case int:
		return fmt.Sprintf("int: %d", x)
	case nil:
		return "nil"
	default:
		return "other"
	}
}
func main() {
	var v any = "Go"
	if s, ok := v.(string); ok {
		fmt.Println(s)
	}
	_, ok := v.(int)
	fmt.Println(ok)
	fmt.Println(describe(42))
}
