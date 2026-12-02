//go:build !windows

package desktop

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/ushineko/fynedesygn/glance/kwin"
)

// DrawerAsksCompositor is whether the panel's drawer needs the compositor
// for the three things a Wayland client cannot do itself: read the room
// beside the window, grow leftwards, and give the keyboard back. True here,
// where the compositor is asked and a desktop without KWin goes without.
const DrawerAsksCompositor = true

// The object the compositor reports the room beside the panel to, and the
// names the drawer's scripts are loaded under.
const (
	roomPath   = "/Room"
	roomIface  = "io.ushineko.hayami.Room"
	roomMethod = "Report"

	// screenMethod is what the screen's name is reported to (spec 121).
	screenMethod = "Screen"

	holdName  = "hayami-hold-edge"
	roomName  = "hayami-room"
	yieldName = "hayami-yield"

	screenName = "hayami-screen"
)

// scriptWait bounds one exchange with the compositor. KWin answers in a
// millisecond or two; a compositor that has stopped answering costs this and
// the drawer opens without it.
const scriptWait = 500 * time.Millisecond

/*
Drawer is the compositor's half of the panel's drawer (spec 060 R18,
fynedesygn spec 068): the room beside the window, the right edge held so a
drawer can open on the left, and the keyboard handed back.

All three are KWin scripts, as the window's position is (Position), run over
the session bus. Each failure is quiet: without KWin the drawer opens on the
right and the keyboard stays where the click put it, which is what the
library does when nobody tells it otherwise.
*/
type Drawer struct {
	target kwin.Target

	// docked is whether the window is docked to an edge (spec 121). The
	// compositor then keeps it in its corner, and no script may move it.
	docked bool

	mu     sync.Mutex
	conn   *dbus.Conn
	room   chan [4]int32
	screen chan string
}

// NewDrawer builds the helper for the window of the app with the title.
// Nothing is asked of the compositor until a method is called.
func NewDrawer(appID, title string) *Drawer {
	return &Drawer{target: kwin.Target{Class: appID, Caption: title}}
}

// NewDockedDrawer builds the helper for this program's docked window (spec
// 121). It has no title to find it by, and KWin gives a layer surface the
// name of the program's file as its class, not the app's ID: found on Plasma
// 6.8, where a build called hayami-dev was a window of class hayami-dev.
func NewDockedDrawer() *Drawer {
	class := filepath.Base(os.Args[0])
	if self, err := os.Executable(); err == nil {
		class = filepath.Base(self)
	}
	return &Drawer{target: kwin.Target{Class: class, Untitled: true}, docked: true}
}

// roomReport is the object KWin calls with the room on each side, and with
// the name of the window's screen.
type roomReport struct {
	report func(left, right, above, below int32)
	screen func(name string)
}

// Screen is the D-Bus method the KWin script calls with the screen's name
// (kwin.ReportScreenScript).
func (r roomReport) Screen(name string) *dbus.Error {
	r.screen(name)
	return nil
}

// Report is the D-Bus method the KWin script calls, with the room to the
// left, right, above and below (kwin.ReportRoomAroundScript, spec 120).
func (r roomReport) Report(left, right, above, below int32) *dbus.Error {
	r.report(left, right, above, below)
	return nil
}

// connect opens the session bus and exports the object the room is reported
// to, once. The caller holds the lock.
func (d *Drawer) connect() error {
	if d.conn != nil {
		return nil
	}
	// A connection of its own. The shared one is the position watch's, which
	// closes it when the panel stops.
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNoKWin, err)
	}
	d.room, d.screen = make(chan [4]int32, 1), make(chan string, 1)
	obj := roomReport{
		report: func(left, right, above, below int32) {
			select {
			case d.room <- [4]int32{left, right, above, below}:
			default:
			}
		},
		screen: func(name string) {
			select {
			case d.screen <- name:
			default:
			}
		},
	}
	if err := conn.Export(obj, dbus.ObjectPath(roomPath), roomIface); err != nil {
		return fmt.Errorf("%w: exporting the room object: %w", ErrNoKWin, err)
	}
	d.conn = conn
	return nil
}

// Asks reports whether the drawer needs this helper on this system
// (DrawerAsksCompositor).
func (*Drawer) Asks() bool { return DrawerAsksCompositor }

/*
Room is the room between the window and each edge of the area windows are
placed in, on all four sides, in the compositor's logical pixels, and whether
the compositor said. It is asked at each opening: the answer is one script
loaded, run and unloaded.
*/
func (d *Drawer) Room(ctx context.Context) (Room, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.connect() != nil {
		return Room{}, false
	}
	// The connection's own name: the script calls this process back, and the
	// well-known name belongs to whichever panel took it first.
	names := d.conn.Names()
	if len(names) == 0 {
		return Room{}, false
	}
	select {
	case <-d.room: // an answer nobody waited for
	default:
	}
	ctx, cancel := context.WithTimeout(ctx, scriptWait)
	defer cancel()
	if err := d.run(ctx, roomName, kwin.ReportRoomAroundScript(d.target, names[0], roomPath, roomIface, roomMethod), false); err != nil {
		return Room{}, false
	}
	select {
	case got := <-d.room:
		return Room{
			Left: float32(got[0]), Right: float32(got[1]),
			Above: float32(got[2]), Below: float32(got[3]),
		}, true
	case <-ctx.Done():
		return Room{}, false
	}
}

