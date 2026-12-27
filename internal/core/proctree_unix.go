//go:build !windows

package core

import "os"

// ProcessInfo is one process for a drill-down, from this platform's table.
func ProcessInfo(pid int) ProcInfo { return ReadProc(ProcPath, pid) }

// ProcessChildren are the processes a process started.
func ProcessChildren(pid int) Children { return ProcChildren(ProcPath, pid) }

// ProcessTree is a process and everything it started, children first.
func ProcessTree(pid int) []int { return ProcDescendants(ProcPath, pid) }

// ProcessesNamed is every process of a name and what each started, children
// first, less this process and its ancestors (spec 125).
func ProcessesNamed(name string) []int { return ProcNamed(ProcPath, name, os.Getpid()) }

// EndAsk and EndForce are the two ways a process is ended, as the page names
// them: the signal that asks, and the one that does not.
const (
	EndAsk   = "TERM"
	EndForce = "KILL"
)
