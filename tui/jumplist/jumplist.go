// Package jumplist is the list of exercises of the full-screen view: one line
// per exercise with a mark (done, skipped or pending), the topic, a filter, and
// a cursor. The learner opens it to jump to an exercise.
//
// It knows nothing of a project's exercise type: the project turns each
// exercise into an [Item] and, when the learner presses enter, uses the name of
// the [List.Selected] item.
package jumplist

import (
	"fmt"
	"io"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/cleonte/lingscore/style"
)

// Item is one row of the list.
type Item struct {
	Name  string
	Topic string
	// Done exercises are marked with a tick.
	Done bool
	// Skipped exercises can not be run on this machine (a tool is missing, a Go
	// that is too old). They show Reason instead of the topic.
	Skipped bool
	Reason  string
}

// FilterValue lets the learner find an exercise by its name or its topic.
func (i Item) FilterValue() string { return i.Name + " " + i.Topic }

type delegate struct{}

func (delegate) Height() int                         { return 1 }
func (delegate) Spacing() int                        { return 0 }
func (delegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }

func (delegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	it, ok := item.(Item)
	if !ok {
		return
	}
	mark := style.Dim.Render("·")
	switch {
	case it.Skipped:
		mark = style.Warn.Render("•")
	case it.Done:
		mark = style.OK.Render("✔")
	}
	cursor, name := "  ", it.Name
	if index == m.Index() {
		cursor, name = style.Title.Render("> "), style.Title.Render(name)
	}
	line := fmt.Sprintf("%s%s %s", cursor, mark, name)
	if it.Skipped {
		line += style.Warn.Render("  " + it.Reason)
	} else if it.Topic != "" {
		line += style.Dim.Render("  " + it.Topic)
	}
	_, _ = fmt.Fprint(w, lipgloss.NewStyle().MaxWidth(max(m.Width(), 1)).Render(line))
}

// List is a Bubble Tea list of exercises. It has the methods of the
// bubbles list it is made of (SetSize, SettingFilter, IsFiltered, Index, ...).
type List struct {
	list.Model
}

// New makes a list of items with the one at index current selected, in a
// space of width by height cells. The title, the status bar and the help of
// the bubbles list are off: the view of the project draws its own.
func New(items []Item, current, width, height int) List {
	rows := make([]list.Item, len(items))
	for i, it := range items {
		rows[i] = it
	}
	l := list.New(rows, delegate{}, width, height)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.SetFilteringEnabled(true)
	l.DisableQuitKeybindings()
	l.Select(current)
	return List{Model: l}
}

// Update passes a message to the list.
func (l List) Update(msg tea.Msg) (List, tea.Cmd) {
	var cmd tea.Cmd
	l.Model, cmd = l.Model.Update(msg)
	return l, cmd
}

// Lines is what the list draws, one string per screen line.
func (l List) Lines() []string { return strings.Split(l.View(), "\n") }

// Selected is the item under the cursor, if there is one (a filter can leave
// the list empty).
func (l List) Selected() (Item, bool) {
	it, ok := l.SelectedItem().(Item)
	return it, ok
}

// Action says what a key means to the view that holds the list.
type Action int

const (
	// Handled: the list took the key (moving, typing in the filter).
	Handled Action = iota
	// Quit: the learner wants to leave the program.
	Quit
	// Back: close the list.
	Back
	// Open: use [List.Selected] and close the list.
	Open
)

// Key handles a key while the list is open. The list gets most keys. q quits
// (unless a filter is being typed, where it is just a letter), esc closes the
// list (or, first, ends the filter), and enter opens the item under the cursor.
// The returned command belongs to the list and must be run.
func (l *List) Key(msg tea.KeyPressMsg) (Action, tea.Cmd) {
	key := msg.String()
	switch {
	case key == "ctrl+c", key == "q" && !l.SettingFilter():
		return Quit, nil
	case key == "esc" && !l.SettingFilter() && !l.IsFiltered():
		return Back, nil
	case key == "enter" && !l.SettingFilter():
		if _, ok := l.Selected(); ok {
			return Open, nil
		}
		return Handled, nil
	}
	var cmd tea.Cmd
	*l, cmd = l.Update(msg)
	return Handled, cmd
}
