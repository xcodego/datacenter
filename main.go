package main

import (
	"context"
	"datacenter/app"
	"datacenter/server"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Init(ctx); err != nil {
		panic(err)
	}
	if err := server.Run(ctx); err != nil {
		panic(err)
	}
	<-ctx.Done()
	server.Stop()
	app.Stop()
}
