package main

import("context";"fmt";"time")
func wait(ctx context.Context)error{<-ctx.Done();return ctx.Err()}
func main(){ctx,cancel:=context.WithTimeout(context.Background(),time.Millisecond);defer cancel();fmt.Println(wait(ctx))}
