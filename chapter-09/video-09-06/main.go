package main

import("fmt";"net";"time";"io")
func exchange()(string,error){listener,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{return "",e};defer listener.Close();done:=make(chan struct{});go func(){defer close(done);c,e:=listener.Accept();if e!=nil{return};defer c.Close();c.SetDeadline(time.Now().Add(time.Second));io.WriteString(c,"hello")}();c,e:=net.DialTimeout("tcp",listener.Addr().String(),time.Second);if e!=nil{listener.Close();<-done;return "",e};defer c.Close();c.SetDeadline(time.Now().Add(time.Second));data,e:=io.ReadAll(c);<-done;return string(data),e}
func main(){fmt.Println(exchange())}
