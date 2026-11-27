package workspace_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cleonte/lingscore/workspace"
	. "github.com/onsi/gomega"
)

const embedded = `title = "x"

[[exercises]]
name = "a"
hint = "new a"

[[exercises]]
name = "b"

[[exercises]]
name = "c"
`

const mine = `title = "x"

[[exercises]]
name = "a"
hint = "old a"

[[exercises]]
name = "c"
`

func TestSplitInfo(t *testing.T) {
	g := NewWithT(t)
	header, names, blocks := workspace.SplitInfo(embedded)
	g.Expect(header).To(Equal("title = \"x\"\n\n"))
	g.Expect(names).To(Equal([]string{"a", "b", "c"}))
	g.Expect(blocks["b"]).To(Equal("[[exercises]]\nname = \"b\"\n\n"))

	header, names, _ = workspace.SplitInfo("just text\n")
	g.Expect(header).To(Equal("just text\n"))
	g.Expect(names).To(BeEmpty())
}

func TestChangedEntries(t *testing.T) {
	g := NewWithT(t)
	g.Expect(workspace.ChangedEntries(embedded, mine)).To(Equal([]string{"a"}))
	g.Expect(workspace.ChangedEntries(mine, mine)).To(BeEmpty())
}

func TestMergeInfoAddsInOrderAndReplacesChanged(t *testing.T) {
	g := NewWithT(t)
	merged := workspace.MergeInfo(embedded, mine, []string{"a", "b", "c"}, []string{"b"}, []string{"a"})
	g.Expect(merged).To(Equal(embedded))
}

func TestMergeInfoKeepsUnknownEntries(t *testing.T) {
	g := NewWithT(t)
	own := mine + "\n[[exercises]]\nname = \"mine\"\n"
	merged := workspace.MergeInfo(embedded, own, []string{"a", "b", "c"}, []string{"b"}, nil)
	_, names, _ := workspace.SplitInfo(merged)
	g.Expect(names).To(Equal([]string{"a", "b", "c", "mine"}))
}

func TestMergeInfoAddsAtTheStart(t *testing.T) {
	g := NewWithT(t)
	merged := workspace.MergeInfo(embedded, "[[exercises]]\nname = \"b\"\n", []string{"a", "b"}, []string{"a"}, nil)
	_, names, _ := workspace.SplitInfo(merged)
	g.Expect(names).To(Equal([]string{"a", "b"}))
}

func TestDecide(t *testing.T) {
	old, edited, now := []byte("old"), []byte("edited"), []byte("new")
	tests := []struct {
		name     string
		current  []byte
		original []byte
		recorded string
		known    bool
		want     workspace.Action
	}{
		{"same file, nothing recorded", now, now, "", false, workspace.Record},
		{"same file, recorded", now, now, workspace.Hash(old), true, workspace.Nothing},
		{"untouched, binary has newer", old, now, workspace.Hash(old), true, workspace.Refresh},
		{"edited, binary has newer", edited, now, workspace.Hash(old), true, workspace.Newer},
		{"edited, binary unchanged", edited, old, workspace.Hash(old), true, workspace.Nothing},
		{"differs, nothing recorded", old, now, "", false, workspace.Nothing},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			NewWithT(t).Expect(workspace.Decide(tt.current, tt.original, tt.recorded, tt.known)).To(Equal(tt.want))
		})
	}
}

func TestWriteFile(t *testing.T) {
	g := NewWithT(t)
	target := filepath.Join(t.TempDir(), "a", "b.txt")
	g.Expect(workspace.WriteFile(target, []byte("one"), false)).To(Succeed())
	g.Expect(workspace.WriteFile(target, []byte("two"), false)).To(Succeed())
	data, _ := os.ReadFile(target)
	g.Expect(string(data)).To(Equal("one"))
	g.Expect(workspace.WriteFile(target, []byte("two"), true)).To(Succeed())
	data, _ = os.ReadFile(target)
	g.Expect(string(data)).To(Equal("two"))
}

func TestDescribe(t *testing.T) {
	g := NewWithT(t)
	g.Expect(workspace.Describe([]string{"a", "b"})).To(Equal("a, b"))
	g.Expect(workspace.Describe([]string{"a", "b", "c", "d", "e"})).To(Equal("a, b, c and 2 more"))
}
