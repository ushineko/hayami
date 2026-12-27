package gui_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ushineko/hayami/internal/core"
	"github.com/ushineko/hayami/internal/gui"
	"github.com/ushineko/hayami/internal/view"
)

/*
TestHelperKillName is not a test: it is the process the kill-by-name tests
end, this test binary run again under a name of the test's own. Not a copy
of sleep or sh: where coreutils is one program that picks its tool by its
own name, a copy under another name runs nothing. "parent" starts a child
of the test binary's own name first, so ending it is ending a tree.
*/
func TestHelperKillName(t *testing.T) {
	switch os.Getenv("HAYAMI_KILLNAME_HELPER") {
	case "parent":
		c := exec.CommandContext(t.Context(), os.Getenv("HAYAMI_KILLNAME_CHILD"), "-test.run=^TestHelperKillName$") //nolint:gosec // the test binary
		c.Env = append(os.Environ(), "HAYAMI_KILLNAME_HELPER=sleep")
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Minute)
	case "sleep":
		time.Sleep(10 * time.Minute)
	default:
		t.Skip("only run as a child")
	}
}

// named copies this test binary to a name of the test's own, so the
// processes it starts are the only ones of that name on the machine.
func named(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(os.Args[0])
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, b, 0o700)) //nolint:gosec // a program to run
	return path
}

// helper runs the program as TestHelperKillName in the mode given.
func helper(ctx context.Context, program, mode string) *exec.Cmd {
	c := exec.CommandContext(ctx, program, "-test.run=^TestHelperKillName$")
	c.Env = append(os.Environ(), "HAYAMI_KILLNAME_HELPER="+mode, "HAYAMI_KILLNAME_CHILD="+os.Args[0])
	return c
}

// gone reports whether a process is no longer there, a zombie counted as gone.
func gone(pid int) bool {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return true
	}
	fields := strings.Fields(string(b[strings.LastIndexByte(string(b), ')')+1:]))
	return len(fields) > 0 && fields[0] == "Z"
}

/*
Spec 125 R2-R4, R7, on real processes. Two processes of one name are
siblings, children of this test and not of each other, and one of them has
a child of another name: the shape of a browser under a launcher, which
Kill does not reach. Kill all asks about all three, ends all three on its
second press, and says so; the process this test is, whose page it is not,
is left alone.
*/
func TestKillAllEndsSiblingsOfANameAndWhatTheyStarted(t *testing.T) {
	name := fmt.Sprintf("hk%d", os.Getpid()%1000000)
	program := named(t, name)

	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	a := helper(ctx, program, "sleep")
	b := helper(ctx, program, "parent")
	require.NoError(t, a.Start())
	require.NoError(t, b.Start())
	done := map[int]chan struct{}{}
	for _, c := range []*exec.Cmd{a, b} {
		ch := make(chan struct{})
		done[c.Process.Pid] = ch
		go func() { _ = c.Wait(); close(ch) }()
	}

	var child int
	deadline := time.Now().Add(5 * time.Second)
	for child == 0 && time.Now().Before(deadline) {
		for _, c := range core.ProcessChildren(b.Process.Pid) {
			child = c.PID
		}
		time.Sleep(10 * time.Millisecond)
	}
	require.NotZero(t, child, "the parent started no child")
	t.Cleanup(func() { _ = syscall.Kill(child, syscall.SIGKILL) })
	require.Equal(t, name, core.ProcessInfo(b.Process.Pid).Name)
	require.NotEqual(t, name, core.ProcessInfo(child).Name, "the child is of another name")

	id := view.DetailCPU + "/" + name
	src := drillSource{newDetailSource("cooler", coolerSection(), map[string]view.Detail{
		view.DetailCPU: processes(view.DetailCPU, 3, 1),
		id: {Section: "cooler", ID: id, Title: "CPU by process", Lines: []view.DetailLine{
			{Name: "CPU by process > " + name, Heading: true},
			{Name: "all", Value: "1.0"},
			{Name: "kill all", Value: name, Open: view.KillNameAct(name)},
		}},
	})}
	p, await := drawerPanel(t, src)
	gui.Tap(p, "cooler", "cpu", -1)
	await("the drawer to open", func() bool { return gui.DrawerOpen(p) })
	gui.ChooseIn(p, 0, id)
	await("the name's page", func() bool { return len(gui.KillButtons(p)) == 1 })

	assert.Equal(t, []string{"Kill all"}, labels(gui.KillButtons(p)), "a name's page ends no one process")
	press(t, gui.KillButtons(p), "Kill all")
	asked := gui.KillButtons(p)
	// Kill all was the last button before the pause, so its question is:
	// a Cancel to its right would be where the second press lands.
	assert.Equal(t, []string{"Cancel", "Kill 3?"}, labels(asked), "the question counts what it will end")
	assert.Equal(t, asked[1].Words, []string{"Kill all", "Kill 9999?", "Cancel"},
		"the question keeps Kill all's width, so it is drawn where Kill all was")
	assert.False(t, gone(a.Process.Pid), "one press ended a process")

	press(t, asked, "Kill 3?")
	for pid, ch := range done {
		select {
		case <-ch:
		case <-time.After(10 * time.Second):
			require.Fail(t, "a process of the name is still there", "pid %d", pid)
		}
	}
	deadline = time.Now().Add(10 * time.Second)
	for !gone(child) && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	assert.True(t, gone(child), "the child of one of them is still there")
	assert.False(t, gone(os.Getpid()))
	await("the page to say so", func() bool { return strings.HasPrefix(gui.DrawerKilled(p), core.EndAsk+" sent to 3") })
}

