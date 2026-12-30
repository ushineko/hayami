package desktop

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// The protocol a docked window is made with, and the version that has
// set_exclusive_edge: without it a window anchored to a corner reserves
// nothing.
const (
	layerShell        = "zwlr_layer_shell_v1"
	layerShellVersion = 5
)

// dockRetry is how long after a compositor failed to answer it is asked again.
const dockRetry = 100 * time.Millisecond

// canDock asks the session's compositor whether it offers the layer shell.
func canDock() bool { return askDock(scriptWait) == nil }

// awaitDock asks until the compositor has answered, or for wait.
func awaitDock(wait time.Duration) error {
	end := time.Now().Add(wait)
	for {
		err := askDock(time.Until(end))
		if err == nil || errors.Is(err, ErrNoDock) || errors.Is(err, errWayland) {
			return err
		}
		if time.Until(end) <= dockRetry {
			return fmt.Errorf("the compositor did not say within %s whether a window can dock: %w", wait, err)
		}
		time.Sleep(dockRetry)
	}
}

// askDock asks once, for at most wait. The error is ErrNoDock when the answer
// was no.
func askDock(wait time.Duration) error {
	if strings.EqualFold(os.Getenv("FYNE_PLATFORM"), "x11") {
		return ErrNoDock
	}
	path := waylandSocket(os.Getenv)
	if path == "" {
		return ErrNoDock
	}
	end := time.Now().Add(wait)
	dialer := net.Dialer{Deadline: end}
	conn, err := dialer.DialContext(context.Background(), "unix", path)
	if err != nil {
		return fmt.Errorf("reaching the compositor: %w", err)
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(end); err != nil {
		return fmt.Errorf("asking the compositor: %w", err)
	}
	globals, err := waylandGlobals(conn)
	if err != nil {
		return err
	}
	if globals[layerShell] < layerShellVersion {
		return ErrNoDock
	}
	return nil
}

// waylandSocket is the compositor's socket, or empty outside a Wayland
// session.
func waylandSocket(getenv func(string) string) string {
	name := getenv("WAYLAND_DISPLAY")
	if name == "" || filepath.IsAbs(name) {
		return name
	}
	dir := getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, name)
}

var errWayland = errors.New("the compositor's answer was not understood")

/*
waylandGlobals asks a compositor what it offers: each interface and its
version. It is the first exchange every Wayland client makes, written out
here because this package is part of the terminal panel, which is built
without a display library: get_registry, then a sync, whose answer says every
global has been sent.
*/
func waylandGlobals(conn io.ReadWriter) (map[string]uint32, error) {
	const display, registry, callback = 1, 2, 3
	order := binary.NativeEndian
	var ask []byte
	for _, m := range [][3]uint32{
		{display, 12<<16 | 1, registry}, // wl_display.get_registry
		{display, 12 << 16, callback},   // wl_display.sync, opcode 0
	} {
		for _, word := range m {
			ask = order.AppendUint32(ask, word)
		}
	}
	if _, err := conn.Write(ask); err != nil {
		return nil, fmt.Errorf("asking the compositor: %w", err)
	}

	globals := map[string]uint32{}
	head := make([]byte, 8)
	for {
		if _, err := io.ReadFull(conn, head); err != nil {
			return nil, fmt.Errorf("reading the compositor's answer: %w", err)
		}
		object, word := order.Uint32(head), order.Uint32(head[4:])
		size, opcode := int(word>>16), word&0xffff
		if size < len(head) {
			return nil, errWayland
		}
		body := make([]byte, size-len(head))
		if _, err := io.ReadFull(conn, body); err != nil {
			return nil, fmt.Errorf("reading the compositor's answer: %w", err)
		}
		switch {
		case object == callback:
			return globals, nil
		case object == display && opcode == 0: // wl_display.error
			return nil, errWayland
		case object == registry && opcode == 0: // wl_registry.global
			// The name, the interface as a counted string with its NUL,
			// padded to four bytes, and the version.
			if len(body) < 12 {
				return nil, errWayland
			}
			n := int(order.Uint32(body[4:]))
			end := 8 + (n+3)/4*4
			if n < 1 || n > len(body) || end+4 > len(body) {
				return nil, errWayland
			}
			globals[string(body[8:8+n-1])] = order.Uint32(body[end:])
		}
	}
}
