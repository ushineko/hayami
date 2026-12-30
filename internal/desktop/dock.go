package desktop

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"
)

// layerShellEnv is the variable the GLFW fork (github.com/ushineko/glfw)
// reads when the first window is made: EDGE:ZONE:GAP:SCREEN. With it the
// window is a layer surface docked to that edge; without it GLFW is as it was.
const layerShellEnv = "GLFW_WAYLAND_LAYER_SHELL"

// platformEnv is the variable Fyne chooses Wayland or X11 by, and
// platformBefore what it was before Dock set it.
const platformEnv = "FYNE_PLATFORM"

var (
	platformBefore string
	platformWasSet bool
)

// CanDock reports whether the panel can be docked to a side of the screen
// here (spec 121 R2). A variable, so a test of a page that offers it does not
// depend on the desktop it runs on.
var CanDock = canDock

// ErrNoDock is a session whose compositor answered that a window cannot be
// docked in it.
var ErrNoDock = errors.New("this session's compositor offers no layer shell a window can dock with")

// AwaitDock is CanDock for a panel that is starting and is set to dock (spec
// 129): a compositor slow to answer is waited for, up to wait, and one that
// never does is an error that says so, apart from one that cannot (ErrNoDock).
func AwaitDock(wait time.Duration) error { return awaitDock(wait) }

/*
Dock asks for the next window made to be docked to an edge, gap from the top
of the work area (from its bottom, at the bottom edge), on the named screen,
or on the compositor's choice when screen is empty. The strip it reserves is
as deep as the window, and follows it. Windows is not asked this way: there
the design system docks a window that is already made.

It is called before any window is made,
since the toolkit chooses its platform at the first, and the panel's is the
first shown.
*/
func Dock(edge string, gap int, screen string) error {
	// A name no screen can have, from a settings file edited by hand, is the
	// compositor's choice and not a panel that cannot start.
	if strings.ContainsFunc(screen, unicode.IsControl) {
		screen = ""
	}
	platformBefore, platformWasSet = os.LookupEnv(platformEnv)
	// The fields are separated by colons, and a screen's name is the last.
	if err := os.Setenv(layerShellEnv, fmt.Sprintf("%s:auto:%d:%s", edge, gap, screen)); err != nil {
		return fmt.Errorf("asking for a docked window: %w", err)
	}
	// Only a native Wayland window can be a layer surface.
	if err := os.Setenv(platformEnv, "wayland"); err != nil {
		return fmt.Errorf("asking for a Wayland window: %w", err)
	}
	return nil
}

// Undocked is an environment as it was before Dock's request, for a panel that
// starts itself again: whether it docks is the settings' to say.
func Undocked(env []string) []string {
	out := make([]string, 0, len(env))
	docked := false
	for _, kv := range env {
		if strings.HasPrefix(kv, layerShellEnv+"=") {
			docked = true
			continue
		}
		out = append(out, kv)
	}
	if !docked {
		return out
	}
	out = slices.DeleteFunc(out, func(kv string) bool { return strings.HasPrefix(kv, platformEnv+"=") })
	if platformWasSet {
		out = append(out, platformEnv+"="+platformBefore)
	}
	return out
}
