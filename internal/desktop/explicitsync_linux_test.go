package desktop

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// _testLibraryDir is a library directory holding egl-wayland2 as a
// distribution installs it: the file named for its version and the soname
// linked to it. An empty version is a directory without the library.
func _testLibraryDir(t *testing.T, file string) string {
	t.Helper()
	dir := t.TempDir()
	if file == "" {
		return dir
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, file), nil, 0o600))
	require.NoError(t, os.Symlink(file, filepath.Join(dir, eglWayland2Soname)))
	return dir
}

// _testEnv is an environment that starts with what it is given and records
// what is set in it.
type _testEnv map[string]string

func (e _testEnv) lookup(key string) (string, bool) {
	v, ok := e[key]
	return v, ok
}

func (e _testEnv) set(key, value string) error {
	e[key] = value
	return nil
}

// An egl-wayland2 that leaks under explicit sync has it turned off; one with
// NVIDIA/egl-wayland2#56 is left to use it.
func TestExplicitSyncIsOffOnlyForALeakingEGLWayland2(t *testing.T) {
	cases := []struct {
		file string
		off  bool
	}{
		{"libnvidia-egl-wayland2.so.1.0.2", true},
		{"libnvidia-egl-wayland2.so.1.0.1", true},
		{"libnvidia-egl-wayland2.so.1.0.3", false},
		{"libnvidia-egl-wayland2.so.1.1.0", false},
		{"libnvidia-egl-wayland2.so.2.0.0", false},
	}
	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			env := _testEnv{}
			assert.Equal(t, c.off, disableExplicitSync(env.lookup, env.set, []string{_testLibraryDir(t, c.file)}))
			value, set := env[explicitSyncEnv]
			assert.Equal(t, c.off, set, "whether the variable was set")
			if c.off {
				assert.Equal(t, "1", value)
			}
		})
	}
}

// A value already in the environment is the person's, whatever it is: 0 is
// how a fixed driver is tried with explicit sync.
func TestASetVariableIsLeftAlone(t *testing.T) {
	dir := _testLibraryDir(t, "libnvidia-egl-wayland2.so.1.0.2")
	for _, value := range []string{"0", "1", ""} {
		env := _testEnv{explicitSyncEnv: value}
		assert.False(t, disableExplicitSync(env.lookup, env.set, []string{dir}))
		assert.Equal(t, value, env[explicitSyncEnv])
	}
}

// Without NVIDIA's Wayland library, or with one whose version cannot be read,
// nothing changes; a directory a distribution does not have is passed over.
func TestNoReadableEGLWayland2ChangesNothing(t *testing.T) {
	cases := map[string][]string{
		"no library":       {_testLibraryDir(t, "")},
		"no version":       {_testLibraryDir(t, "libnvidia-egl-wayland2.so.1.0.x")},
		"no directory":     {filepath.Join(t.TempDir(), "absent")},
		"no directories":   nil,
		"unversioned name": {_testLibraryDir(t, "libnvidia-egl-wayland2.so")},
	}
	for name, dirs := range cases {
		t.Run(name, func(t *testing.T) {
			env := _testEnv{}
			assert.False(t, disableExplicitSync(env.lookup, env.set, dirs))
			assert.NotContains(t, env, explicitSyncEnv)
		})
	}
}

// With the library in more than one directory, the newest decides: a fixed
// copy beside an old one means the driver may load the fixed one.
func TestTheNewestEGLWayland2Decides(t *testing.T) {
	old := _testLibraryDir(t, "libnvidia-egl-wayland2.so.1.0.2")
	fixed := _testLibraryDir(t, "libnvidia-egl-wayland2.so.1.0.3")
	absent := filepath.Join(t.TempDir(), "absent")

	env := _testEnv{}
	assert.False(t, disableExplicitSync(env.lookup, env.set, []string{absent, old, fixed}))

	env = _testEnv{}
	assert.True(t, disableExplicitSync(env.lookup, env.set, []string{absent, old}))
}
