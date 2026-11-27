// Package progress keeps what a learner has done in a small JSON file next to
// info.toml (.golings.json, .tflings.json, .k8slings.json): which exercises
// passed, the hash of each exercise file as it was written, and which exercises
// `update` added.
//
// A project has fields of its own (resets, a salt, seeded object ids). They live
// in [Data.Extra] as raw JSON, so they survive every write made through this
// package, and the project reads and writes them with [Data.Get] and [Data.Set].
// The JSON on disk keeps the keys the projects always used.
package progress

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

// Data is the content of a progress file.
type Data struct {
	// Done maps the name of an exercise to the time its check passed. Once done,
	// an exercise stays done, even if the learner breaks it again later.
	Done map[string]time.Time
	// Originals maps an exercise to the SHA-256 of its file as the binary wrote
	// it (init, update). It is how `update` tells a file the learner has not
	// touched from one with their work in it.
	Originals map[string]string
	// New lists the exercises that `update` added, so that `list` can mark them.
	New []string
	// Extra holds the keys of the project's own, as raw JSON.
	Extra map[string]json.RawMessage
}

// Get decodes the project's own key into v. It reports whether the key is there
// and could be decoded.
func (d Data) Get(key string, v any) bool {
	raw, ok := d.Extra[key]
	return ok && json.Unmarshal(raw, v) == nil
}

// Set stores v under the project's own key.
func (d *Data) Set(key string, v any) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if d.Extra == nil {
		d.Extra = map[string]json.RawMessage{}
	}
	d.Extra[key] = raw
	return nil
}

// Delete drops the project's own key.
func (d *Data) Delete(key string) { delete(d.Extra, key) }

const (
	keyDone      = "done"
	keyOriginals = "originals"
	keyNew       = "new"
)

// MarshalJSON writes the known keys and the extra ones, omitting empty ones.
func (d Data) MarshalJSON() ([]byte, error) {
	m := make(map[string]json.RawMessage, len(d.Extra)+3)
	for k, v := range d.Extra {
		m[k] = v
	}
	put := func(key string, empty bool, v any) error {
		if empty {
			delete(m, key)
			return nil
		}
		raw, err := json.Marshal(v)
		if err != nil {
			return err
		}
		m[key] = raw
		return nil
	}
	if err := put(keyDone, len(d.Done) == 0, d.Done); err != nil {
		return nil, err
	}
	if err := put(keyOriginals, len(d.Originals) == 0, d.Originals); err != nil {
		return nil, err
	}
	if err := put(keyNew, len(d.New) == 0, d.New); err != nil {
		return nil, err
	}
	return json.Marshal(m)
}

// UnmarshalJSON reads the known keys and keeps the others in Extra. A known key
// of the wrong type is dropped, not an error: the exercises can be redone.
func (d *Data) UnmarshalJSON(data []byte) error {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	*d = Data{}
	take := func(key string, v any) {
		if raw, ok := m[key]; ok {
			_ = json.Unmarshal(raw, v)
			delete(m, key)
		}
	}
	take(keyDone, &d.Done)
	take(keyOriginals, &d.Originals)
	take(keyNew, &d.New)
	if len(m) > 0 {
		d.Extra = m
	}
	return nil
}

// Store is one progress file.
type Store struct {
	// Dir is the workspace folder, "." when empty.
	Dir string
	// File is the name of the progress file, e.g. ".tflings.json".
	File string
}

// The file is read and written by several commands and by the full-screen view,
// so access in one process is serialised, and a write replaces the file whole.
var mu sync.Mutex

func (s Store) path() string {
	dir := s.Dir
	if dir == "" {
		dir = "."
	}
	return filepath.Join(dir, s.File)
}

func (s Store) read() Data {
	var d Data
	data, err := os.ReadFile(s.path())
	if err != nil {
		return d
	}
	// A damaged file means no progress, not a crash: the exercises can be redone.
	if err := json.Unmarshal(data, &d); err != nil {
		return Data{}
	}
	return d
}

func (s Store) write(d Data) error {
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path()), s.File+"-*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path())
}

// Read returns the content of the file, empty when it is missing or damaged.
func (s Store) Read() Data {
	mu.Lock()
	defer mu.Unlock()
	return s.read()
}

// Update reads the file, applies f and writes it back whole.
func (s Store) Update(f func(*Data)) error {
	mu.Lock()
	defer mu.Unlock()
	d := s.read()
	f(&d)
	return s.write(d)
}

// Passed reports whether the exercise has a recorded pass.
func (s Store) Passed(name string) bool {
	_, ok := s.Read().Done[name]
	return ok
}

// RecordPass records that the check of the exercise passed. A pass that is
// already there keeps its time.
func (s Store) RecordPass(name string) error {
	return s.Update(func(d *Data) {
		if d.Done == nil {
			d.Done = map[string]time.Time{}
		}
		if _, already := d.Done[name]; !already {
			d.Done[name] = time.Now().UTC().Truncate(time.Second)
		}
	})
}

// ForgetPass drops the recorded pass of an exercise (its file was reset, so it
// has to pass again). Without a recorded pass it writes nothing.
func (s Store) ForgetPass(name string) error {
	mu.Lock()
	defer mu.Unlock()
	d := s.read()
	if _, ok := d.Done[name]; !ok {
		return nil
	}
	delete(d.Done, name)
	return s.write(d)
}

// Originals returns the recorded hashes of the exercise files the binary wrote.
func (s Store) Originals() map[string]string { return s.Read().Originals }

// RecordOriginals remembers the hashes of exercise files the binary has just
// written, and which exercises `update` has just added.
func (s Store) RecordOriginals(hashes map[string]string, added []string) error {
	return s.Update(func(d *Data) {
		if d.Originals == nil {
			d.Originals = map[string]string{}
		}
		for name, h := range hashes {
			d.Originals[name] = h
		}
		for _, name := range added {
			if !slices.Contains(d.New, name) {
				d.New = append(d.New, name)
			}
		}
	})
}

// IsNew reports whether `update` added the exercise to this workspace.
func (s Store) IsNew(name string) bool { return slices.Contains(s.Read().New, name) }
