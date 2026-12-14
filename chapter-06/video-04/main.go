package main

import "fmt"

type Account struct{ Balance int }

func (a Account) Show() int         { return a.Balance }
func (a Account) CanPay(n int) bool { return n > 0 && n <= a.Balance }
func (a Account) Preview(n int) int { a.Balance += n; return a.Balance }
func (a *Account) Deposit(n int) {
	if n > 0 {
		a.Balance += n
	}
}
func (a *Account) Withdraw(n int) bool {
	if !a.CanPay(n) {
		return false
	}
	a.Balance -= n
	return true
}

type Celsius float64

func (c Celsius) Fahrenheit() float64 { return float64(c)*9/5 + 32 }
func main() {
	a := Account{Balance: 1000}
	fmt.Println("Preview:", a.Preview(200))
	fmt.Println("Original:", a.Show())
	a.Deposit(500)
	a.Withdraw(300)
	fmt.Println("Final:", a.Show())
	fmt.Println("Fahrenheit:", Celsius(25).Fahrenheit())
	b := Account{Balance: 100}
	b.Preview(50)
	b.Deposit(20)
	fmt.Println("Quiz:", b.Show())
}
