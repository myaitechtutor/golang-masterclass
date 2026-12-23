package main

import "fmt"

type Notifier interface{ Send(string) error }
type Console struct{}

func (Console) Send(m string) error { fmt.Println(m); return nil }

type EmployeeService struct{ notifier Notifier }

func NewEmployeeService(n Notifier) EmployeeService { return EmployeeService{notifier: n} }
func (s EmployeeService) Welcome(name string) error { return s.notifier.Send("Welcome " + name) }
func main() {
	s := NewEmployeeService(Console{})
	if err := s.Welcome("Asha"); err != nil {
		fmt.Println(err)
	}
}
