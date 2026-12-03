package desktop

// canDock is true: the design system docks the window as an AppBar (spec 121
// R19), which every Windows has.
func canDock() bool { return true }
