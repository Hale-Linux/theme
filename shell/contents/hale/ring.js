// The outlines of the ring for a box of size x size and a line of the given width. The angles are the
// brand's (tokens.js); the geometry is the same as in the brand's package "ring".
.pragma library
.import "tokens.js" as Tokens

function point(cx, cy, r, degrees) {
    const a = degrees * Math.PI / 180;
    return [cx + r * Math.cos(a), cy + r * Math.sin(a)];
}

function pair(p) {
    return p[0].toFixed(3) + " " + p[1].toFixed(3);
}

function halfCircle(r, to) {
    return "A" + r.toFixed(3) + " " + r.toFixed(3) + " 0 0 1 " + pair(to);
}

function closed(size, stroke) {
    const c = size / 2, r = c - stroke / 2;
    return "M" + pair([c - r, c]) + halfCircle(r, [c + r, c]) + halfCircle(r, [c - r, c]) + "Z";
}

// The part that travels: its outer edge follows the circle, its weight grows inward from a thin tail
// to a round head.
function heavy(size, stroke) {
    const c = size / 2, steps = 40, outer = [], inner = [];
    const thin = stroke * 0.9, thick = stroke * Tokens.ring.workingWeight;
    const width = t => thin + (thick - thin) * Math.pow(t, 1.15);
    const head = thick / 2;
    const back = head / (c - head) * 180 / Math.PI;
    for (let i = 0; i <= steps; ++i) {
        const t = i / steps, a = Tokens.ring.openAt - back - Tokens.ring.workingArc * (1 - t);
        outer.push(pair(point(c, c, c, a)));
        inner.push(pair(point(c, c, c - width(t), a)));
    }
    return "M" + outer.join("L") + "A" + head.toFixed(3) + " " + head.toFixed(3) + " 0 0 1 " + inner[steps]
        + "L" + inner.reverse().join("L") + "Z";
}

// What is left of a time, clockwise from the top: a band inside the circle, `part` of it from 0 to 1.
function part(size, weight, part) {
    const c = size / 2, end = 360 * part - 90, large = part > 0.5 ? 1 : 0;
    const arc = (r, sweep, to) => "A" + r.toFixed(3) + " " + r.toFixed(3) + " 0 " + large + " " + sweep + " " + pair(to);
    return "M" + pair(point(c, c, c, -90)) + arc(c, 1, point(c, c, c, end))
        + "L" + pair(point(c, c, c - weight, end)) + arc(c - weight, 0, point(c, c, c - weight, -90)) + "Z";
}

// Cut across, the halves slipped past each other. They reach a little beyond the box.
function broken(size, stroke) {
    const c = size / 2, cut = Tokens.ring.brokenAngle, r = c - stroke / 2 - 0.075 * size;
    const slip = point(0, 0, Tokens.ring.brokenSlip * size, cut);
    const apart = point(0, 0, Tokens.ring.brokenApart * size, cut + 90);
    const half = (from, sign) => {
        const x = c + sign * (slip[0] + apart[0]), y = c + sign * (slip[1] + apart[1]);
        return "M" + pair(point(x, y, r, from)) + halfCircle(r, point(x, y, r, from + 180));
    };
    return half(cut, 1) + half(cut + 180, -1);
}
