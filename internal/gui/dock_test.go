package gui_test

import (
	"fmt"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"github.com/stretchr/testify/assert"
	"github.com/ushineko/fynedesygn/glance"

	"github.com/ushineko/hayami/internal/config"
	"github.com/ushineko/hayami/internal/gui"
	"github.com/ushineko/hayami/internal/view"
)

// Spec 121 R7. Docked, the drawers go along the edge, below the cards at a
// side and beside them at the top and bottom, whatever the drawer side says,
// and the setting is left for when the panel floats.
func TestADockedPanelsDrawersGoAlongItsEdge(t *testing.T) {
	for dock, want := range map[string]glance.Side{
		"": glance.Left, config.DockLeft: glance.Below, config.DockRight: glance.Below,
		config.DockTop: glance.Right, config.DockBottom: glance.Right,
	} {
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
			// Where the window docks itself it names its own screen, and a
			// test's window is on none.
			if s.namesAScreen && !glance.CanDock() {
				want = "DP-2"
			}
			assert.Equal(t, []string{want}, screens, "once, and on the screen it was on")
		})
	}
}

// Spec 121 R19. Every edge the settings offer is one the window can dock to.
func TestEveryDockIsAnEdgeOfTheScreen(t *testing.T) {
	seen := map[glance.Edge]string{}
	for _, dock := range config.Docks() {
		edge, ok := gui.EdgeOf(dock)
		assert.Equal(t, dock != config.DockOff, ok, dock)
		if ok {
			assert.Empty(t, seen[edge], "%s is an edge of its own", dock)
			seen[edge] = dock
		}
	}
}

// The preferences window comes back where the change was made, and the rest
// of the command line is kept.
func TestThePanelStartsAgainWithThePreferencesOpen(t *testing.T) {
	assert.Equal(t, []string{"hayami", "--settings", "x.yaml", "--preferences=window"},
		gui.AgainArgs([]string{"hayami", "--preferences=about", "--settings", "x.yaml", "--preferences"}))
}

// Spec 121 R7, R9. Down a side the drawers fill the strip to its end, share
// it as another opens, and never offer Fill; closed, the window is the cards.
func TestADockedPanelsDrawersFillItsStrip(t *testing.T) {
	gui.SettleRoomAtOnce(t)
	d := &compositor{below: 1200, answers: true}
	p, await := dockedPanel(t, config.DockRight, d, coolerDetails())
	closed := gui.WindowHeight(p)
	gui.MeasureDock(p)
	await("the strip", func() bool { return gui.Strip(p) > 0 })
	assert.InDelta(t, closed+1200, gui.Strip(p), 1)
	// The room is what it was before the drawers: asked again, this
	// compositor would say it wrong.
	d.mu.Lock()
	d.answers = false
	d.mu.Unlock()

	gui.ShiftTapSection(p, "cooler")
	await("a drawer", func() bool { return len(gui.OpenDrawers(p)) == 1 })
	assert.InDelta(t, gui.Strip(p), gui.WindowHeight(p), 1)
	alone := gui.DrawerHeights(p)[0]

	gui.ShiftTapSection(p, "cooler")
	await("a second", func() bool { return len(gui.OpenDrawers(p)) == 2 })
	assert.InDelta(t, gui.Strip(p), gui.WindowHeight(p), 1)
	heights := gui.DrawerHeights(p)
	assert.InDelta(t, heights[0], heights[1], 1)
	assert.Less(t, heights[0], alone)
	assert.False(t, gui.FillOffered(p))

	gui.Tap(p, "cooler", "", -1)
	await("all closed", func() bool { return len(gui.OpenDrawers(p)) == 0 })
	assert.InDelta(t, closed, gui.WindowHeight(p), 1)
}

// Spec 121 R6, R9. Along the top or bottom the panel is the floating one with
// its drawers filled: the cards as they were, the drawers beside them to the
// end of the edge, and no taller for them.
func TestADockedRowFillsItsEdge(t *testing.T) {
	gui.SettleRoomAtOnce(t)
	d := &compositor{right: 1200, answers: true}
	p, await := dockedPanel(t, config.DockTop, d, coolerDetails())
	closed := gui.PanelSize(p)
	gui.MeasureDock(p)
	await("the strip", func() bool { return gui.Strip(p) > 0 })
	assert.Equal(t, closed, gui.PanelSize(p), "the strip alone changed the panel")
	// Asked again with a drawer out, this compositor would say it wrong.
	d.mu.Lock()
	d.answers = false
	d.mu.Unlock()

	for n := 1; n <= 2; n++ {
		gui.ShiftTapSection(p, "cooler")
		await("a drawer", func() bool { return len(gui.OpenDrawers(p)) == n })
		assert.InDelta(t, gui.Strip(p), gui.PanelSize(p).Width, 1)
		assert.InDelta(t, closed.Height, gui.PanelSize(p).Height, 1)
	}
	assert.False(t, gui.FillOffered(p))
}

