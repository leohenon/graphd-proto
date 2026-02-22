package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/leohenon/graphd/internal/daemon"
	"github.com/leohenon/graphd/internal/project"
)

func main() {
	root := flag.String("root", "", "project root directory (default: current directory)")
	flag.Parse()

	if *root == "" {
		wd, err := os.Getwd()
		if err != nil {
			log.Fatal(err)
		}
		*root = wd
	}

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		log.Fatal(err)
	}

	paths := project.NewPaths(absRoot)
	d, err := daemon.New(paths)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sig
		cancel()
	}()

	if err := d.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
