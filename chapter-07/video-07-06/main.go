package main

import "fmt"

type Employee struct {
	ID   int
	Name string
}
type EmployeeReader interface{ Find(int) (Employee, bool) }
type EmployeeWriter interface{ Save(Employee) }
type MemoryStore map[int]Employee

func (m MemoryStore) Find(id int) (Employee, bool) { e, ok := m[id]; return e, ok }
func (m MemoryStore) Save(e Employee)              { m[e.ID] = e }

// The reporting service depends only on the capability it needs.
type ReportService struct{ reader EmployeeReader }

func (s ReportService) Name(id int) (string, bool) { e, ok := s.reader.Find(id); return e.Name, ok }
func main() {
	m := MemoryStore{}
	var w EmployeeWriter = m
	w.Save(Employee{1, "Asha"})
	s := ReportService{m}
	fmt.Println(s.Name(1))
}
