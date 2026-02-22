package watcher

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/leohenon/graphd/internal/indexer"
)

const debounceDelay = 500 * time.Millisecond

type Watcher struct {
	watcher  *fsnotify.Watcher
	root     string
	onChange func(path string)
	onRemove func(path string)
}

func New(root string, onChange, onRemove func(path string)) (*Watcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	if err := w.Add(root); err != nil {
		w.Close()
		return nil, err
	}

	return &Watcher{
		watcher:  w,
		root:     root,
		onChange: onChange,
		onRemove: onRemove,
	}, nil
}

func (w *Watcher) Run(ctx context.Context) {
	var mu sync.Mutex
	pending := make(map[string]*time.Timer)

	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}

			if indexer.LanguageForFile(event.Name) == "" {
				continue
			}

			mu.Lock()
			if t, exists := pending[event.Name]; exists {
				t.Stop()
			}

			if event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
				pending[event.Name] = time.AfterFunc(debounceDelay, func() {
					mu.Lock()
					delete(pending, event.Name)
					mu.Unlock()
					w.onRemove(event.Name)
				})
			} else if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) {
				pending[event.Name] = time.AfterFunc(debounceDelay, func() {
					mu.Lock()
					delete(pending, event.Name)
					mu.Unlock()
					w.onChange(event.Name)
				})
			}
			mu.Unlock()

		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			log.Printf("watcher error: %v", err)
		}
	}
}

func (w *Watcher) Close() error {
	return w.watcher.Close()
}
