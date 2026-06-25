package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	appwire "github.com/ihsanuta/golang-boilerplate/wire"
)

func main() {
	app, err := appwire.InitializeApplication()
	if err != nil {
		panic(err)
	}

	go func() {
		if err := app.Echo.Start(
			":" + app.Config.HTTPPort,
		); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	_ = app.Echo.Shutdown(shutdownCtx)
	_ = app.DB.Close()
	_ = app.Logger.Sync()

	os.Exit(0)
}
