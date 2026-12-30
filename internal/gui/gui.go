/*
Package gui is the desktop panel: a glance window from fynedesygn, drawing the
same sections the terminal does.

The window arranges; it does not decide what a section says. Everything here
turns a view.Section into cards and rows, and nothing here reads a sensor.
*/
package gui

import (
	"context"
	"fmt"
	"image/color"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	fynetheme "fyne.io/fyne/v2/theme"

	fd "github.com/ushineko/fynedesygn"
	"github.com/ushineko/fynedesygn/glance"
	fdtheme "github.com/ushineko/fynedesygn/theme"
	"github.com/ushineko/fynedesygn/widgets"

	"github.com/ushineko/hayami/internal/config"
	"github.com/ushineko/hayami/internal/core"
	"github.com/ushineko/hayami/internal/desktop"
	"github.com/ushineko/hayami/internal/panel"
	"github.com/ushineko/hayami/internal/readings"
	"github.com/ushineko/hayami/internal/view"
)

// AppID is the window's identity. The same string is the Wayland app_id Fyne
// derives from it, the desktop file's basename, and what a KWin rule matches
// on, so all three stay in step.
const AppID = "io.ushineko.hayami"

// Options are what the window needs to start.
type Options struct {
	// Sources are the sections, in the order to draw them.
	Sources []panel.Source

	// Title names the window for the taskbar and for a compositor rule.
	Title string

	// Menu builds the panel's context menu. Nil means no menu, which for a
	// glance window means no interface at all.
	Menu func() *fyne.Menu

	// Version is what the preferences window shows in its title.
	Version string

	// Store is the settings, shared with the preferences window. Nil means a
	// panel with nothing to follow, which is what a test has.
	Store *config.Store

	// Preferences opens the preferences window at start as well as the panel,
	// on the page it names. Empty means the window is not opened.
	Preferences string

	// Dock is the edge the window is docked to, one of config.Docks (spec
	// 121). Empty is a panel that floats.
	Dock string

	// Desk is the compositor the detail drawer asks for what a window cannot
	// do itself (spec 060). Nil asks nothing, which is what a test has;
	// Start gives the panel the real one.
	Desk Desk

	// Sections are the sections to build the cards from, by key, where they
	// are already known: a live first reading, or what the cache restored.
	// A key with no entry falls back to asking its source, which is what a
	// test that builds a panel by hand does.
	Sections map[string]view.Section
}

// Panel is the window and the cards in it.
type Panel struct {
	win   *glance.Window
	cards map[string]*card
	opts  Options

	// app is kept so the card opacity can be re-applied when the setting
	// changes: it is a property of the theme, and the theme belongs to the
	// app rather than to the window.
	app fyne.App

	// cache is what each section last read, written out on a timer so the
	// next run opens showing it rather than a blank (spec 013).
	cacheMu sync.Mutex
	cache   readings.Cache

	// live is the sources that have answered this run. Until one has, its
	// card shows what the cache remembered.
	live map[string]bool

	// row is whether the window draws the row arrangement (spec 049): one line
	// per reading, so a row's detail lines are left out, as the terminal
	// leaves them out.
	row bool

	// shown is the sections the settings show (spec 052). Every section has a
	// card and a source; a section not shown is not polled, and wake starts
	// its poll at once when it is shown, rather than at its next interval.
	shownMu sync.Mutex
	shown   map[string]bool
	wake    map[string]chan struct{}

	// drawers are the details beside the cards (spec 060, 088), every one
	// made, the first first, and kit what they share; see drawer.go.
	// drawerOut is whether any is out, for the position watcher, which runs
	// on another goroutine (moved).
	drawers   []*drawer
	kit       drawerKit
	drawerOut atomic.Bool

	// tucked is whether the panel is tucked into its square (spec 091),
	// for the polls and the position watcher, which run on other
	// goroutines.
	tucked atomic.Bool

	// docking is what of the settings the window was made with, and restart
	// starts the panel again when they ask for another, on the screen named
	// (spec 121). Nil where nothing can: a test's panel.
	docking docking
	restart func(screen string)

	// stripGen numbers the measurings of the docked strip; the last one
	// counts (measureDock).
	stripGen atomic.Int64

	// do hands a poll's result to the UI thread. It is fyne.Do; a test with
	// more than one poller replaces it, because the test driver runs fyne.Do
	// on the caller's goroutine and two pollers would then draw at once.
	do func(func())

	// ended is set as the panel begins to quit. See endDraws.
	ended atomic.Bool

	// restoring is set while the drawers of the last run are being put back
	// (restoreLayout). The UI thread's.
	restoring bool
}

/*
endDraws drops what is drawn from now on. Once its loop has ended Fyne runs
what it is given at once, on the caller's goroutine, with GLFW already shut
down: a reading that arrived while the panel was putting its settings away
resized a window that was gone, and the panic lost the settings and the
restart a change to Dock asks for.

It is called before the loop is told to end, not once it has: two readings
that arrived in between were drawn at once, each on its own goroutine, and
that ended the process too (spec 129).
*/
func (p *Panel) endDraws() {
	p.ended.Store(true)
}

// quit ends the panel: every way out of the program but the window's own
// close, which calls endDraws itself.
func (p *Panel) quit() {
	p.endDraws()
	p.app.Quit()
}

// draw is fyne.Do until the panel begins to quit, and nothing after. It looks
// again as it draws: the panel may have quit since it was asked.
func (p *Panel) draw(f func()) {
	if p.ended.Load() {
		return
	}
	fyne.Do(func() {
		if !p.ended.Load() {
			f()
		}
	})
}

// card is one section's card and the pieces in it, kept so a poll repaints
// rather than rebuilding. A glance window is redrawn several times a minute
// and rebuilding at that rate would fight the no-reflow rule.
type card struct {
	card   *glance.Card
	meters []*glance.Meter

	// run holds the section's scrolling run (spec 105): its rows, held to the
	// section's ScrollLines. Every card has one, under its rows and above
	// its plot, hidden while it is empty, because the library takes a card's
	// pieces when it is built and a run can start at any poll.
	run *glance.Scroller

	// spark is the section's trend, for a section that has one. Nil for the
	// rest, which is most of them. traces are the names it has declared, so
	// a later draw recolours a trace rather than declaring it again, which
	// would drop its history and stop its drift (spec 064).
	spark  *glance.Sparkline
	traces map[string]bool

	// grid is the section's cells, for a section whose readings are blocks
	// rather than lines. Nil for the rest, which is every section but the
	// peripherals.
	grid  *glance.CellGrid
	cells []*glance.Cell

	// pinned marks the rows built with their label column held at the name
	// column's width (spec 031), by row ID: the pin travels with the row
	// (spec 044), wherever a row arriving above it puts it.
	pinned map[string]bool

	// nameColumn is the width a pinned label column is held at, for a row
	// built after the card.
	nameColumn float32

	// lines are the rows the section last gave, by ID and before detail lines
	// are flattened in, so a change of arrangement can redraw them.
	lines []view.Row

	// opens is the detail a click anywhere on the card asks for (spec 062).
	// Empty is none.
	opens string
}

// remember keeps what a click on the section's card opens.
func (c *card) remember(sec view.Section) { c.opens = sec.Opens }

