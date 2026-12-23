package main

import ("testing"; "errors")
func TestUpdate(t *testing.T){if !errors.Is(update(2,100),ErrNotFound){t.Fatal("expected missing employee")};var e *SalaryError;if !errors.As(update(1,-100),&e)||e.Amount!=-100{t.Fatal(e)};if update(1,100)!=nil{t.Fatal("valid salary rejected")}}
