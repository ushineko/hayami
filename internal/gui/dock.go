package gui

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"github.com/ushineko/fynedesygn/glance"

	"github.com/ushineko/hayami/internal/config"
	"github.com/ushineko/hayami/internal/desktop"
)

/*
The panel docked to an edge of the screen (spec 121).

Docked, the window is a layer surface on Plasma and an AppBar on Windows: the
system keeps the strip it stands in out of the area other windows are
maximized into, and the window stands in a corner of the edge and grows away
from it. So a docked panel does not remember a position, tuck, or take a size
from the person.

Its drawers share the strip to its end, whatever the drawer side says: in a
column below the cards down the left or right edge, and in a row beside them
along the top or bottom, as a floating panel's do when filled.

On Plasma a window is made docked or floating and cannot change, so a change to
Dock or to its gap starts the panel again, and on Windows too, so the two are
alike (R4).
*/

// docking is the part of the settings that only a new window takes up.
type docking struct {
	edge string
	gap  int
}

// dockingOf is what the settings ask for. The gap of a floating panel is
// nothing: changing it must not start the panel again.
func dockingOf(c config.Config) docking {
	edge := c.DockOrOff()
	if edge == config.DockOff {
		return docking{edge: edge}
	}
	return docking{edge: edge, gap: c.DockGapOrDefault()}
}

// docked reports whether the panel's window was made docked.
func (p *Panel) docked() bool { return p.opts.Dock != "" }

// dockedAlong reports whether the panel is docked along the top or bottom.
func (p *Panel) dockedAlong() bool {
	return p.opts.Dock == config.DockTop || p.opts.Dock == config.DockBottom
}

// dockedDown reports whether the panel is docked down the left or right.
func (p *Panel) dockedDown() bool { return p.docked() && !p.dockedAlong() }

/*
measureDock takes up how long the strip is: the window's length and the room
beyond it, which on Plasma only the compositor knows; on Windows the design
system says (dockWindow). It is asked for when the panel is
first shown and after each change of the drawers, by when the window has
settled, so a panel moved to another screen is right again at the next of
them.

The strip is the window's length and the room beyond it, read at two moments,
so an answer counts only when the window stood still from before it settled
until the answer came (spec 129). At a start the first drawer opened as the
compositor was answering, and a strip of 1807 was taken up on a screen of 1440.
A strip that is taken up is asked for once more, since the window follows it,
and a later call ends an earlier one.
*/
func (p *Panel) measureDock() {
	if !p.docked() || !p.kit.desk.Asks() {
		return
	}
	gen, desk, settle := p.stripGen.Add(1), p.kit.desk, roomSettles
	go func() {
		// At the start the window may not be on the screen yet, and the
		// compositor has nothing to say of it: it is asked again.
		for range stripAsks {
			var before fyne.Size
			seen := p.onUI(func() bool { before = p.win.Window().Canvas().Size(); return true })
			time.Sleep(settle)
			if !seen {
				continue
			}
			if p.stripGen.Load() != gen || p.ended.Load() {
				return
			}
			r, ok := desk.Room(context.Background())
			if !ok {
				continue
			}
			if p.onUI(func() bool {
				return p.stripGen.Load() == gen && p.win.Window().Canvas().Size() == before && !p.setStrip(glance.Room(r))
			}) {
				return
			}
		}
	}()
}

// stripAsks is how many times the compositor is asked for the strip before
// the panel does without: some seconds' worth, with each question's wait.
const stripAsks = 20

// setStrip gives the panel its strip, from the room around the window, and
// reports whether it is another than it had.
func (p *Panel) setStrip(r glance.Room) bool {
	pn := p.win.Panel()
	size := p.win.Window().Canvas().Size()
	window, beyond := size.Height, r.Below
	if p.dockedAlong() {
		window, beyond = size.Width, r.Right
	}
	length := window + beyond
	// The compositor's lengths are whole units and the window's are not: a
	// difference under two is the same strip.
	if was := pn.Strip(); length <= 0 || (length > was-2 && length < was+2) {
		return false
	}
	// A strip measured wrong leaves nothing else to read afterwards.
	fmt.Fprintf(os.Stderr, "hayami: docked at the %s: strip %.0f, the window %.0f and %.0f beyond it\n",
		p.opts.Dock, length, window, beyond)
	pn.SetStrip(length)
	p.renderOpen()
	return true
}

