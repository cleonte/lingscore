// Package marker handles the "I AM NOT DONE" line that an exercise file starts
// with and that a learner removes to say the exercise is finished.
package marker

import (
	"errors"
	"os"
	"regexp"
	"strings"
)

var (
	// Hash matches the marker in files whose comments start with #
	// (Terraform, YAML, shell): "# I AM NOT DONE".
	Hash = regexp.MustCompile(`(?m)^\s*#\s*I\s+AM\s+NOT\s+DONE`)
	// Slashes matches the marker in files whose comments start with // or ///
	// (Go): "// I AM NOT DONE".
	Slashes = regexp.MustCompile(`(?m)^\s*///?\s*I\s+AM\s+NOT\s+DONE`)
)

// ErrNotMarked means the file has no marker line to remove.
var ErrNotMarked = errors.New("the exercise has no 'I AM NOT DONE' marker")

// Present reports whether data has a marker line.
func Present(data []byte, re *regexp.Regexp) bool { return re.Match(data) }

// Gone reports whether the file at path exists and has no marker line. A file
// that cannot be read is not "gone": the exercise is not done.
func Gone(path string, re *regexp.Regexp) bool {
	data, err := os.ReadFile(path)
	return err == nil && !re.Match(data)
}

// Remove deletes the marker line from the file at path, which is what a learner
// does by hand, and keeps the file's permissions. It returns [ErrNotMarked] when
// there is no marker line.
func Remove(path string, re *regexp.Regexp) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.SplitAfter(string(data), "\n")
	kept := make([]string, 0, len(lines))
	removed := false
	for _, line := range lines {
		if re.MatchString(line) {
			removed = true
			continue
		}
		kept = append(kept, line)
	}
	if !removed {
		return ErrNotMarked
	}
	return os.WriteFile(path, []byte(strings.Join(kept, "")), info.Mode().Perm())
}
