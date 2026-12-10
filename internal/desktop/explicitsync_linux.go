package desktop

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

/*
explicitSyncEnv is NVIDIA's documented switch for explicit sync on Wayland.
Set to 1, the driver presents with implicit sync, as it did before
wp_linux_drm_syncobj_v1.

egl-wayland2 1.0.2 and earlier keep each wl_buffer on a private event queue
under explicit sync and never dispatch it. The compositor still sends
wl_buffer.release for every frame, so libwayland holds one event per frame
until the window closes: about 235 bytes a frame, which at the panel's frame
rate is some 15 MB an hour (spec 122, #449). Fixed upstream in
NVIDIA/egl-wayland2#56, which is in every 1.0.3 build. This file can go once
1.0.3 is the oldest egl-wayland2 a supported distribution ships.
*/
const explicitSyncEnv = "__NV_DISABLE_EXPLICIT_SYNC"

// eglWayland2Soname is the name egl-wayland2 is loaded by. It is a link to a
// file named for the full version, libnvidia-egl-wayland2.so.1.0.2.
const eglWayland2Soname = "libnvidia-egl-wayland2.so.1"

// eglWayland2Fixed is the first egl-wayland2 that dispatches what it asks for.
var eglWayland2Fixed = []int{1, 0, 3}

/*
disableExplicitSync sets explicitSyncEnv to 1 when it is unset and the newest
egl-wayland2 in dirs is older than eglWayland2Fixed. A value already set,
including 0, is left alone, so the variable still does what the driver says it
does and a fixed driver can be tried with explicit sync. It reports whether it
set the variable.
*/
func disableExplicitSync(lookupEnv func(string) (string, bool), setenv func(string, string) error, dirs []string) bool {
	if _, set := lookupEnv(explicitSyncEnv); set {
		return false
	}
	version := newestEGLWayland2(dirs)
	if version == nil || slices.Compare(version, eglWayland2Fixed) >= 0 {
		return false
	}
	return setenv(explicitSyncEnv, "1") == nil
}

// newestEGLWayland2 is the highest version egl-wayland2's soname resolves to
// in dirs, or nil when none is there or none can be read.
func newestEGLWayland2(dirs []string) []int {
	var newest []int
	for _, dir := range dirs {
		target, err := filepath.EvalSymlinks(filepath.Join(dir, eglWayland2Soname))
		if err != nil {
			continue
		}
		version := libraryVersion(filepath.Base(target))
		if version != nil && slices.Compare(version, newest) > 0 {
			newest = version
		}
	}
	return newest
}

// libraryVersion reads 1.0.2 from libnvidia-egl-wayland2.so.1.0.2, or nil
// when the name carries no version made of numbers.
func libraryVersion(name string) []int {
	_, suffix, found := strings.Cut(name, ".so.")
	if !found {
		return nil
	}
	parts := strings.Split(suffix, ".")
	version := make([]int, 0, len(parts))
	for _, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return nil
		}
		version = append(version, n)
	}
	return version
}

// nvidiaLibraryDirs are where distributions install NVIDIA's libraries: Arch and
// Fedora's, then Debian and Ubuntu's multiarch directories.
var nvidiaLibraryDirs = []string{
	"/usr/lib",
	"/usr/lib64",
	"/usr/lib/x86_64-linux-gnu",
	"/usr/lib/aarch64-linux-gnu",
}

/*
WorkAroundExplicitSync turns NVIDIA's explicit sync off for this process while
the installed egl-wayland2 leaks a buffer-release event a frame under it
(explicitSyncEnv, spec 122). It is called before any window is made, since the
driver's libraries read the variable when EGL is first used. It reports whether
it set the variable.
*/
func WorkAroundExplicitSync() bool {
	return disableExplicitSync(os.LookupEnv, os.Setenv, nvidiaLibraryDirs)
}
