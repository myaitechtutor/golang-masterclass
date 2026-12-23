package main

import("fmt";"os";"path/filepath")
func save(dir,name,content string)(string,error){p:=filepath.Join(dir,name);return p,os.WriteFile(p,[]byte(content),0600)}
func main(){dir,e:=os.MkdirTemp("","go-files-");if e!=nil{fmt.Println(e);return};defer os.RemoveAll(dir);p,e:=save(dir,"note.txt","Hello Go");if e!=nil{fmt.Println(e);return};b,e:=os.ReadFile(p);fmt.Println(string(b),e)}