// SparkCapacity is how many samples the window's plot holds.
//
// The same as the pane's, because they are drawing the same series: a trend
// that covered a different span in each shell would be two different readings
// with one name. The cooler and the bandwidth trails both keep sixty, so one
// constant covers both; a test holds them equal, and were they ever to differ
// the larger would keep the longer trail whole.
const SparkCapacity = max(panel.CoolerTrail, core.BandwidthTrail)

/*
CellSlack is how many spare cells a card of cells is built with.

The library takes objects at build time and a card rebuilt on a poll would
reflow the window several times a minute, so a cell that was not built cannot
be added. For a meter that is livable -- an account appearing is rare. For a
peripheral it is not: a mouse is switched on, a headset comes off its cradle,
a pair of earbuds is taken out of the case, and a window that had to be
restarted to see any of it is a window nobody would keep open.

Four, which is what the archetype has slots for and more than this machine has
ever had at once. They cost nothing while they are hidden.
*/
const CellSlack = 4

/*
A card's rows follow what is read (spec 044).

A card is built from what the first poll or the cache had, and a row arrives
whenever a source has something new to say: a reason when the cooler stops
answering, a second graphics card, a probe a provider reports. Each row has an
ID (rowIDs), and a poll's rows are matched to the card's by it: a row the card
has is set in place, a new one is inserted at its position among the rows --
always above the plot, which the library guarantees -- and one that has gone is
removed. A value changing is never one of these, so it never moves anything;
a row arriving or leaving is a change of shape, and the panel is re-measured
after it, as after a card being shown.

This replaced four spare rows built hidden with every card (RowSlack), which
pinned labels by position and put a fifth row under the plot.
*/

// MeterLabelWidth pins a card's meter labels to one column, so several meters
// stacked in a card line their captions up and two windows of the same quota
// can be compared at a glance.
//
// Sized to the widest label a usage card draws, "CC work E spend", which
// measures 93.7 at the theme's 12-point text; the column keeps the 8 of air
// the label before the provider shorthand had. The shorthand and its space
// are 18 of the 102 (spec 024). A label wider than this is not cut, it pushes
// its own caption right and out of line with the others.
const MeterLabelWidth float32 = 102

// New builds the window with a card per source. Cards are not drawn until
// their source answers, so the window does not flash empty on the way up.
//
// **Poll the sources before calling this.** A card is built with the rows and
// meters its section has at that moment, and the library takes objects at
// build time: a card built from an empty section stays empty. Start does the
// first poll for this reason, and the window is the real size on its first
// frame rather than growing into it.
func New(a fyne.App, o Options) *Panel {
	if o.Title == "" {
		o.Title = "hayami"
	}
	p := &Panel{
		win: glance.NewWindow(a, glance.Options{
			Title: o.Title,
			OnTop: true,
			Menu:  o.Menu,

			// The one of the three the toolkit can grant. GLFW gives the
			// window a framebuffer with an alpha channel and the design
			// system makes the window's own background transparent, so the
			// desktop shows through the space between cards. The titlebar is
			// KWin's to remove and nothing here can ask for it.
			Translucent: true,

			// Where the panel sits and how big it is are the user's business.
			// A fixed-size window tells the window manager it will not take a
			// resize, so a frameless panel's own Resize menu item is greyed
			// out and there is no way at all to ask for a wider one.
			//
			// It cannot be made *narrower* than its content — Fyne clamps to
			// the minimum size — which is why spec 011 had to narrow the
			// content rather than rely on this. The two are complementary:
			// that one was about the panel being the wrong size, this one is
			// about who gets to change it.
			//
			// Docked, the compositor keeps it in its corner and nobody can
			// resize it, so a width it is given is never the person's.
			Resizable: o.Dock == "",

			// No floor: the window is as wide as its widest card and not a
			// pixel more. The design system's default floor is 260, which is
			// a guard against a panel of one short reading looking like a
			// chip; these cards measure 94, 180, 216 and 218, so the floor
			// was buying nothing and costing forty-two pixels of empty panel
			// down the right-hand side. A panel the user can resize does not
			// need protecting from being narrow, either.
			MinWidth: glance.NoMinWidth,
		}),
		cards: map[string]*card{},
		cache: readings.Cache{},
		shown: map[string]bool{},
		wake:  map[string]chan struct{}{},
		opts:  o,
		app:   a,
	}
	p.do = p.draw
	p.win.Window().SetOnClosed(p.endDraws)

	for _, s := range o.Sources {
		p.wake[s.Key()] = make(chan struct{}, 1)
		p.shown[s.Key()] = true
	}
	nameColumn := nameColumnWidth(a, o)
	for _, s := range o.Sources {
		// The section the card is built from decides its shape for the life
		// of the program, because the library takes its objects now. Where
		// Start restored one from the cache, that is the shape to build.
		sec, ok := o.Sections[s.Key()]
		if !ok {
			sec = s.Section()
		}
		c := glance.NewCard(sec.Title)
		c.SetIcon(sectionIcon(sec.Icon))
		// A section that is its heading -- the clock -- has the heading's
		// other end too, and nothing under it: no scroller, no grid, so the
		// card has nothing but its heading and keeps it in Lines (spec 106).
		bare := sec.HeadingOnly()
		if bare {
			c.SetTitleEnd(sec.TitleEnd, sectionIcon(sec.TitleEndIcon))
			// The sub-heading's size: the reading is the heading, and at the
			// title's size a clock was small for what it is (spec 108).
			c.SetTitleSize(fynetheme.SizeNameSubHeadingText)
		}
		holder := &card{card: c, pinned: map[string]bool{}, nameColumn: nameColumn}
		// The rows the section has now; a row that arrives later is inserted
		// among them by its ID, above the plot (spec 044).
		holder.lines = rowIDs(sec.Lines())
		holder.remember(sec)
		if !bare {
			holder.run = glance.NewScroller(max(1, sec.ScrollLines))
		}
		for _, r := range flatten(holder.lines, true) {
			if r.Scrolls && holder.run != nil {
				holder.run.AddRow(holder.newRow(r))
				continue
			}
			c.AddRow(holder.newRow(r))
		}
		if holder.run != nil {
			if len(holder.run.Rows()) == 0 {
				holder.run.Object().Hide()
			}
			c.Add(holder.run)
		}
		for _, m := range sec.Meters {
			// The window arranges in one column, not the pane's three: the
			// design system's meter pins its label to a width of its own and
			// the card is narrow. Name() is the three parts as one string.
			meter := glance.NewMeter(m.Name(), MeterLabelWidth)
			holder.meters = append(holder.meters, meter)
			c.Add(meter)
		}

		// Every card gets a grid, whether or not it has cells yet. Cells and
		// rows are separate for the reason the view keeps them separate: they
		// are laid out differently, and nothing so far has both.
		//
		// **Whether or not**, because the alternative was a card that could
		// never hold one. The library takes objects at build time, this runs
		// once before the window exists, and a first poll that found nothing
		// therefore left the peripherals card empty for the life of the
		// program -- no grid, and no CellSlack either, because the slack pads
		// a grid that was created. A wireless mouse that has been still
		// answers nothing about one poll in fourteen, so restarting the panel
		// at the wrong moment was enough to do it.
		//
		// An empty grid costs nothing: the library's layout reports a zero
		// size while no cell is shown, so a card of rows is unchanged.
		if !bare {
			holder.grid = glance.NewCellGrid()
		}
		for i := range len(sec.Cells) + CellSlack {
			if bare {
				break
			}
			blank := view.NoQuantity()
			if i < len(sec.Cells) {
				blank = sec.Cells[i].Value
			}
			cell := glance.NewCell("", blank)
			cell.SetShown(i < len(sec.Cells))
			holder.cells = append(holder.cells, cell)
			holder.grid.Add(cell)
		}
		if holder.grid != nil {
			c.Add(holder.grid)
		}

		// A section with a trend to plot gets one. The pane has drawn these
		// since spec 006 and the window never has, which is a parity gap the
		// parity test could not see: it compares which sections each shell
		// draws, not what they draw in them.
		//
		// One plot however many series: the design system's sparkline holds
		// several and by default scales each to its own range, which is what makes the
		// coolant and the processor readable on one line.
		//
		// A section under ScaleShared -- bandwidth -- draws every series
		// against one range, zero to the window's peak, so a quiet interface
		// is the flatter line (spec 021).
		//
		// It drifts over the section's own interval (spec 064): it moves
		// between polls at a constant speed rather than jumping a step when
		// one lands.
		if len(sec.Trails) > 0 {
			holder.spark = glance.NewSparkline(SparkCapacity)
			holder.traces = map[string]bool{}
			if sec.TrailScale == view.ScaleShared {
				holder.spark.SetScale(glance.ScaleShared)
			}
			holder.spark.SetDrift(s.Interval())
			c.AddObject(holder.spark)
		}

		p.cards[s.Key()] = holder
		p.win.Panel().Add(c)
	}
	p.buildDrawer(a, o)
	return p
}

