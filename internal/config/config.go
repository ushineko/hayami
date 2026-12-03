/*
Package config is the program's settings: one YAML file both shells read.

It is a file a person opens, edits and copies between machines, which is why it
is YAML in the user's config directory and not a toolkit's preference blob. The
store underneath is fynedesygn's, which keeps a section this build does not
know rather than dropping it -- two binaries at different versions read this
file, and a save that quietly deleted the other one's setting is the failure
that rule exists for.
*/
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/ushineko/fynedesygn/settings"
	_ "github.com/ushineko/fynedesygn/settings/yamlcodec" // registers .yaml
	fdtheme "github.com/ushineko/fynedesygn/theme"

	"github.com/ushineko/hayami/internal/desktop"
	"github.com/ushineko/hayami/internal/view"
)

// Key is the settings section this program owns. Everything under
// "fynedesygn." belongs to the library.
const Key = "hayami"

// Config is what the user has chosen.
//
// The json tags name the fields in the YAML too: the codec encodes through
// JSON so one set of tags governs both, rather than two sets to keep in step.
type Config struct {
	// Sections are the sections to draw, in the order to draw them. A section
	// that is not listed is not drawn and does not poll.
	Sections []string `json:"sections"`

	// Offered are the sections this file has been given the chance to show
	// (spec 106). A section that is on by default and not yet offered is put
	// in Sections at its place, once; one the person then hides stays hidden,
	// because it is offered from then on. Nil in a file written before this,
	// which had been offered the sections that existed then.
	Offered []string `json:"offered,omitempty"`

	// Arrangement is "stack", "grid" or "row".
	Arrangement string `json:"arrangement"`

	// Interfaces are the network interfaces the bandwidth section watches, as
	// files from before spec 046 carry them. Read through Bandwidth.Get, which
	// prefers the section's own entry; Bandwidth.Set writes both.
	Interfaces []string `json:"interfaces"`

	// Font and Mono are the panel's own faces: the interface family and the
	// monospace one.
	//
	// The panel's own, not the preferences window's. Empty means the family
	// chosen in Appearance, which is what a settings file written before
	// these existed carries.
	//
	// They are two settings and not one because the panel uses both, for the
	// reason the design system keeps them apart: a label is read as words and
	// a reading is read as a column, and a column needs every digit the same
	// width.
	Font string `json:"font"`
	Mono string `json:"mono"`

	// FontSize is the panel's text size, in points.
	//
	// The panel's own, not the preferences window's. They are read at
	// different distances — a panel from across a desk, a settings window at
	// arm's length — and a Fyne theme is application-wide, so the panel
	// carries a theme of its own to hold this.
	//
	// Zero means whatever the appearance says, which is what a settings file
	// written before this field existed carries.
	FontSize float32 `json:"fontSize"`

	// Opacity is how opaque the desktop panel is, as a percentage.
	//
	// It is only ever applied by the compositor, through the window rule:
	// nothing this process draws can be see-through, so this is a number
	// hayami keeps and KWin acts on. Zero means the default, which is what a
	// settings file written before this field existed carries.
	Opacity int `json:"opacity"`

	// HideForFullscreen is whether the desktop panel hides while a full-screen
	// app is in front on its monitor (spec 051): a browser in full screen, a
	// game in windowed or borderless full screen. Nil means on, which is what
	// a settings file written before this field existed carries: a panel over
	// a full-screen app is never wanted. Windows only; KWin already covers the
	// panel with an active full-screen window.
	HideForFullscreen *bool `json:"hideForFullscreen,omitempty"`

	// DrawerSide is the side the detail drawer opens on (spec 060): "right",
	// "left", or "auto" for whichever side of the panel the screen has room
	// on; or, in a column (spec 120), "below", "above", or "vertical" for
	// whichever of the two the screen has room on. Empty is auto, which is
	// what a settings file written before this field existed carries, and so
	// is a value an older build does not know.
	DrawerSide string `json:"drawerSide,omitempty"`

	// Dock is the side of the screen the panel is docked to (spec 121):
	// "left", "right", "top", "bottom", or "off" for a panel that floats. Empty is off, which
	// is what a settings file written before this field existed carries, and
	// so is a value an older build does not know.
	Dock string `json:"dock,omitempty"`

	// DockGap is how far below the top of the work area the docked panel
	// starts, for a desktop whose top panel draws below what it reserves.
	DockGap int `json:"dockGap,omitempty"`

	// DockScreen is the screen it is docked on: the one the panel was on when
	// Dock was turned on, by its connector's name on Plasma and its device's
	// path on Windows. Empty is the system's choice.
	DockScreen string `json:"dockScreen,omitempty"`

	// OpenDetails are the details whose drawers are out, in the order they
	// were opened, Filled whether they fill the room beside a floating panel,
	// and Tucked whether it is tucked into its corner (spec 121 R21). They
	// are how the panel last was, as its position is, and not choices a
	// preferences page offers.
	OpenDetails []OpenDetail `json:"openDetails,omitempty"`
	Filled      bool         `json:"filled,omitempty"`
	Tucked      bool         `json:"tucked,omitempty"`

	// X and Y are where the panel last was, in the compositor's coordinates.
	//
	// Kept because a Wayland client cannot place itself and cannot read
	// where it is: both are the compositor's, and the only way to either is
	// a KWin script. A glance panel lives in one corner of one screen and
	// being asked to put it there again at every login is the friction that
	// makes a thing not worth running.
	//
	// Placed is the marker for "we have a position", because zero is a
	// legal coordinate -- the top-left corner of the leftmost screen -- and
	// a settings file written before these existed has to mean "no".
	X      int  `json:"x"`
	Y      int  `json:"y"`
	Placed bool `json:"placed"`

	// LHM is where LibreHardwareMonitor serves its sensor tree, which is where
	// the processor's temperature comes from on Windows (spec 036). Empty is
	// its default address, http://127.0.0.1:8085/data.json, which is what a
	// settings file written before this field existed carries. Settings file
	// only: it is set once, to match a port changed in LibreHardwareMonitor,
	// and a preferences page for one address would be a page for nobody.
	LHM string `json:"lhm,omitempty"`

	// LHM above is the cooler's setting as files from before spec 046 carry
	// it; read it through Cooler.Get.

	// SectionSettings are each section's own settings, by section key, each
	// decoded by the Setting the section declares (sections.go, spec 046).
	SectionSettings map[string]json.RawMessage `json:"sectionSettings,omitempty"`
}

