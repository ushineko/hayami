package gui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ushineko/hayami/internal/config"
	"github.com/ushineko/hayami/internal/gui"
)

// Spec 121 R21: the panel comes back as it was.

// keptPanel is a panel over a compositor with room for several drawers, its
// settings in a store.
func keptPanel(t *testing.T, dock string, s *config.Store) (*gui.Panel, func(string, func() bool)) {
	t.Helper()
	gui.SettleRoomAtOnce(t)
	d := &compositor{left: 10, right: 5000, below: 5000, answers: true}
	p, await := dockedPanel(t, dock, d, coolerDetails(), netDetails())
	gui.UseStore(p, s)
	return p, await
}

// showing is a config that shows the test's sections, with what was kept.
func showing(s *config.Store) config.Config {
	c := s.Config()
	c.Sections = []string{"cooler", "net", "tall"}
	return c
}

// What was out is out again, in its order, in a new panel on the same
// settings: floating and docked.
func TestThePanelComesBackWithItsDrawers(t *testing.T) {
	for _, dock := range []string{"", config.DockRight, config.DockTop} {
		t.Run("docked to "+dock, func(t *testing.T) {
			s := store(t)
			first, await := keptPanel(t, dock, s)
			gui.ShiftTapSection(first, "net")
			await("one", func() bool { return len(gui.OpenDrawers(first)) == 1 })
			gui.ShiftTapSection(first, "cooler")
			await("two", func() bool { return len(gui.OpenDrawers(first)) == 2 })
			before := gui.OpenDrawers(first)
			require.Equal(t, []string{"net/quotas", "cooler/cpu"}, before)

			second, await := keptPanel(t, dock, s)
			require.Empty(t, gui.OpenDrawers(second))
			gui.RestoreLayout(second, showing(s))
			await("the drawers", func() bool { return !gui.Restoring(second) })
			assert.Equal(t, before, gui.OpenDrawers(second))
		})
	}
}

// Each change is saved as it is made, closing included: a panel that is
// killed has nothing left to save.
func TestWhatIsOutIsSavedAtEachChange(t *testing.T) {
	s := store(t)
	p, await := keptPanel(t, "", s)
	gui.Tap(p, "cooler", "", -1)
	await("open", func() bool { return gui.DrawerOpen(p) })
	assert.Equal(t, []config.OpenDetail{{Section: "cooler", Detail: "cpu"}}, s.Config().OpenDetails)

	gui.ToggleFill(p)
	await("filled", func() bool { return s.Config().Filled })
	tucked(t, p, await)
	assert.True(t, s.Config().Tucked)
	gui.Untuck(p)
	await("back", func() bool { return !gui.Tucked(p) })
	assert.False(t, s.Config().Tucked)

	gui.Tap(p, "cooler", "", -1)
	await("closed", func() bool { return !gui.DrawerOpen(p) })
	assert.Empty(t, s.Config().OpenDetails)
	assert.False(t, s.Config().Filled, "a closed row is not filled")
}

// Fill and the tuck come back with the drawers.
func TestFillAndTheTuckComeBack(t *testing.T) {
	s := store(t)
	c := showing(s)
	c.OpenDetails = []config.OpenDetail{{Section: "cooler", Detail: "cpu"}}
	c.Filled, c.Tucked = true, true
	p, await := keptPanel(t, "", s)
	gui.RestoreLayout(p, c)
	await("filled and tucked", func() bool { return gui.Filled(p) && gui.Tucked(p) })
	assert.Equal(t, []string{"cooler/cpu"}, gui.OpenDrawers(p))
}

// A docked panel neither fills by hand nor tucks, and keeps what the floating
// one had.
func TestADockedPanelKeepsHowTheFloatingOneWas(t *testing.T) {
	s := store(t)
	c := s.Config()
	c.Filled, c.Tucked = true, true
	require.NoError(t, s.SetConfig(c))
	p, await := keptPanel(t, config.DockRight, s)
	gui.Tap(p, "cooler", "", -1)
	await("open", func() bool { return len(s.Config().OpenDetails) == 1 })
	assert.True(t, s.Config().Filled)
	assert.True(t, s.Config().Tucked)
}

// A detail that is not offered any more, and one whose section is hidden, are
// left out, and the rest come back.
func TestADetailThatIsGoneIsLeftOut(t *testing.T) {
	s := store(t)
	p, await := keptPanel(t, "", s)
	c := showing(s)
	c.Sections = []string{"cooler", "tall"}
	c.OpenDetails = []config.OpenDetail{
		{Section: "cooler", Detail: "gone"}, {Section: "nothing", Detail: "x"},
		{Section: "net", Detail: "quotas"}, {Section: "cooler", Detail: "gpu"},
	}
	gui.RestoreLayout(p, c)
	await("the end", func() bool { return !gui.Restoring(p) })
	assert.Equal(t, []string{"cooler/gpu"}, gui.OpenDrawers(p))
}

// A click while the drawers are being put back is the person's, and nothing
// more is put back after it.
func TestAClickEndsThePuttingBack(t *testing.T) {
	s := store(t)
	p, await := keptPanel(t, "", s)
	c := showing(s)
	c.OpenDetails = []config.OpenDetail{{Section: "net", Detail: "quotas"}}
	gui.RestoreLayout(p, c)
	gui.Tap(p, "cooler", "", -1)
	await("the person's", func() bool { return gui.DrawerOpen(p) })
	polling(coolerDetails(), "cpu") // time enough for another to open
	await("draws", func() bool { return true })
	assert.Equal(t, []string{"cooler/cpu"}, gui.OpenDrawers(p))
}

// The place the compositor reports as the window closes arrives once its loop
// has ended, and is saved.
func TestAPlaceReportedAsTheWindowClosesIsSaved(t *testing.T) {
	s := store(t)
	p, _ := keptPanel(t, "", s)
	gui.EndDraws(p)
	gui.Moved(p, s, 1200, 800, int(gui.CardsWidth(p)+0.5))
	assert.Equal(t, [2]int{1200, 800}, placed(s))
}
