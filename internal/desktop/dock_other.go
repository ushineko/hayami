//go:build !linux && !windows

package desktop

// canDock is false: the panel docks through a Wayland compositor's layer
// shell, or on Windows as an AppBar (spec 121).
func canDock() bool { return false }
