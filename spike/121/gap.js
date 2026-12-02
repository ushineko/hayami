// Spike 121: how far below the top of the work area a strip docked to an
// edge must start so it covers no panel. A panel's window can reach further
// down than the room it reserves (a floating panel keeps its gap inside its
// window), so the work area alone is not enough.
//
// EDGE and ZONE are replaced by the caller.
const edge = "EDGE";
const zone = ZONE;
const out = workspace.activeScreen;
const area = workspace.clientArea(KWin.MaximizeArea, out, workspace.currentDesktop);
const left = edge === "left" ? area.x : area.x + area.width - zone;
const right = left + zone;
let reach = area.y;
for (const w of workspace.stackingOrder) {
    if (!w.dock || w.output !== out) continue;
    const g = w.frameGeometry;
    const overlaps = g.x < right && g.x + g.width > left;
    const atTop = g.y <= area.y;
    if (overlaps && atTop) reach = Math.max(reach, g.y + g.height);
}
console.info("SPIKE-GAP " + Math.ceil(reach - area.y));
