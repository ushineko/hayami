package desktop

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// _testDriverDir is a library directory holding the named files, as a
// distribution installs NVIDIA's driver: libnvidia-eglcore named for the
// driver's version.
func _testDriverDir(t *testing.T, files ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, file := range files {
		require.NoError(t, os.WriteFile(filepath.Join(dir, file), nil, 0o600))
	}
	return dir
}

// With NVIDIA's driver installed, the profiler is turned off, whatever the
// driver's version: no version is known to be fixed.
func TestTheDriverProfilerIsOffWhereNVIDIAsDriverIs(t *testing.T) {
	for _, file := range []string{"libnvidia-eglcore.so.620.70.06", "libnvidia-eglcore.so.580.142", "libnvidia-eglcore.so.999.1"} {
		t.Run(file, func(t *testing.T) {
			env := _testEnv{}
			assert.True(t, disableDriverProfiler(env.lookup, env.set, []string{_testDriverDir(t, file)}))
			assert.Equal(t, "0", env[driverProfilerEnv])
		})
	}
}

// A value already in the environment is the person's, whatever it is: 1 is
// how the driver's default is kept.
func TestASetProfilerKeyIsLeftAlone(t *testing.T) {
	dir := _testDriverDir(t, "libnvidia-eglcore.so.620.70.06")
	for _, value := range []string{"0", "1", ""} {
		env := _testEnv{driverProfilerEnv: value}
		assert.False(t, disableDriverProfiler(env.lookup, env.set, []string{dir}))
		assert.Equal(t, value, env[driverProfilerEnv])
	}
}

// Without NVIDIA's driver nothing changes: a machine on Mesa, or one whose
// library directories do not exist, is left as it is.
func TestNoNVIDIADriverChangesNothing(t *testing.T) {
	cases := map[string][]string{
		"empty directory":   {_testDriverDir(t)},
		"other libraries":   {_testDriverDir(t, "libEGL_mesa.so.0", "libnvidia-egl-wayland2.so.1.0.2", "libnvidia-eglcore.so")},
		"no directory":      {filepath.Join(t.TempDir(), "absent")},
		"no directories":    nil,
		"library elsewhere": {filepath.Join(t.TempDir(), "absent"), _testDriverDir(t)},
	}
	for name, dirs := range cases {
		t.Run(name, func(t *testing.T) {
			env := _testEnv{}
			assert.False(t, disableDriverProfiler(env.lookup, env.set, dirs))
			assert.NotContains(t, env, driverProfilerEnv)
		})
	}
}

// The library in any one of the directories is enough.
func TestTheDriverInAnyDirectoryCounts(t *testing.T) {
	absent := filepath.Join(t.TempDir(), "absent")
	env := _testEnv{}
	assert.True(t, disableDriverProfiler(env.lookup, env.set, []string{absent, _testDriverDir(t), _testDriverDir(t, "libnvidia-eglcore.so.620.85.01")}))
	assert.Equal(t, "0", env[driverProfilerEnv])
}
