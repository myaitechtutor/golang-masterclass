package main

import (
	"fmt"
	"sort"
)

func main() {
	stock := map[string]int{"pen": 10, "book": 20, "ruler": 0}
	for _, k := range []string{"ruler", "unknown"} {
		v, ok := stock[k]
		fmt.Println(k, v, ok)
	}
	delete(stock, "unknown")
	for k, v := range stock {
		if v == 0 {
			delete(stock, k)
		}
	}
	keys := make([]string, 0, len(stock))
	for k := range stock {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	total := 0
	for _, k := range keys {
		fmt.Println(k, stock[k])
		total += stock[k]
	}
	fmt.Println("Total:", total)
	alias := stock
	clear(stock)
	fmt.Println("After clear:", len(alias))
}
