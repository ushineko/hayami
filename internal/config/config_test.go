package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ushineko/hayami/internal/config"
	"github.com/ushineko/hayami/internal/desktop"
	"github.com/ushineko/hayami/internal/view"
)

func open(t *testing.T, body string) (*config.Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.yaml")
	if body != "" {
		require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	}
	s, err := config.Open(path)
	require.NoError(t, err)
	return s, path
}

func TestAMachineWithNoSettingsFileGetsTheDefaults(t *testing.T) {
	s, _ := open(t, "")

	c := s.Config()

	assert.Equal(t, []string{"clock", "bandwidth", "usage", "cooler", "peripherals"}, c.Sections)
	assert.Equal(t, "stack", c.Arrangement)
	assert.Empty(t, c.Interfaces,
		"guessing an interface would be this program deciding what is interesting about someone's network")
}

// The file is YAML because a person opens it. If this ever writes JSON, the
// codec registration has been lost and nobody will notice from the program.
func TestTheSettingsFileIsYamlAPersonCanRead(t *testing.T) {
	s, path := open(t, "")

	require.NoError(t, s.SetConfig(config.Config{
		Sections:    []string{"bandwidth"},
		Arrangement: "row",
		Interfaces:  []string{"eth0"},
	}))
	require.NoError(t, s.Flush())

	body, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(body), "arrangement: row")
	assert.NotContains(t, string(body), `"arrangement"`, "this is JSON, not YAML")
}

// Two binaries at different versions read this file. A save that dropped the
// key the other one had set would lose a user's setting silently, which is
// the failure the library's store exists to prevent.
func TestASectionThisBuildDoesNotKnowSurvivesASave(t *testing.T) {
	s, path := open(t, "hayami:\n    arrangement: grid\nsomethingelse:\n    kept: yes\n")

	require.NoError(t, s.SetConfig(config.Config{Arrangement: "row"}))
	require.NoError(t, s.Flush())

	body, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(body), "somethingelse")
	assert.Contains(t, string(body), "kept")
}

// A stray tab in a hand-edited file must not stop the panel. It draws on
// defaults and says so, because a panel that refused to start could not be
// fixed from the pane it failed in.
func TestAnUnreadableFileYieldsDefaultsAndAnError(t *testing.T) {
	s, _ := open(t, "hayami: [this is not a mapping\n")

	assert.Error(t, s.Unreadable())
	assert.Equal(t, config.Default().Arrangement, s.Config().Arrangement)
}

func TestTheArrangementIsReadFromTheFile(t *testing.T) {
	s, _ := open(t, "hayami:\n    arrangement: grid\n")

	a, err := s.Config().ParseArrangement()

	require.NoError(t, err)
	assert.Equal(t, view.ArrangeGrid, a)
}

// Spec 120 R1. The drawer side is one of six, read from the file; empty and
// unknown are auto, so a file from before this spec, or from a later build,
// opens the drawers beside the cards.
func TestTheDrawerSideIsOneOfSix(t *testing.T) {
	assert.Equal(t, []string{"auto", "right", "left", "vertical", "below", "above"}, config.DrawerSides())
	for _, side := range config.DrawerSides() {
		s, _ := open(t, "hayami:\n    drawerSide: "+side+"\n")
		assert.Equal(t, side, s.Config().DrawerSideOrDefault())
	}
	for _, side := range []string{"", "sideways", "Below"} {
		assert.Equal(t, config.DrawerAuto, config.Config{DrawerSide: side}.DrawerSideOrDefault(), side)
	}
}

func TestAHiddenSectionIsOneTheSettingsDoNotName(t *testing.T) {
	c := config.Config{Sections: []string{"bandwidth"}}

	assert.True(t, c.Shows("bandwidth"))
	assert.False(t, c.Shows("cooler"))
}

// AC8. The opacity round-trips through the settings file.
func TestTheOpacityRoundTrips(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.yaml")

	s, err := config.Open(path)
	require.NoError(t, err)

	c := s.Config()
	c.Opacity = 70
	require.NoError(t, s.SetConfig(c))
	require.NoError(t, s.Flush())

	again, err := config.Open(path)
	require.NoError(t, err)
	assert.Equal(t, 70, again.Config().Opacity)
	assert.Equal(t, 70, again.Config().OpacityOrDefault())
}

// AC8. A settings file written before this field existed gets the default
// rather than an invisible panel.
//
// Zero is not a legal opacity, so it is the marker for "not set" — which is
// what every file written before spec 010 carries.
func TestASettingsFileWithNoOpacityGetsTheDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.yaml")
	require.NoError(t, os.WriteFile(path,
		[]byte("hayami:\n    sections:\n        - usage\n"), 0o600))

	s, err := config.Open(path)
	require.NoError(t, err)

	// The store merges the file over Default(), so an old file comes back
	// carrying the default rather than a zero. That is the better behaviour
	// and is what this asserts; OpacityOrDefault is the guard for the case
	// the merge cannot catch, which is a file that names 0 outright.
	assert.Equal(t, desktop.DefaultOpacity, s.Config().Opacity)
	assert.Equal(t, desktop.DefaultOpacity, s.Config().OpacityOrDefault())
}

// An opacity outside the range is not honoured: a panel nobody can see is not
// a setting anyone chose.
func TestAnImpossibleOpacityFallsBackToTheDefault(t *testing.T) {
	for _, v := range []int{-10, 0, 101, 1000} {
		c := config.Config{Opacity: v}
		assert.Equal(t, desktop.DefaultOpacity, c.OpacityOrDefault(), "at %d", v)
	}
}

