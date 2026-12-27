package panel_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ushineko/hayami/internal/core"
	"github.com/ushineko/hayami/internal/panel"
	"github.com/ushineko/hayami/internal/view"
)

// The kill of a name's processes (spec 125 R1, R6), as the pages carry it:
// on the page about a name and on the page about one of its processes, and
// not on the line of what could not be attributed.

// opens are what a page's lines ask for, in order.
func opens(lines []pageLine) []string {
	var out []string
	for _, l := range lines {
		out = append(out, l.open)
	}
	return out
}

func TestABandwidthNamesPageOffersToEndTheName(t *testing.T) {
	b := bandwidthWith(t, 8000, 2000, &netReader{use: netDrillUse(7)})

	d, err := b.PollDetail(t.Context(), "peers/eth0/browser")

	require.NoError(t, err)
	assert.Contains(t, opens(page(d)), view.KillNameAct("browser"))
	assert.NotContains(t, opens(page(d)), view.ActKill, "a name's page ends no one process")
}

// The page about one process offers both, the name's before the tree's, and
// the name is the process's own as the table gives it, which is what the
// kill matches on.
func TestAProcesssPageOffersToEndItsNameAndItsTree(t *testing.T) {
	self := os.Getpid()
	b := bandwidthWith(t, 8000, 2000, &netReader{use: netDrillUse(self)})

	d, err := b.PollDetail(t.Context(), "peers/eth0/browser/"+strconv.Itoa(self))

	require.NoError(t, err)
	got := opens(page(d))
	require.GreaterOrEqual(t, len(got), 2)
	name := core.ProcessInfo(self).Name
	require.NotEmpty(t, name)
	assert.Equal(t, []string{view.KillNameAct(name), view.ActKill}, got[len(got)-2:])
	// The table's name is the program's file name, without ".exe" on Windows.
	if want := strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe"); len(want) < 15 {
		assert.Equal(t, want, name)
	}
}

func TestWhatCouldNotBeAttributedIsNotANameToEnd(t *testing.T) {
	use := netDrillUse(7)
	use.Processes = append(use.Processes, core.NetProcess{PID: 0, Iface: "eth0", Rx: 5, Tx: 5})
	b := bandwidthWith(t, 8000, 2000, &netReader{use: use})

	d, err := b.PollDetail(t.Context(), "peers/eth0/"+view.OtherProcesses)

	require.NoError(t, err)
	for _, open := range opens(page(d)) {
		_, isKill := view.ParseKillName(open)
		assert.False(t, isKill, "the line of what could not be attributed offered to end %q", open)
	}
}

func TestACoolerNamesPageOffersToEndTheName(t *testing.T) {
	c := processorCooler(t, core.Processor{}, 10)

	d, err := c.PollDetail(t.Context(), "cpu/editor")

	require.NoError(t, err)
	assert.Contains(t, opens(page(d)), view.KillNameAct("editor"))
	assert.Empty(t, panel.KillNameLines(view.OtherProcesses))
}

func TestAKillNameActionCarriesItsName(t *testing.T) {
	name, ok := view.ParseKillName(view.KillNameAct("chromium-browser"))
	assert.True(t, ok)
	assert.Equal(t, "chromium-browser", name)
	for _, other := range []string{"", view.ActKill, view.KillNameAct(""), "cpu/editor"} {
		_, ok := view.ParseKillName(other)
		assert.False(t, ok, other)
	}
}
