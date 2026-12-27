package gui

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"github.com/ushineko/fynedesygn/glance"
	fdtheme "github.com/ushineko/fynedesygn/theme"

	"github.com/ushineko/hayami/internal/core"
	"github.com/ushineko/hayami/internal/panel"
	"github.com/ushineko/hayami/internal/view"
)

/*
The drawer's navigation (spec 065): pause, drill and the kill.

A detail line says what a click on it asks for (view.DetailLine.Open): a
detail to open, or one of the named actions. The drawer reports which row
was clicked and this turns that into the ask. Nothing here knows what a
bandwidth peer is, so the same wiring serves any section whose lines carry
an Open.
*/

// rowAsk is what the row under a click asks for, by the line it was drawn
// from. Rows and lines are drawn in step, so the index is the line.
func (p *Panel) rowAsk(r *glance.Row) string { return r.ID() }

/*
tappedRow does what a clicked row asks: it pauses, it goes back, it opens a
drill-down, or it works the kill's two steps.

A kill is two clicks and not one. The first turns the row into a question
and the second answers it, and the question is drawn where the row was, so
the pointer is already over the answer and a person who meant to read is not
one click from ending a process.
*/
func (p *Panel) tappedRow(d *drawer, r *glance.Row) {
	ask := p.rowAsk(r)
	if ask == "" {
		return
	}
	if action, name, ok := view.ParseVPNAct(ask); ok {
		p.pressVPN(d, ask, action, name)
		return
	}
	src, ok := p.source(d.section)
	if !ok {
		return
	}
	det, isDetailer := src.(panel.Detailer)
	if !isDetailer {
		return
	}
	// A heading that reads its part again (spec 102 R9): the reading starts,
	// and the page is asked for again at once so it says so.
	if rf, ok := src.(panel.Refresher); ok && rf.Refresh(ask) {
		p.showDetail(d, det, d.section, d.id)
		return
	}
	switch ask {
	case view.ActPause:
		p.setPaused(d, !d.paused.Load())
	case view.ActBack:
		d.confirming, d.naming = false, nil
		p.showDetail(d, det, d.section, p.drillUp(d, d.id))
	case view.ActKill:
		d.confirming, d.naming = true, nil
		p.renderOne(d)
	case view.ActCancel:
		d.confirming, d.naming = false, nil
		p.renderOne(d)
	case view.ActConfirm:
		d.confirming = false
		p.kill(d, d.id)
	default:
		d.confirming, d.naming = false, nil
		// A drill is read while it is read: opening one stops the list
		// moving under the reader, which is what they asked for by
		// stopping on it.
		was := d.paused.Load()
		p.showDetail(d, det, d.section, ask)
		p.setPaused(d, was)
	}
}

// setPaused stops or restarts the reading of a drawer's detail. The cards
// and the other drawers are not touched: pause is a property of what is
// being read, not of the panel.
func (p *Panel) setPaused(d *drawer, on bool) {
	if d.paused.Load() == on {
		return
	}
	d.paused.Store(on)
	p.renderOne(d)
}

/*
setControls draws the drawer's own state: the button that stops and starts
the reading, and whether the row under the pointer is lit.

The highlight is on only while the reading is stopped. A list that is moving
is not one a person is picking a row out of, and lighting rows as they slide
under a still pointer would be the panel twitching at them.
*/
func (p *Panel) setControls(d *drawer) {
	dr := d.dr
	src, _ := p.source(d.section)
	if !p.drills(d.section) {
		dr.SetButtons()
		dr.SetLeadButton(nil)
		dr.SetHighlight(false)
		return
	}
	words := p.words()
	if up := p.drillUp(d, d.id); up != d.id {
		det, _ := src.(panel.Detailer)
		dr.SetLeadButton(&glance.DrawerSpec{
			Label: words.back,
			Words: []string{words.back},
			On: func() {
				d.confirming, d.naming = false, nil
				p.showDetail(d, det, d.section, up)
			},
		})
	} else {
		dr.SetLeadButton(nil)
	}
	// A page that does not move has nothing to pause, and no process to end
	// (spec 102).
	if st, ok := src.(panel.Still); ok && st.Still() {
		dr.SetHighlight(true)
		dr.SetButtons()
		return
	}

	pause := glance.DrawerSpec{
		Label: words.pause,
		On:    func() { p.setPaused(d, true) },
		Words: []string{words.pause, words.resume},
	}
	if d.paused.Load() {
		pause.Label = words.resume
		pause.On = func() { p.setPaused(d, false) }
		pause.Active = true
	}
	// The rows answer to a click whether or not the reading is stopped, so
	// they light under the pointer whether or not it is: a surface that
	// responds but does not say so is a surface a person pokes at.
	dr.SetHighlight(true)

	dr.SetButtons(append(p.killButtons(d), pause)...)
}

