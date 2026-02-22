package indexer

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/leohenon/graphd/internal/graph"
)

type Indexer struct {
	store *graph.Store
	root  string
	mu    sync.Mutex
}

func New(store *graph.Store, root string) *Indexer {
	return &Indexer{store: store, root: root}
}

func (idx *Indexer) IndexAll(ctx context.Context) (int, error) {
	files, err := Walk(idx.root)
	if err != nil {
		return 0, fmt.Errorf("walk: %w", err)
	}

	count := 0
	for _, path := range files {
		select {
		case <-ctx.Done():
			return count, ctx.Err()
		default:
		}

		if err := idx.IndexFile(ctx, path); err != nil {
			log.Printf("index %s: %v", path, err)
			continue
		}
		count++
	}
	return count, nil
}

func (idx *Indexer) IndexFile(ctx context.Context, path string) error {
	idx.mu.Lock()
	defer idx.mu.Unlock()

	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			idx.removeFile(path)
			return nil
		}
		return err
	}

	modTime := info.ModTime().UnixMilli()

	prevMod, _, err := idx.store.GetFileMetadata(path)
	if err == nil && prevMod == modTime {
		return nil
	}

	source, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	hash := fmt.Sprintf("%x", sha256.Sum256(source))

	if err == nil {
		_, prevHash, err2 := idx.store.GetFileMetadata(path)
		if err2 == nil && prevHash == hash {
			return idx.store.SetFileMetadata(path, modTime, hash)
		}
	}

	language := LanguageForFile(path)
	if language == "" {
		return nil
	}

	rel, err := filepath.Rel(idx.root, path)
	if err != nil {
		return err
	}
	fileFQN := "file:" + rel

	result, err := Parse(ctx, source, language)
	if err != nil {
		return fmt.Errorf("parse %s: %w", rel, err)
	}

	if err := idx.store.DeleteNodesByFQNPrefix(fileFQN + ":"); err != nil {
		return err
	}
	if err := idx.store.DeleteNodeByFQN(fileFQN); err != nil {
		return err
	}

	fileID, err := idx.store.UpsertNode("file", filepath.Base(path), fileFQN, map[string]string{
		"language": language,
		"path":     rel,
	})
	if err != nil {
		return err
	}

	for _, sym := range result.Symbols {
		symFQN := fileFQN + ":" + sym.Name
		symID, err := idx.store.UpsertNode("symbol", sym.Name, symFQN, map[string]string{
			"kind":     sym.Kind,
			"language": language,
			"line":     fmt.Sprintf("%d", sym.Line),
		})
		if err != nil {
			continue
		}
		if err := idx.store.UpsertEdge(fileID, symID, "contains", nil); err != nil {
			continue
		}
	}

	for _, imp := range result.Imports {
		imp = strings.Trim(imp, "\"'`")
		moduleFQN := "module:" + imp
		moduleID, err := idx.store.UpsertNode("module", filepath.Base(imp), moduleFQN, nil)
		if err != nil {
			continue
		}
		if err := idx.store.UpsertEdge(fileID, moduleID, "imports", nil); err != nil {
			continue
		}
	}

	return idx.store.SetFileMetadata(path, modTime, hash)
}

func (idx *Indexer) RemoveFile(path string) {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	idx.removeFile(path)
}

func (idx *Indexer) removeFile(path string) {
	rel, err := filepath.Rel(idx.root, path)
	if err != nil {
		return
	}
	fileFQN := "file:" + rel
	_ = idx.store.DeleteNodesByFQNPrefix(fileFQN + ":")
	_ = idx.store.DeleteNodeByFQN(fileFQN)
	_ = idx.store.DeleteFileMetadata(path)
}
