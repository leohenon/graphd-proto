package project

import "path/filepath"

type Paths struct {
	Root   string
	Dir    string
	Socket string
	PID    string
	DB     string
}

func NewPaths(root string) Paths {
	dir := filepath.Join(root, ".graphd")
	return Paths{
		Root:   root,
		Dir:    dir,
		Socket: filepath.Join(dir, "graphd.sock"),
		PID:    filepath.Join(dir, "graphd.pid"),
		DB:     filepath.Join(dir, "graphd.db"),
	}
}