/*
killButtons are the heading's kills, left of the pause: Kill on the page
about one process, Kill all on a page that offers its name (spec 125), and
while one waits for its answer, that question and a Cancel.

The answer is drawn where the button pressed was, so the pointer is already
over it: Kill's in Kill's place with Cancel to its left, Kill all's in Kill
all's place with Cancel in Kill's, or to its left where there is no Kill.
The row is right-aligned and each
place keeps one pinned width whatever it holds (killWords, nameWords), so a
place does not move when what is in it changes. The other kill is not
offered while one waits: two questions at once is one too many.
*/
func (p *Panel) killButtons(d *drawer) []glance.DrawerSpec {
	name, nameable := p.killName(d)
	if !p.killable(d) {
		d.confirming = false
	}
	if !nameable {
		d.naming = nil
	}
	cancel := func() { d.confirming, d.naming = false, nil; p.renderOne(d) }
	switch {
	case d.confirming:
		return []glance.DrawerSpec{
			{Label: cancelLabel, On: cancel, Words: nameWords},
			{Label: confirmLabel, Words: killWords, On: func() {
				d.confirming = false
				p.kill(d, d.id)
			}},
		}
	case d.naming != nil:
		pids := d.naming
		answer := glance.DrawerSpec{Label: fmt.Sprintf(nameConfirm, len(pids)), Words: nameWords, On: func() {
			d.naming = nil
			p.end(d, pids)
		}}
		// Kill all is the last kill on a page without Kill, so its Cancel
		// goes to its left: on its right, the Cancel would take the place
		// Kill all was in, and the second press would land on it.
		if !p.killable(d) {
			return []glance.DrawerSpec{{Label: cancelLabel, On: cancel, Words: killWords}, answer}
		}
		return []glance.DrawerSpec{answer, {Label: cancelLabel, On: cancel, Words: killWords}}
	}
	var out []glance.DrawerSpec
	if nameable {
		out = append(out, glance.DrawerSpec{Label: killAllLabel, Words: nameWords, On: func() {
			p.askKillName(d, name)
		}})
	}
	if p.killable(d) {
		out = append(out, glance.DrawerSpec{Label: killLabel, Words: killWords, On: func() {
			d.confirming = true
			p.renderOne(d)
		}})
	}
	return out
}

/*
askKillName is Kill all's first press: the processes of the name are read
now, from the process table, and the button asks about that many. The
confirm ends that set and no other, so what is ended is what the person was
shown the count of (spec 125 R3). A name with nothing running says so and
asks nothing.
*/
func (p *Panel) askKillName(d *drawer, name string) {
	pids := core.ProcessesNamed(name)
	if len(pids) == 0 {
		d.killed = "no " + name + " running"
		p.renderOne(d)
		return
	}
	d.confirming, d.naming = false, pids
	p.renderOne(d)
}

// drillUp asks the section where its way out leads, and stays put for a
// section that has no drills.
func (p *Panel) drillUp(d *drawer, id string) string {
	src, ok := p.source(d.section)
	if !ok {
		return id
	}
	dr, ok := src.(panel.Driller)
	if !ok {
		return id
	}
	return dr.DrillUp(id)
}

