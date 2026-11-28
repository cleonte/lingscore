// Package resume tells a terminal how to bring the full-screen view back after
// the terminal restarts (the Program Resume Protocol, OSC 7577, Bubble Tea
// v2.2.0).
//
// The learner's state is on disk (the progress file and the markers in the
// exercise files), so all a restart needs is the same command in the same
// folder: the program that was running, its arguments and the working folder.
// A terminal that does not support the protocol ignores it.
package resume

import (
	"os"

	tea "charm.land/bubbletea/v2"
)

// For is the resume request for a program started as exe with args in dir.
// exe and dir should be absolute: the terminal runs the command later, from
// somewhere else.
func For(exe string, args []string, dir string) *tea.ProgramResume {
	return &tea.ProgramResume{
		Args: append([]string{exe}, args...),
		Dir:  dir,
	}
}

// Current is the resume request for this process: its executable, its
// arguments and its working folder. It is nil when the executable or the folder
// cannot be told, since a command that cannot be found again is no use.
func Current() *tea.ProgramResume {
	exe, err := os.Executable()
	if err != nil {
		return nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return nil
	}
	return For(exe, os.Args[1:], dir)
}

// Set asks the terminal to restart this process, in the folder it runs in, if
// the terminal restarts. Call it on the view a model returns.
func Set(v *tea.View) {
	v.ProgramResume = Current()
}