// Window is the glance window, for a caller that wants the menu or the icon.
func (p *Panel) Window() *glance.Window { return p.win }

/*
Apply brings the window into line with a changed configuration.

Hiding and showing a section is live: a card is drawn when the user allows it
*and* its source has something to say, and this is the first of those. A
section the settings hide is not polled (spec 052), so a cooler section
switched off stops asking the cooler every five seconds for nobody.

**Reordering is live too** (spec 052). Every section has a card, shown or not,
so a section moved or newly shown is a card put in its place
(glance.Panel.SetOrder) rather than one built: nothing is rebuilt, and the
window resizes once. A section newly shown is woken so it polls at once.
*/
func (p *Panel) Apply(c config.Config) {
	p.applyTheme(c)
	arr := arrangement(c)
	// Row is one line per reading in both shells (spec 049): the detail lines
	// a stacked card draws under a reading go, and come back on leaving it.
	// The rows change first, so the arrangement's one resize covers both.
	if row := arr == glance.Lines; row != p.row {
		p.row = row
		for _, card := range p.cards {
			p.rebuild(card, flatten(card.lines, !row))
		}
	}
	oneLine := p.setOneLine(config.Peripherals.Get(c).OneLine)
	p.win.Panel().SetArrangement(arr)
	if oneLine {
		// The arrangement resizes only when it changed, and a fixed-size
		// window grows on its own but shrinks only when asked (quirk 34).
		p.win.Panel().Resize()
	}
	p.win.SetHideForFullscreen(c.HidesForFullscreen())
	p.applyDrawer(c)
	p.followDock(c)

	// And repaint in it. A card restyles its title and its rows; a meter and
	// a sparkline go in as plain canvas objects and have to be told, and
	// without this a panel given a size of its own drew its meters' labels in
	// the size the application had when they were built.
	p.restyle()
	p.setShown(c.Sections)
	for key, card := range p.cards {
		card.card.SetAllowed(c.Shows(key))
	}
	p.order(c.Sections)
	for _, s := range p.opts.Sources {
		panel.ApplySettings(s, c)
		if u, ok := s.(*panel.Usage); ok {
			p.rereadDrawers(u)
			select {
			case p.wake[u.Key()] <- struct{}{}:
			default:
			}
		}
	}
}

/*
setOneLine puts every device on the peripherals card on one line, or as many
as fit (spec 071), and reports whether that changed anything.

The window's alone: a pane cannot grow wider, and already puts every cell on
one line when it is wide enough. In row the library's Lines wins, so the
setting waits there for the window to leave it.
*/
func (p *Panel) setOneLine(on bool) bool {
	c, ok := p.cards[view.PeripheralsInfo.Key]
	if !ok || c.grid == nil || c.grid.OneLine() == on {
		return false
	}
	c.grid.SetOneLine(on)
	return true
}