/*
shareStrip says how a drawer shares the strip: it takes an equal part of what
there is, or, for a breakdown that is read whole, is as tall as its content.
It is called as a drawer's shape changes, and draws the others at what that
leaves them.
*/
func (p *Panel) shareStrip(d *drawer, whole bool) {
	if !p.dockedDown() {
		return
	}
	ems := float32(glance.DrawerHeightInEms)
	if whole {
		ems = d.dr.ContentHeightInEms()
	}
	d.dr.SetShare(!whole, ems)
	for _, o := range p.openDrawers() {
		if o != d {
			p.renderOne(o)
		}
	}
}

// dockWait is how long a panel set to dock waits, at its start, for the
// compositor to say whether it can. A KWin that had just started took up to
// 1.4 s (spec 129), and without its answer there is no window to show either.
const dockWait = 5 * time.Second

// requestDock asks for the panel's window, not yet made, to be docked as the
// settings say, and returns the edge: none where it cannot be, and the panel
// floats.
func requestDock(c config.Config) string {
	edge := c.DockOrOff()
	if edge == config.DockOff {
		return ""
	}
	if err := desktop.AwaitDock(dockWait); err != nil {
		fmt.Fprintln(os.Stderr, "hayami: the panel floats:", err)
		return ""
	}
	if glance.CanDock() {
		return edge // the window docks itself, once there is one: dockWindow
	}
	if err := desktop.Dock(edge, c.DockGapOrDefault(), c.DockScreen); err != nil {
		fmt.Fprintln(os.Stderr, "hayami: the panel floats:", err)
		return ""
	}
	return edge
}

// edges are the settings' edges as the design system names them.
var edges = map[string]glance.Edge{
	config.DockLeft:   glance.EdgeLeft,
	config.DockRight:  glance.EdgeRight,
	config.DockTop:    glance.EdgeTop,
	config.DockBottom: glance.EdgeBottom,
}

// dockWindow docks the panel's window, made and not yet shown, where the
// window does it itself (Windows). The strip's length reaches the panel from
// there, and the open drawers are drawn at their new sizes.
func (p *Panel) dockWindow(c config.Config) {
	if !p.docked() || !glance.CanDock() {
		return
	}
	p.win.Dock(glance.Docking{
		Edge:    edges[p.opts.Dock],
		Gap:     float32(c.DockGapOrDefault()),
		Screen:  c.DockScreen,
		OnStrip: func(float32) { p.renderOpen() },
	})
}

// followDock starts the panel again when the settings ask for another window
// than the one it has. It runs on the UI thread, with every change applied.
func (p *Panel) followDock(c config.Config) {
	want := dockingOf(c)
	if p.restart == nil || want == p.docking {
		return
	}
	p.docking = want
	// Docking a floating panel docks it on the screen it is on (R11), which
	// the compositor is asked for while the window is still there. A docked
	// one keeps the screen it has.
	if p.docked() || want.edge == config.DockOff {
		p.restart("")
		return
	}
	if glance.CanDock() {
		p.restart(p.win.ScreenName())
		return
	}
	desk := p.kit.desk
	go func() {
		screen := desk.Screen(context.Background())
		p.do(func() { p.restart(screen) })
	}()
}

// afterPanel runs something once the panel's window has been shown. The first
// window shown is the one docked, so a preferences window asked for at the
// start waits for the panel: its show is queued when the loop starts, and
// this is queued well after.
func afterPanel(a fyne.App, f func()) {
	a.Lifecycle().SetOnStarted(func() {
		go func() {
			time.Sleep(300 * time.Millisecond)
			fyne.Do(f)
		}()
	})
}

// startAgain replaces this process with a new panel, with the preferences
// window open where the change was made.
func startAgain() error {
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("starting the panel again: %w", err)
	}
	if err := replaceProcess(self, againArgs(os.Args), desktop.Undocked(os.Environ())); err != nil {
		return fmt.Errorf("starting the panel again: %w", err)
	}
	return nil
}

// againArgs is the command line the panel was started with, opening the
// preferences window's Window page in place of any page it named.
func againArgs(args []string) []string {
	out := make([]string, 0, len(args)+1)
	for _, a := range args {
		if a == "--preferences" || strings.HasPrefix(a, "--preferences=") {
			continue
		}
		out = append(out, a)
	}
	return append(out, "--preferences=window")
}
