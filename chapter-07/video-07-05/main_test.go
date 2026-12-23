package main

import "testing"

type fakeNotifier struct{ message string }

func (f *fakeNotifier) Send(m string) error { f.message = m; return nil }
func TestWelcome(t *testing.T) {
	f := &fakeNotifier{}
	s := NewEmployeeService(f)
	if err := s.Welcome("Asha"); err != nil || f.message != "Welcome Asha" {
		t.Fatal(err, f.message)
	}
}
