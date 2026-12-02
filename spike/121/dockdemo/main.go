// dockdemo is spike 121's small example: a Fyne window docked to a screen
// edge, as a layer surface through the patched GLFW on Plasma and as an
// AppBar on Windows.
//
//	dockdemo -edge right -zone 240 -top 0
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	edge := flag.String("edge", "right", "right or left")
	zone := flag.Int("zone", 240, "reserved strip, in logical units; 0 floats over windows")
	top := flag.Int("top", 0, "gap below the top of the work area, in logical units")
	output := flag.String("output", "", "screen to dock on, by connector name (Plasma); empty lets the compositor choose")
	flag.Parse()

	beforeWindow(*edge, *zone, *top, *output)

	a := app.NewWithID("io.ushineko.dockdemo")
	w := newWindow(a)
	w.SetPadded(true)

	const width = 240
	short, tall := float32(320), float32(700)
	wide, high := false, false
	size := func() fyne.Size {
		s := fyne.NewSize(width, short)
		if wide {
			s.Width = 2 * width
		}
		if high {
			s.Height = tall
		}
		return s
	}
	resize := func() {
		w.Resize(size())
		// The window moves itself on Windows; give the resize a moment to land.
		time.AfterFunc(150*time.Millisecond, func() { fyne.Do(func() { afterResize(w) }) })
	}

	clock := widget.NewLabel("")
	go func() {
		for {
			now := time.Now().Format("15:04:05")
			fyne.Do(func() { clock.SetText(now) })
			time.Sleep(time.Second)
		}
	}()

	typed := widget.NewLabel("Typed: (nothing)")
	entry := widget.NewEntry()
	entry.SetPlaceHolder("click and type here")
	entry.OnChanged = func(s string) { typed.SetText("Typed: " + s) }

	var widen, heighten *widget.Button
	widen = widget.NewButton("Widen (overlay)", func() {
		wide = !wide
		if wide {
			widen.SetText("Narrow")
		} else {
			widen.SetText("Widen (overlay)")
		}
		resize()
	})
	heighten = widget.NewButton("Taller", func() {
		high = !high
		if high {
			heighten.SetText("Shorter")
		} else {
			heighten.SetText("Taller")
		}
		resize()
	})
	hide := widget.NewButton("Hide for 3 s", func() {
		w.Hide()
		time.AfterFunc(3*time.Second, func() { fyne.Do(func() { w.Show(); afterResize(w) }) })
	})
	quit := widget.NewButton("Quit", func() { onQuit(); a.Quit() })

	w.SetContent(container.NewVBox(
		widget.NewLabelWithStyle("Docked "+*edge, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel(fmt.Sprintf("strip %d units %s", *zone, *output)),
		clock,
		entry,
		typed,
		widen,
		heighten,
		hide,
		quit,
	))
	w.Resize(size())
	w.Show()
	time.AfterFunc(500*time.Millisecond, func() {
		fyne.Do(func() {
			afterShow(w)
			if r := report(); r != "" {
				exe, _ := os.Executable()
				_ = os.WriteFile(filepath.Join(filepath.Dir(exe), "dockdemo.txt"), []byte(r+"\n"), 0o600)
			}
		})
	})
	a.Run()
	onQuit()
}
