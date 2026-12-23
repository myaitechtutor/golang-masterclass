package main

import ("testing"; "errors")
func TestCombined(t *testing.T){e:=combined();var v *ValidationError;if !errors.Is(e,ErrUnavailable)||!errors.As(e,&v)||v.Field!="email"{t.Fatal(e)}}
