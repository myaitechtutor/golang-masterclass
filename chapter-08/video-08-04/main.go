package main

import ("fmt"; "errors")
var ErrUnavailable=errors.New("unavailable")
type ValidationError struct{Field string}
func(e *ValidationError)Error()string{return "invalid "+e.Field}
func combined()error{return errors.Join(fmt.Errorf("service: %w",ErrUnavailable),&ValidationError{"email"})}
func main(){e:=combined();var v *ValidationError;fmt.Println(errors.Is(e,ErrUnavailable));if errors.As(e,&v){fmt.Println(v.Field)}}