// Screen is the name of the screen the window is on, its connector, or empty
// when the compositor did not say (spec 121 R11).
func (d *Drawer) Screen(ctx context.Context) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.connect() != nil {
		return ""
	}
	names := d.conn.Names()
	if len(names) == 0 {
		return ""
	}
	select {
	case <-d.screen: // an answer nobody waited for
	default:
	}
	ctx, cancel := context.WithTimeout(ctx, scriptWait)
	defer cancel()
	if err := d.run(ctx, screenName, kwin.ReportScreenScript(d.target, names[0], roomPath, roomIface, screenMethod), false); err != nil {
		return ""
	}
	select {
	case name := <-d.screen:
		return name
	case <-ctx.Done():
		return ""
	}
}

/*
HoldEdge loads the script that keeps the edge away from the drawers where it
is when the window's width changes, and reports whether the right edge is
held now, which is what a drawer on the left needs to open there.

left says the drawers are on the left: the right edge is held and the window
grows leftwards. Otherwise the left edge is held and it grows rightwards. A
right drawer needed nothing on Plasma 6.7, which left x alone; Plasma 6.8
keeps a window's centre as it grows, and the cards moved by half of each
drawer (fynedesygn #236). One script at a time, under one name: the right
edge's loaded for a drawer on the right would make it grow leftwards too.

It is loaded again at each asking, never taken as still there from the last
(spec 100): the name is the compositor's, and another panel, or a build from
before spec 100 quitting, can unload it or leave its own edge's under it. A
load is a millisecond or two, at a drawer's first opening and an unfolding.
*/
func (d *Drawer) HoldEdge(ctx context.Context, left bool) bool {
	if d.docked {
		return left
	}
	script := kwin.HoldLeftEdgeScript(d.target)
	if left {
		script = kwin.HoldRightEdgeScript(d.target)
	}
	return d.hold(ctx, script) && left
}

/*
HoldCorner loads the script that keeps a corner of the window where it is
while the window tucks into its square and unfolds again (spec 091,
fynedesygn spec 081), a bottom corner, the right one when right is set, and
reports whether it is held. A column of drawers holds a corner while it is
out too (spec 120): the bottom one above the cards, the top one below them
(bottom false), the right one for a panel nearer the screen's right edge, so
the column widens leftwards.

It is loaded under the edge script's name and so in its place: the corner
script holds the bottom edge as well, and a panel whose cards change while it
is loaded would grow upwards. HoldEdge puts the edge's back after the panel
unfolds.
*/
func (d *Drawer) HoldCorner(ctx context.Context, right, bottom bool) bool {
	if d.docked {
		// The compositor keeps a docked window in its top corner.
		return !bottom
	}
	if !bottom {
		return d.hold(ctx, kwin.HoldTopCornerScript(d.target, right))
	}
	return d.hold(ctx, kwin.HoldCornerScript(d.target, right))
}

// hold loads a script that stays under holdName, in place of whatever is
// loaded there, and reports whether it loaded. run unloads what was there
// first.
func (d *Drawer) hold(ctx context.Context, script string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.connect() != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, scriptWait)
	defer cancel()
	return d.run(ctx, holdName, script, true) == nil
}

// Yield gives the keyboard back to the window a person was in before they
// clicked the panel. The script acts only when the panel is the active
// window.
func (d *Drawer) Yield(ctx context.Context) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.connect() != nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, scriptWait)
	defer cancel()
	_ = d.run(ctx, yieldName, kwin.YieldFocusScript(d.target), false)
}

// Stop unloads what was left loaded, unless another process is the panel of
// record: what is loaded under the names is then that panel's (spec 100).
func (d *Drawer) Stop() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.conn == nil {
		return
	}
	if !anotherPanel(d.conn) {
		ctx, cancel := context.WithTimeout(context.Background(), scriptWait)
		defer cancel()
		for _, name := range []string{holdName, roomName, yieldName, screenName} {
			d.unload(ctx, name)
		}
	}
	_ = d.conn.Close()
	d.conn = nil
}

// run loads a script under a name and runs it, and unloads it again unless
// it is one that stays. A script already loaded under the name is unloaded
// first, for the reason Position.load gives. The caller holds the lock.
func (d *Drawer) run(ctx context.Context, name, body string, stay bool) error {
	path, err := writeScript(body)
	if err != nil {
		return err
	}
	defer remove(path)

	d.unload(ctx, name)
	call := kwin.LoadScriptCall()
	var id int
	if err := d.conn.Object(call.Destination, dbus.ObjectPath(call.Path)).
		CallWithContext(ctx, call.Interface+"."+call.Method, 0, path, name).Store(&id); err != nil {
		return fmt.Errorf("%w: loading the %s script: %w", ErrNoKWin, name, err)
	}
	run := kwin.RunCall(id)
	if err := d.conn.Object(run.Destination, dbus.ObjectPath(run.Path)).
		CallWithContext(ctx, run.Interface+"."+run.Method, 0).Err; err != nil {
		return fmt.Errorf("%w: running the %s script: %w", ErrNoKWin, name, err)
	}
	if !stay {
		d.unload(ctx, name)
	}
	return nil
}

// unload takes a script out of the compositor by name. One that is not
// loaded is answered false and nothing else.
func (d *Drawer) unload(ctx context.Context, name string) {
	unload := kwin.UnloadScriptCall()
	_ = d.conn.Object(unload.Destination, dbus.ObjectPath(unload.Path)).
		CallWithContext(ctx, unload.Interface+"."+unload.Method, 0, name).Err
}
