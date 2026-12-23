package main

import("context";"errors";"fmt";"golang.org/x/sync/errgroup")
func run(ctx context.Context,fail bool)error{g,ctx:=errgroup.WithContext(ctx);g.Go(func()error{if fail{return errors.New("job failed")};return nil});g.Go(func()error{if fail{<-ctx.Done();return ctx.Err()};return nil});return g.Wait()}
func main(){fmt.Println(run(context.Background(),true))}