// OpenDetail names a detail that was out: its section's key and its own ID.
type OpenDetail struct {
	Section string `json:"section"`
	Detail  string `json:"detail"`
}

// Position is where the panel last was, and whether it has ever been told.
func (c Config) Position() (x, y int, ok bool) { return c.X, c.Y, c.Placed }

// WithPosition is the config with a new position remembered.
func (c Config) WithPosition(x, y int) Config {
	c.X, c.Y, c.Placed = x, y, true
	return c
}

// FontSizeOr is the panel's text size, falling back to the appearance's when
// the panel has not been given one of its own.
//
// Zero is not a legal size, so it is the marker for "not set" — which is what
// every settings file written before this field existed has.
func (c Config) FontSizeOr(appearance float32) float32 {
	if c.FontSize <= 0 {
		return appearance
	}
	return c.FontSize
}

// PanelAppearance is the appearance the panel draws in: the one chosen in
// Appearance, with whatever the panel has been given of its own laid over it.
//
// A field the panel has not been given falls through to the appearance, so a
// panel that has only been given a size still follows the scheme and the faces
// the user picked for everything else.
func (c Config) PanelAppearance(a fdtheme.Appearance) fdtheme.Appearance {
	if c.Font != "" {
		a.Font = c.Font
	}
	if c.Mono != "" {
		a.Mono = c.Mono
	}
	a.TextSize = c.FontSizeOr(a.TextSize)
	return a
}

// The sides a drawer can be told to open on.
const (
	DrawerAuto  = "auto"
	DrawerRight = "right"
	DrawerLeft  = "left"
	// DrawerVertical chooses above or below by the room, DrawerBelow and
	// DrawerAbove name one: the drawers in a column (spec 120).
	DrawerVertical = "vertical"
	DrawerBelow    = "below"
	DrawerAbove    = "above"
)

// DrawerSides are the sides in the order a chooser lists them.
func DrawerSides() []string {
	return []string{DrawerAuto, DrawerRight, DrawerLeft, DrawerVertical, DrawerBelow, DrawerAbove}
}

// DrawerSideOrDefault is DrawerSide with the unset and the unknown resolved:
// auto.
func (c Config) DrawerSideOrDefault() string {
	switch c.DrawerSide {
	case DrawerRight, DrawerLeft, DrawerVertical, DrawerBelow, DrawerAbove:
		return c.DrawerSide
	}
	return DrawerAuto
}

// The sides the panel can be docked to.
const (
	DockOff   = "off"
	DockLeft  = "left"
	DockRight = "right"
	// DockTop and DockBottom open the drawers beside the cards.
	DockTop    = "top"
	DockBottom = "bottom"
)

// MaxDockGap is the largest gap the preferences offer.
const MaxDockGap = 40

// Docks are the choices of Dock in the order a chooser lists them.
func Docks() []string { return []string{DockOff, DockLeft, DockRight, DockTop, DockBottom} }

// DockOrOff is Dock with the unset and the unknown resolved: off.
func (c Config) DockOrOff() string {
	switch c.Dock {
	case DockLeft, DockRight, DockTop, DockBottom:
		return c.Dock
	}
	return DockOff
}

// DockGapOrDefault is DockGap held to what the preferences offer: a file edited
// by hand does not put the panel off its screen.
func (c Config) DockGapOrDefault() int { return min(max(0, c.DockGap), MaxDockGap) }

// HidesForFullscreen is HideForFullscreen with the unset nil resolved: on.
func (c Config) HidesForFullscreen() bool {
	return c.HideForFullscreen == nil || *c.HideForFullscreen
}

// WithHideForFullscreen is the config with the full-screen hiding set.
func (c Config) WithHideForFullscreen(on bool) Config {
	c.HideForFullscreen = &on
	return c
}