// Spec 129 R5. A drawer that opens while the compositor is answering makes the
// window longer than the one the answer is about: the two added up to a strip
// longer than the screen, and the panel ran off it.
func TestAWindowThatGrowsWhileItIsMeasuredIsMeasuredAgain(t *testing.T) {
	const screen = 1600
	gui.SettleRoomIn(t, 100*time.Millisecond)
	late := make(chan struct{})
	d := &compositor{answers: true, late: late}
	p, await := dockedPanel(t, config.DockTop, d, coolerDetails())
	longest := float32(0)
	watch := func() {
		longest = max(longest, gui.Strip(p))
		d.mu.Lock()
		d.right = screen - gui.PanelSize(p).Width
		d.mu.Unlock()
	}
	watch()
	gui.MeasureDock(p)
	await("the question", func() bool { watch(); rooms, _ := d.asked(); return rooms == 1 })

	gui.ShiftTapSection(p, "cooler")
	await("a drawer", func() bool { watch(); return len(gui.OpenDrawers(p)) == 1 })
	close(late)
	await("the strip", func() bool { watch(); return gui.Strip(p) > 0 })
	settled := time.Now().Add(500 * time.Millisecond)
	await("it to settle", func() bool { watch(); return time.Now().After(settled) })

	assert.InDelta(t, screen, longest, 2, "the longest strip taken up")
	assert.InDelta(t, screen, gui.Strip(p), 2)
	assert.InDelta(t, screen, gui.PanelSize(p).Width, 2)
}

// A reading that arrives once the window's loop has ended is dropped: drawn,
// it resized a window GLFW had already let go of, and the panel crashed
// before it had saved its settings or started itself again.
func TestNothingIsDrawnOnceTheWindowHasGone(t *testing.T) {
	p := gui.New(test.NewTempApp(t), gui.Options{Title: "hayami"})
	drawn := 0
	gui.Do(p, func() { drawn++ })
	assert.Equal(t, 1, drawn)
	gui.EndDraws(p)
	gui.Do(p, func() { drawn++ })
	assert.Equal(t, 1, drawn, "drawn after the end")
}

// Spec 129 R3. The panel stops drawing before its loop is told to end, by
// Quit or by the window's close: what arrived between the two was drawn on the
// caller's goroutine, two at once.
func TestNothingIsDrawnOnceThePanelBeginsToQuit(t *testing.T) {
	for name, end := range map[string]func(*gui.Panel){"quit": gui.Quit, "the window closed": gui.CloseWindow} {
		p := gui.New(test.NewTempApp(t), gui.Options{Title: "hayami"})
		drawn := 0
		gui.Do(p, func() { drawn++ })
		end(p)
		gui.Do(p, func() { drawn++ })
		assert.Equal(t, 1, drawn, name)
	}
}

// A breakdown that changes as it is read, the peers, keeps its part of the
// strip: sized to its content, every drawer moved at each reading. One that is
// read whole is as tall as its content.
func TestAReadingDoesNotShareTheStripAgain(t *testing.T) {
	gui.SettleRoomAtOnce(t)
	peers := func(n int, whole bool) view.Detail {
		part := view.Detail{Section: "net", ID: view.DetailPeers, Title: "eth0"}
		for i := range n {
			part.Lines = append(part.Lines, view.PeerLine(fmt.Sprintf("peer %d", i), 0, 1024, 512))
		}
		return view.Detail{Section: "net", ID: view.DetailPeers, Title: "Peers", Parts: []view.Detail{part}, Whole: whole}
	}
	net := newDetailSource("net", view.Section{Title: "Net", Opens: view.DetailPeers,
		Rows: []view.Row{{ID: "eth0", Label: "eth0", Value: "1"}}},
		map[string]view.Detail{view.DetailPeers: peers(3, false)})
	d := &compositor{below: 1200, answers: true}
	p, await := dockedPanel(t, config.DockRight, d, coolerDetails(), net)
	gui.MeasureDock(p)
	await("the strip", func() bool { return gui.Strip(p) > 0 })
	d.mu.Lock()
	d.answers = false
	d.mu.Unlock()

	gui.ShiftTapSection(p, "cooler")
	await("the list", func() bool { return len(gui.OpenDrawers(p)) == 1 })
	gui.ShiftTapSection(p, "net")
	await("the peers", func() bool { return len(gui.OpenDrawers(p)) == 2 })
	read := func() {
		was, _ := net.count(view.DetailPeers)
		await("readings", func() bool { n, _ := net.count(view.DetailPeers); return n > was+2 })
		// The third reading is taken once the second's draw is queued, and
		// this draws it.
		await("their draws", func() bool { return true })
	}
	read()
	before := gui.DrawerHeights(p)
	assert.InDelta(t, before[0], before[1], 40, "not an equal part")
	for _, n := range []int{9, 1, 6} {
		net.set(view.DetailPeers, peers(n, false))
		read()
		assert.Equal(t, before, gui.DrawerHeights(p), "with %d peers", n)
	}

	net.set(view.DetailPeers, peers(2, true))
	read()
	after := gui.DrawerHeights(p)
	assert.Less(t, after[1], before[1], "read whole, it took more than it needs")
	assert.Greater(t, after[0], before[0], "the list did not take the rest")
}
