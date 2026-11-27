package style_test

import (
	"image/color"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/cleonte/lingscore/style"
	. "github.com/onsi/gomega"
)

func TestStylesKeepTheirColorsAndWeight(t *testing.T) {
	g := NewWithT(t)
	cases := []struct {
		name string
		got  lipgloss.Style
		fg   color.Color
		bold bool
	}{
		{"Title", style.Title, lipgloss.Color("6"), true},
		{"Dim", style.Dim, lipgloss.Color("8"), false},
		{"OK", style.OK, lipgloss.Color("2"), true},
		{"Warn", style.Warn, lipgloss.Color("3"), false},
		{"Err", style.Err, lipgloss.Color("1"), false},
	}
	for _, c := range cases {
		g.Expect(c.got.GetForeground()).To(Equal(c.fg), c.name)
		g.Expect(c.got.GetBold()).To(Equal(c.bold), c.name)
	}
}

func TestRule(t *testing.T) {
	g := NewWithT(t)
	g.Expect(lipgloss.Width(style.Rule(12))).To(Equal(12))
	g.Expect(lipgloss.Width(style.Rule(0))).To(Equal(1), "never empty")
	g.Expect(lipgloss.Width(style.Rule(-3))).To(Equal(1))
}
