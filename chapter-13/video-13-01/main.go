package main

import("fmt";"strings";"strconv";"bytes";"regexp")
var digits=regexp.MustCompile("^[0-9]+$")
func parseID(s string)(int,error){s=strings.TrimSpace(s);if !digits.MatchString(s){return 0,fmt.Errorf("invalid ID: %q",s)};return strconv.Atoi(s)}
func main(){fmt.Println(parseID(" 42 "));var b bytes.Buffer;b.WriteString("Hello ");b.WriteString("Go");fmt.Println(b.String())}
