package gui

import (
	"context"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"

	"github.com/ushineko/hayami/internal/config"
	"github.com/ushineko/hayami/internal/desktop"
)

/*
The panel docked to a side of the screen (spec 121).

Docked, the window is a layer surface: the compositor puts it in the top
corner of the edge, keeps the strip the cards stand in out of the area other
windows are maximized into, and grows the window away from the edge. So a
docked panel does not remember a position, tuck, or take a size from the
person, and its drawers open in a column below the cards whatever the drawer
side says.

A window is made docked or floating and cannot change, so a change to Dock or
to its gap starts the panel again (R4).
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

// dockable is what this session can do of what the settings ask: a panel
// that cannot dock floats.
func dockable(c config.Config) string {
	if edge := c.DockOrOff(); edge != config.DockOff && desktop.CanDock() {
		return edge
	}
	return ""
}

// docked reports whether the panel's window was made docked.
func (p *Panel) docked() bool { return p.opts.Dock != "" }

// requestDock asks for the window, not yet shown, to be docked, with a strip
// as wide as the cards are now.
func (p *Panel) requestDock(c config.Config) error {
	scale := p.app.Settings().Scale()
	if scale <= 0 {
		scale = 1
	}
	zone := int(math.Ceil(float64(p.win.Panel().CardsSize().Width * scale)))
	return desktop.Dock(p.opts.Dock, zone, c.DockGapOrDefault(), c.DockScreen)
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
