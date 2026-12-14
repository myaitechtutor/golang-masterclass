package main

import "fmt"

type Student struct {
	Name       string
	Age, Score int
}
type Address struct{ City string }
type Customer struct {
	Name    string
	Address Address
}
type ProductID int
type IDAlias = int
type Order struct {
	ID              ProductID
	Price, Quantity int
}

func show(s Student)                 { fmt.Println(s.Name, s.Score) }
func newStudent(name string) Student { return Student{Name: name} }
func main() {
	s := Student{Name: "Mia", Age: 12, Score: 90}
	fmt.Println(s.Name, s.Score)
	s.Score = 95
	fmt.Println(s.Score)
	var empty Student
	fmt.Printf("%+v\n", empty)
	a := Student{Name: "Mia", Score: 90}
	b := a
	b.Score = 100
	fmt.Println(a.Score, b.Score)
	fmt.Println(Student{"Raj", 13, 88})
	show(a)
	fmt.Println(newStudent("Mia"))
	c := Customer{Name: "Mia", Address: Address{City: "Bengaluru"}}
	fmt.Println(c.Address.City)
	students := []Student{{Name: "Mia", Score: 90}, {Name: "Raj", Score: 88}}
	fmt.Println(students[1].Name)
	var id ProductID = 101
	var n int = int(id)
	var alias IDAlias = n
	fmt.Println(id, n, alias)
	o := Order{ID: 101, Price: 250, Quantity: 3}
	fmt.Println(o.Price * o.Quantity)
	b = a
	b.Score = 75
	fmt.Println(a.Score)
}