// Draw brings a section's card up to date. It is called on the UI thread.
//
// A card whose row count changed is rebuilt; otherwise the rows are set in
// place. The count changes when the user edits the watched interfaces, which
// is a real event, and not when a number does.
func (p *Panel) Draw(key string, sec view.Section, drawn bool) {
	c, ok := p.cards[key]
	if !ok {
		return
	}

	// A source that has not answered yet this run shows what the panel last
	// knew instead of nothing, until it does. Not for a source that *has*
	// answered: then an empty poll means the section has gone, and a reading
	// kept indefinitely would be the panel insisting on hardware that is no
	// longer there. Fifteen seconds of blank while a mouse wakes is the
	// whole of what this is for (spec 013).
	if drawn && !sec.Restored {
		// A live reading, and only a live one. A restored section arrives
		// here with drawn set as well -- it is a section to draw -- and
		// counting it as having been heard would stop the cache standing in
		// on the *next* empty poll, which is a second or two later and hid
		// the card again.
		p.heard(key)
	} else if !drawn {
		if restored, err := p.lastKnown(key); err == nil {
			// The readings come from the cache; the reasons stay this poll's.
			// A reason is a statement about now, and the cache has none of its
			// own -- but "the coolant is the last one heard" and "the cooler
			// would not answer" are both true at once and the card should say
			// both.
			reasons := sec.Reasons
			sec, drawn = restored, true
			sec.Reasons = reasons
		}
	}

	// A section with nothing to show but a reason for having nothing is still
	// a section: an absent card and absent hardware are indistinguishable, and
	// telling them apart is the whole point (issue #54).
	drawn = drawn || len(sec.Reasons) > 0
	c.card.SetAvailable(drawn)
	if !drawn {
		return
	}

	// A source that was answering and has stopped keeps its last values and
	// draws them dim, marker and all. The card does the whole of it; this
	// only has to say which state it is in, and to say it before the rows are
	// set so a row written afterwards is not left bright.
	// Dim either way, but only a source that has *stopped* is unavailable.
	// A restored reading is the last one heard by a panel that has not asked
	// yet, and saying otherwise reports a fault where there is a device that
	// has not woken up.
	if sec.Gone {
		c.card.SetStale(true)
	} else {
		// A stale reading (#172) is dim like a restored one, and only that:
		// it was heard this run, above.
		c.card.SetLastKnown(sec.Restored || sec.Stale)
	}

	// What the section could not fit is a hover away rather than on the card.
	// The panel is read at a glance by somebody who is not hovering, so this
	// is only ever detail -- the peripherals the two cells had no room for.
	c.card.SetTip(sec.Hover())

	// The rows matched by ID: set in place, inserted, or removed (spec 044).
	// The panel is re-measured below in every case.
	c.lines = rowIDs(sec.Lines())
	c.remember(sec)
	if sec.TitleEnd != "" {
		// A heading that is the reading -- the clock's time and date --
		// changes in place (spec 106).
		if c.card.Title() != sec.Title {
			c.card.SetTitle(sec.Title)
		}
		if c.card.TitleEnd() != sec.TitleEnd {
			c.card.SetTitleEnd(sec.TitleEnd, sectionIcon(sec.TitleEndIcon))
		}
	}
	if c.run != nil && sec.ScrollLines > 0 && sec.ScrollLines != c.run.Visible() {
		c.run.SetVisible(sec.ScrollLines)
	}
	p.rebuild(c, flatten(c.lines, !p.row))

	// A cell the card was not built with cannot be added now, for the reason
	// the meters below give: the library takes objects at build time. A
	// peripheral appearing is not rare, though, which is why a card is built
	// with room and the surplus cells are hidden rather than missing -- see
	// drawCells.
	p.drawCells(c, sec.Cells, sec.Dimmed())

	// Meters follow the reading dynamically: toggling a provider group in
	// Preferences or discovering a new account adds meters through Card.Add
	// and hides surplus ones so the window updates live without a restart
	// (spec 126).
	for i, m := range sec.Meters {
		if i >= len(c.meters) {
			meter := glance.NewMeter(m.Name(), MeterLabelWidth)
			c.meters = append(c.meters, meter)
			c.card.Add(meter)
		}
		c.meters[i].Object().Show()
		c.meters[i].SetLabel(m.Name())

		// The figures go in the slots rather than into one caption. A row
		// with a stretch in it is as wide as its widest pair; the same
		// figures concatenated made this window 655 px wide against 268 px
		// for the rest of the panel.
		c.meters[i].Set(m.Fraction, m.Caption, status(m.Status))
		c.meters[i].SetTrailing(m.Reset)
		c.meters[i].SetStats(m.StatsLeft, m.StatsRight)
	}
	for i := len(sec.Meters); i < len(c.meters); i++ {
		c.meters[i].Object().Hide()
	}

	// The plot is given the whole series rather than the newest sample: the
	// section keeps the trails and this is a view of them, so a window that
	// missed a poll or was rebuilt still draws the same shape the pane does.
	//
	// The colours are set on every draw because they follow the reading --
	// the coolant's band, and Dim for a section whose source has stopped
	// answering -- and a section that gains a trail should not have to wait
	// for a restart to plot it. A trace is declared once and recoloured
	// after, and the samples go over in one call, which is what lets the plot
	// tell a new sample (it drifts) from a new history (it is redrawn in
	// place). A trace the section no longer has is emptied.
	if c.spark != nil && len(sec.Trails) > 0 {
		samples := make(map[string][]float64, len(c.traces)+len(sec.Trails))
		for name := range c.traces {
			samples[name] = nil
		}
		for _, t := range sec.Trails {
			colour := p.trailColour(t, sec)
			if c.traces[t.Name] {
				c.spark.SetColour(t.Name, colour)
			} else {
				c.spark.AddSeries(t.Name, colour, view.SparkMinSpan)
				c.traces[t.Name] = true
			}
			samples[t.Name] = t.Samples
		}
		c.spark.SetSamples(samples)
	}

	/*
		Re-measure, because a card can get shorter.

		The design system resizes the window when a card is added or hidden,
		which is the case its own comment is about (quirk 34: a Fyne window
		grows to fit and never shrinks back on its own). It cannot know about
		a card whose *contents* shrank — a detail line that went away, a
		peripheral that was unplugged, a meter's stats row that emptied — and
		those happen on a poll, several times a minute.

		Without this the window keeps its high-water mark and draws panel
		background below the last card. It shows as a band of empty window at
		the bottom that never goes away, because nothing ever lowers the
		requested size again.
	*/
	p.win.Panel().Resize()

	// The drawer is the cards' height, so a card that grew or shrank changes
	// how many lines it has room for.
	p.renderDrawer()
}

/*
drawCells brings a card's cells up to date.

A cell the card was not built with cannot be added: the library takes objects
at build time, and a card rebuilt on a poll would reflow the window several
times a minute. Unlike a meter, though, a section gaining one is an ordinary
event -- a mouse is switched on, a headset comes off its cradle -- so the
surplus is drawn as a hidden cell rather than dropped, and a device that
appears fills one.

A cell the section emitted is never hidden; only the slack beyond what the
section emitted is. The peripherals section emits a cell per device and none
for an empty slot (spec 070), so the card grows and shrinks with the desk.

CellSlack is how many spare there are. A window that has to be restarted to see
a peripheral is a window nobody would keep open.
*/
func (p *Panel) drawCells(c *card, cells []view.Cell, dim bool) {
	for i, cell := range c.cells {
		if i >= len(cells) {
			cell.SetShown(false)
			continue
		}
		cl := cells[i]
		cell.SetName(cl.Label)
		cell.SetNote(cl.Note)
		rd := reading(view.Row{Value: cl.Value, Unit: cl.Unit, Status: cl.Status})
		// The section's dimming reaches its cells. A card dims its own rows
		// when it is told it is stale, and a cell is not one of them: it is
		// a separate object holding its own reading, so a restored section
		// drew a live-looking percentage until this was here.
		rd.Stale = cl.Stale || dim
		cell.Set(rd)
		// A level has a bar under it and a band or a placeholder does not
		// (spec 025). The row is reserved either way, so this never changes
		// the card's height; the bar dims with the reading, in the library.
		if cl.HasBar {
			cell.SetBar(cl.Bar, status(cl.Status))
		} else {
			cell.ClearBar()
		}
		cell.SetShown(true)
	}
}

// flatten turns a row with a detail line into two rows.
//
// The design system's card has no second line under a row: a glance.Row is one
// label and one value. The terminal draws the detail right-aligned under the
// value and the window draws it as its own quiet row, which keeps both shells
// showing the same numbers. A row for it in the library would be better and is
// in this spec's gaps.
//
// A detail line's ID is its row's and its place under it, so a detail whose
// figures change every poll -- an interface's totals -- is the same row.
func flatten(rows []view.Row, details bool) []view.Row {
	out := make([]view.Row, 0, len(rows))
	for _, r := range rows {
		bare := r
		bare.Detail = ""
		if !details {
			// The row arrangement: each line is read alone, as in a pane.
			if bare.Label == "" {
				bare.Label = bare.PaneLabel
			}
			out = append(out, bare)
			continue
		}
		out = append(out, bare)
		for i, d := range r.DetailLines() {
			out = append(out, view.Row{
				ID: fmt.Sprintf("%s/detail:%d", r.ID, i+1), Value: d, Status: view.Info, Scrolls: r.Scrolls,
			})
		}
	}
	return out
}

/*
rowIDs gives every row an ID, keeping the one its builder gave (spec 044).

A row without one is named by what does not change while it is the same row:
its label ("label:Wi-Fi 2"), or for a row with no label, its text -- a reason's
sentence ("text:no interfaces chosen"). A value is never part of it: a rate
that changes every poll would make every poll a new row. Two rows that would
share a name are told apart by their order ("#2"), which is stable for as long
as the section emits them in the same order.
*/
func rowIDs(rows []view.Row) []view.Row {
	out := make([]view.Row, len(rows))
	seen := map[string]int{}
	for i, r := range rows {
		id := r.ID
		switch {
		case id != "":
		case r.Label != "":
			id = "label:" + r.Label
		default:
			id = "text:" + r.Value
		}
		seen[id]++
		if n := seen[id]; n > 1 {
			id = fmt.Sprintf("%s#%d", id, n)
		}
		r.ID = id
		out[i] = r
	}
	return out
}

