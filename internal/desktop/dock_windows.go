package desktop

import "time"

// canDock is true: the design system docks the window as an AppBar (spec 121
// R19), which every Windows has.
func canDock() bool { return true }

func awaitDock(time.Duration) error { return nil }
