package daemon

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"syscall"
	"time"

	"github.com/leohenon/graphd/internal/graph"
	"github.com/leohenon/graphd/internal/indexer"
	"github.com/leohenon/graphd/internal/project"
	"github.com/leohenon/graphd/internal/tasks"
	"github.com/leohenon/graphd/internal/watcher"
)

const Version = "0.1.0"

type Daemon struct {
	paths     project.Paths
	store     *graph.Store
	tasks     *tasks.Store
	indexer   *indexer.Indexer
	watcher   *watcher.Watcher
	listener  net.Listener
	startTime time.Time
}

func New(paths project.Paths) (*Daemon, error) {
	if err := os.MkdirAll(paths.Dir, 0755); err != nil {
		return nil, err
	}
	store, err := graph.Open(paths.DB)
	if err != nil {
		return nil, fmt.Errorf("open store: %w", err)
	}
	idx := indexer.New(store, paths.Root)
	taskStore := tasks.NewStore(store.DB())

	return &Daemon{
		paths:   paths,
		store:   store,
		tasks:   taskStore,
		indexer: idx,
	}, nil
}

func (d *Daemon) Run(ctx context.Context) error {
	d.startTime = time.Now()
	d.cleanStaleSocket()

	if err := os.WriteFile(d.paths.PID, []byte(strconv.Itoa(os.Getpid())), 0644); err != nil {
		return err
	}

	ln, err := net.Listen("unix", d.paths.Socket)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	d.listener = ln

	go func() {
		log.Printf("starting initial index of %s", d.paths.Root)
		n, err := d.indexer.IndexAll(ctx)
		if err != nil {
			log.Printf("index error: %v", err)
		} else {
			log.Printf("indexed %d files", n)
		}
	}()

	w, err := watcher.New(d.paths.Root, func(path string) {
		if err := d.indexer.IndexFile(ctx, path); err != nil {
			log.Printf("reindex %s: %v", path, err)
		}
	}, func(path string) {
		d.indexer.RemoveFile(path)
	})
	if err != nil {
		log.Printf("watcher: %v (continuing without watching)", err)
	} else {
		d.watcher = w
		go w.Run(ctx)
	}

	go func() {
		<-ctx.Done()
		ln.Close()
	}()

	log.Printf("graphd listening on %s", d.paths.Socket)

	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				d.shutdown()
				return nil
			default:
				log.Printf("accept: %v", err)
				continue
			}
		}
		go d.serve(conn)
	}
}

func (d *Daemon) shutdown() {
	if d.watcher != nil {
		d.watcher.Close()
	}
	if d.listener != nil {
		d.listener.Close()
	}
	d.store.Close()
	os.Remove(d.paths.Socket)
	os.Remove(d.paths.PID)
	log.Println("graphd shut down")
}

func (d *Daemon) cleanStaleSocket() {
	data, err := os.ReadFile(d.paths.PID)
	if err != nil {
		return
	}
	pid, err := strconv.Atoi(string(data))
	if err != nil {
		return
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return
	}
	if proc.Signal(syscall.Signal(0)) != nil {
		os.Remove(d.paths.Socket)
		os.Remove(d.paths.PID)
	}
}