// newRow builds the card's row for r. A row whose label is a hardware name
// has its label column pinned, so the name arriving -- or being longer than
// "CPU" -- cannot widen the card (spec 031); the pin is the row's own.
func (c *card) newRow(r view.Row) *glance.Row {
	pin := r.LabelWidth > 0
	row := glance.NewRowWidth(r.Label, r.Value, pinWidth(pin, c.nameColumn))
	row.SetID(r.ID)
	c.pinned[r.ID] = pin
	return row
}

/*
rebuild brings a card's rows into line with want, by ID (spec 044).

A row the card has is set in place. A row it does not have is built and
inserted at its position among the rows, which the library puts above the
plot. A row the section no longer has is removed. A row in the wrong place --
two rows that swapped -- is moved. None of this happens because a value
changed, so a value never moves anything; Draw re-measures the panel after.
*/
func (p *Panel) rebuild(c *card, want []view.Row) {
	// The run's rows go to the run and the rest to the card (spec 105); a row
	// moving between them is taken out of one and built in the other.
	var fixed, run []view.Row
	for _, r := range want {
		if r.Scrolls && c.run != nil {
			run = append(run, r)
		} else {
			fixed = append(fixed, r)
		}
	}
	p.rebuildIn(c, c.card, fixed, run)
	if c.run == nil {
		return
	}
	p.rebuildIn(c, c.run, run, fixed)
	if shown := len(run) > 0; shown != c.run.Object().Visible() {
		if shown {
			c.run.Object().Show()
		} else {
			c.run.Object().Hide()
		}
	}
}

// rows is what holds a card's rows: the card itself, or its run.
type rows interface {
	Rows() []*glance.Row
	RowByID(id string) *glance.Row
	RemoveRow(id string) bool
	InsertRow(at int, r *glance.Row) error
}

// rebuildIn brings one holder's rows into line with want, by ID. Rows in
// elsewhere belong to the card's other holder and are left to it.
func (p *Panel) rebuildIn(c *card, in rows, want, elsewhere []view.Row) {
	keep := make(map[string]bool, len(want))
	for _, r := range want {
		keep[r.ID] = true
	}
	moving := make(map[string]bool, len(elsewhere))
	for _, r := range elsewhere {
		moving[r.ID] = true
	}
	for _, row := range slices.Clone(in.Rows()) {
		if !keep[row.ID()] {
			in.RemoveRow(row.ID())
			if !moving[row.ID()] {
				delete(c.pinned, row.ID())
			}
		}
	}
	for i, r := range want {
		row := in.RowByID(r.ID)
		if rows := in.Rows(); row == nil || i >= len(rows) || rows[i] != row {
			if row != nil {
				in.RemoveRow(r.ID)
			} else {
				row = c.newRow(r)
			}
			// Cannot fail: i is at most the rows' length, and the ID is not
			// in the holder -- it was just removed or never there.
			_ = in.InsertRow(i, row)
		}
		label := r.Label
		if c.pinned[r.ID] {
			// A sentence landing in a row built for a name is cut where it
			// can be read, not clipped mid-letter.
			label = view.Cut(label, view.LabelWidth)
		}
		row.SetLabel(label)
		row.Set(p.value(r))
		row.SetShown(true)
	}
}

// reading turns a view row's value into what the library draws.
func reading(r view.Row) glance.Reading {
	text := r.Value
	if r.Unit != "" {
		text += " " + r.Unit
	}
	rd := glance.Known(text, status(r.Status))
	rd.Stale = r.Stale
	return rd
}

/*
value is what a row's value draws: its reading, and for a row with parts each
part in its own colour (spec 031) -- a bandwidth row's down and up rates in
their own bands, independently.

The emphases the design system has no status for are given colours: Accent the
scheme's info colour, Strong the design system's categorical magenta, the one
of its colours no verdict and no first or second plot trace takes, and bold.
Warn is the library's own amber. Resolved in the panel's theme for the reason
trailColour gives; a stale row is dimmed by the library, parts and all.
*/
func (p *Panel) value(r view.Row) glance.Reading {
	if len(r.Parts) == 0 {
		return reading(r)
	}
	th, variant := p.theme()
	parts := make([]glance.Part, 0, len(r.Parts))
	for _, part := range r.Parts {
		gp := glance.Part{Text: part.Text, Status: status(part.Status)}
		switch part.Status {
		case view.Accent:
			gp.Colour = th.Color(widgets.StatusColorName(fd.StatusInfo), variant)
		case view.Strong:
			gp.Colour, gp.Bold = glance.SeriesColour(th, StrongSeries), true
		}
		parts = append(parts, gp)
	}
	if r.Unit != "" {
		parts = append(parts, glance.Part{Text: " " + r.Unit, Status: fd.StatusInfo})
	}
	rd := glance.Parted(parts...)
	rd.Stale = r.Stale
	return rd
}

/*
nameColumnWidth is the width a hardware name's label column is pinned to:
view.LabelWidth characters in the panel's own face and size (spec 031).

Measured on lower-case letters, the width of a typical name's characters: every
short name either desk produces measures well inside it ("Kraken Elite V2" is
84 of 111 at the default size), and a pin measured on capitals would widen
the cooler card on a desk whose names are short. A name of fifteen capitals is
clipped at the edge; its full form is in the tip.

From the settings the panel will be drawn in, not the application's theme,
because the rows are built before Apply gives the panel its face. A text size
changed while the panel is up is not followed until the next start: the
library takes the width at build time.
*/
func nameColumnWidth(a fyne.App, o Options) float32 {
	c := config.Default()
	if o.Store != nil {
		c = o.Store.Config()
	}
	var th fyne.Theme
	if a != nil {
		th = c.PanelAppearance(Appearance(a, o.Store)).Theme()
	}
	if th == nil {
		th = fynetheme.DefaultTheme()
	}
	t := canvas.NewText(strings.Repeat("n", view.LabelWidth), nil)
	t.TextSize = th.Size(fynetheme.SizeNameText)
	t.FontSource = th.Font(fyne.TextStyle{})
	return t.MinSize().Width
}

// pinWidth is the label width a row is built with: the name column for a row
// that holds a name, and zero -- the library's unpinned row -- for the rest.
func pinWidth(pin bool, nameColumn float32) float32 {
	if pin {
		return nameColumn
	}
	return 0
}

// StrongSeries is the design system's series colour Strong is drawn in:
// magenta, the third of its categorical colours. A bandwidth card shares it
// with the trace of a fourth interface, which is further down a card than most
// desks reach.
const StrongSeries = 3

// theme is the panel's own theme and the variant it is drawn in.
func (p *Panel) theme() (fyne.Theme, fyne.ThemeVariant) {
	variant := fynetheme.VariantDark
	if p.app != nil {
		variant = p.app.Settings().ThemeVariant()
	}
	return p.win.Panel().Theme(), variant
}

