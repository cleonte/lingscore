package progress_test

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/cleonte/lingscore/progress"
	. "github.com/onsi/gomega"
)

func store(t *testing.T) progress.Store {
	t.Helper()
	return progress.Store{Dir: t.TempDir(), File: ".x.json"}
}

func TestMissingAndDamagedFilesReadAsEmpty(t *testing.T) {
	g := NewWithT(t)
	s := store(t)
	g.Expect(s.Passed("a")).To(BeFalse())
	g.Expect(os.WriteFile(filepath.Join(s.Dir, s.File), []byte("{not json"), 0o644)).To(Succeed())
	g.Expect(s.Read().Done).To(BeEmpty())
	g.Expect(s.RecordPass("a")).To(Succeed())
	g.Expect(s.Passed("a")).To(BeTrue())
}

func TestRecordPassKeepsTheFirstTime(t *testing.T) {
	g := NewWithT(t)
	s := store(t)
	g.Expect(s.RecordPass("a")).To(Succeed())
	first := s.Read().Done["a"]
	g.Expect(first.IsZero()).To(BeFalse())
	g.Expect(s.RecordPass("a")).To(Succeed())
	g.Expect(s.Read().Done["a"]).To(Equal(first))
}

func TestForgetPass(t *testing.T) {
	g := NewWithT(t)
	s := store(t)
	g.Expect(s.ForgetPass("a")).To(Succeed())
	_, err := os.Stat(filepath.Join(s.Dir, s.File))
	g.Expect(err).To(HaveOccurred(), "nothing to forget, nothing written")
	g.Expect(s.RecordPass("a")).To(Succeed())
	g.Expect(s.ForgetPass("a")).To(Succeed())
	g.Expect(s.Passed("a")).To(BeFalse())
}

func TestOriginalsAndNew(t *testing.T) {
	g := NewWithT(t)
	s := store(t)
	g.Expect(s.RecordOriginals(map[string]string{"a": "h1"}, []string{"b"})).To(Succeed())
	g.Expect(s.RecordOriginals(map[string]string{"c": "h2"}, []string{"b", "d"})).To(Succeed())
	g.Expect(s.Originals()).To(Equal(map[string]string{"a": "h1", "c": "h2"}))
	g.Expect(s.Read().New).To(Equal([]string{"b", "d"}))
	g.Expect(s.IsNew("b")).To(BeTrue())
	g.Expect(s.IsNew("a")).To(BeFalse())
}

// A file written by tflings or k8slings today must keep every key, the ones this
// package does not know included, through any write.
func TestRoundTripKeepsTheProjectsOwnKeys(t *testing.T) {
	g := NewWithT(t)
	s := store(t)
	old := `{
  "format": 2,
  "done": {"a": "2026-11-01T10:00:00Z"},
  "resets": {"a": 2},
  "seeds": {"fix1": {"Deployment/web": "uid-1"}},
  "originals": {"a": "h"},
  "salt": "ab12cd34",
  "new": ["b"]
}`
	g.Expect(os.WriteFile(filepath.Join(s.Dir, s.File), []byte(old), 0o644)).To(Succeed())

	g.Expect(s.RecordPass("c")).To(Succeed())
	g.Expect(s.ForgetPass("c")).To(Succeed())

	d := s.Read()
	var format int
	g.Expect(d.Get("format", &format)).To(BeTrue())
	g.Expect(format).To(Equal(2))
	var resets map[string]int
	g.Expect(d.Get("resets", &resets)).To(BeTrue())
	g.Expect(resets).To(Equal(map[string]int{"a": 2}))
	var salt string
	g.Expect(d.Get("salt", &salt)).To(BeTrue())
	g.Expect(salt).To(Equal("ab12cd34"))
	var seeds map[string]map[string]string
	g.Expect(d.Get("seeds", &seeds)).To(BeTrue())
	g.Expect(seeds["fix1"]["Deployment/web"]).To(Equal("uid-1"))
	g.Expect(d.Originals).To(Equal(map[string]string{"a": "h"}))
	g.Expect(d.New).To(Equal([]string{"b"}))
	g.Expect(d.Done).To(HaveKey("a"))
}

func TestExtraKeysSetAndDelete(t *testing.T) {
	g := NewWithT(t)
	s := store(t)
	g.Expect(s.Update(func(d *progress.Data) {
		_ = d.Set("salt", "xyz")
	})).To(Succeed())
	var salt string
	g.Expect(s.Read().Get("salt", &salt)).To(BeTrue())
	g.Expect(salt).To(Equal("xyz"))
	g.Expect(s.Update(func(d *progress.Data) { d.Delete("salt") })).To(Succeed())
	g.Expect(s.Read().Get("salt", &salt)).To(BeFalse())
}

func TestEmptyFieldsAreOmitted(t *testing.T) {
	g := NewWithT(t)
	s := store(t)
	g.Expect(s.RecordPass("a")).To(Succeed())
	g.Expect(s.ForgetPass("a")).To(Succeed())
	data, err := os.ReadFile(filepath.Join(s.Dir, s.File))
	g.Expect(err).NotTo(HaveOccurred())
	g.Expect(string(data)).To(MatchRegexp(`^\{\s*\}\s*$`))
}

func TestConcurrentUpdatesDoNotLoseWrites(t *testing.T) {
	g := NewWithT(t)
	s := store(t)
	var wg sync.WaitGroup
	for _, name := range []string{"a", "b", "c", "d", "e", "f"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = s.RecordPass(name)
		}()
	}
	wg.Wait()
	g.Expect(s.Read().Done).To(HaveLen(6))
	entries, _ := os.ReadDir(s.Dir)
	g.Expect(entries).To(HaveLen(1), "no temporary files left behind")
}
