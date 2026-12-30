package gui

import (
	"fmt"

	"fyne.io/fyne/v2"

	fdtheme "github.com/ushineko/fynedesygn/theme"

	"github.com/ushineko/hayami/internal/config"
	"github.com/ushineko/hayami/internal/panel"
	"github.com/ushineko/hayami/internal/prefs"
)

// OpacitySteps are the opacities the menu offers.
//
// A short list, not a slider. A menu is for trying a value and seeing the
// desktop come through; the exact number is the preferences' business, and a
// slider in a context menu is a thing nobody can hit.
var OpacitySteps = []int{100, 95, 90, 85, 80, 70}

/*
Menu is the panel's whole interface: preferences, opacity, quit.

Three items, deliberately. The program this replaces grew six nested submenus —
opacity, font size, devices and their slots and their types, two providers and
their intervals, every interface and what to do with it — which is a settings
dialog wearing a menu's clothes. Everything that is a setting lives in the
preferences window; what is left here is the window's own state and the way
out.

A glance window has no controls of its own (docs/glance.md), so this menu is
the only thing a person can press. That is the reason to keep it short rather
than the reason to fill it.

The opacity here fades the cards and saves as it goes, which is the same thing
the preferences' slider does — one setting, one mechanism, drawn by the
toolkit. The titlebar is the only thing on this panel that needs a compositor.
*/
func Menu(a fyne.App, store *config.Store, version string, onChange func(config.Config)) func() *fyne.Menu {
	menu, _ := MenuWith(a, store, version, onChange, a.Quit)
	return menu
}

// MenuWith is Menu, and also the function that opens the preferences window,
// for a caller that offers another way in: a command-line flag, a desktop
// entry's second action, or a panel somewhere a person cannot right-click.
// quit is what Quit does.
func MenuWith(a fyne.App, store *config.Store, version string, onChange func(config.Config), quit func()) (func() *fyne.Menu, func(page string)) { //nolint:revive // the callback is the panel's only way back
	var window *prefs.Window

	// applied is every route by which the panel's theme changes: the Window
	// screen, the Appearance screen the panel falls back to, and the opacity
	// submenu. They are one function because the panel does not care which of
	// them it was.
	applied := func(c config.Config) {
		if onChange != nil {
			onChange(c)
		}
	}

	// open takes the page to show; empty leaves the window where it was, or
	// on its first page when it is new.
	open := func(page string) {
		// One window, however many times the menu is used. A second copy is
		// two views of one file, and the one nobody is looking at is the one
		// that overwrites.
		if window == nil {
			window = prefs.New(a, prefs.Options{
				Store:      store,
				Version:    version,
				Theme:      themeFor(store, applied),
				OnChange:   func() { applied(store.Config()) },
				Page:       page,
				VPNSystems: panel.VPNSystems,
			})
		}
		window.ShowPage(page)
	}

	return func() *fyne.Menu {
		return fyne.NewMenu("",
			fyne.NewMenuItem("Preferences…", func() { open("") }),
			opacityItem(store, applied),
			fyne.NewMenuItem("Quit", quit),
		)
	}, open
}

/*
opacityItem is the submenu that fades the cards.

It saves, and the panel re-fades as soon as it does. There is no second
mechanism and no compositor involved: the window's background is already
transparent and the cards are drawn by the toolkit, so this is a theme being
rebuilt and it works on any desktop.

An earlier version of this applied live over KWin's D-Bus and deliberately did
not save, on the reasoning that a menu is for trying a value. That was built on
a wrong premise — that the toolkit could not be translucent and KWin had to do
it — and once the premise went, so did the reason for two mechanisms.
*/
func opacityItem(store *config.Store, onChange func(config.Config)) *fyne.MenuItem {
	current := store.Config().OpacityOrDefault()

	items := make([]*fyne.MenuItem, 0, len(OpacitySteps))
	for _, step := range OpacitySteps {
		item := fyne.NewMenuItem(fmt.Sprintf("%d %%", step), func() {
			c := store.Config()
			c.Opacity = step
			if err := store.SetConfig(c); err != nil {
				return
			}
			if onChange != nil {
				onChange(c)
			}
		})
		item.Checked = step == current
		items = append(items, item)
	}

	item := fyne.NewMenuItem("Opacity", nil)
	item.ChildMenu = fyne.NewMenu("", items...)
	return item
}

/*
themeFor builds the theme hook the preferences window hands to the shell.

Two things happen here and both are necessary.

**The theme it returns is the preferences window's own, and nothing of the
panel's belongs in it.** It used to carry the card opacity, on the reasoning
that setting a theme replaces whatever was wrapped around the last one — which
was true while this window owned the application's theme and stopped being true
the moment it took OwnAppearance instead. What it produced was a settings
window whose every button and separator was drawn at ninety-five per cent,
over a framebuffer the panel had already asked GLFW to make transparent: the
desktop showed through the controls. The fade belongs to the cards, and the
cards are the panel's, so it is applied where the panel's theme is built and
nowhere else.

Then the panel is told. A glance window paints from its own objects rather
than from the canvas, so a new theme reaches the preferences window and leaves
the panel drawn in the old face until something else rebuilds it. The
notification is queued rather than made here: this runs *while* the shell is
working out what theme to apply, and a panel that restyled at that moment
would restyle to the theme it already had.

**It notifies only when the appearance has changed**, and that is load-bearing
twice over.

The shell asks for a theme whenever it lays itself out, which includes the
moment the preferences window is built — so an unconditional notification
made the panel set the application's theme immediately after this window had
wrapped itself in its own, and a theme set on the application rebuilds every
window and takes the wrapping with it. The symptom was the whole preferences
window drawn in the panel's text size: 8 pt against the 12 pt on its own
Appearance screen, or 20 against 12, always the panel's.

And the notification now puts this window's wrapping back, which would be a
loop if every layout notified.
*/
func themeFor(store *config.Store, notify func(config.Config)) func(fdtheme.Appearance) fyne.Theme {
	return themeWith(store, notify, func(f func()) { go fyne.Do(f) })
}

// themeWith is themeFor with the queue named, so a test can watch what would
// be queued without a running event loop. The queue is the only thing about
// this that needs Fyne, and it is the only thing a test cannot have.
func themeWith(
	store *config.Store,
	notify func(config.Config),
	queue func(func()),
) func(fdtheme.Appearance) fyne.Theme {
	var last fdtheme.Appearance
	first := true

	return func(a fdtheme.Appearance) fyne.Theme {
		changed := first || a != last
		last, first = a, false

		if notify != nil && changed {
			queue(func() { notify(store.Config()) })
		}
		return a.Theme()
	}
}