// trailColour is what a plot's line is drawn in: the trail's own status, or
// the theme's disabled colour for a section whose source has stopped
// answering.
//
// **Resolved in the panel's theme, not the application's.** A sparkline is
// given colours rather than a status, so this is the one place the panel
// picks a colour by hand -- and the application's theme is the preferences
// window's, which would put that window's scheme on the panel's plot.
//
// The dim case is the design system's disabled role rather than a status,
// because there is no dim status: fd.Status is a verdict, and "we have not
// heard from this in a minute" is not one. The pane makes the same choice in
// its own vocabulary, and the two shells must not disagree about what a stale
// plot looks like.
//
// **The bandwidth trails are coloured by series**, not by status (spec 021):
// an interface's two lines take the design system's series colour for its
// ordinal, the up line the faded form of it, so a pair reads as a pair and one
// interface from another. There is no verdict in a byte rate to colour.
//
// **So are the cooler's CPU and GPU traces** (spec 026): they share a plot
// with the coolant, each on its own scale, so colour is the only thing telling
// them apart. The view marks every such trail Coloured; the coolant is not,
// and keeps its band colour, which is a verdict.
func (p *Panel) trailColour(t view.Trail, sec view.Section) color.Color {
	th, variant := p.theme()
	if sec.Gone {
		return th.Color(fynetheme.ColorNameDisabled, variant)
	}
	if t.Coloured {
		c := glance.SeriesColour(th, t.Series)
		if t.Secondary {
			c = glance.Faded(c)
		}
		return c
	}
	return th.Color(widgets.StatusColorName(status(t.Status)), variant)
}

/*
arrangement is how the window lays its cards out: all three of the view's.

Grid reflows the cards into columns when the panel is wide enough for them,
stack is one above another, and row is a pane's shape -- one line per
reading with its bar taking the slack, no headings and no plots -- which the
design system draws as glance.Lines (fynedesygn spec 057, this spec 049).
Until it did, the window stacked a row setting (spec 047).

The window used to ignore the setting entirely, and its own preferences
screen said so: three choices, none of which it honoured.
*/
func arrangement(c config.Config) glance.Arrangement {
	a, err := c.ParseArrangement()
	if err != nil {
		return glance.Stack
	}
	switch a {
	case view.ArrangeGrid:
		return glance.Grid
	case view.ArrangeRow:
		return glance.Lines
	}
	return glance.Stack
}

// status maps this program's verdict onto the design system's. They are the
// same vocabulary; the view keeps its own so that it and the terminal panel
// stay free of Fyne.
func status(s view.Status) fd.Status {
	switch s {
	case view.Good:
		return fd.StatusGood
	case view.Warn:
		return fd.StatusWarn
	case view.Bad:
		return fd.StatusBad
	default:
		return fd.StatusInfo
	}
}

// Poll runs every source on its own cadence until the context is done, drawing
// each answer on the UI thread.
func (p *Panel) Poll(ctx context.Context) {
	for _, s := range p.opts.Sources {
		go pollOne(ctx, s, p)
	}
	go p.keepCache(ctx)
}

/*
restore decides what each card is built from, and marks the ones drawn from
the cache.

A live reading always wins. The cache fills in only for a source that gave
nothing on the first poll, which is what a sleeping mouse looks like: it
answers nothing about one poll in fourteen, and without this the section is
blank for an interval.

drawn is updated in place, because a section restored from the cache is a
section to draw.
*/
func restore(sources []panel.Source, drawn map[string]bool, cached readings.Cache) map[string]view.Section {
	out := make(map[string]view.Section, len(sources))
	for _, src := range sources {
		key := src.Key()
		if drawn[key] {
			out[key] = section(sources, key)
			continue
		}
		if restored, err := cached.Restore(key); err == nil {
			out[key], drawn[key] = restored, true
		}
	}
	return out
}

/*
rememberPosition puts the panel back where it was, and keeps it there.

The watch is set before the restore, because the restore's first effect is a
geometry change the watch should see as the position it already holds rather
than as a move to remember.

The restore is asked for before the window exists, and that is fine: the
script waits for the window (issue #106). The first version slept 600 ms and
then moved whatever was on screen; a cold start took 2.15 s to put a window
there.

What comes back is how to stop: the watch script unloaded and the bus name
released, to run after the window has gone and before the process does. A
failure is printed rather than returned: a panel without its memory is still
a panel, and a silent failure here cost an evening (issue #106).
*/
func (p *Panel) rememberPosition(store *config.Store, title string) (stop func()) {
	if store == nil {
		return func() {}
	}
	// The title tells the panel from the preferences window, which has
	// the same app ID (issue #107).
	pos := desktop.NewPosition(AppID, title)

	// Saved only when it differs from what is held, so the storm of
	// geometryChanged a drag produces is one write at the end of it.
	if err := pos.Watch(func(x, y, width int) { p.moved(store, x, y, width) }); err != nil {
		fmt.Fprintln(os.Stderr, "hayami: the position will not be remembered:", err)
		return func() {}
	}

	if x, y, ok := store.Config().Position(); ok {
		if err := pos.Restore(x, y); err != nil {
			fmt.Fprintln(os.Stderr, "hayami: the position was not restored:", err)
		}
	}
	return pos.Stop
}

/*
moved remembers the place the panel came to rest at: where its cards are,
whether or not the drawer is out (spec 062).

A drawer on the left grows the window leftwards, so while it is out the
window's corner is a drawer's width from where the cards are, and that is not
where the panel was put: saved, a panel quit with its drawer open came back
that far to the left. The first answer was to save nothing while the drawer
was out, and it was not enough. The window is also at its open width for a
moment after the drawer has closed, and a report of that corner was saved as
the panel's; and a panel dragged with its drawer out was remembered where it
had been.

So the corner is worked out from the report. The compositor says how wide
the window is; where that is wider than the cards by a drawer, on the left,
the cards begin that much further along.

width is nought where the desktop cannot say it in the panel's own units,
on Windows, and there a move with the drawer out is still not remembered.
Called from the watcher's goroutine; the widths are the UI thread's to read.
*/
func (p *Panel) moved(store *config.Store, x, y, width int) {
	// The square's place is not the panel's (spec 091 R5).
	if p.tucked.Load() {
		return
	}
	if width <= 0 {
		if p.drawerOut.Load() {
			return
		}
		p.place(store, x, y, 0)
		return
	}
	save := func() {
		shift := p.drawerShift(float32(width))
		p.place(store, x+shift, y, shift)
	}
	// The place reported as the window closed arrives as the panel ends, and is
	// saved all the same: it draws nothing.
	if p.ended.Load() {
		save()
		return
	}
	p.do(save)
}

/*
drawerShift is how far the cards are from the corner of a window that wide:
the drawers' widths and their gaps when the window is the cards and drawers
on the left, and nothing otherwise.

Only a difference that is a whole number of drawers is taken (spec 088 R14).
A window a person is dragging wider is wider than its cards too, until the
next reading, and its corner is theirs.
*/
func (p *Panel) drawerShift(width float32) int {
	pn := p.win.Panel()
	dr := pn.Drawer()
	extra, reach := width-pn.CardsSize().Width, dr.Reach()
	if dr.Side() != glance.Left || reach <= 0 {
		return 0
	}
	// A filled row is the drawers' width now, not a number of Reaches
	// (spec 090 R5).
	if pn.Filled() {
		if have := pn.DrawersWidth(); extra >= have-2 && extra <= have+2 {
			return int(extra + 0.5)
		}
		return 0
	}
	// The compositor's widths are whole pixels and these are not: two of
	// them rounded are within two of the difference. Drawers of different
	// widths (spec 093) are known by the widths the row has had.
	for _, w := range p.kit.rowWidths {
		if extra >= w-2 && extra <= w+2 {
			return int(extra + 0.5)
		}
	}
	n := float32(int(extra/reach + 0.5))
	if n < 1 || extra < n*reach-2 || extra > n*reach+2 {
		return 0
	}
	return int(extra + 0.5)
}

