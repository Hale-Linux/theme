// KWin hands a window its new outline only together with the next picture of that window, and one that shows nothing
// new draws none: it keeps the outline of the colours before. One pixel more and back makes each of them draw.
// hale-mood tells KWin to read its settings when this script listens: the outline is reckoned anew right after that.
const grown = [];
function later(ms, work) {
    const t = new QTimer();
    t.singleShot = true;
    t.timeout.connect(work);
    t.start(ms);
}
function grow() {
    for (const w of workspace.windowList()) {
        // A maximized window and one without a frame have no outline; a tile and one in the hand keep their place.
        if (!w.managed || !(w.normalWindow || w.dialog) || w.noBorder || !w.resizeable || w.minimized || w.fullScreen
            || w.maximizeMode !== 0 || w.tile || w.move || w.resize)
            continue;
        const g = w.frameGeometry;
        grown.push({ window: w, x: g.x, y: g.y, width: g.width, height: g.height });
        w.frameGeometry = { x: g.x, y: g.y, width: g.width, height: g.height + 1 };
    }
    later(150, shrink);
}
function shrink() {
    for (const o of grown.splice(0)) {
        const w = o.window;
        // whoever has been moved, resized or closed meanwhile has drawn, and keeps what it has
        if (!w || w.deleted || w.move || w.resize || w.tile || w.maximizeMode !== 0 || w.fullScreen)
            continue;
        const g = w.frameGeometry;
        if (g.x === o.x && g.y === o.y && g.width === o.width)
            w.frameGeometry = { x: o.x, y: o.y, width: o.width, height: o.height };
    }
}
let heard = false;
options.configChanged.connect(() => {
    if (!heard)
        later(50, grow);
    heard = true;
});
