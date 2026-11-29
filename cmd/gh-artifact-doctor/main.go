package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/vxxqv/gh-artifact-doctor/internal/doctor"
)

var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := doctor.Run(ctx, os.Args[1:], os.Stdout, os.Stderr, doctor.RunGH, version)
	stop()
	os.Exit(code)
}
