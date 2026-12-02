package main

// Spike S3: the window docks as an AppBar. The shell keeps the strip out of
// the work area for as long as the AppBar is registered.

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
	"fyne.io/fyne/v2/driver/desktop"
)

var (
	shell32  = syscall.NewLazyDLL("shell32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")
	appBar   = shell32.NewProc("SHAppBarMessage")
	setPos   = user32.NewProc("SetWindowPos")
	getRect  = user32.NewProc("GetWindowRect")
	monFrom  = user32.NewProc("MonitorFromWindow")
	monInfo  = user32.NewProc("GetMonitorInfoW")
	dpiFor   = user32.NewProc("GetDpiForWindow")
	regMsg   = user32.NewProc("RegisterWindowMessageW")
	topmost  = ^uintptr(0) // HWND_TOPMOST (-1)
	dockEdge string
	dockZone int
	dockTop  int
	hwnd     uintptr
	strip    rect
	last     string
)

const (
	abmNew      = 0
	abmRemove   = 1
	abmQueryPos = 2
	abmSetPos   = 3
	abeLeft     = 0
	abeRight    = 2

	swpNoSize     = 0x0001
	swpNoActivate = 0x0010
)

type rect struct{ L, T, R, B int32 }

type appBarData struct {
	Size     uint32
	Wnd      uintptr
	Callback uint32
	Edge     uint32
	Rc       rect
	Param    uintptr
}

type monitorInfo struct {
	Size  uint32
	Mon   rect
	Work  rect
	Flags uint32
}

func beforeWindow(edge string, zone, top int, _ string) {
	dockEdge, dockZone, dockTop = edge, zone, top
}

// newWindow is a splash window: no titlebar, as the panel has none.
func newWindow(a fyne.App) fyne.Window {
	if d, ok := a.Driver().(desktop.Driver); ok {
		return d.CreateSplashWindow()
	}
	return a.NewWindow("dock demo")
}

func scale() float64 {
	if dpi, _, _ := dpiFor.Call(hwnd); dpi != 0 {
		return float64(dpi) / 96
	}
	return 1
}

func data() appBarData {
	d := appBarData{Wnd: hwnd, Edge: abeRight}
	d.Size = uint32(unsafe.Sizeof(d))
	if dockEdge == "left" {
		d.Edge = abeLeft
	}
	return d
}

// afterShow registers the AppBar and reserves the strip.
func afterShow(w fyne.Window) {
	nw, ok := w.(driver.NativeWindow)
	if !ok {
		last = "no native window"
		return
	}
	nw.RunNative(func(ctx any) {
		if c, ok := ctx.(driver.WindowsWindowContext); ok {
			hwnd = c.HWND
		}
	})
	if hwnd == 0 {
		last = "no HWND"
		return
	}

	name, _ := syscall.UTF16PtrFromString("hayami-dockdemo-appbar")
	msg, _, _ := regMsg.Call(uintptr(unsafe.Pointer(name)))
	d := data()
	d.Callback = uint32(msg)
	ok1, _, _ := appBar.Call(abmNew, uintptr(unsafe.Pointer(&d)))

	var mi monitorInfo
	mi.Size = uint32(unsafe.Sizeof(mi))
	mon, _, _ := monFrom.Call(hwnd, 2)
	monInfo.Call(mon, uintptr(unsafe.Pointer(&mi)))

	px := int32(float64(dockZone) * scale())
	d = data()
	d.Rc = mi.Mon
	if dockEdge == "left" {
		d.Rc.R = d.Rc.L + px
	} else {
		d.Rc.L = d.Rc.R - px
	}
	appBar.Call(abmQueryPos, uintptr(unsafe.Pointer(&d)))
	asked := d.Rc
	// The shell may move the rectangle off another AppBar or the taskbar;
	// keep its width ours.
	if dockEdge == "left" {
		d.Rc.R = d.Rc.L + px
	} else {
		d.Rc.L = d.Rc.R - px
	}
	appBar.Call(abmSetPos, uintptr(unsafe.Pointer(&d)))
	strip = d.Rc
	last = fmt.Sprintf("ABM_NEW=%d query=%v set=%v monitor=%v work-before=%v scale=%.2f",
		ok1, asked, strip, mi.Mon, mi.Work, scale())
	place()
	// The shell applies the new work area after ABM_SETPOS returns and moves
	// a window lying outside it back in; place it again once that is done.
	// The real thing answers ABN_POSCHANGED instead.
	time.AfterFunc(time.Second, func() { fyne.Do(place) })
}

// place moves the window into the strip's top corner, keeping its size, so
// a wider window reaches over the windows beside the strip.
func place() {
	if hwnd == 0 {
		return
	}
	var r rect
	getRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	width := r.R - r.L
	x := strip.L
	if dockEdge != "left" {
		x = strip.R - width
	}
	y := strip.T + int32(float64(dockTop)*scale())
	setPos.Call(hwnd, topmost, uintptr(x), uintptr(y), 0, 0, swpNoSize|swpNoActivate)
}

func afterResize(fyne.Window) { place() }

func onQuit() {
	if hwnd == 0 {
		return
	}
	d := data()
	appBar.Call(abmRemove, uintptr(unsafe.Pointer(&d)))
}

func report() string { return last }
