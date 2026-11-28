// Package checkall is the runner behind "check every exercise" in the
// full-screen view: it runs a function over all the exercises, a few at a time,
// keeps the state of each one for the view to draw, and can be cancelled.
//
// It knows nothing of exercises or of how one is run: the project passes the
// values to check and a function that turns one of them into a [Result], and
// draws the lines itself.
package checkall

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"
)

// Status is where one item is in the check.
type Status int

const (
	Waiting Status = iota
	Running
	Passed
	Failed
	Skipped
)

// Done reports whether the item has an answer.
func (s Status) Done() bool { return s >= Passed }

// Result is the answer for one item. Status must be Passed, Failed or Skipped.
// Detail is the first problem of a failure, or why it was skipped.
type Result struct {
	Status Status
	Detail string
}

// Item is one value being checked and what is known of it so far.
type Item[T any] struct {
	Value  T
	Status Status
	Detail string
}

// DoneMsg is what a worker sends when one item is checked. The model passes it
// to [Check.Finish].
type DoneMsg struct {
	ID     int // which check it belongs to
	Index  int
	Result Result
}

// Check is one run over a list of values. Use the zero value and [Check.Start].
// Like a run of one exercise, its results carry an id, so those of a check that
// was cancelled are dropped.
type Check[T any] struct {
	Items []Item[T]

	id      int
	cancel  context.CancelFunc
	ctx     context.Context
	run     func(context.Context, T) Result
	next    int // index of the next item to start
	active  int // how many are running now
	workers int
}

// Active reports whether items are still being checked.
func (c *Check[T]) Active() bool { return c.cancel != nil }

// Start begins checking values, workers at a time, with run. It returns the
// commands that start the first items. Calling it again while a check is
// active cancels that check first.
func (c *Check[T]) Start(values []T, workers int, run func(context.Context, T) Result) tea.Cmd {
	c.Stop()
	c.id++
	c.ctx, c.cancel = context.WithCancel(context.Background())
	c.run = run
	c.workers = max(workers, 1)
	c.Items = make([]Item[T], len(values))
	for i, v := range values {
		c.Items[i] = Item[T]{Value: v}
	}
	c.next, c.active = 0, 0

	if len(values) == 0 {
		c.cancel()
		c.cancel = nil
		return nil
	}
	var cmds []tea.Cmd
	for range c.workers {
		if cmd := c.startNext(); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	return tea.Batch(cmds...)
}

// startNext starts the next item that has not been started yet.
func (c *Check[T]) startNext() tea.Cmd {
	if c.next >= len(c.Items) {
		return nil
	}
	index := c.next
	c.next++
	c.Items[index].Status = Running
	c.active++

	value, id, run, ctx := c.Items[index].Value, c.id, c.run, c.ctx
	return func() tea.Msg {
		return DoneMsg{ID: id, Index: index, Result: run(ctx, value)}
	}
}

// Finish records the answer for one item and starts the next. It returns nil
// for the message of a check that was cancelled.
func (c *Check[T]) Finish(msg DoneMsg) tea.Cmd {
	if msg.ID != c.id || c.cancel == nil || msg.Index >= len(c.Items) {
		return nil
	}
	item := &c.Items[msg.Index]
	item.Status, item.Detail = msg.Result.Status, msg.Result.Detail
	c.active--

	if cmd := c.startNext(); cmd != nil {
		return cmd
	}
	if c.active == 0 {
		c.cancel()
		c.cancel = nil
	}
	return nil
}

// Stop cancels a check that is still going. What was started finishes with an
// older id, so [Check.Finish] ignores it.
func (c *Check[T]) Stop() {
	if c.cancel != nil {
		c.cancel()
		c.cancel = nil
		c.id++
	}
}

// Counts says how many items passed, failed, were skipped, and how many have an
// answer.
func (c *Check[T]) Counts() (passed, failed, skipped, done int) {
	for _, item := range c.Items {
		switch item.Status {
		case Passed:
			passed++
		case Failed:
			failed++
		case Skipped:
			skipped++
		}
		if item.Status.Done() {
			done++
		}
	}
	return
}

// Title is the first line of the view: the progress while checking, the totals
// after.
func (c *Check[T]) Title() string {
	passed, failed, skipped, done := c.Counts()
	if c.Active() {
		return fmt.Sprintf("Checking the exercises… %d/%d", done, len(c.Items))
	}
	return fmt.Sprintf("Checked %d exercises: %d work, %d do not, %d skipped", len(c.Items), passed, failed, skipped)
}
