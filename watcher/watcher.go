// Package watcher reports when exercise files change. It is shared by golings,
// tflings and k8slings; each says which files count as an exercise file.
package watcher

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
)

// Watch reports changes to the files below root that match isExercise until ctx
// is done, then closes the returned channel. Editor backups, swap files and
// temporary files are for isExercise to leave out, see [SkipEditorFiles]. Each value is the sorted list of files that changed
// since the previous one: a burst of events is held back until nothing has
// happened for the quiet period, so one save produces one value.
//
// Folders created later are watched too. Creating or renaming a file counts as
// a change as well as writing it, because many editors (vim, JetBrains) save by
// writing a temporary file and renaming it over the original.
func Watch(ctx context.Context, root string, quiet time.Duration, isExercise func(name string) bool) (<-chan []string, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	// The events are read from the start, while the folders are still being
	// added: the Windows backend of fsnotify waits for its event loop to take
	// each folder, and the loop waits for somebody to read an event that arrived
	// meanwhile (an editor, an indexer, antivirus software), which is a deadlock.
	ctx, cancel := context.WithCancel(ctx)
	changes := make(chan []string)
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		defer cancel()
		defer close(changes)
		defer func() { _ = w.Close() }()

		pending := map[string]bool{}
		// The timer only runs while there are pending changes.
		timer := time.NewTimer(quiet)
		timer.Stop()
		defer timer.Stop()

		for {
			select {
			case <-ctx.Done():
				return

			case event, ok := <-w.Events:
				if !ok {
					return
				}
				if event.Has(fsnotify.Create) {
					if info, err := os.Stat(event.Name); err == nil && info.IsDir() {
						_ = addTree(w, event.Name)
						continue
					}
				}
				if !isExercise(event.Name) || !event.Has(fsnotify.Write|fsnotify.Create|fsnotify.Rename) {
					continue
				}
				pending[event.Name] = true
				timer.Reset(quiet)

			case _, ok := <-w.Errors:
				// Nothing useful to do about a failed event; keep watching.
				if !ok {
					return
				}

			case <-timer.C:
				batch := make([]string, 0, len(pending))
				for name := range pending {
					batch = append(batch, name)
				}
				slices.Sort(batch)
				clear(pending)

				select {
				case changes <- batch:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	if err := addTree(w, root); err != nil {
		cancel()
		<-stopped // the goroutine closes the watcher
		return nil, err
	}
	return changes, nil
}

func addTree(w *fsnotify.Watcher, root string) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return w.Add(path)
		}
		return nil
	})
}

// SkipEditorFiles is true for names an editor does not create as backup or
// scratch files (leading "." or "#"). Filters combine it with their own
// extension test.
func SkipEditorFiles(name string) bool {
	base := filepath.Base(name)
	return !strings.HasPrefix(base, ".") && !strings.HasPrefix(base, "#")
}
