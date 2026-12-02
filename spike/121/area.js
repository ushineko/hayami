// Prints, for the spike, how KWin sees each window and the maximize area.
const out = [];
for (const w of workspace.stackingOrder) {
    if (!w.normalWindow && !w.dock) continue;
    out.push(`${w.resourceClass} on=${w.output ? w.output.name : "?"} max=${w.maximizeMode || 0} dock=${w.dock} x11=${!!w.windowId} strut=${JSON.stringify(w.strut || null)} ` +
        `frame=${w.frameGeometry.x},${w.frameGeometry.y} ${w.frameGeometry.width}x${w.frameGeometry.height}`);
}
for (const o of workspace.screens) {
    const a = workspace.clientArea(KWin.MaximizeArea, o, workspace.currentDesktop);
    out.push(`output ${o.name} maximize=${a.x},${a.y} ${a.width}x${a.height}`);
}
console.info("SPIKE-AREA " + out.join(" | "));
