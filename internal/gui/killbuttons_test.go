package gui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ushineko/fynedesygn/glance"

	"github.com/ushineko/hayami/internal/gui"
	"github.com/ushineko/hayami/internal/view"
)

/*
Spec 125 R1, R4, on the page about one process: Kill all left of Kill;
while either waits for its answer the other is not offered, and the answer
is drawn in the place of the button pressed, which keeps its width, so the
pointer is over it. Nothing is ended: the questions are answered Cancel.
*/
func TestAProcesssPageOffersKillAllBesideKill(t *testing.T) {
	id := view.DetailCPU + "/editor/4411"
	src := drillSource{newDetailSource("cooler", coolerSection(), map[string]view.Detail{
		view.DetailCPU: processes(view.DetailCPU, 3, 1),
		id: {Section: "cooler", ID: id, Title: "CPU by process", Lines: []view.DetailLine{
			{Name: "CPU by process > editor > 4411", Heading: true},
			{Name: "pid", Value: "4411"},
			{Name: "kill all", Value: "editor", Open: view.KillNameAct("editor")},
			{Name: "kill", Open: view.ActKill},
		}},
	})}
	p, await := drawerPanel(t, src)
	gui.Tap(p, "cooler", "cpu", -1)
	await("the drawer to open", func() bool { return gui.DrawerOpen(p) })
	gui.ChooseIn(p, 0, id)
	await("the process's page", func() bool { return len(gui.KillButtons(p)) == 2 })

	idle := gui.KillButtons(p)
	assert.Equal(t, []string{"Kill all", "Kill"}, labels(idle))
	assert.NotContains(t, gui.DrawerLines(p), "kill all", "the offer is a button, not a row as well")

	press(t, idle, "Kill")
	asked := gui.KillButtons(p)
	require.Equal(t, []string{"Cancel", "Confirm?"}, labels(asked), "Kill all is not offered while Kill waits")
	assert.Equal(t, idle[1].Words, asked[1].Words, "the confirm keeps Kill's width")
	assert.Equal(t, idle[0].Words, asked[0].Words, "the cancel keeps Kill all's width")
	press(t, asked, "Cancel")
	assert.Equal(t, []string{"Kill all", "Kill"}, labels(gui.KillButtons(p)))

}

// drillSource is a detail source whose IDs under a list are drills, as the
// cooler's are.
type drillSource struct{ *detailSource }

func (d drillSource) Drills(id string) bool { return strings.Contains(id, "/") }
func (d drillSource) DrillUp(id string) string {
	if i := strings.LastIndex(id, "/"); i >= 0 {
		return id[:i]
	}
	return id
}

// labels are the buttons' words, in the heading's order.
func labels(specs []glance.DrawerSpec) []string {
	var out []string
	for _, s := range specs {
		out = append(out, s.Label)
	}
	return out
}

// press presses the button with the label given.
func press(t *testing.T, specs []glance.DrawerSpec, label string) {
	t.Helper()
	for _, s := range specs {
		if s.Label == label {
			s.On()
			return
		}
	}
	require.Fail(t, "no button "+label, "buttons %v", labels(specs))
}
