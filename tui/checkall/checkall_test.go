package checkall

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// drain runs the commands the way Bubble Tea does and feeds every DoneMsg back
// to Finish, until nothing is left.
func drain(t *testing.T, c *Check[string], cmd tea.Cmd) {
	t.Helper()
	queue := []tea.Cmd{cmd}
	for len(queue) > 0 {
		cmd, queue = queue[0], queue[1:]
		if cmd == nil {
			continue
		}
		switch msg := cmd().(type) {
		case DoneMsg:
			queue = append(queue, c.Finish(msg))
		case tea.BatchMsg:
			queue = append(queue, msg...)
		}
	}
}

func TestChecksEverythingAndCounts(t *testing.T) {
	var c Check[string]
	cmd := c.Start([]string{"a", "b", "c", "d", "e"}, 2, func(_ context.Context, v string) Result {
		switch v {
		case "b":
			return Result{Failed, "broken"}
		case "d":
			return Result{Skipped, "needs a newer Go"}
		}
		return Result{Status: Passed}
	})
	if !c.Active() {
		t.Fatal("not active after Start")
	}
	drain(t, &c, cmd)

	if c.Active() {
		t.Error("still active after every item finished")
	}
	passed, failed, skipped, done := c.Counts()
	if passed != 3 || failed != 1 || skipped != 1 || done != 5 {
		t.Errorf("counts = %d %d %d %d", passed, failed, skipped, done)
	}
	if got := c.Items[1]; got.Status != Failed || got.Detail != "broken" {
		t.Errorf("item b = %+v", got)
	}
	if want := "Checked 5 exercises: 3 work, 1 do not, 1 skipped"; c.Title() != want {
		t.Errorf("title = %q, want %q", c.Title(), want)
	}
}

func TestRunsAtMostWorkersAtATime(t *testing.T) {
	var running, peak atomic.Int32
	var c Check[string]
	cmd := c.Start([]string{"1", "2", "3", "4", "5", "6", "7", "8"}, 3, func(_ context.Context, _ string) Result {
		n := running.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
		running.Add(-1)
		return Result{Status: Passed}
	})
	// Run the commands for real, concurrently, as the runtime does.
	var mu sync.Mutex
	var wg sync.WaitGroup
	var launch func(tea.Cmd)
	launch = func(cmd tea.Cmd) {
		if cmd == nil {
			return
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			msg := cmd()
			switch msg := msg.(type) {
			case tea.BatchMsg:
				for _, cmd := range msg {
					launch(cmd)
				}
			case DoneMsg:
				mu.Lock()
				next := c.Finish(msg)
				mu.Unlock()
				launch(next)
			}
		}()
	}
	launch(cmd)
	wg.Wait()

	if peak.Load() > 3 {
		t.Errorf("%d ran at once, want at most 3", peak.Load())
	}
	if _, _, _, done := c.Counts(); done != 8 {
		t.Errorf("done = %d, want 8", done)
	}
}

func TestStopDropsLateResults(t *testing.T) {
	var c Check[string]
	cmd := c.Start([]string{"a", "b", "c"}, 1, func(_ context.Context, _ string) Result {
		return Result{Status: Passed}
	})
	msg := cmd().(DoneMsg) // the first one finishes...
	c.Stop()               // ...but the check was cancelled before it is recorded
	if next := c.Finish(msg); next != nil {
		t.Error("Finish started more work after Stop")
	}
	if c.Active() {
		t.Error("active after Stop")
	}
	if c.Items[0].Status != Running {
		t.Errorf("a result of a cancelled check was recorded: %v", c.Items[0].Status)
	}
}

func TestStartCancelsThePreviousCheck(t *testing.T) {
	var c Check[string]
	c.Start([]string{"a"}, 1, func(context.Context, string) Result { return Result{Status: Passed} })
	old := c.ctx
	c.Start([]string{"b"}, 1, func(context.Context, string) Result { return Result{Status: Passed} })
	if old.Err() == nil {
		t.Error("the first check was not cancelled by the second Start")
	}
}

func TestTitleWhileChecking(t *testing.T) {
	var c Check[string]
	c.Start([]string{"a", "b"}, 1, func(context.Context, string) Result { return Result{Status: Passed} })
	if want := "Checking the exercises… 0/2"; c.Title() != want {
		t.Errorf("title = %q, want %q", c.Title(), want)
	}
}

func TestEmpty(t *testing.T) {
	var c Check[string]
	if cmd := c.Start(nil, 4, nil); cmd != nil {
		t.Error("Start of nothing returned a command")
	}
	if c.Active() {
		t.Error("a check of nothing is active")
	}
	if _, _, _, done := c.Counts(); done != 0 {
		t.Errorf("done = %d", done)
	}
}
