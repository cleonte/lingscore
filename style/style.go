// Package style holds the terminal styles that golings, tflings and k8slings
// share, so that their full-screen views look the same. The colors are the
// 16 ANSI ones, so they follow the user's terminal theme.
package style

import (
	"strings"

	"charm.land/lipgloss/v2"
)

var (
	// Title is for the name of the program and for headings: bold cyan.
	Title = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	// Dim is for secondary text and rules: bright black.
	Dim = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	// OK is for success: bold green.
	OK = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("2"))
	// Warn is for things to look at: yellow.
	Warn = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	// Err is for failures: red.
	Err = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
)

// Rule is a dim horizontal line that is width cells wide (at least one).
func Rule(width int) string {
	return Dim.Render(strings.Repeat("─", max(width, 1)))
}
