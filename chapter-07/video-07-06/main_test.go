package main

import "testing"

func TestReport(t *testing.T) {
	m := MemoryStore{1: Employee{1, "Asha"}}
	s := ReportService{m}
	if n, ok := s.Name(1); !ok || n != "Asha" {
		t.Fatal(n, ok)
	}
	if _, ok := s.Name(2); ok {
		t.Fatal("unexpected employee")
	}
}
