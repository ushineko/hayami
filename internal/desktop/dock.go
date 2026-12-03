package desktop

import (
	"fmt"
	"os"
	"strings"
)

// layerShellEnv is the variable the GLFW fork (github.com/ushineko/glfw)
// reads when the first window is made: EDGE:ZONE:GAP:SCREEN. With it the
// window is a layer surface docked to that edge; without it GLFW is as it was.
const layerShellEnv = "GLFW_WAYLAND_LAYER_SHELL"

// CanDock reports whether the panel can be docked to a side of the screen
// here (spec 121 R2). A variable, so a test of a page that offers it does not
// depend on the desktop it runs on.
var CanDock = canDock

/*
Dock asks for the next window made to be docked to an edge, gap from the top
of the work area (from its bottom, at the bottom edge), on the named screen,
or on the compositor's choice when screen is empty. The strip it reserves is
as deep as the window, and follows it. It is called before the panel's window
is shown, and no other window may be shown first.
*/
func Dock(edge string, gap int, screen string) error {
	// The fields are separated by colons, and a screen's name is the last.
	if err := os.Setenv(layerShellEnv, fmt.Sprintf("%s:auto:%d:%s", edge, gap, screen)); err != nil {
		return fmt.Errorf("asking for a docked window: %w", err)
	}
	// Only a native Wayland window can be a layer surface.
	if err := os.Setenv("FYNE_PLATFORM", "wayland"); err != nil {
		return fmt.Errorf("asking for a Wayland window: %w", err)
	}
	return nil
}

// Undocked is an environment without Dock's request, for a panel that starts
// itself again: whether it docks is the settings' to say.
func Undocked(env []string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		if !strings.HasPrefix(kv, layerShellEnv+"=") {
			out = append(out, kv)
		}
	}
	return out
}
