package gui

import (
	"context"
	"slices"
	"time"

	"github.com/ushineko/hayami/internal/config"
	"github.com/ushineko/hayami/internal/panel"
)

/*
The panel comes back as it was (spec 121 R21): its drawers in their order,
filled or not, tucked or not. Whether it is docked is a setting already.

What is out is saved at each change, not at the end, so a panel that is killed
or loses its session comes back too. It is put back once the window is on the
screen and placed, one drawer after another: each is sized by the room the
ones before it leave, which the compositor says only once the window has
settled.

A click ends the putting back: from then on what is out is the person's.
*/

// restoreAsks is how many times the compositor is asked whether the window is
// there before the drawers are opened without its answer.
const restoreAsks = 8

// restoreWait is how long one drawer may take to open before the next is
// opened without it.
const restoreWait = 2 * time.Second

// keepLayout saves what is out, when it is not what is saved. It runs on the
// UI thread after a change of the drawers, of Fill, or of the tuck.
func (p *Panel) keepLayout() {
	if p.opts.Store == nil || p.restoring {
		return
	}
	c := p.opts.Store.Config()
	now := c
	now.OpenDetails = nil
	for _, d := range p.openDrawers() {
		id := d.id
		// A drill is one process or one peer, which may be gone by the next
		// start: the list it was reached through is what comes back.
		if det, ok := p.detailer(d.section); ok {
			id = detailRoot(det, id)
		}
		now.OpenDetails = append(now.OpenDetails, config.OpenDetail{Section: d.section, Detail: id})
	}
	now.Tucked = p.tucked.Load()
	// Docked, the drawers always fill and the panel does not tuck: what it
	// did while floating is kept for when it floats again.
	if p.docked() {
		now.Filled, now.Tucked = c.Filled, c.Tucked
	} else {
		now.Filled = p.win.Panel().Filled()
	}
	if now.Filled == c.Filled && now.Tucked == c.Tucked && slices.Equal(now.OpenDetails, c.OpenDetails) {
		return
	}
	_ = p.opts.Store.SetConfig(now)
}

// restoreLayout puts back what was out when the panel last ran. It is called
// before the window is shown and returns at once.
func (p *Panel) restoreLayout(c config.Config) {
	tuck := c.Tucked && !p.docked()
	if len(c.OpenDetails) == 0 && !tuck {
		return
	}
	p.restoring = true
	settle := roomSettles
	go func() {
		p.awaitWindow(settle)
		for _, o := range c.OpenDetails {
			if !p.onUI(func() bool { return p.reopen(c, o) }) {
				continue
			}
			for end := time.Now().Add(restoreWait); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
				if p.onUI(func() bool { return !p.restoring || p.showing(o.Section, o.Detail) != nil }) {
					break
				}
			}
			time.Sleep(settle)
		}
		p.do(func() {
			if !p.restoring {
				return
			}
			p.restoring = false
			if c.Filled && !p.docked() && p.win.Panel().Opened() > 0 && !p.win.Panel().Filled() {
				p.toggleFill()
			}
			if tuck {
				p.askTuck()
			}
		})
	}()
}

// awaitWindow waits until the window is on the screen: until the compositor
// can say where it is, where it is the one to ask, and a moment elsewhere.
func (p *Panel) awaitWindow(settle time.Duration) {
	for range restoreAsks {
		time.Sleep(settle)
		if !p.kit.desk.Asks() {
			return
		}
		if _, ok := p.kit.desk.Room(context.Background()); ok {
			return
		}
	}
}

// reopen opens one of the details that were out, and reports whether it is on
// its way: not one whose section is hidden or no longer offers it, and nothing
// once a person has clicked.
func (p *Panel) reopen(c config.Config, o config.OpenDetail) bool {
	src, ok := p.source(o.Section)
	if !ok || !p.restoring || !c.Shows(o.Section) || !panel.Offers(src, o.Detail) {
		return false
	}
	det, ok := p.detailer(o.Section)
	if !ok || p.showing(o.Section, o.Detail) != nil {
		return false
	}
	p.addDrawer(det, o.Section, o.Detail)
	return true
}

// onUI asks a question on the UI thread and waits for the answer. A panel
// that is ending does not answer, and the answer is then no.
func (p *Panel) onUI(ask func() bool) bool {
	answer := make(chan bool, 1)
	p.do(func() { answer <- ask() })
	select {
	case a := <-answer:
		return a
	case <-time.After(restoreWait):
		return false
	}
}
