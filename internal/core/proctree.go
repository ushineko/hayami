package core

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// ProcInfo is what is known of one process for a drill-down: who it is, who
// started it, and how much of the machine it is holding.
type ProcInfo struct {
	PID  int
	PPID int
	Name string
	// ParentName is the parent's whole name; empty where it could not be
	// read.
	ParentName string
	Cmdline    string
	State      string
	Threads    int
	Sockets    int
	Started    string
	User       string
	Gone       bool
}

// Parent is the process that started this one as a page names it:
// "name (pid)", or nothing where it could not be read.
func (p ProcInfo) Parent() string {
	if p.ParentName == "" {
		return ""
	}
	return ProcRef{PID: p.PPID, Name: p.ParentName}.String()
}

// ProcRef is a process by its PID and its whole name.
type ProcRef struct {
	PID  int
	Name string
}

// String is the process as a page names it: "name (pid)".
func (r ProcRef) String() string { return fmt.Sprintf("%s (%d)", r.Name, r.PID) }

// Children are the processes a process started.
type Children []ProcRef

/*
ReadProc reads one process, and reports Gone for one that has exited.

A drill-down outlives the reading that opened it: a person stops the list on
a process and reads about it, and the process may be gone by the time they
do. That is a state the page says plainly rather than an error.
*/
func ReadProc(root string, pid int) ProcInfo {
	info := ProcInfo{PID: pid}
	dir := filepath.Join(root, strconv.Itoa(pid))
	status, err := os.ReadFile(filepath.Join(dir, "status"))
	if err != nil {
		info.Gone = true
		return info
	}
	for _, line := range strings.Split(string(status), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		switch key {
		case "Name":
			info.Name = value
		case "PPid":
			info.PPID, _ = strconv.Atoi(value)
		case "State":
			info.State = value
		case "Threads":
			info.Threads, _ = strconv.Atoi(value)
		}
	}
	info.Name = FullProcName(dir, info.Name)
	if b, err := os.ReadFile(filepath.Join(dir, "cmdline")); err == nil {
		info.Cmdline = strings.TrimSpace(strings.ReplaceAll(string(b), "\x00", " "))
	}
	if fds, err := os.ReadDir(filepath.Join(dir, "fd")); err == nil {
		for _, fd := range fds {
			if link, err := os.Readlink(filepath.Join(dir, "fd", fd.Name())); err == nil &&
				strings.HasPrefix(link, "socket:") {
				info.Sockets++
			}
		}
	}
	if info.PPID > 0 {
		if b, err := os.ReadFile(filepath.Join(root, strconv.Itoa(info.PPID), "comm")); err == nil {
			parent := filepath.Join(root, strconv.Itoa(info.PPID))
			info.ParentName = FullProcName(parent, strings.TrimSpace(string(b)))
		}
	}
	return info
}

// ProcChildren are the processes a process started, newest last. It walks
// every process once: /proc has no index from a parent to its children.
func ProcChildren(root string, pid int) Children {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var out Children
	for _, e := range entries {
		child, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, e.Name(), "status"))
		if err != nil {
			continue
		}
		name, ppid := "", 0
		for _, line := range strings.Split(string(b), "\n") {
			switch {
			case strings.HasPrefix(line, "Name:"):
				name = strings.TrimSpace(strings.TrimPrefix(line, "Name:"))
			case strings.HasPrefix(line, "PPid:"):
				ppid, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "PPid:")))
			}
		}
		if ppid == pid {
			out = append(out, ProcRef{PID: child, Name: FullProcName(filepath.Join(root, e.Name()), name)})
		}
	}
	return out
}

/*
ProcDescendants is a process and everything it started, children before
their parents.

A program is often a tree and not a process: a browser is a parent and forty
children, and ending the parent alone leaves the forty running, reparented
to init, still holding their sockets. Ending them in this order means a
child is signalled while its parent is still there to have been its parent,
which is how a person reads what they asked for.

The whole table is read once and the tree built from it, because /proc has
no index from a parent to its children and asking per process would walk it
once per generation.
*/
func ProcDescendants(root string, pid int) []int {
	t, err := readProcTable(root, false)
	if err != nil {
		return []int{pid}
	}
	return t.tree([]int{pid}, nil)
}

/*
ProcNamed is every process of a name and everything each of them started,
children before parents (spec 125): what ends a program whose processes are
siblings under a launcher, which ending one process's tree does not.

The name is the one the lists give (FullProcName). self and its ancestors
are never in it: ending the terminal or the session a panel was started from
would end the panel.
*/
func ProcNamed(root, name string, self int) []int {
	t, err := readProcTable(root, true)
	if err != nil {
		return nil
	}
	return t.named(name, self)
}

// procTable is a process table as much as a tree needs of it: each
// process's parent and, when asked for, its name.
type procTable struct {
	parent map[int]int
	name   map[int]string
}

// readProcTable reads every process's parent, and its name with names.
func readProcTable(root string, names bool) (procTable, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return procTable{}, fmt.Errorf("reading the process table: %w", err)
	}
	t := procTable{parent: map[int]int{}, name: map[int]string{}}
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		b, err := os.ReadFile(filepath.Join(root, e.Name(), "status"))
		if err != nil {
			continue
		}
		comm := ""
		for line := range strings.SplitSeq(string(b), "\n") {
			key, value, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			value = strings.TrimSpace(value)
			switch key {
			case "Name":
				comm = value
			case "PPid":
				if ppid, err := strconv.Atoi(value); err == nil {
					t.parent[pid] = ppid
				}
			}
		}
		if names {
			t.name[pid] = FullProcName(filepath.Join(root, e.Name()), comm)
		}
	}
	return t, nil
}

/*
tree is the roots and everything they started, breadth first for the
generations and then reversed, so the deepest are signalled first and the
roots last. A process in skip, and what it started, is left out; one reached
twice is listed once.
*/
func (t procTable) tree(roots []int, skip map[int]bool) []int {
	kids := map[int][]int{}
	for pid, ppid := range t.parent {
		kids[ppid] = append(kids[ppid], pid)
	}
	for _, k := range kids {
		sort.Ints(k)
	}
	seen := map[int]bool{}
	var order []int
	for _, r := range roots {
		if !seen[r] && !skip[r] {
			seen[r] = true
			order = append(order, r)
		}
	}
	for i := 0; i < len(order); i++ {
		for _, c := range kids[order[i]] {
			if !seen[c] && !skip[c] {
				seen[c] = true
				order = append(order, c)
			}
		}
	}
	slices.Reverse(order)
	return order
}

/*
named is every process of a name and what each started, less self and its
ancestors.

The roots are the processes of the name with no process of the name above
them, so a browser whose renderers are its own children is one tree, walked
from the top, and not forty trees in no order.
*/
func (t procTable) named(name string, self int) []int {
	skip := map[int]bool{}
	for n := self; n > 0 && !skip[n]; n = t.parent[n] {
		skip[n] = true
	}
	var roots []int
	for pid, n := range t.name {
		if n != name || skip[pid] {
			continue
		}
		under := false
		seen := map[int]bool{pid: true}
		for up := t.parent[pid]; up > 0 && !seen[up]; up = t.parent[up] {
			seen[up] = true
			if t.name[up] == name && !skip[up] {
				under = true
				break
			}
		}
		if !under {
			roots = append(roots, pid)
		}
	}
	sort.Ints(roots)
	return t.tree(roots, skip)
}