// killable reports whether the open page is about a process that is there to
// be ended. The section says so by offering the action; this does not go
// looking for processes of its own.
func (p *Panel) killable(d *drawer) bool {
	for _, l := range panel.DrillLines(d.detail) {
		if l.Open == view.ActKill {
			return true
		}
	}
	return false
}

// killName is the name the open page offers to end every process of, as the
// section says by carrying the action (spec 125).
func (p *Panel) killName(d *drawer) (string, bool) {
	for _, l := range panel.DrillLines(d.detail) {
		if name, ok := view.ParseKillName(l.Open); ok {
			return name, true
		}
	}
	return "", false
}

/*
kill ends the process a drill-down is about, and everything it started:
SIGTERM to the tree, and SIGKILL after killGrace to whatever is still there.

The tree and not the process alone. A browser is a parent and forty
children; ending the parent leaves the forty running, reparented to init and
still holding their sockets, which to the person who pressed the button
looks as though nothing happened at all.

The outcome is said on the page, with counts, because some of a tree can be
ended and some refused: anything this user did not start answers with a
refusal, and a panel that said nothing would look as though it had worked.
*/
func (p *Panel) kill(d *drawer, id string) {
	pid, ok := panel.DrillPID(id)
	if !ok {
		return
	}
	p.end(d, core.ProcessTree(pid))
}

/*
end asks the processes to end, children first as they are given, and makes
whatever is still there after killGrace end, saying on the page what became
of each step. It is the kill's and Kill all's alike.
*/
func (p *Panel) end(d *drawer, pids []int) {
	sent, refused, err := endAll(pids, false)
	if err != nil {
		// A machine where this is not done yet says so, rather than
		// reporting nought sent as though the processes had refused.
		d.killed = err.Error()
		p.renderOne(d)
		return
	}
	// Nothing asked and nothing refused is a tree with nothing to ask
	// through -- on Windows, processes with no window -- and a grace would
	// be a wait for an answer that cannot come.
	grace := time.Duration(0)
	if sent > 0 || refused > 0 {
		grace = killGrace
		d.killed = fmt.Sprintf("%s sent to %d", core.EndAsk, sent)
		if refused > 0 {
			d.killed += fmt.Sprintf(", %d refused", refused)
		}
		p.renderOne(d)
	}

	go func() {
		time.Sleep(grace)
		left := alive(pids)
		if len(left) == 0 {
			p.do(func() {
				d.killed = fmt.Sprintf("gone (%d ended)", len(pids))
				p.renderOne(d)
			})
			return
		}
		killed, denied, _ := endAll(left, true)
		p.do(func() {
			d.killed = fmt.Sprintf("%s sent to %d", core.EndForce, killed)
			if denied > 0 {
				d.killed += fmt.Sprintf(", %d refused", denied)
			}
			p.renderOne(d)
		})
	}()
}

// killGrace is how long a process is given to end when asked before it is
// made to.
const killGrace = 5 * time.Second

/*
decorate adds to a reading what the drawer knows and the section does not:
whether the reading is stopped, and where a kill has got to.

The section reads the machine; it has no business knowing that a person has
stopped the list or is being asked to confirm something. So the state lives
here and is drawn on top, which also means every section gets the pause from
the one place.
*/
func (p *Panel) decorate(drawer *drawer, d view.Detail) view.Detail {
	d = p.withVPNControls(drawer, d)
	if !p.drills(d.Section) {
		return d
	}
	decorated := func(lines []view.DetailLine) []view.DetailLine {
		out := make([]view.DetailLine, 0, len(lines)+2)
		for _, l := range lines {
			// The kill is a button in the heading. The section still says
			// it is available by carrying the line, which killable reads;
			// drawing it as a row as well would offer it twice.
			if _, byName := view.ParseKillName(l.Open); byName || l.Open == view.ActKill {
				continue
			}
			out = append(out, l)
		}
		if drawer.killed != "" {
			out = append(out, view.DetailLine{Name: "  " + drawer.killed, Heading: true})
		}
		return out
	}

	if len(d.Parts) > 0 {
		parts := make([]view.Detail, len(d.Parts))
		copy(parts, d.Parts)
		// The pause belongs to the drawer, not to each part of it, so it
		// goes on the first and the rest are left alone.
		if len(parts) > 0 {
			parts[0].Lines = decorated(parts[0].Lines)
		}
		d.Parts = parts
		return d
	}
	d.Lines = decorated(d.Lines)
	return d
}

