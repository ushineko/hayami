package gui_test

import (
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/assert"
	"github.com/ushineko/fynedesygn/glance"

	"github.com/ushineko/hayami/internal/config"
	"github.com/ushineko/hayami/internal/gui"
)

// Spec 121 R7. Docked, the drawers go below the cards whatever the drawer
// side says, and the setting is left for when the panel floats.
func TestADockedPanelsDrawersGoBelowWhateverTheSideSays(t *testing.T) {
	for dock, want := range map[string]glance.Side{"": glance.Left, config.DockRight: glance.Below} {
		p := gui.New(test.NewTempApp(t), gui.Options{Title: "hayami", Dock: dock})
		c := config.Default()
		c.DrawerSide = config.DrawerLeft
		p.Apply(c)
		side, _ := gui.DrawerSide(p)
		assert.Equal(t, want, side, "docked to %q", dock)
	}
}

// Spec 121 R4, R11. A change to Dock starts the panel again on the screen it
// is on, a change to the gap does while docked, and nothing else does.
func TestAChangeToDockStartsThePanelAgain(t *testing.T) {
	type step struct {
		name         string
		dock         string
		from, to     func(*config.Config)
		restarts     bool
		namesAScreen bool
	}
	none := func(*config.Config) {}
	right := func(c *config.Config) { c.Dock = config.DockRight }
	for _, s := range []step{
		{name: "docked", from: none, to: right, restarts: true, namesAScreen: true},
		{name: "undocked", dock: config.DockRight, from: right, to: none, restarts: true},
		{name: "the other edge", dock: config.DockRight, from: right,
			to: func(c *config.Config) { c.Dock = config.DockLeft }, restarts: true},
		{name: "a gap while docked", dock: config.DockRight, from: right,
			to: func(c *config.Config) { right(c); c.DockGap = 8 }, restarts: true},
		{name: "a gap while floating", from: none, to: func(c *config.Config) { c.DockGap = 8 }},
		{name: "the opacity", from: none, to: func(c *config.Config) { c.Opacity = 70 }},
	} {
		t.Run(s.name, func(t *testing.T) {
			p := gui.New(test.NewTempApp(t), gui.Options{Title: "hayami", Dock: s.dock, Desk: &compositor{}})
			drain := gui.QueueDraws(p)
			made, changed := config.Default(), config.Default()
			s.from(&made)
			s.to(&changed)
			var screens []string
			gui.OnRestart(p, made, func(screen string) { screens = append(screens, screen) })

			p.Apply(made)
			p.Apply(changed)
			p.Apply(changed)
			if !s.restarts {
				drain()
				assert.Empty(t, screens)
				return
			}
			assert.Eventually(t, func() bool { drain(); return len(screens) > 0 }, 5*time.Second, 5*time.Millisecond)
			want := ""
			if s.namesAScreen {
				want = "DP-2"
			}
			assert.Equal(t, []string{want}, screens, "once, and on the screen it was on")
		})
	}
}

// The preferences window comes back where the change was made, and the rest
// of the command line is kept.
func TestThePanelStartsAgainWithThePreferencesOpen(t *testing.T) {
	assert.Equal(t, []string{"hayami", "--settings", "x.yaml", "--preferences=window"},
		gui.AgainArgs([]string{"hayami", "--preferences=about", "--settings", "x.yaml", "--preferences"}))
}