/*
Spec 125 R4, on a process's page, where Kill all is left of Kill: its
question is drawn in its place and its Cancel in Kill's, so neither moves
under the pointer, and Kill is not offered while it waits. Cancel ends
nothing.
*/
func TestKillAllOnAProcesssPageAsksInItsOwnPlace(t *testing.T) {
	name := fmt.Sprintf("hq%d", os.Getpid()%1000000)
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	cmd := helper(ctx, named(t, name), "sleep")
	require.NoError(t, cmd.Start())
	go func() { _ = cmd.Wait() }()

	id := fmt.Sprintf("%s/%s/%d", view.DetailCPU, name, cmd.Process.Pid)
	src := drillSource{newDetailSource("cooler", coolerSection(), map[string]view.Detail{
		view.DetailCPU: processes(view.DetailCPU, 3, 1),
		id: {Section: "cooler", ID: id, Title: "CPU by process", Lines: []view.DetailLine{
			{Name: "CPU by process > " + name, Heading: true},
			{Name: "kill all", Value: name, Open: view.KillNameAct(name)},
			{Name: "kill", Open: view.ActKill},
		}},
	})}
	p, await := drawerPanel(t, src)
	gui.Tap(p, "cooler", "cpu", -1)
	await("the drawer to open", func() bool { return gui.DrawerOpen(p) })
	gui.ChooseIn(p, 0, id)
	await("the process's page", func() bool { return len(gui.KillButtons(p)) == 2 })

	idle := gui.KillButtons(p)
	press(t, idle, "Kill all")
	asked := gui.KillButtons(p)
	require.Equal(t, []string{"Kill 1?", "Cancel"}, labels(asked))
	assert.Equal(t, idle[0].Words, asked[0].Words, "the question keeps Kill all's width")
	assert.Equal(t, idle[1].Words, asked[1].Words, "the cancel keeps Kill's width")

	press(t, asked, "Cancel")
	assert.Equal(t, []string{"Kill all", "Kill"}, labels(gui.KillButtons(p)))
	assert.False(t, gone(cmd.Process.Pid), "Cancel ended the process")
}