// place saves a place the cards are at, unless it is the one held. A place
// worked out from a wider window is a whole number of pixels rounded twice,
// so one a pixel from the place held is the same place.
func (p *Panel) place(store *config.Store, x, y, shift int) {
	c := store.Config()
	if had, hadY, ok := c.Position(); ok && hadY == y {
		if had == x || (shift != 0 && had-x >= -1 && had-x <= 1) {
			return
		}
	}
	_ = store.SetConfig(c.WithPosition(x, y))
}

// CacheInterval is how often the readings are written out.
//
// Not on every poll: the bandwidth section polls every two seconds and a
// glance panel has no business writing to disk thirty times a minute. Fifteen
// seconds is longer than every interval but that one, so most polls are
// written promptly and the busiest is coalesced.
const CacheInterval = 15 * time.Second

// loadCache reads what the panel last knew. A cache that is not there, cannot
// be read or does not parse is a cold start: the panel works without it.
func loadCache() readings.Cache {
	path, err := readings.Path()
	if err != nil {
		return readings.Cache{}
	}
	return readings.Load(path, time.Now())
}

// seed starts the panel off with what was already on disk, so a section that
// has not reported this run keeps the reading it had.
func (p *Panel) seed(c readings.Cache) {
	p.cacheMu.Lock()
	defer p.cacheMu.Unlock()
	if p.cache == nil {
		p.cache = readings.Cache{}
	}
	for key, e := range c {
		p.cache[key] = e
	}
}

// heard notes that a source has answered this run, which ends the cache
// standing in for it.
func (p *Panel) heard(key string) {
	p.cacheMu.Lock()
	defer p.cacheMu.Unlock()
	if p.live == nil {
		p.live = map[string]bool{}
	}
	p.live[key] = true
}

// lastKnown is the cached reading for a source that has not answered yet.
func (p *Panel) lastKnown(key string) (view.Section, error) {
	p.cacheMu.Lock()
	defer p.cacheMu.Unlock()
	if p.live[key] {
		return view.Section{}, readings.ErrNoEntry
	}
	return p.cache.Restore(key)
}

// remember records a section for the next write.
func (p *Panel) remember(key string, sec view.Section) {
	p.cacheMu.Lock()
	defer p.cacheMu.Unlock()
	if p.cache == nil {
		p.cache = readings.Cache{}
	}
	// Restored is not written back: what goes in the cache is a reading, and
	// whether it is being *drawn* as a last-known one is the next run's
	// question rather than this one's. Reasons are not written back either --
	// they are never serialised, and dropping them here keeps the in-memory
	// cache the same thing the file is.
	sec.Restored = false
	sec.Reasons = nil
	p.cache[key] = readings.Entry{At: time.Now(), Section: sec}
}

// writeCache puts the readings on disk, coalesced across every section.
//
// A failure is not reported anywhere. It is a cache: the panel drew the
// readings already, and a user who cannot write to their own cache directory
// has a problem this panel is not going to tell them about usefully.
func (p *Panel) writeCache() {
	path, err := readings.Path()
	if err != nil {
		return
	}
	p.cacheMu.Lock()
	snapshot := make(readings.Cache, len(p.cache))
	for k, v := range p.cache {
		snapshot[k] = v
	}
	p.cacheMu.Unlock()

	if len(snapshot) == 0 {
		return
	}
	_ = readings.Save(path, snapshot)
}

// keepCache writes the readings on a timer until the context is done.
func (p *Panel) keepCache(ctx context.Context) {
	t := time.NewTicker(CacheInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			p.writeCache()
			return
		case <-t.C:
			p.writeCache()
		}
	}
}

// pollOne is one source's loop. Each keeps its own interval: a byte counter
// and a thermal probe share a window and nothing else.
func pollOne(ctx context.Context, s panel.Source, p *Panel) {
	// A timer set again after each poll, for the time the source asks: its
	// interval, or for a paced source -- the clock -- the turn of the next
	// second (spec 106).
	t := time.NewTimer(panel.Wait(s, time.Now()))
	defer t.Stop()
	key := s.Key()
	for {
		// A section the settings do not show is not asked (spec 052): it
		// waits for its wake, which Apply sends when it is shown.
		if !p.isShown(key) {
			select {
			case <-ctx.Done():
				return
			case <-p.wake[key]:
				continue
			}
		}
		// The error is not what decides whether anything is drawn. A source
		// that failed says so in its section's reasons, and Draw knows that a
		// section with a reason is a section to draw -- discarding the error
		// into a hidden card is the silence this spec is about (issue #54).
		drawn, _ := s.Poll(ctx)
		sec := s.Section()
		if drawn {
			p.remember(s.Key(), sec)
		}
		p.do(func() { p.Draw(s.Key(), sec, drawn) })

		t.Reset(panel.Wait(s, time.Now()))
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-p.wake[key]:
		}
	}
}

// first polls every source once and reports which of them answered.
//
// It runs before the window exists, so it blocks: there is nothing to keep
// responsive yet, and a panel that opened before its first reading would
// resize in front of the person who opened it.
func first(ctx context.Context, sources []panel.Source, shows func(string) bool) map[string]bool {
	out := make(map[string]bool, len(sources))
	for _, s := range sources {
		// A section the settings do not show is not asked (spec 052).
		if !shows(s.Key()) {
			continue
		}
		drawn, _ := s.Poll(ctx)
		out[s.Key()] = drawn || len(s.Section().Reasons) > 0
	}

	return out
}

// section finds a source's current drawing by key.
func section(sources []panel.Source, key string) view.Section {
	for _, s := range sources {
		if s.Key() == key {
			return s.Section()
		}
	}
	return view.Section{}
}

