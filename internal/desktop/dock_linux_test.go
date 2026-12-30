package desktop

import (
	"bytes"
	"encoding/binary"
	"io"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// message is one Wayland event as a compositor sends it.
func message(object, opcode uint32, body []byte) []byte {
	out := binary.NativeEndian.AppendUint32(nil, object)
	out = binary.NativeEndian.AppendUint32(out, uint32(8+len(body))<<16|opcode) //nolint:gosec // a test's few bytes
	return append(out, body...)
}

func global(name uint32, iface string, version uint32) []byte {
	body := binary.NativeEndian.AppendUint32(nil, name)
	body = binary.NativeEndian.AppendUint32(body, uint32(len(iface)+1)) //nolint:gosec // a test's few bytes
	body = append(body, iface...)
	body = append(body, 0)
	for len(body)%4 != 0 {
		body = append(body, 0)
	}
	return message(2, 0, binary.NativeEndian.AppendUint32(body, version))
}

// compositor listens as a session's compositor does and offers the layer
// shell at a version, or not at all at 0.
func compositor(t *testing.T, version uint32) {
	t.Helper()
	slowCompositor(t, version, 0, 0)
}

// slowCompositor is one that hangs up on the first callers it has, and takes
// its time to answer the next.
func slowCompositor(t *testing.T, version uint32, hangsUp int, takes time.Duration) {
	t.Helper()
	// Not t.TempDir: a socket's path may be no longer than 107 bytes.
	dir, err := os.MkdirTemp("", "wl")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	var lc net.ListenConfig
	l, err := lc.Listen(t.Context(), "unix", filepath.Join(dir, "wayland-9"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for range hangsUp {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			_ = conn.Close()
		}
		conn, err := l.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		if _, err := io.ReadFull(conn, make([]byte, 24)); err != nil {
			return
		}
		time.Sleep(takes)
		answer := global(1, "wl_compositor", 6)
		if version > 0 {
			answer = append(answer, global(2, layerShell, version)...)
		}
		_, _ = conn.Write(append(answer, message(3, 0, make([]byte, 4))...))
	}()
	t.Setenv("XDG_RUNTIME_DIR", dir)
	t.Setenv("WAYLAND_DISPLAY", "wayland-9")
	t.Setenv("FYNE_PLATFORM", "")
}

// Spec 121 R2. Docking is offered where the compositor has the layer shell at
// a version that reserves a strip for a corner, and nowhere else.
func TestDockingIsOfferedOnlyWithTheLayerShellAtVersionFive(t *testing.T) {
	for version, want := range map[uint32]bool{0: false, 4: false, 5: true, 6: true} {
		compositor(t, version)
		assert.Equal(t, want, canDock(), "layer shell version %d", version)
	}
}

// Spec 129 R1, R2. A panel that is starting waits for a compositor slower than
// a page of the preferences would, and tells one that cannot from one that did
// not say.
func TestAStartingPanelWaitsForTheCompositor(t *testing.T) {
	slowCompositor(t, 5, 0, scriptWait+200*time.Millisecond)
	require.NoError(t, awaitDock(5*time.Second), "slow to answer")

	slowCompositor(t, 5, 2, 0)
	require.NoError(t, awaitDock(5*time.Second), "hung up on twice")

	slowCompositor(t, 4, 0, 0)
	require.ErrorIs(t, awaitDock(5*time.Second), ErrNoDock)

	slowCompositor(t, 5, 0, time.Second)
	err := awaitDock(200 * time.Millisecond)
	require.ErrorContains(t, err, "did not say within 200ms")
	assert.NotErrorIs(t, err, ErrNoDock)
}

func TestDockingIsNotOfferedOnX11(t *testing.T) {
	compositor(t, 5)
	t.Setenv("FYNE_PLATFORM", "x11")
	assert.False(t, canDock(), "the panel was told to run on X11")

	t.Setenv("FYNE_PLATFORM", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	assert.False(t, canDock(), "there is no Wayland session")
}

// An answer cut short or malformed is an error, never a panic or a wait.
func TestAMalformedAnswerFromTheCompositorIsAnError(t *testing.T) {
	long := global(1, "wl_seat", 1)
	binary.NativeEndian.PutUint32(long[12:], 1<<31)
	for name, answer := range map[string][]byte{
		"nothing":           nil,
		"a short header":    {1, 2, 3},
		"a size of nothing": binary.NativeEndian.AppendUint32(binary.NativeEndian.AppendUint32(nil, 2), 0),
		"a short global":    message(2, 0, make([]byte, 4)),
		"too long a string": long,
		"an error":          message(1, 0, make([]byte, 12)),
	} {
		_, err := waylandGlobals(struct {
			io.Reader
			io.Writer
		}{bytes.NewReader(answer), io.Discard})
		assert.Error(t, err, name)
	}
}

// What the fork reads, and what a panel starting itself again leaves behind.
func TestTheDockRequestIsSetAndTakenOutAgain(t *testing.T) {
	t.Setenv(layerShellEnv, "")
	t.Setenv("FYNE_PLATFORM", "")
	require.NoError(t, Dock("right", 8, "DP-2"))
	assert.Equal(t, "right:auto:8:DP-2", os.Getenv(layerShellEnv))
	assert.Equal(t, "wayland", os.Getenv("FYNE_PLATFORM"))

	env := []string{"A=1", layerShellEnv + "=right:1:0:", "FYNE_PLATFORM=wayland", "B=2"}
	assert.Equal(t, []string{"A=1", "B=2", "FYNE_PLATFORM="}, Undocked(env), "as it was set before")
	require.NoError(t, os.Unsetenv("FYNE_PLATFORM"))
	require.NoError(t, Dock("right", 8, "DP-2"))
	assert.Equal(t, []string{"A=1", "B=2"}, Undocked(env), "as it was: not set")
	floating := []string{"A=1", "FYNE_PLATFORM=x11"}
	assert.Equal(t, floating, Undocked(floating), "a panel that was not docked changed nothing")
}

// A screen's name edited into nonsense is the compositor's choice of screen,
// not a panel that cannot start.
func TestAScreenNoCompositorCanHaveIsItsChoice(t *testing.T) {
	t.Setenv(layerShellEnv, "")
	t.Setenv("FYNE_PLATFORM", "")
	require.NoError(t, Dock("left", 0, "DP\x00-2"))
	assert.Equal(t, "left:auto:0:", os.Getenv(layerShellEnv))
}
