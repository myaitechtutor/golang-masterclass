package main

import "fmt"

type Person struct{ Name string }

func (p Person) Greet() string    { return "Hello " + p.Name }
func (p *Person) Rename(n string) { p.Name = n }

type Address struct{ City string }
type Employee struct {
	Profile Person
	ID      int
}
type Staff struct {
	Person
	ID int
}
type Manager struct {
	Person
	Name string
}
type A struct{ Name string }
type B struct{ Name string }
type C struct {
	A
	B
}
type SharedStaff struct {
	*Person
	ID int
}
type Order struct {
	Customer Person
	Shipping Address
}

func main() {
	e := Employee{Profile: Person{Name: "Mia"}, ID: 101}
	fmt.Println(e.Profile.Name)
	s := Staff{Person: Person{Name: "Mia"}, ID: 101}
	fmt.Println(s.Greet())
	s.Rename("Tara")
	fmt.Println(s.ID, s.Greet())
	m := Manager{Person: Person{Name: "Inner"}, Name: "Outer"}
	fmt.Println(m.Name, m.Person.Name)
	c := C{A: A{"A"}, B: B{"B"}}
	fmt.Println(c.A.Name, c.B.Name)
	p := &Person{Name: "Mia"}
	shared := SharedStaff{Person: p}
	shared.Rename("Tara")
	fmt.Println(p.Name)
	s.Name = "Tara"
	fmt.Println(s.Person.Name)
}
