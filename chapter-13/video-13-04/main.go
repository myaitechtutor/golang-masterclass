package main

import("fmt";"io";"bufio";"strings";"os")
func copyLines(r io.Reader,w io.Writer)error{s:=bufio.NewScanner(r);out:=bufio.NewWriter(w);for s.Scan(){if _,e:=fmt.Fprintln(out,strings.ToUpper(s.Text()));e!=nil{return e}};if e:=s.Err();e!=nil{return e};return out.Flush()}
func main(){if e:=copyLines(strings.NewReader("hello\ngo\n"),os.Stdout);e!=nil{fmt.Println(e)}}
