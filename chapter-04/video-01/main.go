package main

import "fmt"

func update(a *[3]int) { a[0] = 100 }
func main() {
	var zero [3]int
	fmt.Println("Zero:", zero)
	scores := [...]int{80, 90, 70}
	fmt.Println("Length/capacity:", len(scores), cap(scores))
	for i, v := range scores {
		fmt.Println(i, v)
	}
	b := scores
	b[0] = 100
	fmt.Println("Copy:", scores, b)
	update(&scores)
	fmt.Println("Updated:", scores)
	sales := [7]int{120, 150, 90, 200, 80, 160, 100}
	total := 0
	for _, v := range sales {
		total += v
	}
	fmt.Printf("Total: %d, average: %.2f\n", total, float64(total)/float64(len(sales)))
	matrix := [2][2]int{{1, 2}, {3, 4}}
	fmt.Println("Matrix:", matrix[1][0])
	fmt.Println("Equal:", [2]int{1, 2} == [2]int{1, 2})
}
