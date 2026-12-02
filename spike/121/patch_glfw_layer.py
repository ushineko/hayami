"""Spike S2: a layer-shell path in a throwaway copy of go-gl/glfw.

With GLFW_SPIKE_LAYER=right:ZONE (or left:ZONE), the first window shown is a
zwlr_layer_surface_v1 anchored to that top corner, with an exclusive zone of
ZONE surface units on that edge, in place of an xdg_toplevel. Nothing else
changes.
"""
import pathlib
import sys

src = pathlib.Path(sys.argv[1]) / "glfw" / "src"


def sub(path, old, new, count=1):
    text = path.read_text()
    if text.count(old) != count:
        raise SystemExit(f"{path.name}: expected {count} of {old[:60]!r}, found {text.count(old)}")
    path.write_text(text.replace(old, new))


plat = src / "wl_platform.h"
sub(plat, "        struct xdg_toplevel*    toplevel;\n",
    "        struct xdg_toplevel*    toplevel;\n        struct zwlr_layer_surface_v1* layer;\n")
sub(plat, "    struct xdg_wm_base*         wmBase;\n",
    "    struct xdg_wm_base*         wmBase;\n    struct zwlr_layer_shell_v1* layerShell;\n")

init = src / "wl_init.c"
sub(init, '#define types _glfw_idle_inhibit_types\n#include "idle-inhibit-unstable-v1-client-protocol-code.h"\n#undef types\n',
    '#define types _glfw_idle_inhibit_types\n#include "idle-inhibit-unstable-v1-client-protocol-code.h"\n#undef types\n\n'
    '#define types _glfw_layer_shell_types\n#include "wlr-layer-shell-unstable-v1-client-protocol-code.h"\n#undef types\n')
sub(init, '    else if (strcmp(interface, "zxdg_decoration_manager_v1") == 0)\n',
    '    else if (strcmp(interface, "zwlr_layer_shell_v1") == 0)\n'
    '    {\n'
    '        _glfw.wl.layerShell =\n'
    '            wl_registry_bind(registry, name, &zwlr_layer_shell_v1_interface,\n'
    '                             version < 5 ? version : 5);\n'
    '    }\n'
    '    else if (strcmp(interface, "zxdg_decoration_manager_v1") == 0)\n')

win = src / "wl_window.c"
sub(win, '#include "fractional-scale-v1-client-protocol.h"\n',
    '#include "fractional-scale-v1-client-protocol.h"\n#include "wlr-layer-shell-unstable-v1-client-protocol.h"\n')