/*
drills reports whether the open section's drawer carries the navigation.

It asks about the section and not about the detail on show. The question is
whether to draw the button that stops the reading and to light the row
under the pointer, and the answer is the same on a list as on a page
reached from it: a list whose rows lead somewhere needs the light most of
all, because without it nothing says a row can be clicked.

Asking the detail instead is what left the cooler's three lists inert.
They answered no for themselves -- a list is not a drill, only the pages
below it are -- so they were drawn with no pause and no hover, exactly as
they had been before any of this existed.
*/
func (p *Panel) drills(section string) bool {
	src, ok := p.source(section)
	if !ok {
		return false
	}
	_, ok = src.(panel.Driller)
	return ok
}

// The words with no glyph in them, which need no face to be right.
const (
	killLabel    = "Kill"
	confirmLabel = "Confirm?"
	cancelLabel  = "Cancel"
	killAllLabel = "Kill all"
	// nameConfirm is Kill all's question, with the count of what it ends.
	nameConfirm = "Kill %d?"
)

// killWords and nameWords are the widths of the heading's two kill places:
// Kill's, which holds Kill, its question or a Cancel, and Kill all's, which
// holds Kill all, its question or a Cancel. A place keeps its width whatever
// it holds, so an answer is drawn where its question was.
var (
	killWords = []string{killLabel, confirmLabel, cancelLabel}
	nameWords = []string{killAllLabel, fmt.Sprintf(nameConfirm, 9999), cancelLabel}
)

// buttonWords are the drawer's glyph-carrying labels, for the face the
// panel is drawn in.
type buttonWords struct{ pause, resume, back, press string }

/*
words are the button labels, each with a glyph the face can draw.

A character picked by eye is a character that draws as a missing-glyph box
on the next machine. U+2190 was absent from Adwaita Sans, and U+25C2 --
chosen here to fix that, and checked against one face on one desk -- drew as
a box on Windows. Neither face had U+25C2 at all: the desk that said it was
right was quietly substituting another font behind it, which is why looking
proved nothing (fynedesygn spec 073, spec 066 gap 3).

So the face is asked rather than a desk, and asked again every time the
controls are drawn, because a person can change the panel's font while it is
running. The emoji forms are still avoided -- U+25B6 and U+23F8 come from a
colour emoji font here and read as pictures stuck to a word.
*/
func (p *Panel) words() buttonWords {
	th, _ := p.theme()
	plain := fyne.TextStyle{}
	return buttonWords{
		// Two bars for a pause, falling back to two ASCII pipes.
		pause:  fdtheme.FirstDrawable(th, plain, "\u2016", "||") + " Pause",
		resume: fdtheme.FirstDrawable(th, plain, fdtheme.ForwardGlyphs...) + " Resume",
		back:   fdtheme.FirstDrawable(th, plain, fdtheme.BackGlyphs...) + " Back",
		press:  fdtheme.FirstDrawable(th, plain, fdtheme.ForwardGlyphs...) + " ",
	}
}

/*
tappedCell opens the day a cell of a forge's fortnight stands for (spec 102
R6), or goes back to the overview when the day is the one already open.
*/
func (p *Panel) tappedCell(d *drawer, h *glance.HeatStrip, i int) {
	for j, built := range d.parts {
		if built.days != h || j >= len(d.detail.Parts) {
			continue
		}
		days := d.detail.Parts[j].Days
		if days == nil || i >= len(days.Opens) {
			return
		}
		src, ok := p.source(d.section)
		if !ok {
			return
		}
		det, ok := src.(panel.Detailer)
		if !ok {
			return
		}
		ask := days.Opens[i]
		if i == days.Selected {
			ask = p.drillUp(d, d.id)
		}
		p.showDetail(d, det, d.section, ask)
		return
	}
}
