package desktop

import (
	"os"
	"path/filepath"
)

/*
driverProfilerEnv is a key NVIDIA's driver reads but does not document. Set to
0, it stops a host-memory leak in libnvidia-eglcore: one array, allocated
during each swap, that grows by about 48 bytes a frame and is never trimmed.
At the panel's frame rate that is some 2.5 MB an hour (spec 123, #452).

Users found the key, not NVIDIA (forums.developer.nvidia.com, threads 371770
and 385726). A decompilation reading takes it for the switch of a per-context
GPU busy-time profiler that is on by default; that is unconfirmed, and so is
what else it changes. No driver is known to be fixed, so there is no version to
stop at: this file can go when one is, or kept as long as the leak is.
*/
const driverProfilerEnv = "__GL_4718a5"

// eglcoreGlob matches NVIDIA's EGL core library, which every version of the
// proprietary driver installs as libnvidia-eglcore.so.<driver version>.
const eglcoreGlob = "libnvidia-eglcore.so.*"

/*
disableDriverProfiler sets driverProfilerEnv to 0 when it is unset and
NVIDIA's EGL core library is in one of dirs. A value already set, whatever it
is, is left alone, so setting it to 1 keeps the driver's default. It reports
whether it set the variable.
*/
func disableDriverProfiler(lookupEnv func(string) (string, bool), setenv func(string, string) error, dirs []string) bool {
	if _, set := lookupEnv(driverProfilerEnv); set {
		return false
	}
	if !nvidiaEGLInstalled(dirs) {
		return false
	}
	return setenv(driverProfilerEnv, "0") == nil
}

// nvidiaEGLInstalled reports whether NVIDIA's EGL core library is in any of
// dirs. A directory that does not exist is passed over.
func nvidiaEGLInstalled(dirs []string) bool {
	for _, dir := range dirs {
		matches, err := filepath.Glob(filepath.Join(dir, eglcoreGlob))
		if err == nil && len(matches) > 0 {
			return true
		}
	}
	return false
}

/*
WorkAroundDriverProfiler turns off, for this process, the NVIDIA driver feature
that leaks a little memory every frame (driverProfilerEnv, spec 123). Like
WorkAroundExplicitSync it is called before any window is made, since the
driver reads its keys when it is loaded. It reports whether it set the
variable.
*/
func WorkAroundDriverProfiler() bool {
	return disableDriverProfiler(os.LookupEnv, os.Setenv, nvidiaLibraryDirs)
}
