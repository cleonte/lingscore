package resume

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestFor(t *testing.T) {
	got := For("/usr/local/bin/golings", []string{"watch", "--exercises", "ex"}, "/work/learn")
	want := &tea.ProgramResume{
		Args: []string{"/usr/local/bin/golings", "watch", "--exercises", "ex"},
		Dir:  "/work/learn",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("For = %+v, want %+v", got, want)
	}
}

func TestForDoesNotShareArgs(t *testing.T) {
	args := make([]string, 1, 4)
	args[0] = "watch"
	a := For("/bin/x", args, "/d")
	_ = append(args, "--extra")
	if len(a.Args) != 2 || a.Args[1] != "watch" {
		t.Errorf("Args = %v", a.Args)
	}
}

func TestCurrent(t *testing.T) {
	pr := Current()
	if pr == nil {
		t.Fatal("Current = nil")
	}
	if !filepath.IsAbs(pr.Args[0]) {
		t.Errorf("executable %q is not absolute", pr.Args[0])
	}
	if !reflect.DeepEqual(pr.Args[1:], os.Args[1:]) {
		t.Errorf("args = %v, want %v", pr.Args[1:], os.Args[1:])
	}
	wd, _ := os.Getwd()
	if pr.Dir != wd {
		t.Errorf("Dir = %q, want %q", pr.Dir, wd)
	}
}

func TestSet(t *testing.T) {
	v := tea.NewView("x")
	Set(&v)
	if v.ProgramResume == nil {
		t.Error("ProgramResume not set")
	}
}
