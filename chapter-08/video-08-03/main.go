package main

import ("fmt"; "errors")
var ErrMissing=errors.New("employee not found")
func wrapped()error{return fmt.Errorf("repository: %w",ErrMissing)}
func formatted()error{return fmt.Errorf("repository: %v",ErrMissing)}
func main(){fmt.Println(errors.Is(wrapped(),ErrMissing));fmt.Println(errors.Is(formatted(),ErrMissing))}
