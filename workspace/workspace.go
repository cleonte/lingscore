// Package workspace holds the parts of `init` and `update` that are the same
// in golings, tflings and k8slings: cutting and merging the text of info.toml,
// deciding what to do with an exercise file the binary has a newer version of,
// and writing files. It knows nothing of how a project names, parses or tracks
// its exercises; the callers keep that.
package workspace

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	infoBlock = regexp.MustCompile(`(?m)^\[\[exercises\]\]`)
	infoName  = regexp.MustCompile(`(?m)^name\s*=\s*"([^"]+)"`)
)

// Hash is the hex SHA-256 of data. It is what a project records for the file it
// wrote, so that a later update can tell whether the learner changed it.
func Hash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// SplitInfo cuts the text of an info.toml into what comes before the first
// [[exercises]] table and the text of each table by exercise name, in order. It
// works on the text, not on the parsed manifest, so that nothing else in the
// file is rewritten.
func SplitInfo(text string) (header string, names []string, blocks map[string]string) {
	blocks = map[string]string{}
	locs := infoBlock.FindAllStringIndex(text, -1)
	if len(locs) == 0 {
		return text, nil, blocks
	}
	header = text[:locs[0][0]]
	for i, loc := range locs {
		end := len(text)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		block := text[loc[0]:end]
		if m := infoName.FindStringSubmatch(block); m != nil {
			names = append(names, m[1])
			blocks[m[1]] = block
		}
	}
	return header, names, blocks
}

// ChangedEntries are the exercises that both texts list and whose table is
// different in the embedded one (a corrected objective, a better hint), in the
// order of the workspace.
func ChangedEntries(embeddedText, workspaceText string) []string {
	_, names, mine := SplitInfo(workspaceText)
	_, _, embedded := SplitInfo(embeddedText)
	var changed []string
	for _, n := range names {
		if eb, ok := embedded[n]; ok && strings.TrimSpace(eb) != strings.TrimSpace(mine[n]) {
			changed = append(changed, n)
		}
	}
	return changed
}

// MergeInfo returns the workspace's info.toml with the tables of the added
// exercises put in, each after the exercise that comes before it in order (the
// names of the embedded manifest, in its order), and the tables of the changed
// exercises replaced by the embedded ones. Tables of the workspace that the
// embedded manifest does not know stay where they are.
func MergeInfo(embeddedText, workspaceText string, order, added, changed []string) string {
	header, names, blocks := SplitInfo(workspaceText)
	_, _, embeddedBlocks := SplitInfo(embeddedText)
	for _, n := range changed {
		blocks[n] = embeddedBlocks[n]
	}
	prev := ""
	for _, n := range order {
		if !slices.Contains(added, n) {
			prev = n
			continue
		}
		at := 0
		if i := slices.Index(names, prev); prev != "" && i >= 0 {
			at = i + 1
		}
		blocks[n] = blankLineAfter(embeddedBlocks[n])
		names = slices.Insert(names, at, n)
		prev = n
	}
	var b strings.Builder
	b.WriteString(header)
	for i, n := range names {
		block := blocks[n]
		if i < len(names)-1 {
			block = blankLineAfter(block)
		}
		b.WriteString(block)
	}
	return b.String()
}

func blankLineAfter(block string) string {
	if strings.HasSuffix(block, "\n\n") {
		return block
	}
	return strings.TrimRight(block, "\n") + "\n\n"
}

// Action is what to do with the file of an exercise the workspace already has.
type Action int

const (
	// Nothing: leave the file alone.
	Nothing Action = iota
	// Record: the file is the binary's version and no hash is recorded for it
	// yet, so record one; a later release can then refresh it.
	Record
	// Refresh: the learner never changed the file and the binary has a newer
	// one, so replace it.
	Refresh
	// Newer: the binary has a newer file, but the learner changed the old one,
	// so do not replace it; `reset` does, and loses their work.
	Newer
)

// Decide chooses what to do with an exercise file. current is the file in the
// workspace, original the binary's version, recorded the hash of the version
// the workspace was last given, and known says whether there is one.
func Decide(current, original []byte, recorded string, known bool) Action {
	switch {
	case string(current) == string(original):
		if !known {
			return Record
		}
		return Nothing
	case known && Hash(current) == recorded:
		return Refresh
	case known && recorded != Hash(original):
		return Newer
	}
	return Nothing
}

// WriteFile writes a file, creating its folder. Without overwrite it leaves an
// existing file alone.
func WriteFile(target string, data []byte, overwrite bool) error {
	if !overwrite {
		if _, err := os.Stat(target); err == nil {
			return nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, data, 0o644)
}

// Describe is a short phrase for a list of names: "config5, config6 and 24 more".
func Describe(names []string) string {
	if len(names) <= 3 {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(names[:3], ", "), len(names)-3)
}
