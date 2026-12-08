import QtQuick

// The win's rosette: a scalloped ring with two ribbon tails and a white middle with one star per level of the
// tablet beaten (a check where no tablet played). An own drawing in the palette of docs/pictures.md: yellow ring,
// sky tails, ink outlines and stars on paper; with colour off the ring and tails turn grey and the shape, the
// outlines and the stars carry it. Drawn once, at its size; no animation. `Clean` (docs/refresh.md) draws it
// from black once when it changes, so no ghost of an older picture stays.
Item {
    id: r
    property int stars: 0
    readonly property color ring: Theme.on ? Theme.yellow : Theme.grey1
    readonly property color tail: Theme.on ? Theme.sky : Theme.grey2
    implicitWidth: 200; implicitHeight: 240
    Canvas {
        id: cv
        anchors.fill: parent
        antialiasing: true
        // Paint again only when what it shows changes; the first paint comes with the size.
        readonly property string look: r.stars + " " + r.ring + " " + r.tail + " " + width + "x" + height
        onLookChanged: requestPaint()
        onPaint: {
            const g = getContext("2d")
            g.reset()
            const w = width, h = height
            const cx = w / 2, cy = w / 2       // the ring sits at the top; the tails hang below it
            const lw = Math.max(4, Math.round(w / 45))
            g.lineWidth = lw
            g.lineJoin = "round"
            g.strokeStyle = Theme.ink
            // Two tails, each with a notch at the end.
            const tails = [[-1, 0.30], [1, 0.30]]
            for (const t of tails) {
                const s = t[0]
                g.beginPath()
                g.moveTo(cx + s * w * 0.08, cy)
                g.lineTo(cx + s * w * 0.30, cy)
                g.lineTo(cx + s * w * 0.40, h - lw)
                g.lineTo(cx + s * w * 0.27, h - w * 0.10)
                g.lineTo(cx + s * w * 0.14, h - lw)
                g.closePath()
                g.fillStyle = r.tail
                g.fill(); g.stroke()
            }
            // The scalloped ring: 16 round lobes.
            const lobes = 16, ro = w / 2 - lw, rl = ro * 0.16, rr = ro - rl
            g.beginPath()
            for (let i = 0; i <= lobes; i++) {
                const a0 = (i - 0.5) * 2 * Math.PI / lobes, a1 = (i + 0.5) * 2 * Math.PI / lobes
                const am = i * 2 * Math.PI / lobes
                const p0 = [cx + rr * Math.cos(a0), cy + rr * Math.sin(a0)]
                const pm = [cx + (ro + rl * 0.35) * Math.cos(am), cy + (ro + rl * 0.35) * Math.sin(am)]
                const p1 = [cx + rr * Math.cos(a1), cy + rr * Math.sin(a1)]
                if (i === 0) g.moveTo(p0[0], p0[1])
                g.quadraticCurveTo(pm[0], pm[1], p1[0], p1[1])
            }
            g.closePath()
            g.fillStyle = r.ring
            g.fill(); g.stroke()
            // The white middle with an ink ring.
            const rm = ro * 0.62
            g.beginPath(); g.arc(cx, cy, rm, 0, 2 * Math.PI); g.closePath()
            g.fillStyle = Theme.paper
            g.fill(); g.stroke()
            g.fillStyle = Theme.ink
            const n = Math.max(0, Math.min(8, r.stars))
            if (n === 0) {
                // A check, as Sign's: a short foot and a long stem.
                g.lineWidth = Math.max(lw * 1.6, rm * 0.2)
                g.lineCap = "round"
                g.beginPath()
                g.moveTo(cx - rm * 0.45, cy + rm * 0.02)
                g.lineTo(cx - rm * 0.12, cy + rm * 0.35)
                g.lineTo(cx + rm * 0.48, cy - rm * 0.36)
                g.stroke()
                return
            }
            // The stars: one row up to three, else two rows.
            const rows = n <= 3 ? [n] : [Math.ceil(n / 2), Math.floor(n / 2)]
            const per = Math.max(rows[0], rows[1] || 0)
            const sr = Math.min(rm * 0.82 / per, rm * (rows.length === 1 ? 0.42 : 0.34))
            rows.forEach((k, ri) => {
                const y = rows.length === 1 ? cy : cy + (ri === 0 ? -1 : 1) * sr * 1.05
                for (let j = 0; j < k; j++) {
                    const x = cx + (j - (k - 1) / 2) * sr * 2.05
                    g.beginPath()
                    for (let q = 0; q < 10; q++) {
                        const a = -Math.PI / 2 + q * Math.PI / 5
                        const rad = q % 2 === 0 ? sr : sr * 0.45
                        const px = x + rad * Math.cos(a), py = y + rad * Math.sin(a)
                        if (q === 0) g.moveTo(px, py); else g.lineTo(px, py)
                    }
                    g.closePath()
                    g.fill()
                }
            })
        }
    }
    // Each time the card comes (or the stars change) the rosette draws from black once.
    Clean { look: r.visible ? r.stars + "/" + r.ring : "" }
}
