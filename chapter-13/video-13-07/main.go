package main

import("log/slog";"io";"os")
func logger(w io.Writer)*slog.Logger{return slog.New(slog.NewJSONHandler(w,&slog.HandlerOptions{Level:slog.LevelInfo}))}
func main(){l:=logger(os.Stdout).With("service","employees");l.Info("employee created","employee_id",42);l.Debug("hidden at info level")}
