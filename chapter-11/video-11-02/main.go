package main

import("context";"fmt")
type requestKey struct{}
func requestID(ctx context.Context)string{v,_:=ctx.Value(requestKey{}).(string);return v}
func main(){ctx:=context.WithValue(context.Background(),requestKey{},"req-1");fmt.Println(requestID(ctx))}
