//go:build !linux

package desktop

// WorkAroundExplicitSync does nothing: egl-wayland2 is NVIDIA's library for
// Wayland, which only the Linux panel draws through (spec 122).
func WorkAroundExplicitSync() bool { return false }
