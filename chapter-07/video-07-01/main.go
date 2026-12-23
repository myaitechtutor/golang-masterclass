package main

import "fmt"

type Notifier interface{ Notify(string) string }
type Email struct{}

func (Email) Notify(message string) string { return "Email: " + message }

type SMS struct{}

func (SMS) Notify(message string) string         { return "SMS: " + message }
func announce(n Notifier, message string) string { return n.Notify(message) }
func main()                                      { fmt.Println(announce(Email{}, "Welcome")); fmt.Println(announce(SMS{}, "Welcome")) }
