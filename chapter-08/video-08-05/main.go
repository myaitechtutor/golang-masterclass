package main

import ("fmt"; "errors")
var ErrNotFound=errors.New("employee not found")
type SalaryError struct{Amount int}
func(e *SalaryError)Error()string{return fmt.Sprintf("invalid salary: %d",e.Amount)}
func update(id,amount int)error{if id!=1{return ErrNotFound};if amount<0{return &SalaryError{amount}};return nil}
func main(){fmt.Println(update(2,100));fmt.Println(update(1,-100))}
