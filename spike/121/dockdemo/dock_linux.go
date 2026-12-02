package main

import (
	"fmt"
	"os"

	"fyne.io/fyne/v2"
)

// beforeWindow docks through the patched GLFW: the switch is read when the
// window is made.
func beforeWindow(edge string, zone, top int, output string) {
	os.Setenv("GLFW_SPIKE_LAYER", fmt.Sprintf("%s:%d:%d:%s", edge, zone, top, output))
	os.Setenv("FYNE_PLATFORM", "wayland")
}

func newWindow(a fyne.App) fyne.Window { return a.NewWindow("dock demo") }

func afterShow(fyne.Window)   {}
func afterResize(fyne.Window) {}
func onQuit()                 {}
func report() string          { return "" }
