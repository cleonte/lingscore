package jumplist_test

import (
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/cleonte/lingscore/tui/jumplist"
	. "github.com/onsi/gomega"
)

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func items() []jumplist.Item {
	return []jumplist.Item{
		{Name: "vars1", Topic: "variables", Done: true},
		{Name: "vars2", Topic: "variables"},
		{Name: "race1", Topic: "concurrency", Skipped: true, Reason: "needs the race detector"},
		{Name: "loops1", Topic: "loops"},
	}
}

func plain(l jumplist.List) string { return ansi.ReplaceAllString(strings.Join(l.Lines(), "\n"), "") }

func key(s string) tea.KeyPressMsg {
	switch s {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	}
	return tea.KeyPressMsg{Code: rune(s[0]), Text: s}
}

func TestRowsShowMarksNamesAndTopicsOrReasons(t *testing.T) {
	g := NewWithT(t)
	out := plain(jumplist.New(items(), 1, 80, 10))
	g.Expect(out).To(MatchRegexp(`✔ vars1\s+variables`))
	g.Expect(out).To(MatchRegexp(`> · vars2\s+variables`), "the cursor is on the current one")
	g.Expect(out).To(MatchRegexp(`• race1\s+needs the race detector`))
	g.Expect(out).NotTo(ContainSubstring("concurrency"), "a skipped row shows the reason, not the topic")
	g.Expect(out).To(MatchRegexp(`· loops1\s+loops`))
}

func TestARowWithoutATopicHasNoTrailingSpace(t *testing.T) {
	g := NewWithT(t)
	l := jumplist.New([]jumplist.Item{{Name: "x1"}}, 0, 80, 5)
	g.Expect(strings.TrimRight(plain(l), "\n ")).To(MatchRegexp(`> · x1$`))
}

func TestFilterValueCoversNameAndTopic(t *testing.T) {
	g := NewWithT(t)
	g.Expect(jumplist.Item{Name: "vars1", Topic: "variables"}.FilterValue()).To(Equal("vars1 variables"))
}

func TestSelectedAndOpen(t *testing.T) {
	g := NewWithT(t)
	l := jumplist.New(items(), 1, 80, 10)
	it, ok := l.Selected()
	g.Expect(ok).To(BeTrue())
	g.Expect(it.Name).To(Equal("vars2"))

	act, _ := l.Key(key("enter"))
	g.Expect(act).To(Equal(jumplist.Open))
	act, _ = l.Key(key("down"))
	g.Expect(act).To(Equal(jumplist.Handled))
	it, _ = l.Selected()
	g.Expect(it.Name).To(Equal("race1"))
}

func TestQuitAndBack(t *testing.T) {
	g := NewWithT(t)
	l := jumplist.New(items(), 0, 80, 10)
	act, _ := l.Key(key("q"))
	g.Expect(act).To(Equal(jumplist.Quit))
	act, _ = l.Key(key("ctrl+c"))
	g.Expect(act).To(Equal(jumplist.Quit))
	act, _ = l.Key(key("esc"))
	g.Expect(act).To(Equal(jumplist.Back))
}

func TestWhileTypingAFilterQIsALetterAndEscEndsTheFilter(t *testing.T) {
	g := NewWithT(t)
	l := jumplist.New(items(), 0, 80, 10)
	act, _ := l.Key(key("/"))
	g.Expect(act).To(Equal(jumplist.Handled))
	g.Expect(l.SettingFilter()).To(BeTrue())

	act, _ = l.Key(key("q"))
	g.Expect(act).To(Equal(jumplist.Handled), "q is typed into the filter")
	g.Expect(l.FilterValue()).To(Equal("q"))

	act, _ = l.Key(key("esc"))
	g.Expect(act).To(Equal(jumplist.Handled), "esc ends the filter first")
	g.Expect(l.SettingFilter()).To(BeFalse())
	g.Expect(l.IsFiltered()).To(BeFalse())
}

func TestAnEmptyListHasNothingToOpen(t *testing.T) {
	g := NewWithT(t)
	l := jumplist.New(nil, 0, 80, 5)
	_, ok := l.Selected()
	g.Expect(ok).To(BeFalse())
	act, _ := l.Key(key("enter"))
	g.Expect(act).To(Equal(jumplist.Handled))
}