// OpacityOrDefault is the opacity to use, resolving the unset zero.
//
// Zero is not a legal opacity — an invisible panel is not a setting anyone
// chose — so it is the marker for "not set", which is what every settings
// file written before this field existed has.
func (c Config) OpacityOrDefault() int {
	if c.Opacity <= 0 || c.Opacity > 100 {
		return desktop.DefaultOpacity
	}
	return c.Opacity
}

// Default is what a machine with no settings file gets: everything that exists
// so far, stacked, and no interfaces -- the bandwidth section stays dark until
// the user names one, because guessing an interface would be this program
// deciding what is interesting about someone's network.
func Default() Config {
	return Config{
		Sections:    view.DefaultSections(),
		Arrangement: "stack",
		Opacity:     desktop.DefaultOpacity,
	}
}

// Path is where the settings live: $XDG_CONFIG_HOME/hayami/settings.yaml, or
// ~/.config/hayami/settings.yaml.
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("finding the configuration directory: %w", err)
	}
	return filepath.Join(dir, "hayami", "settings.yaml"), nil
}

// Store is the settings file and the program's view of it.
type Store struct {
	store *settings.Store
}

// Open reads the settings at a path, creating nothing until something is set.
//
// A file that does not parse is not an error here. The library returns the
// store anyway and refuses to save over a file nobody could read; the panel
// draws on defaults and says so, because a panel that would not start could
// not be fixed from the pane it failed in. Unreadable carries the reason.
func Open(path string) (*Store, error) {
	s, err := settings.Open(path)
	var parse *settings.ParseError
	if err != nil && !errors.As(err, &parse) {
		return nil, fmt.Errorf("opening the settings: %w", err)
	}
	return &Store{store: s}, nil
}

// Config is the program's settings, with a default for every field the file
// does not carry. A file that cannot be parsed yields the defaults and the
// error is available from Unreadable, so the panel draws rather than refusing
// to start over a stray tab character.
func (s *Store) Config() Config {
	c := Default()
	s.store.Get(Key, &c)
	if c.Arrangement == "" {
		c.Arrangement = "stack"
	}
	c.offer()
	return c
}

// sectionsBeforeOffering are the sections every settings file had been
// offered before Offered existed (spec 106): the ones there were.
var sectionsBeforeOffering = []string{"bandwidth", "usage", "cooler", "peripherals"}

/*
offer puts each section that is on by default and has not been offered into
Sections at its place in view.Sections, and marks it offered (spec 106): the
clock, at the top, once. It changes nothing on disk until the settings are
next saved, and is the same on every read until then.
*/
func (c *Config) offer() {
	if c.Offered == nil {
		c.Offered = slices.Clone(sectionsBeforeOffering)
	}
	for i, info := range view.Sections() {
		if !info.Default || slices.Contains(c.Offered, info.Key) {
			continue
		}
		c.Offered = append(c.Offered, info.Key)
		if c.Shows(info.Key) {
			continue
		}
		c.Sections = slices.Insert(slices.Clone(c.Sections), min(i, len(c.Sections)), info.Key)
	}
}

// SetConfig writes the settings back.
func (s *Store) SetConfig(c Config) error {
	if err := s.store.Set(Key, c); err != nil {
		return fmt.Errorf("saving the settings: %w", err)
	}
	return nil
}

// Unreadable reports a settings file that could not be parsed, so a program
// can say so rather than silently running on defaults and losing the file on
// its next save.
func (s *Store) Unreadable() error {
	//nolint:wrapcheck // the library's message names the file and the line,
	// which is the whole point of showing it to someone.
	return s.store.Unreadable()
}

// Settings is the store underneath, for the parts of the settings file this
// package does not own.
//
// The design system keeps the appearance — scheme, fonts, text size, scale —
// in its own section of the same file, and reads and writes it through this
// type. hayami neither parses nor validates any of it; it hands the store
// over and lets the library do both.
func (s *Store) Settings() *settings.Store { return s.store }

// Flush writes any pending change now, without giving the store up.
func (s *Store) Flush() error {
	if err := s.store.Flush(); err != nil {
		return fmt.Errorf("writing the settings: %w", err)
	}
	return nil
}

/*
Close writes any pending change and stops the store writing on its own.

For a program about to exit, which is the case this was missing. A change
made in the last moments -- the position the compositor reported as the
window went away is the one that matters here -- is in the store's memory with
a write scheduled a second later, and the process does not last a second. The
panel lost the position it had just been moved to, every time, and the only
reason the setting ever reached disk was that the panel usually sat still for
longer than the timer.
*/
func (s *Store) Close() error {
	if err := s.store.Close(); err != nil {
		return fmt.Errorf("writing the settings: %w", err)
	}
	return nil
}

// ParseArrangement is the configured arrangement, or an error naming what the
// user typed when it is not one.
func (c Config) ParseArrangement() (view.Arrangement, error) {
	return view.ParseArrangement(c.Arrangement)
}

// Shows reports whether a section key is one the user asked for.
func (c Config) Shows(key string) bool {
	for _, k := range c.Sections {
		if k == key {
			return true
		}
	}
	return false
}
