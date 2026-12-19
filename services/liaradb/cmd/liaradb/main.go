package main

import (
	"context"
	"flag"
	"log/slog"

	"github.com/liaradb/liaradb/server"
	"github.com/liaradb/liaradb/storage/filecache"
)

var (
	_ = flag.Int("port", 50051, "The server port")
)

func main() {
	flag.Parse()

	if err := run(); err != nil {
		slog.Error("main", "error", err)
	}
}

func run() error {
	conf, err := server.LoadConfig(".")
	if err != nil {
		return err
	}

	a := server.New(conf, filecache.New())
	return a.Run(context.Background())
}