// Start builds the window, starts the polls and runs until it closes.
func Start(o Options) error {
	// Before the toolkit starts, because GLFW reads the cursor theme from the
	// environment when it initialises and never again. The Wayland backend
	// has no cursor-shape-v1, so without this a native Wayland window shows
	// the default cursor theme rather than the one the desktop is set to --
	// a pointer that does not match every other window on the screen
	// (fynedesygn quirk 15).
	fdtheme.ApplyCursorTheme()

	a := app.NewWithID(AppID)
	Appearance(a, o.Store).Apply(a)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// A signal is a close. The panel is stopped by whoever started it --
	// a session ending, a service stopping, a kill from a shell -- and a
	// process that dies on the spot leaves its scripts loaded in the
	// compositor and its last position unwritten (issue #106). The quit
	// goes through the toolkit so ShowAndRun returns and the tidying below
	// runs as it does for a close.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	var p *Panel
	quit := func() {
		if p == nil {
			a.Quit()
			return
		}
		p.quit()
	}
	go func() {
		select {
		case <-signals:
			fyne.Do(quit)
		case <-ctx.Done():
		}
	}()

	// What the panel last knew, before anything is asked. A section whose
	// first live poll comes back empty is drawn from this instead of blank,
	// and a card is built the size of it -- the card takes its objects at
	// build time, so its shape is decided here or not at all (spec 013).
	cached := loadCache()

	// The first reading before the first frame: a card is built with the
	// pieces its section has, so a section polled after the window is built
	// would have nowhere to put them.
	shows := func(string) bool { return true }
	if o.Store != nil {
		shows = o.Store.Config().Shows
	}
	drawn := first(ctx, o.Sources, shows)

	sections := restore(o.Sources, drawn, cached)

	// The menu needs the panel it changes and the panel needs the menu before
	// its window exists, so the closure is made first and the pointer filled
	// in after. It runs on a tap, long after New has returned.
	var open func(page string)
	if o.Store != nil {
		o.Menu, open = MenuWith(a, o.Store, o.Version, func(c config.Config) {
			if p != nil {
				p.Apply(c)
				p.restyle()
			}
		}, quit)
	}

	o.Sections = sections
	if o.Store != nil {
		o.Dock = requestDock(o.Store.Config())
	}
	if o.Dock != "" {
		o.Desk = desktop.NewDockedDrawer()
	} else {
		o.Desk = desktop.NewDrawer(AppID, o.Title)
	}
	a.SetIcon(appIcon())

	p = New(a, o)
	again := false
	if o.Store != nil {
		p.docking = dockingOf(o.Store.Config())
		p.dockWindow(o.Store.Config())
		p.restart = func(screen string) {
			if screen != "" {
				c := o.Store.Config()
				c.DockScreen = screen
				_ = o.Store.SetConfig(c)
			}
			again = true
			p.quit()
		}
	}
	// A docked panel is where its edge is; the place it had floating is kept
	// for when it floats again (spec 121 R10).
	forget := func() {}
	if !p.docked() {
		forget = p.rememberPosition(o.Store, o.Title)
	}

	// The panel starts out remembering what it already knew. Without this
	// the first write replaces the file with only the sections that reported
	// *this* run, which drops the entry for the one section that did not --
	// the very one the cache exists for.
	p.seed(cached)
	for key, ok := range drawn {
		sec, found := sections[key]
		if !found {
			sec = section(o.Sources, key)
		}
		p.Draw(key, sec, ok)
	}
	if o.Store != nil {
		p.Apply(o.Store.Config())
	}
	if o.Preferences != "" && open != nil {
		if p.docked() {
			afterPanel(a, func() { open(o.Preferences) })
		} else {
			open(o.Preferences)
		}
	}
	p.measureDock()
	if o.Store != nil {
		p.restoreLayout(o.Store.Config())
	}
	p.Poll(ctx)

	p.win.ShowAndRun()
	p.endDraws()

	// The detail's poll first: on Windows the network list holds a trace
	// session open, which outlives a process that does not close it.
	p.stopDetails()
	p.kit.desk.Stop()

	// The window has gone. The scripts come out of the compositor first,
	// while the process is still here to ask. Anything set in the window's
	// last moments -- the position the compositor reported as it closed is
	// the one that matters -- is in the store's memory with a write
	// scheduled a second later, and the process does not last a second.
	forget()
	var unsaved error
	if o.Store != nil {
		unsaved = o.Store.Close()
	}
	if again {
		// Settings that could not be written are no reason to end without a
		// panel: it starts again as they are on disk.
		if unsaved != nil {
			fmt.Fprintln(os.Stderr, "hayami:", unsaved)
		}
		return startAgain()
	}
	return unsaved
}

/*
Appearance is the scheme, the fonts and the text size the user chose.

The panel used to hard-code BreezeDark and a default face, which meant the
Appearance screen in the preferences window changed the preferences window and
nothing else — a font chooser that had no effect on the thing it was next to.
It is the same file and the design system already keeps the section, reads it
and writes it; all this does is ask.

A store that is not there is a panel started before its settings exist, and
the design system's own defaults are the right answer to that.
*/
func Appearance(a fyne.App, store *config.Store) fdtheme.Appearance {
	if store == nil {
		return fdtheme.DefaultAppearance()
	}
	return fdtheme.LoadAppearanceFrom(store.Settings(), a.Preferences())
}

/*
applyTheme gives the panel its own face and leaves the application's alone.

**The application's belongs to the preferences window, deliberately.** That is
the window with *overlays* — a font chooser, a dropdown, the context menu —
and an overlay is added to the canvas's overlay stack rather than to a window's
content, so nothing can override one. Whatever the application's theme is, an
overlay wears it.

It used to be the other way round, on the reasoning that a card is a canvas
object and a subtree override does not reach one. That was true and it was the
wrong conclusion: it meant the application's theme was the panel's, so opening
the font chooser from the preferences window drew the whole dialog in the
panel's face and the panel's card fade — a see-through list of font names at
eight points. The design system carries the panel's face explicitly now
(fynedesygn spec 042), so the panel needs nothing from the application.

The card fade goes here, on the panel's own theme, for the same reason: it is
the cards' and has no business anywhere else.
*/
func (p *Panel) applyTheme(c config.Config) {
	if p.app == nil {
		return
	}
	a := c.PanelAppearance(Appearance(p.app, p.opts.Store))
	p.win.Panel().SetTheme(withCardOpacity(a.Theme(), c.OpacityOrDefault()))
}

/*
restyle repaints everything in the panel in the current theme.

The design system's card restyles its title and its rows, and it cannot do
more: a meter and a sparkline are added to it through AddObject, which takes a
plain canvas object, so the card has no way to know they have a Restyle of
their own. This program added them and holds them, so this is where they are
told.

The symptom when they are not is oddly specific and was reported as one: a
change of text size takes effect everywhere in the panel *except* the usage
section, because that is the only section whose readings are meters rather
than rows.
*/
func (p *Panel) restyle() {
	for _, c := range p.cards {
		for _, m := range c.meters {
			m.Restyle()
		}
		if c.grid != nil {
			c.grid.Restyle()
		}
		if c.spark != nil {
			c.spark.Refresh()
		}
	}
	// The panel last, so it measures the cards after they have been resized
	// by whatever the new face and size are.
	p.win.Panel().Restyle()
	p.restyleDrawer()
}

// isShown is whether the settings show a section, for its poll.
func (p *Panel) isShown(key string) bool {
	// A tucked panel shows nothing, and reads nothing (spec 091 R3).
	if p.tucked.Load() {
		return false
	}
	p.shownMu.Lock()
	defer p.shownMu.Unlock()
	return p.shown[key]
}

// setShown records which sections the settings show, and wakes the poll of
// each one newly shown so it reads at once (spec 052).
func (p *Panel) setShown(keys []string) {
	now := make(map[string]bool, len(keys))
	for _, k := range keys {
		now[k] = true
	}
	p.shownMu.Lock()
	was := p.shown
	p.shown = now
	p.shownMu.Unlock()
	for k := range now {
		if was[k] {
			continue
		}
		select {
		case p.wake[k] <- struct{}{}:
		default:
		}
	}
}

// order puts the cards in the settings' order: the shown sections first, in
// the order given, then the rest (spec 052).
func (p *Panel) order(keys []string) {
	var cards []*glance.Card
	for _, k := range panel.Ordered(keys) {
		if c, ok := p.cards[k]; ok {
			cards = append(cards, c.card)
		}
	}
	_ = p.win.Panel().SetOrder(cards...)
}
