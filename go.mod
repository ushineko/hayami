module github.com/ushineko/hayami

go 1.26.0

require (
	fyne.io/fyne/v2 v2.8.4-0.20261130204706-a01a7aa7b76b
	github.com/Microsoft/go-winio v0.6.4
	github.com/charmbracelet/bubbletea v1.3.10
	github.com/charmbracelet/lipgloss v1.1.1-0.20250404203927-76690c660834
	github.com/cilium/ebpf v0.22.0
	github.com/coder/websocket v1.8.15
	github.com/fyne-io/oksvg v0.2.1-0.20260918172519-a9af55fa95d9
	github.com/godbus/dbus/v5 v5.2.4
	github.com/google/go-github/v93 v93.0.0
	github.com/mdlayher/wifi v0.9.0
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3
	github.com/spf13/cobra v1.10.2
	github.com/srwiley/rasterx v0.0.0-20220730225603-2ab79fcdd4ef
	github.com/stretchr/testify v1.12.1
	github.com/ushineko/fynedesygn v0.1.130
	github.com/ushineko/fynstall v0.2.6
	github.com/ushineko/sanshoku v0.8.0
	gitlab.com/gitlab-org/api/client-go v1.46.0
	go.yaml.in/yaml/v3 v3.0.6
	golang.org/x/image v0.47.0
	golang.org/x/net v0.60.0
	golang.org/x/sys v0.49.0
)

require (
	fyne.io/systray v1.12.3-0.20260810170012-af4e8e793ec4 // indirect
	github.com/BurntSushi/toml v1.6.0 // indirect
	github.com/FyshOS/fancyfs v0.0.1 // indirect
	github.com/anthonynsimon/bild v0.14.0 // indirect
	github.com/aymanbagabas/go-osc52/v2 v2.0.1 // indirect
	github.com/charmbracelet/colorprofile v0.2.3-0.20250311203215-f60798e515dc // indirect
	github.com/charmbracelet/x/ansi v0.10.1 // indirect
	github.com/charmbracelet/x/cellbuf v0.0.13 // indirect
	github.com/charmbracelet/x/term v0.2.1 // indirect
	github.com/clipperhouse/uax29/v2 v2.2.0 // indirect
	github.com/erikgeiser/coninput v0.0.0-20211004153227-1c3628e74d0f // indirect
	github.com/fsnotify/fsnotify v1.9.0 // indirect
	github.com/fyne-io/gl-js v0.2.1-0.20261121122654-840fe93a293a // indirect
	github.com/fyne-io/glfw-js v0.4.0 // indirect
	github.com/fyne-io/image v0.1.1 // indirect
	github.com/go-gl/gl v0.0.0-20260331235117-4566fea9a276 // indirect
	github.com/go-gl/glfw/v3.4/glfw v0.1.0-pre.2 // indirect
	github.com/go-text/render v0.2.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/google/go-querystring v1.2.0 // indirect
	github.com/hack-pad/go-indexeddb v0.3.2 // indirect
	github.com/hack-pad/safejs v0.1.0 // indirect
	github.com/hashicorp/go-cleanhttp v0.5.2 // indirect
	github.com/hashicorp/go-retryablehttp v0.7.8 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/jeandeaual/go-locale v0.0.0-20250612000132-0ef82f21eade // indirect
	github.com/jsummers/gobmp v0.0.0-20230614200233-a9de23ed2e25 // indirect
	github.com/lucasb-eyer/go-colorful v1.2.0 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mattn/go-localereader v0.0.1 // indirect
	github.com/mattn/go-runewidth v0.0.24 // indirect
	github.com/mdlayher/genetlink v1.4.0 // indirect
	github.com/mdlayher/netlink v1.11.2 // indirect
	github.com/mdlayher/socket v0.6.0 // indirect
	github.com/muesli/ansi v0.0.0-20230316100256-276c6243b2f6 // indirect
	github.com/muesli/cancelreader v0.2.2 // indirect
	github.com/muesli/termenv v0.16.0 // indirect
	github.com/nfnt/resize v0.0.0-20180221191011-83c6a9932646 // indirect
	github.com/nicksnyder/go-i18n/v2 v2.5.1 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/rymdport/portal v0.4.2 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
	github.com/srwiley/oksvg v0.0.0-20221011165216-be6e8873101c // indirect
	github.com/xo/terminfo v0.0.0-20220910002029-abceb7e1c41e // indirect
	github.com/yuin/goldmark v1.8.2 // indirect
	golang.org/x/crypto v0.57.0 // indirect
	golang.org/x/oauth2 v0.34.0 // indirect
	golang.org/x/sync v0.24.0 // indirect
	golang.org/x/text v0.43.0 // indirect
	golang.org/x/time v0.14.0 // indirect
)

// Fyne at a01a7aa, the develop commit required above, plus fixes not yet in a
// tagged release, from github.com/ushineko/fyne (specs 084 and 119):
//   - on Linux, a resize no longer makes the GL context current per event,
//     which stalled a window drag on NVIDIA;
//   - the theme cache holds what an override covers weakly, so what was closed
//     can be freed;
//   - batched text is drawn premultiplied, so a translucent window keeps its
//     alpha at the edges of a glyph;
//   - the scroller builds on darwin without cgo;
//   - a font cache clear lets the old faces, glyph atlas and shaper plans go,
//     and keeps parsed fonts for one clear, so a theme change does not leak;
//   - the canvas caches give back a burst's map space, and drop what was taken
//     out of a window at the next sweep rather than a minute later;
//   - golang.org/x/image at v0.43.0, past four TIFF decoder advisories;
//   - a picture no bigger than where it is drawn is not resampled;
//   - fallback fonts are parsed when a rune needs them, not with every style;
//   - an RGBA image with fewer pixels than its size is not uploaded to GL;
//   - on Wayland, a window told to redraw does not wait for a frame from before
//     its surface was taken off the screen, which left it blank (spec 121).
// Drop this for the first tagged Fyne release that carries them all.
replace fyne.io/fyne/v2 => github.com/ushineko/fyne/v2 v2.9.0-ushineko.7

// GLFW cannot make a layer surface, which is what docks the panel on Wayland
// (spec 121). The fork makes the first window one when the panel asks for it
// through the environment. It also drops a mouse button GLFW has no number
// for, which GLFW 3.4 aborted on (#470), and is otherwise the version it
// starts from.
replace github.com/go-gl/glfw/v3.4/glfw => github.com/ushineko/glfw/v3.4/glfw v0.1.0-ushineko.2
