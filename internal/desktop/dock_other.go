//go:build !linux

package desktop

// canDock is false: the panel docks through a Wayland compositor's layer
// shell, and the AppBar that does it on Windows is not built yet (spec 121
// R19).
func canDock() bool { return false }
