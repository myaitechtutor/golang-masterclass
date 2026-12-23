package main

import("fmt";"flag";"os";"io")
func config(args []string)(string,error){fallback:=os.Getenv("APP_ENV");if fallback==""{fallback="development"};fs:=flag.NewFlagSet("app",flag.ContinueOnError);fs.SetOutput(io.Discard);env:=fs.String("env",fallback,"application environment");if e:=fs.Parse(args);e!=nil{return "",e};return *env,nil}
func main(){v,e:=config(os.Args[1:]);if e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(2)};fmt.Println(v)}