layer_code = r'''
// Spike S2: the layer surface the panel docks with.
static _GLFWwindow* spikeLayerWindow = NULL;

static void layerSurfaceHandleConfigure(void* userData,
                                        struct zwlr_layer_surface_v1* surface,
                                        uint32_t serial,
                                        uint32_t width,
                                        uint32_t height)
{
    _GLFWwindow* window = userData;
    zwlr_layer_surface_v1_ack_configure(surface, serial);
    int w = width ? (int) width : window->wl.width;
    int h = height ? (int) height : window->wl.height;
    if (resizeWindow(window, w, h))
    {
        _glfwInputWindowSize(window, window->wl.width, window->wl.height);
        if (window->wl.visible)
            _glfwInputWindowDamage(window);
    }
    if (!window->wl.visible)
    {
        window->wl.visible = GLFW_TRUE;
        _glfwInputWindowDamage(window);
    }
}

static void layerSurfaceHandleClosed(void* userData,
                                     struct zwlr_layer_surface_v1* surface)
{
    _glfwInputWindowCloseRequest(userData);
}

static const struct zwlr_layer_surface_v1_listener layerSurfaceListener =
{
    layerSurfaceHandleConfigure,
    layerSurfaceHandleClosed
};

static GLFWbool createLayerShellObjects(_GLFWwindow* window)
{
    const char* spec = getenv("GLFW_SPIKE_LAYER");
    if (!spec || !_glfw.wl.layerShell || (spikeLayerWindow && spikeLayerWindow != window))
        return GLFW_FALSE;

    uint32_t edge = ZWLR_LAYER_SURFACE_V1_ANCHOR_RIGHT;
    if (strncmp(spec, "left", 4) == 0)
        edge = ZWLR_LAYER_SURFACE_V1_ANCHOR_LEFT;
    const char* colon = strchr(spec, ':');
    int zone = colon ? atoi(colon + 1) : window->wl.width;
    const char* colon2 = colon ? strchr(colon + 1, ':') : NULL;
    int top = colon2 ? atoi(colon2 + 1) : 0;
    const char* colon3 = colon2 ? strchr(colon2 + 1, ':') : NULL;
    struct wl_output* output = NULL;
    if (colon3 && colon3[1])
    {
        for (int i = 0; i < _glfw.monitorCount; i++)
        {
            if (strcmp(_glfw.monitors[i]->name, colon3 + 1) == 0)
                output = _glfw.monitors[i]->wl.output;
        }
    }

    window->wl.xdg.layer = zwlr_layer_shell_v1_get_layer_surface(
        _glfw.wl.layerShell, window->wl.surface, output,
        ZWLR_LAYER_SHELL_V1_LAYER_TOP, "io.ushineko.hayami");
    if (!window->wl.xdg.layer)
        return GLFW_FALSE;
    spikeLayerWindow = window;

    zwlr_layer_surface_v1_add_listener(window->wl.xdg.layer, &layerSurfaceListener, window);
    zwlr_layer_surface_v1_set_anchor(window->wl.xdg.layer,
                                     ZWLR_LAYER_SURFACE_V1_ANCHOR_TOP | edge);
    zwlr_layer_surface_v1_set_size(window->wl.xdg.layer, window->wl.width, window->wl.height);
    zwlr_layer_surface_v1_set_exclusive_zone(window->wl.xdg.layer, zone);
    zwlr_layer_surface_v1_set_margin(window->wl.xdg.layer, top, 0, 0, 0);
    if (zwlr_layer_surface_v1_get_version(window->wl.xdg.layer) >= 5)
        zwlr_layer_surface_v1_set_exclusive_edge(window->wl.xdg.layer, edge);
    if (zwlr_layer_surface_v1_get_version(window->wl.xdg.layer) >= 4)
        zwlr_layer_surface_v1_set_keyboard_interactivity(window->wl.xdg.layer,
            ZWLR_LAYER_SURFACE_V1_KEYBOARD_INTERACTIVITY_ON_DEMAND);

    wl_surface_commit(window->wl.surface);
    wl_display_roundtrip(_glfw.wl.display);
    return GLFW_TRUE;
}

static GLFWbool createShellObjects(_GLFWwindow* window)
{
    if (createLayerShellObjects(window))
        return GLFW_TRUE;

'''
sub(win, "static GLFWbool createShellObjects(_GLFWwindow* window)\n{\n", layer_code.lstrip("\n"))
sub(win, "    if (window->wl.xdg.toplevel)\n        xdg_toplevel_destroy(window->wl.xdg.toplevel);\n",
    "    if (window->wl.xdg.layer)\n        zwlr_layer_surface_v1_destroy(window->wl.xdg.layer);\n\n"
    "    if (window->wl.xdg.toplevel)\n        xdg_toplevel_destroy(window->wl.xdg.toplevel);\n")
sub(win, "    window->wl.xdg.toplevel = NULL;\n    window->wl.xdg.surface = NULL;\n",
    "    window->wl.xdg.toplevel = NULL;\n    window->wl.xdg.layer = NULL;\n    window->wl.xdg.surface = NULL;\n")
sub(win, "        if (!resizeWindow(window, width, height))\n            return;\n\n",
    "        if (!resizeWindow(window, width, height))\n            return;\n\n"
    "        if (window->wl.xdg.layer)\n"
    "            zwlr_layer_surface_v1_set_size(window->wl.xdg.layer, width, height);\n\n")
sub(win, "    if (!window->wl.libdecor.frame && !window->wl.xdg.toplevel)\n",
    "    if (!window->wl.libdecor.frame && !window->wl.xdg.toplevel && !window->wl.xdg.layer)\n")
print("patched")
