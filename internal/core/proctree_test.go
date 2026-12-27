package core

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// statusTree writes a /proc whose processes have only a status file, each
// with its name and parent, and returns its root.
func statusTree(t *testing.T, procs map[int][2]string) string {
	t.Helper()
	root := t.TempDir()
	for pid, p := range procs {
		dir := filepath.Join(root, strconv.Itoa(pid))
		require.NoError(t, os.MkdirAll(dir, 0o755))
		status := "Name:\t" + p[0] + "\nState:\tS (sleeping)\nPPid:\t" + p[1] + "\n"
		require.NoError(t, os.WriteFile(filepath.Join(dir, "status"), []byte(status), 0o600))
	}
	return root
}

/*
A browser on a desk, as spec 125 describes it: a launcher of another name
starts two processes of the name, which are siblings and not each other's
descendants; one of them has a child of another name. The panel runs under
a terminal that is itself of the name, and has a sibling of the name too.

	1 init
	  10 launcher
	    11 browser
	      13 helper
	    12 browser
	  20 browser          (the terminal; an ancestor of the panel)
	    21 panel          (self)
	    22 browser
*/
func browserTree(t *testing.T) string {
	t.Helper()
	return statusTree(t, map[int][2]string{
		1:  {"init", "0"},
		10: {"launcher", "1"},
		11: {"browser", "10"},
		12: {"browser", "10"},
		13: {"helper", "11"},
		20: {"browser", "1"},
		21: {"panel", "20"},
		22: {"browser", "20"},
		30: {"editor", "1"},
	})
}

// Spec 125 R2, R5. Every process of the name and what each started, and
// neither the panel nor its ancestors, nor anything only an excluded process
// started besides its own processes of the name.
func TestEveryProcessOfANameIsEndedButThePanelsOwn(t *testing.T) {
	got := ProcNamed(browserTree(t), "browser", 21)

	assert.ElementsMatch(t, []int{11, 12, 13, 22}, got)
	assert.NotContains(t, got, 20, "the panel's terminal is its ancestor")
	assert.NotContains(t, got, 21, "the panel is not one of its own kills")
	assert.NotContains(t, got, 10, "the launcher is not of the name")
}

// Spec 125 R2. A child is signalled before its parent, as a tree's are.
func TestANamesChildrenComeBeforeTheirParents(t *testing.T) {
	got := ProcNamed(browserTree(t), "browser", 21)

	pos := map[int]int{}
	for i, pid := range got {
		pos[pid] = i
	}
	assert.Less(t, pos[13], pos[11], "the helper before the browser that started it")
}

// A program whose processes are its own children is one tree, each process
// listed once.
func TestANameUnderItselfIsListedOnce(t *testing.T) {
	root := statusTree(t, map[int][2]string{
		1: {"init", "0"},
		5: {"browser", "1"},
		6: {"browser", "5"},
		7: {"browser", "6"},
	})

	assert.Equal(t, []int{7, 6, 5}, ProcNamed(root, "browser", 99))
}

// A name nobody has ends nothing, and a table that cannot be read is
// nothing to end rather than the process asked about.
func TestANameNobodyHasIsNothing(t *testing.T) {
	assert.Empty(t, ProcNamed(browserTree(t), "absent", 21))
	assert.Empty(t, ProcNamed(filepath.Join(t.TempDir(), "absent"), "browser", 21))
}

// The table read for names still gives a process's tree as it did.
func TestATreeIsStillChildrenFirst(t *testing.T) {
	assert.Equal(t, []int{13, 11}, ProcDescendants(browserTree(t), 11))
}
