package marker_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cleonte/lingscore/marker"
	. "github.com/onsi/gomega"
)

func write(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "f")
	if err := os.WriteFile(p, []byte(content), 0o640); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPresent(t *testing.T) {
	g := NewWithT(t)
	g.Expect(marker.Present([]byte("# I AM NOT DONE\nx"), marker.Hash)).To(BeTrue())
	g.Expect(marker.Present([]byte("  #   i am not done"), marker.Hash)).To(BeFalse(), "case matters")
	g.Expect(marker.Present([]byte("x # I AM NOT DONE"), marker.Hash)).To(BeFalse(), "only at the start of a line")
	g.Expect(marker.Present([]byte("// I AM NOT DONE"), marker.Slashes)).To(BeTrue())
	g.Expect(marker.Present([]byte("/// I  AM  NOT DONE"), marker.Slashes)).To(BeTrue())
	g.Expect(marker.Present([]byte("// I AM NOT DONE"), marker.Hash)).To(BeFalse())
}

func TestRemove(t *testing.T) {
	g := NewWithT(t)
	p := write(t, "package main\n// I AM NOT DONE\nfunc main() {}\n")
	before, _ := os.Stat(p) // Windows has no 0640: compare with what the file had
	g.Expect(marker.Remove(p, marker.Slashes)).To(Succeed())
	data, _ := os.ReadFile(p)
	g.Expect(string(data)).To(Equal("package main\nfunc main() {}\n"))
	info, _ := os.Stat(p)
	g.Expect(info.Mode().Perm()).To(Equal(before.Mode().Perm()), "Remove keeps the file's permissions")
	g.Expect(marker.Remove(p, marker.Slashes)).To(MatchError(marker.ErrNotMarked))
	g.Expect(marker.Remove(filepath.Join(t.TempDir(), "missing"), marker.Hash)).To(HaveOccurred())
}

func TestGone(t *testing.T) {
	g := NewWithT(t)
	g.Expect(marker.Gone(write(t, "# I AM NOT DONE\n"), marker.Hash)).To(BeFalse())
	g.Expect(marker.Gone(write(t, "done\n"), marker.Hash)).To(BeTrue())
	g.Expect(marker.Gone(filepath.Join(t.TempDir(), "missing"), marker.Hash)).To(BeFalse())
}
