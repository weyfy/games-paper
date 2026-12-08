import QtQuick
import "../../shell"

// One tile of Deep halls, drawn from its four-letter code (see View in deephalls.go): ground, light, thing,
// and the mark where a foe stood before. Every drawing has a black outline, so the shape alone names the thing
// when colour is off. The canvas paints again only when its look (code, hero, colour, size) changes: one step
// repaints a few tiles.
//   ground: wall (dark grey), floor (white; light grey when only remembered), door (wood), open door (two posts),
//           stairs (steps going down), water (blue with waves), trap (spikes, violet with colour)
//   foes:   mite, moth, lump, hound, beetle, eel, owl, keeper; rose with colour, the keeper red. Asleep: "z".
//   hero:   soldier (crested helmet), scout (pointed hood), healer (a plus on the chest); blue with colour
//   things: on a gold disc: draught (red flask), spark scroll (bolt), light scroll (sun), blade, shield,
//           gold (coins), heart stone (a red heart gem). '&' draws a heart alone, for the health line.
//   mark:   where a foe stood before your last action: yellow with colour, and a dashed ring
Canvas {
    id: c
    property string code: "    "
    property string hero: "soldier"
    readonly property bool colour: Theme.on
    readonly property string look: "[" + code + "] " + hero + (colour ? " colour " : " grey ") + width + "x" + height
    onLookChanged: requestPaint()
    antialiasing: true

    onPaint: {
        const g = getContext("2d")
        g.reset()
        const s = Math.min(width, height)
        if (s <= 0) return
        const ground = code.charAt(0), light = code.charAt(1), thing = code.charAt(2), mark = code.charAt(3)
        const seenNow = light !== "r"
        // The ground fills the whole tile on whole pixels.
        let fill = ""
        if (ground === "#") fill = seenNow ? Theme.grey3 : Theme.grey2
        else if (ground === "~") fill = colour ? Theme.sky : Theme.paper
        else if (ground !== " ") fill = seenNow ? Theme.paper : Theme.grey1
        if (mark === "x") fill = Theme.lastFill
        if (fill !== "") { g.fillStyle = fill; g.fillRect(0, 0, width, height) }
        if (ground !== " " && ground !== "#") { // a thin frame on whole pixels, so known floor reads as tiles
            g.lineWidth = 1; g.strokeStyle = seenNow ? Theme.grey1 : Theme.grey2
            g.strokeRect(0.5, 0.5, width - 1, height - 1)
        }

        g.save()
        g.translate((width - s) / 2, (height - s) / 2)
        g.scale(s, s)
        g.lineJoin = "round"; g.lineCap = "round"
        g.lineWidth = Math.max(0.035, 2.5 / s)
        g.strokeStyle = Theme.ink
        const fs = () => { g.fill(); g.stroke() }
        const circle = (x, y, r) => { g.beginPath(); g.arc(x, y, r, 0, 2 * Math.PI) }
        const ellipse = (x, y, rx, ry) => { g.beginPath(); g.ellipse(x - rx, y - ry, 2 * rx, 2 * ry) }
        const poly = (pts) => { g.beginPath(); g.moveTo(pts[0], pts[1]); for (let i = 2; i < pts.length; i += 2) g.lineTo(pts[i], pts[i + 1]); g.closePath() }

        // ---- ground signs ----
        if (ground === "+") { // a closed door: planks in a frame, a knob
            g.fillStyle = colour ? Theme.wood : Theme.paper
            g.beginPath(); g.rect(0.14, 0.06, 0.72, 0.88); fs()
            g.beginPath(); g.moveTo(0.38, 0.06); g.lineTo(0.38, 0.94); g.moveTo(0.62, 0.06); g.lineTo(0.62, 0.94); g.stroke()
            g.fillStyle = Theme.ink; circle(0.74, 0.52, 0.05); g.fill()
        } else if (ground === "'") { // an open door: the two posts
            g.fillStyle = colour ? Theme.wood : Theme.paper
            g.beginPath(); g.rect(0.04, 0.04, 0.14, 0.92); fs()
            g.beginPath(); g.rect(0.82, 0.04, 0.14, 0.92); fs()
        } else if (ground === ">") { // stairs: steps going down to the right
            g.fillStyle = Theme.grey1
            poly([0.1, 0.9, 0.1, 0.22, 0.32, 0.22, 0.32, 0.44, 0.54, 0.44, 0.54, 0.66, 0.76, 0.66, 0.76, 0.9]); fs()
            g.fillStyle = Theme.ink
            poly([0.62, 0.12, 0.9, 0.12, 0.9, 0.4]); g.fill()
            g.beginPath(); g.moveTo(0.62, 0.4); g.lineTo(0.88, 0.14); g.stroke()
        } else if (ground === "~") { // water: two waves
            for (const y of [0.36, 0.66]) {
                g.beginPath(); g.moveTo(0.1, y)
                g.bezierCurveTo(0.22, y - 0.1, 0.32, y - 0.1, 0.4, y)
                g.bezierCurveTo(0.48, y + 0.1, 0.58, y + 0.1, 0.66, y)
                g.bezierCurveTo(0.74, y - 0.1, 0.84, y - 0.1, 0.9, y)
                g.stroke()
            }
        } else if (ground === "^") { // a found trap: spikes from a plate
            g.fillStyle = colour ? Theme.violet : Theme.paper
            g.beginPath(); g.rect(0.12, 0.7, 0.76, 0.14); fs()
            g.beginPath()
            for (let i = 0; i < 4; i++) { const x = 0.14 + i * 0.18; g.moveTo(x, 0.7); g.lineTo(x + 0.09, 0.26); g.lineTo(x + 0.18, 0.7) }
            g.closePath(); fs()
        }
        if (mark === "x" && thing === " ") { // where a foe stood: a dashed ring
            // Drawn as twelve short arcs: the canvas dash pattern does not scale with the tile.
            for (let i = 0; i < 12; i++) {
                const a = i * Math.PI / 6
                g.beginPath(); g.arc(0.5, 0.5, 0.28, a, a + Math.PI / 10, false); g.stroke()
            }
        }

        // ---- things ----
        const foeFill = colour ? Theme.rose : Theme.paper
        const eyes = (x1, x2, y, r, shut) => {
            if (shut) {
                g.beginPath(); g.moveTo(x1 - r, y); g.lineTo(x1 + r, y); g.moveTo(x2 - r, y); g.lineTo(x2 + r, y); g.stroke()
                return
            }
            g.fillStyle = Theme.paper; circle(x1, y, r); fs(); circle(x2, y, r); fs()
            g.fillStyle = Theme.ink; circle(x1, y, r * 0.45); g.fill(); circle(x2, y, r * 0.45); g.fill()
        }
        const sleepSign = () => {
            g.save(); g.lineWidth = Math.max(0.03, 2 / s)
            for (const [x, y, k] of [[0.72, 0.2, 0.12], [0.86, 0.06, 0.09]]) {
                g.beginPath(); g.moveTo(x, y); g.lineTo(x + k, y); g.lineTo(x, y + k); g.lineTo(x + k, y + k); g.stroke()
            }
            g.restore()
        }
        const lower = thing.toLowerCase()
        const isFoe = thing !== " " && lower >= "a" && lower <= "h" && thing !== "&"
        const asleep = isFoe && thing === lower
        if (isFoe) g.fillStyle = foeFill
        if (lower === "a" && isFoe) { // cellar mite: a round tick with six legs
            g.beginPath()
            for (const k of [-1, 1]) for (const y of [0.46, 0.58, 0.7]) { g.moveTo(0.5 + k * 0.18, y); g.lineTo(0.5 + k * 0.38, y + (y - 0.58) * 1.4 + 0.08) }
            g.stroke()
            g.fillStyle = foeFill; ellipse(0.5, 0.6, 0.24, 0.2); fs()
            circle(0.5, 0.36, 0.1); fs()
            eyes(0.45, 0.55, 0.35, 0.035, asleep)
        } else if (lower === "b" && isFoe) { // ash moth: four wings, a thin body, feathered feelers
            poly([0.5, 0.42, 0.08, 0.14, 0.12, 0.52]); fs()
            poly([0.5, 0.42, 0.92, 0.14, 0.88, 0.52]); fs()
            poly([0.5, 0.5, 0.18, 0.86, 0.36, 0.56]); fs()
            poly([0.5, 0.5, 0.82, 0.86, 0.64, 0.56]); fs()
            g.fillStyle = Theme.grey2; ellipse(0.5, 0.52, 0.06, 0.24); fs()
            g.beginPath(); g.moveTo(0.48, 0.3); g.lineTo(0.38, 0.1); g.moveTo(0.52, 0.3); g.lineTo(0.62, 0.1); g.stroke()
            eyes(0.46, 0.54, 0.34, 0.03, asleep)
        } else if (lower === "c" && isFoe) { // mud lump: a heap with a drip and odd eyes
            g.beginPath(); g.moveTo(0.1, 0.84)
            g.bezierCurveTo(0.06, 0.5, 0.3, 0.2, 0.52, 0.22)
            g.bezierCurveTo(0.8, 0.22, 0.96, 0.56, 0.9, 0.84)
            g.closePath(); fs()
            g.beginPath(); g.moveTo(0.3, 0.84); g.bezierCurveTo(0.28, 0.92, 0.36, 0.96, 0.36, 0.9); g.stroke()
            eyes(0.4, 0.62, 0.48, 0.07, asleep)
            g.beginPath(); g.moveTo(0.4, 0.66); g.bezierCurveTo(0.48, 0.62, 0.56, 0.7, 0.64, 0.66); g.stroke()
        } else if (lower === "d" && isFoe) { // rib hound: a lean dog with its ribs showing
            g.beginPath(); g.moveTo(0.22, 0.42); g.lineTo(0.72, 0.42); g.lineTo(0.74, 0.62); g.lineTo(0.22, 0.62); g.closePath(); fs()
            g.beginPath() // legs and tail
            g.moveTo(0.28, 0.62); g.lineTo(0.24, 0.9); g.moveTo(0.4, 0.62); g.lineTo(0.42, 0.9)
            g.moveTo(0.62, 0.62); g.lineTo(0.6, 0.9); g.moveTo(0.7, 0.62); g.lineTo(0.76, 0.9)
            g.moveTo(0.22, 0.46); g.lineTo(0.06, 0.3); g.stroke()
            g.fillStyle = foeFill // the head with a pointed ear and a snout
            poly([0.66, 0.44, 0.7, 0.18, 0.78, 0.28, 0.96, 0.36, 0.94, 0.46, 0.78, 0.52]); fs()
            g.beginPath() // ribs
            for (const x of [0.36, 0.46, 0.56]) { g.moveTo(x, 0.44); g.bezierCurveTo(x + 0.05, 0.5, x + 0.05, 0.54, x, 0.6) }
            g.stroke()
            eyes(0.8, 0.8, 0.34, 0.03, asleep)
        } else if (lower === "e" && isFoe) { // slate beetle: a split shell, pincers, six legs
            g.beginPath()
            for (const k of [-1, 1]) for (const y of [0.42, 0.56, 0.7]) { g.moveTo(0.5 + k * 0.2, y); g.lineTo(0.5 + k * 0.38, y + 0.08) }
            g.moveTo(0.42, 0.22); g.lineTo(0.34, 0.08); g.moveTo(0.58, 0.22); g.lineTo(0.66, 0.08)
            g.stroke()
            g.fillStyle = colour ? Theme.grey2 : Theme.paper; circle(0.5, 0.26, 0.1); fs()
            g.fillStyle = foeFill; ellipse(0.5, 0.58, 0.24, 0.3); fs()
            g.beginPath(); g.moveTo(0.5, 0.3); g.lineTo(0.5, 0.88); g.stroke()
            eyes(0.45, 0.55, 0.25, 0.03, asleep)
        } else if (lower === "f" && isFoe) { // pit eel: a thick S with a fin and a gaping head
            const path = () => { g.beginPath(); g.moveTo(0.14, 0.86); g.bezierCurveTo(0.6, 0.98, 0.84, 0.66, 0.5, 0.52); g.bezierCurveTo(0.16, 0.38, 0.4, 0.1, 0.78, 0.2) }
            g.save(); g.lineWidth = 0.22; path(); g.stroke(); g.restore()
            g.save(); g.lineWidth = 0.22 - 2 * Math.max(0.035, 2.5 / s); g.strokeStyle = foeFill; path(); g.stroke(); g.restore()
            g.fillStyle = foeFill; poly([0.72, 0.12, 0.92, 0.12, 0.84, 0.24, 0.94, 0.32, 0.72, 0.3]); fs()
            eyes(0.72, 0.72, 0.18, 0.035, asleep)
        } else if (lower === "g" && isFoe) { // gloom owl: a round body, ear tufts, big eyes, a beak
            poly([0.22, 0.32, 0.24, 0.1, 0.38, 0.24]); fs()
            poly([0.78, 0.32, 0.76, 0.1, 0.62, 0.24]); fs()
            ellipse(0.5, 0.56, 0.32, 0.36); fs()
            g.beginPath(); g.moveTo(0.3, 0.78); g.lineTo(0.38, 0.72); g.lineTo(0.46, 0.78); g.moveTo(0.54, 0.78); g.lineTo(0.62, 0.72); g.lineTo(0.7, 0.78); g.stroke()
            eyes(0.38, 0.62, 0.42, 0.1, asleep)
            g.fillStyle = colour ? Theme.yellow : Theme.paper; poly([0.44, 0.52, 0.56, 0.52, 0.5, 0.64]); fs()
        } else if (lower === "h" && isFoe) { // deep keeper: a tall hooded giant with a three-pointed crown
            g.fillStyle = colour ? Theme.red : Theme.grey2
            g.beginPath(); g.moveTo(0.1, 0.96); g.lineTo(0.18, 0.5)
            g.bezierCurveTo(0.2, 0.2, 0.8, 0.2, 0.82, 0.5); g.lineTo(0.9, 0.96); g.closePath(); fs()
            g.fillStyle = Theme.ink; ellipse(0.5, 0.48, 0.18, 0.15); g.fill()
            g.fillStyle = colour ? Theme.yellow : Theme.paper
            poly([0.3, 0.26, 0.32, 0.04, 0.42, 0.18, 0.5, 0.02, 0.58, 0.18, 0.68, 0.04, 0.7, 0.26]); fs()
            if (asleep) {
                g.strokeStyle = Theme.paper; g.beginPath(); g.moveTo(0.38, 0.48); g.lineTo(0.46, 0.48); g.moveTo(0.54, 0.48); g.lineTo(0.62, 0.48); g.stroke(); g.strokeStyle = Theme.ink
            } else {
                g.fillStyle = colour ? Theme.yellow : Theme.paper; circle(0.42, 0.48, 0.04); g.fill(); circle(0.58, 0.48, 0.04); g.fill()
            }
        }
        if (asleep) sleepSign()

        if (thing === "@") { // the hero: shoulders, a head, and the sign of the hero kind
            const body = colour ? Theme.sky : Theme.paper
            g.fillStyle = body
            g.beginPath(); g.moveTo(0.16, 0.94); g.bezierCurveTo(0.16, 0.6, 0.84, 0.6, 0.84, 0.94); g.closePath(); fs()
            if (hero === "scout") { // a pointed hood
                poly([0.5, 0.06, 0.74, 0.5, 0.26, 0.5]); fs()
                g.fillStyle = Theme.paper; circle(0.5, 0.42, 0.12); fs()
                g.beginPath(); g.moveTo(0.8, 0.94); g.lineTo(0.92, 0.5); g.stroke() // a bow staff
                g.beginPath(); g.moveTo(0.92, 0.5); g.lineTo(0.86, 0.56); g.moveTo(0.92, 0.5); g.lineTo(0.96, 0.58); g.stroke()
            } else {
                g.fillStyle = Theme.paper; circle(0.5, 0.38, 0.17); fs()
                if (hero === "soldier") { // a helmet with a crest
                    g.fillStyle = colour ? Theme.grey2 : Theme.grey1
                    g.beginPath(); g.moveTo(0.32, 0.38); g.bezierCurveTo(0.32, 0.14, 0.68, 0.14, 0.68, 0.38); g.closePath(); fs()
                    g.fillStyle = colour ? Theme.red : Theme.ink
                    g.beginPath(); g.moveTo(0.38, 0.2); g.bezierCurveTo(0.44, 0.02, 0.62, 0.02, 0.7, 0.12); g.lineTo(0.6, 0.2); g.closePath(); fs()
                } else { // healer: a plus on the chest
                    g.fillStyle = colour ? Theme.red : Theme.ink
                    poly([0.46, 0.66, 0.54, 0.66, 0.54, 0.72, 0.6, 0.72, 0.6, 0.8, 0.54, 0.8, 0.54, 0.88, 0.46, 0.88, 0.46, 0.8, 0.4, 0.8, 0.4, 0.72, 0.46, 0.72]); g.fill()
                }
                g.fillStyle = Theme.ink; circle(0.44, 0.4, 0.025); g.fill(); circle(0.56, 0.4, 0.025); g.fill()
            }
        }

        const disc = () => { g.fillStyle = colour ? Theme.yellow : Theme.paper; circle(0.5, 0.5, 0.44); fs() }
        const heart = (x, y, k, fillColour) => {
            g.fillStyle = fillColour
            g.beginPath(); g.moveTo(x, y + 0.36 * k)
            g.bezierCurveTo(x - 0.5 * k, y + 0.02 * k, x - 0.36 * k, y - 0.34 * k, x, y - 0.12 * k)
            g.bezierCurveTo(x + 0.36 * k, y - 0.34 * k, x + 0.5 * k, y + 0.02 * k, x, y + 0.36 * k)
            g.closePath(); fs()
        }
        if (thing === "&") heart(0.5, 0.5, 1.1, colour ? Theme.red : Theme.ink)
        if (thing === "!") { // a draught: a round red flask with a cork
            disc()
            g.fillStyle = colour ? Theme.red : Theme.grey2
            g.beginPath(); g.moveTo(0.44, 0.28); g.lineTo(0.44, 0.4); g.bezierCurveTo(0.24, 0.46, 0.26, 0.8, 0.5, 0.8)
            g.bezierCurveTo(0.74, 0.8, 0.76, 0.46, 0.56, 0.4); g.lineTo(0.56, 0.28); g.closePath(); fs()
            g.fillStyle = colour ? Theme.wood : Theme.paper; g.beginPath(); g.rect(0.42, 0.18, 0.16, 0.1); fs()
        } else if (thing === "?" || thing === "=") { // a scroll; a bolt for the spark, a sun for the light
            disc()
            g.fillStyle = Theme.paper
            g.beginPath(); g.rect(0.26, 0.26, 0.48, 0.5); fs()
            g.beginPath(); g.rect(0.22, 0.2, 0.56, 0.08); fs(); g.beginPath(); g.rect(0.22, 0.74, 0.56, 0.08); fs()
            if (thing === "?") {
                g.fillStyle = colour ? Theme.blue : Theme.ink
                poly([0.54, 0.3, 0.38, 0.52, 0.5, 0.52, 0.44, 0.72, 0.62, 0.46, 0.5, 0.46]); g.fill()
            } else {
                g.fillStyle = colour ? Theme.red : Theme.ink
                circle(0.5, 0.51, 0.08); g.fill()
                g.beginPath()
                for (let i = 0; i < 8; i++) { const a = i * Math.PI / 4; g.moveTo(0.5 + 0.12 * Math.cos(a), 0.51 + 0.12 * Math.sin(a)); g.lineTo(0.5 + 0.18 * Math.cos(a), 0.51 + 0.18 * Math.sin(a)) }
                g.stroke()
            }
        } else if (thing === "/") { // a blade
            disc()
            g.fillStyle = colour ? Theme.grey1 : Theme.paper
            poly([0.72, 0.18, 0.78, 0.22, 0.44, 0.6, 0.38, 0.56]); fs()
            g.fillStyle = colour ? Theme.wood : Theme.grey2
            poly([0.3, 0.5, 0.36, 0.48, 0.5, 0.62, 0.46, 0.68]); fs()
            g.beginPath(); g.moveTo(0.4, 0.6); g.lineTo(0.24, 0.76); g.stroke()
        } else if (thing === "]") { // a shield with a cross
            disc()
            g.fillStyle = colour ? Theme.blue : Theme.paper
            g.beginPath(); g.moveTo(0.28, 0.24); g.lineTo(0.72, 0.24); g.lineTo(0.72, 0.5)
            g.bezierCurveTo(0.72, 0.68, 0.6, 0.76, 0.5, 0.82); g.bezierCurveTo(0.4, 0.76, 0.28, 0.68, 0.28, 0.5); g.closePath(); fs()
            g.strokeStyle = colour ? Theme.paper : Theme.ink
            g.beginPath(); g.moveTo(0.5, 0.3); g.lineTo(0.5, 0.74); g.moveTo(0.34, 0.44); g.lineTo(0.66, 0.44); g.stroke()
            g.strokeStyle = Theme.ink
        } else if (thing === "$") { // gold: a pile of three coins
            g.fillStyle = colour ? Theme.yellow : Theme.paper
            for (const [x, y] of [[0.36, 0.64], [0.64, 0.64], [0.5, 0.4]]) {
                ellipse(x, y, 0.18, 0.18); fs()
                ellipse(x, y, 0.1, 0.1); g.stroke()
            }
        } else if (thing === "*") { // the heart stone: a red cut gem in a heart's shape on the gold disc
            disc()
            heart(0.5, 0.48, 0.8, colour ? Theme.red : Theme.grey2)
            g.beginPath(); g.moveTo(0.36, 0.4); g.lineTo(0.5, 0.52); g.lineTo(0.64, 0.4); g.moveTo(0.5, 0.52); g.lineTo(0.5, 0.74); g.stroke()
        }
        g.restore()
    }
}