// The panel keeps a text size of its own, separate from the appearance's.
//
// A Fyne theme is application-wide, so without this the panel and the
// preferences window would share a size — and they are read at different
// distances.
func TestThePanelKeepsItsOwnFontSize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.yaml")

	s, err := config.Open(path)
	require.NoError(t, err)

	c := s.Config()
	c.FontSize = 9
	require.NoError(t, s.SetConfig(c))
	require.NoError(t, s.Flush())

	again, err := config.Open(path)
	require.NoError(t, err)
	assert.InDelta(t, 9, again.Config().FontSize, 0.01)
}

// Unset means "whatever the appearance says", which is what every settings
// file written before the field existed carries.
func TestAnUnsetFontSizeFollowsTheAppearance(t *testing.T) {
	assert.InDelta(t, 14, config.Config{}.FontSizeOr(14), 0.01)
	assert.InDelta(t, 14, config.Config{FontSize: 0}.FontSizeOr(14), 0.01)
	assert.InDelta(t, 14, config.Config{FontSize: -3}.FontSizeOr(14), 0.01)
	assert.InDelta(t, 9, config.Config{FontSize: 9}.FontSizeOr(14), 0.01)
}

/*
A change is on disk after Close, and nothing writes after it.

The panel sets its position from a compositor callback as the window goes
away, and a scheduled write does not outlive the process. Nothing called
anything on the way out, so the setting reached disk only when the panel had
been left alone for longer than the store's quiet second -- which is most of
the time, and is why this was not obvious.
*/
func TestAChangeMadeOnTheWayOutIsOnDisk(t *testing.T) {
	s, path := open(t, "")

	require.NoError(t, s.SetConfig(s.Config().WithPosition(12, 34)))
	require.NoError(t, s.Close())

	again, err := config.Open(path)
	require.NoError(t, err)
	x, y, ok := again.Config().Position()
	require.True(t, ok, "the position was not written")
	assert.Equal(t, 12, x)
	assert.Equal(t, 34, y)
}

// Closing twice is not an error: a program with a window-closed path and a
// signal path must be able to go through both.
func TestClosingTheStoreTwiceIsNotAnError(t *testing.T) {
	s, _ := open(t, "")

	require.NoError(t, s.SetConfig(s.Config().WithPosition(1, 2)))
	require.NoError(t, s.Close())
	require.NoError(t, s.Close())
}

// Spec 051. Hiding while a full-screen app is in front is on unless turned
// off: a settings file written before it existed carries nothing, and nothing
// is on. Turned off, it stays off across a restart.
func TestHidingForAFullScreenAppIsOnUnlessTurnedOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.yaml")
	require.NoError(t, os.WriteFile(path,
		[]byte("hayami:\n    sections:\n        - usage\n"), 0o600))

	s, err := config.Open(path)
	require.NoError(t, err)
	assert.True(t, s.Config().HidesForFullscreen(), "a file without the setting hides for a full-screen app")

	require.NoError(t, s.SetConfig(s.Config().WithHideForFullscreen(false)))
	require.NoError(t, s.Flush())
	again, err := config.Open(path)
	require.NoError(t, err)
	assert.False(t, again.Config().HidesForFullscreen(), "turned off, it came back on after a restart")

	require.NoError(t, again.SetConfig(again.Config().WithHideForFullscreen(true)))
	assert.True(t, again.Config().HidesForFullscreen())
}

// Spec 106 R1. A file from before the clock gets it at the top, once: the
// person's own order is kept under it, and a section they had hidden stays
// hidden.
func TestAnOldFileIsOfferedTheClockAtTheTop(t *testing.T) {
	s, path := open(t, "hayami:\n  sections: [cooler, bandwidth]\n")
	c := s.Config()
	assert.Equal(t, []string{"clock", "cooler", "bandwidth"}, c.Sections,
		"the clock not at the top, or the person's order or choice changed")
	assert.Contains(t, c.Offered, "clock")
	require.NoError(t, s.SetConfig(c))
	require.NoError(t, s.Flush())

	again, err := config.Open(path)
	require.NoError(t, err)
	assert.Equal(t, []string{"clock", "cooler", "bandwidth"}, again.Config().Sections, "offered twice")
}

// Spec 106 R1. A person who hides or moves the clock keeps their choice: it
// has been offered, and is not offered again.
func TestAHiddenClockStaysHidden(t *testing.T) {
	s, path := open(t, "hayami:\n  sections: [cooler]\n")
	c := s.Config()
	c.Sections = []string{"cooler"}
	require.NoError(t, s.SetConfig(c))
	require.NoError(t, s.Flush())

	again, err := config.Open(path)
	require.NoError(t, err)
	assert.Equal(t, []string{"cooler"}, again.Config().Sections, "a hidden clock came back")

	c = again.Config()
	c.Sections = []string{"cooler", "clock"}
	require.NoError(t, again.SetConfig(c))
	require.NoError(t, again.Flush())
	third, err := config.Open(path)
	require.NoError(t, err)
	assert.Equal(t, []string{"cooler", "clock"}, third.Config().Sections, "a moved clock was moved back")
}

// Spec 121 R1, R3. Dock is off or one of the four edges, and anything else is
// off; a gap that is unset or negative is none.
func TestDockIsOffUnlessItNamesAnEdge(t *testing.T) {
	for dock, want := range map[string]string{
		"": config.DockOff, "off": config.DockOff, "middle": config.DockOff,
		"left": config.DockLeft, "right": config.DockRight,
		"top": config.DockTop, "bottom": config.DockBottom,
	} {
		assert.Equal(t, want, config.Config{Dock: dock}.DockOrOff(), dock)
	}
	for gap, want := range map[int]int{-3: 0, 0: 0, 8: 8, 90000: config.MaxDockGap} {
		assert.Equal(t, want, config.Config{DockGap: gap}.DockGapOrDefault())
	}
}
