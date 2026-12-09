import QtQuick
import "../../shell"

// River delta: an own game for two. 24 six-sided tiles fan out from the sea (bottom) up the river (top). The
// helper holds every rule (delta.go, play.go); the page draws the view and sends the taps.
// Upright the delta fills the top, the bands, the orders and the lines stand below it on the left, the market
// and the choices on the right. On its side the delta stands left with the bands, the orders and the lines
// under it; the market and the choices stand in a column on the right. The season wheel and the season's words
// sit in the two empty corners above the delta.
// A tile shows its good by a drawn sign and a letter, its four seasons by four small marks (filled: it pays),
// and the hut on it by the owner's piece (a hall: the piece in a square frame). A face-down tile is hatched with
// a "?"; a covered tile shows waves. A tile the next flood takes has a heavy frame and a wave sign on top.
// A tap on a tile or a channel shows what can be built there and its cost; one more tap builds. Each tile and
// each boat is its own drawing, so only a part whose look changes draws again. No animation and no timer.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property var lk: v && v.link ? v.link : null
    readonly property bool ready: !!v && !!v.tiles && v.tiles.length === 24 && !!v.players && v.players.length === 2 && !!v.costs
    readonly property var tiles: ready ? v.tiles : []
    readonly property var cost: ready ? v.costs : null
    readonly property int me: ready ? v.you : 0
    readonly property int other: 1 - me
    readonly property bool named: !!lk && !!lk.together
    readonly property bool linkedUp: !lk || lk.state === "play" || lk.state === "away"
    // The page may send a step now.
    readonly property bool free: ready && !v.over && linkedUp && !(lk && lk.pending) && !app.busy && !(app.thinking && !lk)
    readonly property bool myTurn: free && v.myTurn
    readonly property var offer: ready ? v.offer : null
    readonly property bool offerToMe: !!offer && offer.from !== me && !v.over
    readonly property bool canStep: myTurn && !offer          // build, trade, deliver, feast
    readonly property int gap: Math.round(20 * u)

    readonly property var goodWords: ["reed", "clay", "fish", "salt"]
    readonly property var goodLetters: ["R", "C", "F", "S"]
    readonly property var seasonWords: ["spring", "summer", "autumn", "winter"]
    readonly property var seasonShort: ["Spr", "Sum", "Aut", "Win"]

    Component.onCompleted: Levels.top = Math.max(Levels.top, 3)
    PointHandler { onActiveChanged: if (active) linkCard.wake() }

    // ---- Words ----
    function plural(n, one, many) { return n + " " + (n === 1 ? one : many) }
    // nameOf: a side at the start of a line. On one tablet the seats go by colour (with colour off by sign).
    function nameOf(s) {
        if (!ready) return ""
        if (v.mode === "same") return Theme.seatName(s)
        if (s === me) return "You"
        if (v.mode === "tablet") return "The tablet"
        return named ? lk.with : "The other player"
    }
    function nameIn(s) { const n = nameOf(s); return n === "You" || n === "The tablet" || n === "The other player" ? n.charAt(0).toLowerCase() + n.slice(1) : n }
    function whose(s) { const n = nameOf(s); return n === "You" ? "Your" : n + "'s" }
    function whoseIn(s) { const n = nameOf(s); return n === "You" ? "your" : nameIn(s) + "'s" }
    function goodFill(k) { return Theme.rowFill([1, 3, 0, 2][k] || 0) } // reed mint, clay rose, fish sky, salt yellow
    // "2 reed, 1 fish"; "nothing" for none.
    function goodsText(g) {
        const out = []
        for (let k = 0; k < 4; k++) if (g && g[k] > 0) out.push(g[k] + " " + goodWords[k])
        return out.length ? out.join(", ") : "nothing"
    }
    function sum(g) { let n = 0; for (let k = 0; k < 4; k++) n += g ? g[k] : 0; return n }
    function tileWord(t) { const x = tiles[t]; return x && x.good >= 0 ? "a " + goodWords[x.good] + " tile" : "a tile" }
    function seasonsText(bits) {
        const out = []
        for (let q = 0; q < 4; q++) if (bits & (1 << q)) out.push(seasonWords[q])
        return out.join(" and ")
    }
    // The payout of a seat this season: one line.
    function payLine(s) {
        if (!ready) return ""
        const e = v.last.find(x => x.kind === "pay" && x.seat === s)
        if (!e) return ""
        const hidden = sum(e.goods) === 0 && e.count > 0
        return nameOf(s) + " got " + (hidden ? plural(e.count, "good", "goods") : goodsText(e.goods)) + "."
    }
    function evText(e) {
        const n = nameOf(e.seat), g = e.good >= 0 ? goodWords[e.good] : ""
        switch (e.kind) {
        case "hut": return n + " built a hut on " + tileWord(e.tile) + "."
        case "hall": return n + " made a hall on " + tileWord(e.tile) + "."
        case "boat": return n + " put a boat on a channel."
        case "find": return "The boat opened a " + g + " tile: " + nameIn(e.seat) + " took " + e.n + " " + g + "."
        case "feast": return n + " held a feast: " + plural(cost.feastPoints, "point", "points") + "."
        case "sell": return n + " sold 1 " + g + " for " + plural(e.n, "shell", "shells") + "."
        case "buy": return n + " bought 1 " + g + " for " + plural(e.n, "shell", "shells") + "."
        case "offer": return n + " offered " + goodsText(e.goods) + " for " + goodsText(e.back) + "."
        case "accept": return n + " took the offer."
        case "refuse": return n + " said no to the offer."
        case "back": return n + " took the offer back."
        case "lapse": return "The offer ended with the turn."
        case "deliver": return n + " delivered " + e.name + ": " + plural(e.n, "point", "points") + "."
        case "end": return n + " ended the turn."
        case "help": return n + (n === "You" ? " are" : " is") + " behind: " + plural(e.n, "shell", "shells") + ", and the first turn."
        }
        return ""
    }
    // The lines of this season (the flood, the payouts, the help), then the newest moves.
    readonly property var seasonLines: {
        if (!ready) return []
        const q = seasonWords[v.season], floods = v.last.filter(e => e.kind === "flood").length
        const out = [q.charAt(0).toUpperCase() + q.slice(1) + (floods > 0 ? ": the flood covered " + plural(floods, "tile", "tiles") + "." : " pays:")]
        for (const s of [me, other]) {
            const l = payLine(s)
            if (l !== "") out.push(l)
        }
        for (const e of v.last) if (e.kind === "help") out.push(evText(e))
        return out
    }
    readonly property var moveLines: ready ? v.events.filter(e => e.kind !== "end").map(evText).filter(t => t !== "") : []

    // The one line under the bar: the season, what the seat got, what to do.
    function turnLine() {
        if (!ready) return ""
        if (v.over) {
            if (v.won < 0) return "The game is over: a draw."
            const tie = v.players[0].score.Total === v.players[1].score.Total
            return "The game is over: " + nameOf(v.won) + (nameOf(v.won) === "You" ? " win" : " wins")
                + (tie ? " on more goods and shells left." : ".")
        }
        const s = "Season: " + seasonWords[v.season] + "."
        if (offerToMe) return s + " " + nameOf(offer.from) + " makes " + (nameOf(me) === "You" ? "you" : nameIn(me)) + " an offer: take it or say no."
        if (!v.myTurn) {
            if (app.thinking && v.mode === "tablet") return s + " The tablet, " + Levels.seat(v.level, 3) + ", plays …"
            return s + " " + whose(v.turn) + " turn."
        }
        if (offer) return s + " " + (v.mode === "same" ? nameOf(me) + ": the" : "Your") + " offer waits for an answer."
        const pay = payLine(me) !== "" ? " " + payLine(me) : ""
        return s + pay + (v.mode === "same" ? " " + nameOf(me) + ": trade" : " Trade") + " or build, then End turn."
    }
    function linkText() {
        if (!lk) return ""
        if (lk.state === "away") return lk.together ? lk.text : "The other player is gone for now."
        if (lk.note !== "") return lk.note
        if (lk.pending) return "Sending …"
        if (lk.trying) return "The room does not answer. Trying again."
        return ""
    }

    // ---- The choice on the board: a tile or a channel ----
    property string selKind: ""
    property int selI: -1
    property string pressKey: ""
    property string turnKey: ""
    // One tablet for two: the seat whose step it is changed; the page says to hand the tablet over.
    property int lastYou: -1
    property bool handOver: false
    // The goods lie open on one tablet: said once.
    property bool openTold: false
    onVChanged: {
        if (!ready) return
        const k = v.round + ":" + v.turn + ":" + v.over
        if (k !== turnKey) { turnKey = k; selKind = ""; selI = -1 }
        if (v.mode === "same" && lastYou >= 0 && v.you !== lastYou) handOver = true
        lastYou = v.you
        if (v.mode === "same" && !v.over && !openTold) { openTold = true; openNote.open() }
    }
    function act(a) { handOver = false; app.act(a) }
    function choose(kind, i) {
        if (selKind === kind && selI === i) { selKind = ""; selI = -1; return }
        selKind = kind; selI = i
    }
    readonly property int selTile: ready && selKind === "tile" && selI >= 0 && selI < 24 ? selI : -1
    readonly property int selEdge: ready && selKind === "edge" && selI >= 0 && selI < v.edges.length ? selI : -1

    // ---- Geometry: pointy-top hexagons, row 0 at the sea (bottom) ----
    readonly property real sq3: Math.sqrt(3)
    readonly property int topRow: 3
    readonly property int span: 16 // half tile widths of the widest row
    readonly property int top0: bar.height + Math.round(gap / 2)
    readonly property int lineH: Math.round(96 * u)
    readonly property int sideW: land ? Math.round(600 * u) : 0
    readonly property var boardBox: {
        const y = top0 + lineH + Math.round(gap / 2)
        const w = land ? width - sideW - 3 * gap : width - 2 * gap
        const hMax = land ? height * 0.52 : height * 0.4
        return { x: gap, y: y, w: w, h: hMax }
    }
    readonly property real rad: Math.max(20, Math.min(boardBox.w / (span / 2 * sq3), boardBox.h / (1.5 * topRow + 2.45)))
    readonly property real hw: sq3 * rad
    readonly property real ox: boardBox.x + (boardBox.w - span / 2 * hw) / 2
    readonly property real oy: boardBox.y
    readonly property real boardH: (1.5 * topRow + 2.45) * rad
    // A tile while the view changes under a Repeater that still has its old count.
    readonly property var blankTile: ({ good: -1, seasons: 0, open: false, wet: false, owner: -1, hall: false, warn: false, row: 0, x2: 0, hut: "", hallWhy: "" })
    function tileAt(t) { return tiles[t] || blankTile }
    function tcx(t) { return ox + tileAt(t).x2 * hw / 2 }
    function tcy(t) { return oy + rad + (topRow - tileAt(t).row) * 1.5 * rad }
    // The channels round each tile.
    readonly property var edgesOf: {
        const out = []
        for (let t = 0; t < 24; t++) out.push([])
        if (!ready) return out
        v.edges.forEach((e, i) => { out[e[0]].push(i); out[e[1]].push(i) })
        return out
    }
    // hit: the tile or channel under a point of the board: the inner circle of a tile is the tile, the ring
    // near a side shared with another tile is the channel there.
    function hit(px, py) {
        let best = -1, bd = 1e12
        for (let t = 0; t < tiles.length; t++) {
            const dx = px - tcx(t), dy = py - tcy(t), d = dx * dx + dy * dy
            if (d < bd) { bd = d; best = t }
        }
        const d = Math.sqrt(bd)
        if (best < 0 || d > rad) return null
        if (d < 0.45 * rad) return { kind: "tile", i: best }
        const ax = (px - tcx(best)) / d, ay = (py - tcy(best)) / d
        let be = -1, bc = Math.cos(Math.PI / 6) - 0.001
        for (const e of edgesOf[best]) {
            const o = v.edges[e][0] === best ? v.edges[e][1] : v.edges[e][0]
            const bx = tcx(o) - tcx(best), by = tcy(o) - tcy(best), l = Math.hypot(bx, by)
            const c = (ax * bx + ay * by) / l
            if (c >= bc) { bc = c; be = e }
        }
        return be >= 0 ? { kind: "edge", i: be } : { kind: "tile", i: best }
    }
    // Upright: the blocks under the delta in two columns: the bands, the orders and the lines on the left, the
    // market and the choices on the right. On its side: the market and the choices in the right column; under the
    // delta the bands and the lines on the left, the orders on the right.
    readonly property int y1: Math.round(oy + boardH + gap)
    readonly property int colW: land ? Math.floor((boardBox.w - gap) / 2) : Math.floor((width - 3 * gap) / 2)
    readonly property int bandH: Math.round(176 * u)
    readonly property int orderH: Math.round(128 * u)
    readonly property int ordersH: Math.round(58 * u) + 3 * (orderH + Math.round(12 * u))
    readonly property var bandsBox: ({ x: gap, y: y1, w: colW, h: 2 * bandH + gap })
    readonly property var ordersBox: land ? { x: 2 * gap + colW, y: y1, w: colW, h: height - y1 - gap }
                                          : { x: gap, y: bandsBox.y + bandsBox.h + gap, w: colW, h: ordersH }
    readonly property var linesBox: land ? { x: gap, y: bandsBox.y + bandsBox.h + gap, w: colW, h: height - (bandsBox.y + bandsBox.h + gap) - gap }
                                         : { x: gap, y: ordersBox.y + ordersBox.h + gap, w: colW, h: height - (ordersBox.y + ordersBox.h + gap) - gap }
    readonly property int marketRow: Math.round(88 * u)
    readonly property var marketBox: land ? { x: width - sideW - gap, y: boardBox.y, w: sideW, h: Math.round(60 * u) + 4 * (marketRow + Math.round(8 * u)) }
                                          : { x: 2 * gap + colW, y: y1, w: colW, h: Math.round(60 * u) + 4 * (marketRow + Math.round(8 * u)) }
    readonly property var actBox: ({ x: marketBox.x, y: marketBox.y + marketBox.h + gap, w: marketBox.w, h: height - (marketBox.y + marketBox.h + gap) - gap })

    // ---- Drawing a good's sign in a box of size s around (x, y) ----
    function drawGood(c, k, x, y, s, ink) {
        c.fillStyle = ink; c.strokeStyle = ink
        if (k === 0) { // reed: three stalks with heads
            c.lineWidth = Math.max(2, s * 0.07)
            for (const dx of [-0.26, 0, 0.26]) {
                c.beginPath(); c.moveTo(x + dx * s * 0.6, y + 0.46 * s); c.lineTo(x + dx * s, y - 0.12 * s); c.stroke()
                c.fillRect(x + dx * s - 0.07 * s, y - 0.46 * s, 0.14 * s, 0.36 * s)
            }
        } else if (k === 1) { // clay: bricks
            const bw = 0.42 * s, bh = 0.24 * s
            c.fillRect(x - 0.45 * s, y - 0.32 * s, bw, bh); c.fillRect(x + 0.03 * s, y - 0.32 * s, bw, bh)
            c.fillRect(x - 0.21 * s, y - 0.02 * s, bw, bh)
            c.fillRect(x - 0.45 * s, y + 0.28 * s, bw, bh * 0.8); c.fillRect(x + 0.03 * s, y + 0.28 * s, bw, bh * 0.8)
        } else if (k === 2) { // fish: body and tail
            c.beginPath(); c.ellipse(x - 0.46 * s, y - 0.2 * s, 0.66 * s, 0.4 * s); c.fill()
            c.beginPath(); c.moveTo(x + 0.12 * s, y); c.lineTo(x + 0.46 * s, y - 0.24 * s); c.lineTo(x + 0.46 * s, y + 0.24 * s); c.closePath(); c.fill()
            c.fillStyle = Theme.paper; c.beginPath(); c.ellipse(x - 0.34 * s, y - 0.08 * s, 0.1 * s, 0.1 * s); c.fill()
        } else { // salt: a heap and three grains
            c.beginPath(); c.moveTo(x - 0.46 * s, y + 0.42 * s); c.lineTo(x, y - 0.12 * s); c.lineTo(x + 0.46 * s, y + 0.42 * s); c.closePath(); c.fill()
            for (const p of [[-0.26, -0.3], [0.02, -0.44], [0.28, -0.28]]) {
                c.save(); c.translate(x + p[0] * s, y + p[1] * s); c.rotate(Math.PI / 4)
                c.fillRect(-0.06 * s, -0.06 * s, 0.12 * s, 0.12 * s); c.restore()
            }
        }
    }
    readonly property real warnWaveY: 0.74 // the wave mark of a tile the next flood takes: its height above the centre, in radii
    function drawWaves(c, x, y, w, s, ink) {
        c.strokeStyle = ink; c.lineWidth = Math.max(2, s * 0.1)
        c.beginPath()
        const n = Math.max(2, Math.round(w / s))
        c.moveTo(x, y)
        for (let i = 0; i < n; i++) {
            const x0 = x + i * w / n
            c.quadraticCurveTo(x0 + w / n / 4, y - s * 0.35, x0 + w / n / 2, y)
            c.quadraticCurveTo(x0 + 3 * w / n / 4, y + s * 0.35, x0 + w / n, y)
        }
        c.stroke()
    }

    Bar {
        id: bar
        app: page.app; title: "River delta"; width: parent.width
        status: page.linkText() !== "" ? page.linkText() : page.moveLines.length ? page.moveLines[page.moveLines.length - 1] : ""
        Btn { u: page.u; quiet: true; text: "Code"; visible: !!page.lk && linkCard.hidden && page.lk.state === "waiting"; onClicked: linkCard.hidden = false }
        Btn { u: page.u; quiet: true; text: "Signs"; onClicked: signs.open() }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: setup.open() }
    }

    // ---- The turn line ----
    Label {
        visible: page.ready
        x: page.gap; y: page.top0; width: page.width - 2 * page.gap; height: page.lineH
        verticalAlignment: Text.AlignVCenter
        wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
        font.bold: true; font.pixelSize: Math.round(Theme.body * page.u)
        text: page.turnLine()
    }

    // ---- The delta ----
    Item {
        id: board
        anchors.fill: parent
        visible: page.ready

        // The sea under the mouth row.
        Canvas {
            x: Math.round(page.ox); y: Math.round(page.oy + 6.3 * page.rad)
            width: Math.round(page.span / 2 * page.hw); height: Math.round(0.65 * page.rad)
            readonly property string look: Theme.on + " " + width + "x" + height
            onLookChanged: requestPaint()
            onPaint: {
                const c = getContext("2d")
                c.reset()
                c.fillStyle = Theme.selectFill; c.fillRect(0, 0, width, height)
                page.drawWaves(c, width * 0.3, height * 0.62, width * 0.4, height * 0.3, Theme.ink)
            }
        }
        Label {
            x: Math.round(page.ox + 0.3 * page.hw); y: Math.round(page.oy + 6.62 * page.rad)
            font.bold: true; font.pixelSize: Math.round(Theme.small * page.u); text: "Sea"
        }
        Label {
            x: Math.round(page.ox + page.span / 2 * page.hw - width - 0.3 * page.hw); y: Math.round(page.oy + 6.62 * page.rad)
            font.pixelSize: Math.round(Theme.small * page.u); text: "It rises each winter."
        }

        // The season wheel in the top left corner: four quarters, the season now filled, the hand on it; winter
        // carries the waves of the flood.
        Canvas {
            id: wheel
            readonly property int d: Math.round(Math.min(1.5 * page.rad, 2.3 * page.hw - 10 * page.u))
            x: Math.round(page.ox + 0.15 * page.hw); y: Math.round(page.oy)
            width: d; height: d
            readonly property int season: page.ready ? page.v.season : 0
            readonly property real hand: 0.28 // the hand's length in radii: clear of the word it points at (tst_page: wheelHand)
            readonly property string look: season + " " + Theme.on + " " + width
            onLookChanged: requestPaint()
            onPaint: {
                const c = getContext("2d"), r = d / 2 - 3, cx = d / 2, cy = d / 2
                c.reset()
                for (let q = 0; q < 4; q++) {
                    const a0 = -Math.PI / 2 + q * Math.PI / 2, a1 = a0 + Math.PI / 2
                    c.beginPath(); c.moveTo(cx, cy); c.arc(cx, cy, r, a0, a1, false); c.closePath()
                    c.fillStyle = q === season ? Theme.selectFill : Theme.paper; c.fill()
                    c.strokeStyle = Theme.ink; c.lineWidth = q === season ? Math.max(4, d * 0.035) : 2; c.stroke()
                }
                // the waves in winter's quarter
                page.drawWaves(c, cx - r * 0.66, cy - r * 0.7, r * 0.52, r * 0.16, Theme.ink)
                // the hand
                const am = -Math.PI / 2 + (season + 0.5) * Math.PI / 2
                c.strokeStyle = Theme.ink; c.lineWidth = Math.max(4, d * 0.04); c.lineCap = "round"
                c.beginPath(); c.moveTo(cx, cy); c.lineTo(cx + Math.cos(am) * r * hand, cy + Math.sin(am) * r * hand); c.stroke()
                c.fillStyle = Theme.ink; c.beginPath(); c.ellipse(cx - d * 0.05, cy - d * 0.05, d * 0.1, d * 0.1); c.fill()
            }
            Repeater {
                model: 4
                Label {
                    readonly property real am: -Math.PI / 2 + (index + 0.5) * Math.PI / 2
                    x: Math.round(wheel.d / 2 + Math.cos(am) * wheel.d * 0.3 - width / 2 - (index === 3 ? wheel.d * 0.04 : 0)) // winter's word clear of the hand
                    y: Math.round(wheel.d / 2 + Math.sin(am) * wheel.d * 0.3 - height / 2 + (index === 3 ? wheel.d * 0.02 : 0))
                    font.bold: index === wheel.season
                    font.pixelSize: Math.round(Math.min(Theme.small * page.u, wheel.d * 0.15)); text: page.seasonShort[index]
                }
            }
        }
        // The season's words in the top right corner.
        Column {
            readonly property real rightX: page.ox + page.span / 2 * page.hw - 0.1 * page.hw
            width: Math.round(2.4 * page.hw); x: Math.round(rightX - width); y: Math.round(page.oy)
            spacing: Math.round(4 * page.u)
            Label {
                width: parent.width; horizontalAlignment: Text.AlignRight; elide: Text.ElideRight
                font.bold: true; font.pixelSize: Math.round(Theme.small * page.u)
                text: !page.ready ? "" : "Season " + page.v.round + " of " + page.v.rounds + ": " + page.seasonWords[page.v.season]
            }
            Label {
                width: parent.width; horizontalAlignment: Text.AlignRight; elide: Text.ElideRight
                font.pixelSize: Math.round(Theme.small * page.u)
                text: !page.ready ? "" : page.v.round >= page.v.rounds ? "The last season."
                    : page.v.round + 1 >= page.v.rounds ? "Next: " + page.seasonWords[(page.v.season + 1) % 4] + ", the last."
                    : "Next: " + page.seasonWords[(page.v.season + 1) % 4] + ", then " + page.seasonWords[(page.v.season + 2) % 4]
            }
            Label {
                width: parent.width; horizontalAlignment: Text.AlignRight; elide: Text.ElideRight
                font.bold: page.ready && page.v.floodIn === 1
                font.pixelSize: Math.round(Theme.small * page.u)
                text: !page.ready ? "" : page.v.floodIn < 0 ? "No flood before the end." : page.v.floodIn === 0 ? "The flood came this winter."
                    : page.v.floodIn === 1 ? "Flood next season." : "Flood in " + page.v.floodIn + " seasons."
            }
        }

        // The tiles.
        Repeater {
            model: page.ready ? 24 : 0
            Item {
                id: cell
                readonly property var t: page.tileAt(index)
                readonly property bool pressed: page.pressKey === "t" + index
                readonly property bool chosen: page.selTile === index
                readonly property bool marked: page.lastTiles.indexOf(index) >= 0
                readonly property real rr: page.rad
                x: Math.round(page.tcx(index) - page.hw / 2); y: Math.round(page.tcy(index) - page.rad)
                width: Math.round(page.hw); height: Math.round(2 * page.rad)

                Canvas {
                    anchors.fill: parent
                    readonly property color fill: cell.pressed ? Theme.pressed : !cell.t.open ? Theme.grey1 : cell.t.wet ? Theme.paper : page.goodFill(cell.t.good)
                    readonly property string look: fill + " " + cell.t.good + " " + cell.t.seasons + " " + cell.t.open + cell.t.wet + cell.t.warn
                        + cell.chosen + cell.marked + " " + (page.ready ? page.v.season : 0) + " " + Theme.on + " " + width + "x" + height
                    onLookChanged: requestPaint()
                    onPaint: {
                        const c = getContext("2d"), w = width, h = height, R = h / 2, t = cell.t
                        const ink = cell.pressed ? Theme.paper : Theme.ink
                        c.reset()
                        const hex = (k) => {
                            c.beginPath()
                            for (let i = 0; i < 6; i++) {
                                const a = Math.PI / 6 + i * Math.PI / 3
                                const x = w / 2 + k * R * Math.cos(a), y = h / 2 + k * R * Math.sin(a)
                                if (i === 0) c.moveTo(x, y); else c.lineTo(x, y)
                            }
                            c.closePath()
                        }
                        c.lineJoin = "round"
                        hex(0.97); c.fillStyle = fill; c.fill()
                        if (!t.open && !cell.pressed) { // face down: hatched
                            c.save(); hex(0.97); c.clip()
                            c.strokeStyle = Theme.grey3; c.lineWidth = Math.max(2, R * 0.025)
                            for (let k = -2 * w; k < 2 * w; k += R * 0.22) { c.beginPath(); c.moveTo(k, 0); c.lineTo(k + h, h); c.stroke() }
                            c.restore()
                        }
                        hex(0.97); c.strokeStyle = Theme.ink; c.lineWidth = Math.max(2, R * 0.035); c.stroke()
                        if (t.wet) {
                            for (const dy of [-0.42, -0.05, 0.32]) page.drawWaves(c, w / 2 - 0.62 * R, h / 2 + dy * R, 1.24 * R, 0.22 * R, ink)
                        }
                        if (t.open && !t.wet) {
                            page.drawGood(c, t.good, w / 2 - 0.24 * R, h / 2 - 0.4 * R, 0.42 * R, ink)
                            // the four seasons: filled where the tile pays; a bar under the season now
                            const m = 0.17 * R, g = 0.07 * R, x0 = w / 2 - (4 * m + 3 * g) / 2, y0 = h / 2 + 0.0 * R
                            for (let q = 0; q < 4; q++) {
                                const x = x0 + q * (m + g)
                                c.lineWidth = Math.max(2, R * 0.03); c.strokeStyle = ink; c.fillStyle = ink
                                if (t.seasons & (1 << q)) c.fillRect(x, y0, m, m); else c.strokeRect(x + 1, y0 + 1, m - 2, m - 2)
                                if (q === page.v.season) c.fillRect(x - 0.02 * R, y0 + m + 0.05 * R, m + 0.04 * R, Math.max(3, 0.045 * R))
                            }
                        }
                        if (t.warn && !cell.pressed) { hex(0.84); c.strokeStyle = Theme.bad; c.lineWidth = R * 0.1; c.stroke() }
                        if (cell.chosen && !cell.pressed) { hex(0.8); c.strokeStyle = Theme.select; c.lineWidth = R * 0.12; c.stroke() }
                        if (t.warn && !cell.pressed) { // the next flood takes it: waves on a patch of the tile's own colour over the frames
                            const y = h / 2 - page.warnWaveY * R, r = 0.1 * R
                            c.beginPath(); c.moveTo(w / 2 - 0.34 * R, y - r); c.lineTo(w / 2 + 0.34 * R, y - r)
                            c.arc(w / 2 + 0.34 * R, y, r, -Math.PI / 2, Math.PI / 2); c.lineTo(w / 2 - 0.34 * R, y + r)
                            c.arc(w / 2 - 0.34 * R, y, r, Math.PI / 2, 3 * Math.PI / 2); c.closePath()
                            c.fillStyle = fill; c.fill()
                            page.drawWaves(c, w / 2 - 0.3 * R, y, 0.6 * R, 0.16 * R, Theme.ink)
                        }
                        if (cell.marked && !cell.pressed) { // a small flag at the top: the last move or flood
                            c.beginPath(); c.moveTo(w / 2, h / 2 - 0.95 * R); c.lineTo(w / 2 + 0.2 * R, h / 2 - 0.66 * R)
                            c.lineTo(w / 2 - 0.2 * R, h / 2 - 0.66 * R); c.closePath()
                            c.fillStyle = Theme.lastMark; c.fill()
                        }
                    }
                }
                Label {
                    visible: cell.t.open && !cell.t.wet
                    x: Math.round(parent.width / 2 + 0.06 * cell.rr); y: Math.round(parent.height / 2 - 0.4 * cell.rr - height / 2)
                    font.bold: true; font.pixelSize: Math.round(0.42 * cell.rr)
                    color: cell.pressed ? Theme.paper : Theme.ink
                    text: cell.t.good >= 0 ? page.goodLetters[cell.t.good] : ""
                }
                Label {
                    visible: !cell.t.open
                    anchors.horizontalCenter: parent.horizontalCenter; y: Math.round(parent.height / 2 - 0.42 * cell.rr - height / 2)
                    font.bold: true; font.pixelSize: Math.round(0.5 * cell.rr)
                    color: cell.pressed ? Theme.paper : Theme.ink
                    text: "?"
                }
                Label {
                    visible: cell.t.wet
                    anchors.horizontalCenter: parent.horizontalCenter; y: Math.round(parent.height / 2 + 0.5 * cell.rr - height / 2)
                    font.pixelSize: Math.round(Math.min(Theme.small * page.u, 0.26 * cell.rr))
                    color: cell.pressed ? Theme.paper : Theme.ink
                    text: "water"
                }
                // The hut: the owner's piece; a hall: the piece in a square frame.
                Rectangle {
                    visible: cell.t.owner >= 0 && cell.t.hall
                    anchors.horizontalCenter: parent.horizontalCenter
                    y: Math.round(parent.height / 2 + 0.47 * cell.rr - height / 2)
                    width: Math.round(0.62 * cell.rr); height: width
                    color: "transparent"; border.width: Math.max(4, Math.round(0.07 * cell.rr)); border.color: cell.pressed ? Theme.paper : Theme.ink
                }
                Piece {
                    visible: cell.t.owner >= 0
                    anchors.horizontalCenter: parent.horizontalCenter
                    y: Math.round(parent.height / 2 + 0.47 * cell.rr - height / 2)
                    size: Math.round((cell.t.hall ? 0.48 : 0.56) * cell.rr); seat: Math.max(0, cell.t.owner); pressed: cell.pressed
                }
            }
        }

        // The channels: a boat in its owner's colour with the owner's sign; a dashed hull where a boat may go
        // round the chosen tile; a heavy hull for the chosen channel.
        Repeater {
            model: page.ready ? page.v.edges.length : 0
            Item {
                id: ch
                readonly property var e: page.ready && page.v.edges[index] ? page.v.edges[index] : [0, 0]
                readonly property int owner: page.ready && index < page.v.boats.length ? page.v.boats[index] : -1
                readonly property bool pressed: page.pressKey === "e" + index
                readonly property bool chosen: page.selEdge === index
                readonly property bool may: page.selTile >= 0 && page.canStep && owner < 0 && page.edgesOf[page.selTile].indexOf(index) >= 0
                    && page.v.boatWhy[index] === ""
                readonly property bool marked: page.lastEdges.indexOf(index) >= 0
                readonly property real mx: (page.tcx(e[0]) + page.tcx(e[1])) / 2
                readonly property real my: (page.tcy(e[0]) + page.tcy(e[1])) / 2
                readonly property real ang: Math.atan2(page.tcy(e[1]) - page.tcy(e[0]), page.tcx(e[1]) - page.tcx(e[0])) * 180 / Math.PI + 90
                visible: owner >= 0 || pressed || chosen || may
                width: Math.round(0.72 * page.rad); height: Math.round(0.32 * page.rad)
                x: Math.round(mx - width / 2); y: Math.round(my - height / 2)
                rotation: ang
                Canvas {
                    anchors.fill: parent
                    readonly property string look: ch.owner + " " + ch.pressed + ch.chosen + ch.may + ch.marked + " " + Theme.on + " " + width + "x" + height
                    onLookChanged: requestPaint()
                    onPaint: {
                        const c = getContext("2d"), w = width, h = height, b = Math.max(3, h * 0.1)
                        c.reset()
                        const hull = () => {
                            c.beginPath(); c.moveTo(b, h / 2); c.lineTo(w * 0.22, b); c.lineTo(w * 0.78, b); c.lineTo(w - b, h / 2)
                            c.lineTo(w * 0.78, h - b); c.lineTo(w * 0.22, h - b); c.closePath()
                        }
                        hull()
                        if (ch.pressed) { c.fillStyle = Theme.pressed; c.fill(); return }
                        if (ch.owner >= 0) {
                            c.fillStyle = Theme.seatColour(ch.owner); c.fill()
                            c.strokeStyle = ch.chosen ? Theme.select : ch.marked ? Theme.lastMark : Theme.ink
                            c.lineWidth = ch.chosen || ch.marked ? b * 1.8 : b; c.stroke()
                        } else {
                            c.fillStyle = Theme.paper; c.fill()
                            c.strokeStyle = ch.chosen ? Theme.select : Theme.target; c.lineWidth = ch.chosen ? b * 1.8 : b
                            c.stroke()
                            // dashes inside: the place is free
                            c.fillStyle = c.strokeStyle
                            for (let x = w * 0.3; x < w * 0.7; x += w * 0.16) c.fillRect(x, h / 2 - b / 2, w * 0.08, b)
                        }
                    }
                }
                Sign {
                    visible: ch.owner >= 0 && !ch.pressed
                    anchors.centerIn: parent; width: Math.round(parent.height * 0.62); height: width
                    kind: Theme.seatSigns[Math.max(0, ch.owner)] || "dot"
                    colour: Theme.seatSignInk(Math.max(0, ch.owner))
                }
            }
        }

        // One area takes every tap on the delta and finds the tile or channel under the finger.
        MouseArea {
            x: Math.round(page.ox); y: Math.round(page.oy)
            width: Math.round(page.span / 2 * page.hw); height: Math.round(6.5 * page.rad)
            enabled: page.ready
            function at(m) { return page.hit(m.x + x, m.y + y) }
            onPressed: (m) => { const h = at(m); page.pressKey = h ? (h.kind === "tile" ? "t" : "e") + h.i : "" }
            onReleased: page.pressKey = ""
            onCanceled: page.pressKey = ""
            onClicked: (m) => { const h = at(m); if (h) page.choose(h.kind, h.i) }
        }
    }
    // Tiles and boats of the last moves of the other side and of the flood.
    readonly property var lastTiles: {
        if (!ready) return []
        const out = []
        for (const e of v.events) if (e.seat !== me && (e.kind === "hut" || e.kind === "hall" || e.kind === "find")) out.push(e.tile)
        for (const e of v.last) if (e.kind === "flood") out.push(e.tile)
        return out
    }
    readonly property var lastEdges: ready ? v.events.filter(e => e.seat !== me && e.kind === "boat").map(e => e.tile) : []

    // ---- The two sides: name, points, goods, shells, buildings ----
    Repeater {
        model: page.ready ? 2 : 0
        Rectangle {
            id: band
            readonly property int s: index === 0 ? page.me : page.other
            readonly property var p: page.v.players[s]
            readonly property bool turn: !page.v.over && page.v.turn === s
            x: page.bandsBox.x; y: page.bandsBox.y + index * (page.bandH + page.gap)
            width: page.bandsBox.w; height: page.bandH
            radius: Math.round(14 * page.u); antialiasing: true
            color: Theme.seatFill(s); border.width: turn ? Theme.outline * 2 : Theme.line; border.color: Theme.ink
            Column {
                x: Math.round(18 * page.u); y: Math.round(12 * page.u); width: parent.width - 2 * x
                spacing: Math.round(8 * page.u)
                Item {
                    width: parent.width; height: Math.round(52 * page.u)
                    Piece { id: bp; anchors.verticalCenter: parent.verticalCenter; size: Math.round(50 * page.u); seat: band.s }
                    Label {
                        anchors.left: bp.right; anchors.leftMargin: Math.round(12 * page.u); anchors.verticalCenter: parent.verticalCenter
                        width: parent.width - bp.width - pts.width - Math.round(30 * page.u); elide: Text.ElideRight
                        font.bold: true; font.pixelSize: Math.round(Theme.body * page.u)
                        text: (band.p.tablet ? "The tablet, " + Levels.seat(page.v.level, 3) : page.nameOf(band.s)) + (band.turn ? " ◆ on turn" : "")
                    }
                    Label {
                        id: pts
                        anchors.right: parent.right; anchors.verticalCenter: parent.verticalCenter
                        font.bold: true; font.pixelSize: Math.round(Theme.big * page.u)
                        text: page.plural(band.p.score.Total, "point", "points")
                    }
                }
                Row {
                    spacing: Math.round(10 * page.u)
                    Repeater {
                        model: band.p.goods ? 4 : 0
                        GoodChip { pg: page; k: index; h: Math.round(54 * page.u); text: page.goodLetters[index] + " " + (band.p.goods ? band.p.goods[index] : 0) }
                    }
                    Label {
                        visible: !band.p.goods
                        anchors.verticalCenter: parent.verticalCenter
                        font.pixelSize: Math.round(Theme.body * page.u)
                        text: "Goods: " + band.p.count + " in all ·"
                    }
                    Label {
                        anchors.verticalCenter: parent.verticalCenter
                        font.bold: true; font.pixelSize: Math.round(Theme.body * page.u)
                        text: page.plural(band.p.shells, "shell", "shells")
                    }
                }
                Label {
                    width: parent.width; elide: Text.ElideRight
                    font.pixelSize: Math.round(Theme.small * page.u)
                    text: "Huts " + band.p.huts + " · halls " + band.p.halls + " · boats " + band.p.boats
                        + " · orders " + band.p.orders + " · feasts " + band.p.feasts
                }
            }
        }
    }

    // ---- The open orders ----
    Rectangle {
        visible: page.ready
        x: page.ordersBox.x; y: page.ordersBox.y; width: page.ordersBox.w; height: page.ordersBox.h
        radius: Math.round(14 * page.u); antialiasing: true
        color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
        Label {
            x: Math.round(18 * page.u); y: Math.round(10 * page.u); width: parent.width - 2 * x; elide: Text.ElideRight
            font.bold: true; font.pixelSize: Math.round(Theme.body * page.u)
            text: !page.ready ? "" : "Orders · " + page.v.stack + " more face down"
        }
        Repeater {
            id: repOrd; readonly property var items: page.ready ? page.v.orders : []
            model: items.length
            Item {
                readonly property var o: repOrd.items[index]
                x: Math.round(18 * page.u); y: Math.round(58 * page.u) + index * (page.orderH + Math.round(12 * page.u))
                width: parent.width - 2 * x; height: page.orderH
                Rectangle { width: parent.width; height: Theme.line; color: Theme.grey2; y: -Math.round(6 * page.u) }
                Column {
                    width: parent.width - deliver.width - Math.round(12 * page.u)
                    spacing: Math.round(4 * page.u)
                    Label {
                        width: parent.width; elide: Text.ElideRight
                        font.bold: true; font.pixelSize: Math.round(Theme.small * page.u)
                        text: o.name + ": " + page.plural(o.points, "point", "points")
                    }
                    Row {
                        spacing: Math.round(8 * page.u)
                        Repeater {
                            model: 4
                            GoodChip {
                                visible: o.need[index] > 0
                                pg: page; k: index; h: Math.round(42 * page.u); text: page.goodLetters[index] + " " + o.need[index]
                            }
                        }
                    }
                    Label {
                        visible: o.why !== "" && page.canStep
                        width: parent.width; elide: Text.ElideRight
                        font.pixelSize: Math.round(Theme.small * page.u); color: Theme.grey3
                        text: o.why
                    }
                }
                Btn {
                    id: deliver
                    anchors.right: parent.right; anchors.top: parent.top
                    u: page.u; text: "Deliver"; enabled: page.canStep && o.why === ""
                    onClicked: page.act({ deliver: o.id })
                }
            }
        }
    }

    // ---- This season and the last moves ----
    Rectangle {
        visible: page.ready
        x: page.linesBox.x; y: page.linesBox.y; width: page.linesBox.w; height: page.linesBox.h
        radius: Math.round(14 * page.u); antialiasing: true
        color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
        clip: true
        readonly property int lineH: Math.round(Theme.small * 1.3 * page.u)
        readonly property int fit: Math.max(1, Math.floor((height - Math.round(24 * page.u)) / lineH))
        readonly property var all: page.seasonLines.concat(page.moveLines.slice(-Math.max(0, fit - page.seasonLines.length)))
        Column {
            x: Math.round(18 * page.u); y: Math.round(12 * page.u); width: parent.width - 2 * x
            Repeater {
                id: repLine; readonly property var items: parent.parent.all.slice(0, parent.parent.fit)
                model: items.length
                Label {
                    readonly property var modelData: repLine.items[index]
                    width: parent.width; height: parent.parent.lineH; elide: Text.ElideRight; verticalAlignment: Text.AlignVCenter
                    font.pixelSize: Math.round(Theme.small * page.u)
                    font.bold: index < page.seasonLines.length
                    text: modelData
                }
            }
        }
    }

    // ---- The market ----
    Rectangle {
        id: market
        visible: page.ready
        x: page.marketBox.x; y: page.marketBox.y; width: page.marketBox.w; height: page.marketBox.h
        radius: Math.round(14 * page.u); antialiasing: true
        color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
        readonly property int rowH: page.marketRow
        Label {
            x: Math.round(18 * page.u); y: Math.round(10 * page.u); width: parent.width - 2 * x; elide: Text.ElideRight
            font.bold: true; font.pixelSize: Math.round(Theme.body * page.u)
            text: !page.ready ? "" : "Market · " + page.plural(page.v.steps, "step", "steps") + " left"
        }
        Repeater {
            model: page.ready ? 4 : 0
            Item {
                readonly property int k: index
                readonly property int mv: page.v.moved[k]
                readonly property var mine: page.v.players[page.me]
                x: Math.round(18 * page.u); y: Math.round(56 * page.u) + index * (market.rowH + Math.round(8 * page.u))
                width: market.width - 2 * x; height: market.rowH
                GoodChip {
                    id: mchip
                    anchors.verticalCenter: parent.verticalCenter
                    pg: page; k: parent.k; h: Math.round(58 * page.u); text: page.goodWords[parent.k]
                }
                Column {
                    anchors.left: mchip.right; anchors.leftMargin: Math.round(12 * page.u); anchors.verticalCenter: parent.verticalCenter
                    width: parent.width - mchip.width - sell.width - buy.width - Math.round(40 * page.u)
                    Label {
                        width: parent.width; elide: Text.ElideRight
                        font.pixelSize: Math.round(Theme.small * page.u); font.bold: true
                        text: "sells " + page.v.prices[parent.parent.k] + (parent.parent.mv > 0 ? " ▲" : parent.parent.mv < 0 ? " ▼" : "")
                    }
                    Label {
                        width: parent.width; elide: Text.ElideRight
                        font.pixelSize: Math.round(Theme.small * page.u)
                        text: "buys " + page.v.buy[parent.parent.k]
                    }
                }
                Btn {
                    id: sell
                    anchors.right: buy.left; anchors.rightMargin: Math.round(10 * page.u); anchors.verticalCenter: parent.verticalCenter
                    u: page.u; text: "Sell"
                    enabled: page.canStep && page.v.steps > 0 && !!parent.mine.goods && parent.mine.goods[parent.k] > 0
                    onClicked: page.act({ sell: parent.k })
                }
                Btn {
                    id: buy
                    anchors.right: parent.right; anchors.verticalCenter: parent.verticalCenter
                    u: page.u; text: "Buy"
                    enabled: page.canStep && page.v.steps > 0 && parent.mine.shells >= page.v.buy[parent.k]
                    onClicked: page.act({ buy: parent.k })
                }
            }
        }
    }

    // ---- The choices: whose step, the chosen tile or channel, an offer, and Offer, Feast, End turn ----
    Rectangle {
        id: choices
        visible: page.ready
        x: page.actBox.x; y: page.actBox.y; width: page.actBox.w; height: page.actBox.h
        radius: Math.round(14 * page.u); antialiasing: true
        color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
        readonly property int pad: Math.round(18 * page.u)
        readonly property var t: page.selTile >= 0 ? page.tiles[page.selTile] : null
        readonly property var ed: page.selEdge >= 0 ? page.v.edges[page.selEdge] : null
        readonly property int boatOwner: page.selEdge >= 0 ? page.v.boats[page.selEdge] : -1
        Column {
            x: choices.pad; y: choices.pad; width: parent.width - 2 * x
            spacing: Math.round(12 * page.u)
            // The game is over: the count per source stays in view after the end card.
            Label {
                visible: page.ready && page.v.over
                width: choices.width - 2 * choices.pad; wrapMode: Text.Wrap
                font.bold: true; font.pixelSize: Math.round(Theme.body * page.u)
                text: page.ready && page.v.over ? page.turnLine() : ""
            }
            Loader { active: page.ready && page.v.over; visible: active; sourceComponent: countGrid }
            Btn { u: page.u; strong: true; text: "New game"; visible: page.ready && page.v.over && !page.app.togetherLive; onClicked: setup.open() }
            // Whose step it is; on one tablet the hand-over.
            Row {
                visible: page.ready && !page.v.over
                spacing: Math.round(12 * page.u)
                Piece {
                    anchors.verticalCenter: parent.verticalCenter; size: Math.round(52 * page.u)
                    seat: page.offerToMe ? page.me : page.ready ? page.v.turn : 0
                }
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    width: choices.width - 2 * choices.pad - Math.round(64 * page.u); wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                    font.bold: true; font.pixelSize: Math.round(Theme.body * page.u)
                    text: {
                        if (!page.ready) return ""
                        const s = page.offerToMe ? page.me : page.v.turn
                        const n = page.whose(s) + (page.offerToMe ? " answer." : " turn.")
                        return page.v.mode === "same" && page.handOver ? n + " Hand the tablet to " + page.nameOf(s) + "." : n
                    }
                }
            }
            // An offer to me: take it or say no.
            Label {
                visible: page.offerToMe
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * page.u)
                text: !page.offerToMe ? "" : page.nameOf(page.offer.from) + " gives " + page.goodsText(page.offer.give) + " and asks for "
                    + page.goodsText(page.offer.want) + "."
            }
            Label {
                visible: page.offerToMe && page.offer.why !== ""
                width: parent.width; wrapMode: Text.Wrap; color: Theme.grey3
                font.pixelSize: Math.round(Theme.small * page.u); text: page.offerToMe ? page.offer.why : ""
            }
            Row {
                visible: page.offerToMe
                spacing: Math.round(14 * page.u)
                Btn { u: page.u; strong: true; text: "Take it"; enabled: page.free && page.offerToMe && page.offer.why === ""; onClicked: page.act({ accept: true }) }
                Btn { u: page.u; text: "Say no"; enabled: page.free && page.offerToMe; onClicked: page.act({ refuse: true }) }
            }
            // My own offer waits.
            Label {
                visible: !!page.offer && !page.offerToMe && page.ready && !page.v.over
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * page.u)
                text: !page.offer ? "" : whoseOffer() + page.goodsText(page.offer.give) + " for " + page.goodsText(page.offer.want)
                    + ". It waits for " + page.whoseIn(1 - page.offer.from).replace(/'s$/, "").replace(/^your$/, "you") + "."
                function whoseOffer() { return page.whose(page.offer.from) + " offer: " }
            }
            Btn {
                visible: !!page.offer && !page.offerToMe && page.myTurn
                u: page.u; text: "Take the offer back"; onClicked: page.act({ back: true })
            }
            // The chosen tile.
            Label {
                visible: !page.offer && !!choices.t
                width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 3; elide: Text.ElideRight
                font.pixelSize: Math.round(Theme.body * page.u)
                text: {
                    const t = choices.t
                    if (!t) return ""
                    if (!t.open) return "This tile still lies face down. A boat next to it opens it."
                    if (t.wet) return "Water covers this tile. A boat beside it catches 1 fish each season."
                    let s = "A " + page.goodWords[t.good] + " tile: it pays in " + page.seasonsText(t.seasons) + "."
                    if (t.owner >= 0) s += " " + page.whose(t.owner) + (t.hall ? " hall takes " + page.cost.hallPay : " hut takes " + page.cost.hutPay) + " each time."
                    else if (t.warn) s += " The flood takes it next winter, unless a hut stands on it."
                    return s
                }
            }
            // The chosen channel.
            Label {
                visible: !page.offer && !!choices.ed
                width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 3; elide: Text.ElideRight
                font.pixelSize: Math.round(Theme.body * page.u)
                text: {
                    const e = choices.ed
                    if (!e) return ""
                    const w = (t) => page.tiles[t].wet ? "water" : page.tileWord(t)
                    let s = "A channel between " + w(e[0]) + " and " + w(e[1]) + "."
                    if (choices.boatOwner >= 0) s += " " + page.whose(choices.boatOwner) + " boat lies here."
                    else s += " A boat opens the face-down tiles beside it."
                    return s
                }
            }
            // The build that fits the choice, its cost, and why not.
            Repeater {
                id: repBuild
                readonly property var items: {
                    if (!page.ready || page.offer || page.v.over) return []
                    const out = [], t = choices.t
                    if (t && t.open && !t.wet && t.owner < 0) out.push({ what: "hut", label: "Build a hut", cost: page.cost.hut, why: t.hut, at: page.selTile })
                    if (t && t.owner === page.me && !t.hall) out.push({ what: "hall", label: "Make it a hall", cost: page.cost.hall, why: t.hallWhy, at: page.selTile })
                    if (choices.ed && choices.boatOwner < 0) out.push({ what: "boat", label: "Put a boat here", cost: page.cost.boat, why: page.v.boatWhy[page.selEdge], at: page.selEdge })
                    return out
                }
                model: items.length
                Column {
                    id: buildItem
                    readonly property var modelData: repBuild.items[index]
                    readonly property string whole: modelData ? modelData.label + ": " + page.goodsText(modelData.cost) : ""
                    // A button wider than the box (on its side the box is narrow) shows the build alone and gives
                    // its cost a line of its own below: no word is cut and nothing passes the frame.
                    readonly property bool fits: wholeBtn.implicitWidth <= width
                    width: choices.width - 2 * choices.pad
                    spacing: Math.round(6 * page.u)
                    Btn { id: wholeBtn; visible: false; u: page.u; text: buildItem.whole } // measures the whole label
                    Btn {
                        u: page.u; strong: modelData.why === ""; enabled: page.canStep && modelData.why === ""
                        text: buildItem.fits ? buildItem.whole : modelData.label
                        onClicked: { const a = {}; a[modelData.what] = modelData.at; page.act(a) }
                    }
                    Label {
                        visible: !buildItem.fits
                        width: parent.width; wrapMode: Text.Wrap
                        font.pixelSize: Math.round(Theme.small * page.u)
                        text: "It costs " + page.goodsText(modelData.cost) + "."
                    }
                    Label {
                        visible: modelData.why !== ""
                        width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                        font.pixelSize: Math.round(Theme.small * page.u); color: Theme.grey3
                        text: "Not now: " + modelData.why.charAt(0).toLowerCase() + modelData.why.slice(1)
                    }
                }
            }
            Label {
                visible: page.ready && !page.offer && !choices.t && !choices.ed && !page.v.over
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.small * page.u); color: Theme.grey3
                text: "Tap a tile for a hut or a hall, or the line between two tiles for a boat."
            }
        }
        // Offer, Feast, End turn.
        Flow {
            id: flow
            x: choices.pad; width: parent.width - 2 * x
            y: parent.height - height - choices.pad
            spacing: Math.round(14 * page.u)
            visible: page.ready && !page.v.over
            Btn {
                u: page.u; text: page.myTurn && page.cost && page.v.offers < page.cost.offers ? "Offer (" + page.v.offers + " left)" : "Offer …"
                enabled: page.canStep && page.v.offers > 0
                onClicked: offerSheet.openNew()
            }
            Btn {
                u: page.u; text: "Feast"
                enabled: page.canStep && page.v.feast === ""
                onClicked: page.act({ feast: true })
            }
            Btn {
                u: page.u; strong: page.myTurn && !page.offer; text: "End turn"
                enabled: page.myTurn
                onClicked: page.act({ end: true })
            }
        }
        Label {
            visible: page.ready && !page.v.over && page.canStep
            x: choices.pad; width: parent.width - 2 * x
            y: flow.y - height - Math.round(20 * page.u)
            wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
            font.pixelSize: Math.round(Theme.small * page.u); color: Theme.grey3
            text: !page.ready || !page.cost ? "" : "Feast: " + (page.cost.feast.every(n => n === 1) ? "1 of each good" : page.goodsText(page.cost.feast))
                + " for " + page.plural(page.cost.feastPoints, "point", "points") + "." + (page.v.feast !== "" ? " " + page.v.feast : "")
        }
    }

    // ---- Waiting for the first view ----
    Label {
        visible: !page.ready && !page.lk
        x: page.gap * 2; y: bar.height + page.gap * 2; width: page.width - 4 * page.gap
        wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.big * page.u)
        text: "Tap New to set up a game: against the tablet, two people at one tablet, or two tablets."
    }

    // ---- The offer: goods given and goods wanted, 1 to 4 each ----
    Panel {
        id: offerSheet
        pg: page; title: page.ready ? "An offer to " + (page.nameOf(page.other) === "The tablet" ? "the tablet" : page.nameIn(page.other)) : ""
        property var give: [0, 0, 0, 0]
        property var want: [0, 0, 0, 0]
        function openNew() { give = [0, 0, 0, 0]; want = [0, 0, 0, 0]; open() }
        function add(side, k, d) {
            const g = give.slice(), w = want.slice(), max = page.cost ? page.cost.offerMax : 4
            const a = side === "give" ? g : w, b = side === "give" ? w : g
            const n = a[k] + d
            if (n < 0 || d > 0 && page.sum(a) >= max) return
            if (side === "give" && d > 0 && (!mine || !mine.goods || n > mine.goods[k])) return // never more than the seat holds
            a[k] = n
            if (n > 0) b[k] = 0 // never a good for the same good
            give = g; want = w
        }
        readonly property var mine: page.ready ? page.v.players[page.me] : null
        readonly property bool okToSend: page.sum(give) >= 1 && page.sum(want) >= 1 && !!mine && !!mine.goods
            && [0, 1, 2, 3].every(k => give[k] <= mine.goods[k])
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.small * page.u)
            text: !page.ready || !page.cost ? "" : "Give 1 to " + page.cost.offerMax + " goods for 1 to " + page.cost.offerMax + ". "
                + (page.v.players[page.other].goods ? page.nameOf(page.other) + " holds " + page.goodsText(page.v.players[page.other].goods) + "."
                    : page.nameOf(page.other) + " holds " + page.plural(page.v.players[page.other].count, "good", "goods") + " in all.")
        }
        Repeater {
            model: ["give", "want"]
            Column {
                readonly property string side: modelData
                width: parent.width; spacing: Math.round(10 * page.u)
                Label { font.bold: true; font.pixelSize: Math.round(Theme.body * page.u); text: side === "give" ? "You give" : "You want" }
                Flow {
                    width: parent.width; spacing: Math.round(16 * page.u)
                    Repeater {
                        model: 4
                        Row {
                            readonly property int k: index
                            readonly property int n: (side === "give" ? offerSheet.give : offerSheet.want)[k]
                            spacing: Math.round(6 * page.u)
                            Btn { u: page.u; text: "−"; enabled: n > 0; onClicked: offerSheet.add(side, k, -1) }
                            GoodChip { anchors.verticalCenter: parent.verticalCenter; pg: page; k: parent.k; h: Math.round(70 * page.u); text: page.goodLetters[parent.k] + " " + parent.n }
                            Btn { u: page.u; text: "+"; enabled: side !== "give" || !!offerSheet.mine && !!offerSheet.mine.goods && n < offerSheet.mine.goods[k]
                                onClicked: offerSheet.add(side, k, 1) }
                        }
                    }
                }
            }
        }
        Btn {
            u: page.u; strong: true; enabled: offerSheet.okToSend
            text: "Offer " + page.goodsText(offerSheet.give) + " for " + page.goodsText(offerSheet.want)
            onClicked: { offerSheet.close(); page.act({ give: offerSheet.give, want: offerSheet.want }) }
        }
        Label {
            visible: text !== ""; width: parent.width; wrapMode: Text.Wrap; color: Theme.grey3
            font.pixelSize: Math.round(Theme.small * page.u)
            text: offerSheet.okToSend ? "" : page.sum(offerSheet.give) < 1 ? "Choose at least 1 good to give."
                : page.sum(offerSheet.want) < 1 ? "Choose at least 1 good you want." : "You do not hold these goods."
        }
    }

    // ---- One tablet for two: said once ----
    Panel {
        id: openNote
        pg: page; title: "One tablet for two"
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "On one tablet both sides see all goods. Hand the tablet over at the end of each turn, and for an offer."
        }
    }

    // ---- The end: the result and the count by source for both sides ----
    EndCard {
        app: page.app
        together: page.named
        otherName: page.named ? page.lk.with : ""
        result: !page.ready || !page.v.over || (page.lk && page.lk.state === "ended") ? "" : page.v.result
        winWord: page.ready && page.v.mode === "same" && page.v.won >= 0 ? page.nameOf(page.v.won) + " wins" : "You win"
        lossWord: page.ready && page.v.mode === "tablet" ? "The tablet wins" : page.named ? page.lk.with + " wins" : "The other player wins"
        drawWord: "A draw"
        text: {
            if (!page.ready || !page.v.over) return ""
            const a = page.v.players[0].score.Total, b = page.v.players[1].score.Total
            let s = "After " + page.v.rounds + " seasons."
            if (a === b) s += " Equal points: " + (page.v.won < 0 ? "equal goods and shells left too." : "more goods and shells left win.")
            if (!page.named && page.v.mode !== "same")
                s += page.v.theyAgain && !page.v.again ? " " + page.nameOf(page.other) + " wants another game." : page.v.again && !page.v.theyAgain ? " Waiting for " + page.nameIn(page.other) + "." : ""
            return s
        }
        againWaits: !page.named && page.ready && !!page.v.again && !page.v.theyAgain
        extra: countGrid
        onAgain: {
            if (page.lk) page.app.act({ again: true }) // two tablets: the room asks the other tablet
            else page.app.newGame({ mode: page.v.mode, level: page.v.level, short: page.v.short })
        }
    }

    // The end count per source for both sides: on the end card and in the choices box.
    Component {
        id: countGrid
            Grid {
                columns: 3
                columnSpacing: Math.round(30 * page.u); rowSpacing: Math.round(6 * page.u)
                readonly property var sc: page.ready ? [page.v.players[page.me].score, page.v.players[page.other].score] : []
                readonly property var rows: [["", ""], ["Huts", "Huts"], ["Halls", "Halls"], ["Orders", "Orders"], ["Feasts", "Feasts"],
                    ["Shells", "1 per " + (page.cost ? page.cost.shellPoint : 5) + " shells"], ["Total", "All points"]]
                Repeater {
                    model: page.ready ? parent.rows.length * 3 : 0
                    Label {
                        readonly property int r: Math.floor(index / 3)
                        readonly property int col: index % 3
                        readonly property var row: parent.rows[r]
                        font.pixelSize: Math.round(Theme.body * page.u); font.bold: r === 0 || r === parent.rows.length - 1
                        text: r === 0 ? (col === 0 ? "Points" : page.nameOf(col === 1 ? page.me : page.other))
                            : col === 0 ? row[1] : parent.sc.length === 2 ? String(parent.sc[col - 1][row[0]]) : ""
                    }
                }
            }
        }

    LinkCard {
        id: linkCard
        app: page.app; lk: page.lk; game: "River delta"; waitButton: "Wait"
        roomLine: "The room deals the tiles. Each tablet sees only its own goods. The room closes after 20 minutes without players."
        onNewGame: setup.open()
    }

    // ---- The signs: what each drawing means ----
    Panel {
        id: signs
        pg: page; title: "Signs"
        Row {
            spacing: Math.round(18 * page.u)
            Repeater {
                model: 4
                GoodChip { pg: page; k: index; h: Math.round(64 * page.u); text: page.goodLetters[index] + " " + page.goodWords[index] }
            }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "Each tile shows its good by a sign and a letter. The four small marks are spring, summer, autumn and winter: "
                + "a filled mark is a season the tile pays. The bar under a mark is the season now. A piece is a hut; a piece in a square frame is a hall."
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "Hatched with a question mark: a tile still face down. Waves: water. A heavy frame with waves on top: the flood takes the tile "
                + "next winter. A boat lies on the line between two tiles; a dashed hull is a place for a boat. A small flag: the last move or flood. "
                + "In the market, ▲ is a price that rose with the last sale or buy, ▼ one that fell."
        }
    }

    // ---- New game: Who plays (shell/WhoSheet.qml), the level, the length ----
    WhoSheet {
        id: setup
        app: page.app; game: "delta"; lk: page.lk
        current: !page.v ? "" : page.v.mode === "same" ? "two" : page.v.mode === "tablet" ? "tablet" : ""
        linkOpts: ({ mode: "linked", level: 1, short: len.value === "short" })
        onStart: (way) => page.app.newGame(way === "two" ? { mode: "same", level: 1, short: len.value === "short" }
            : { mode: "tablet", level: lv.value, short: len.value === "short" })
        Choice {
            id: lv; visible: setup.way === "tablet"; width: parent.width; u: page.u; title: "Level"
            value: page.ready && page.v.level ? page.v.level : 2
            options: [[1, "1"], [2, "2"], [3, "3"]]
        }
        Label {
            visible: setup.way === "tablet"
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "Gentle builds what it can. Fair plans its goods a few steps ahead. Strong plans further and trades with care."
        }
        Choice {
            id: len; width: parent.width; u: page.u; title: "Length"
            value: page.ready && page.v.short ? "short" : "long"
            options: [["long", "12 seasons"], ["short", "8 seasons"]]
        }
    }

    // ---- Parts ----

    // A good's chip: its light colour, its sign and a text (a letter and a count, or the good's word).
    component GoodChip: Rectangle {
        id: chip
        property var pg
        property int k: 0
        property int h: 50
        property string text: ""
        height: h; width: Math.round(h * 0.9 + gl.implicitWidth + h * 0.3)
        radius: Math.round(h * 0.2); antialiasing: true
        color: pg.goodFill(k); border.width: Theme.line; border.color: Theme.ink
        Canvas {
            x: Math.round(chip.h * 0.12); y: Math.round(chip.h * 0.12); width: Math.round(chip.h * 0.76); height: width
            readonly property string look: chip.k + " " + Theme.on + " " + width
            onLookChanged: requestPaint()
            onPaint: { const c = getContext("2d"); c.reset(); chip.pg.drawGood(c, chip.k, width / 2, height / 2, width, Theme.ink) }
        }
        Label {
            id: gl
            x: Math.round(chip.h * 0.95); anchors.verticalCenter: parent.verticalCenter
            font.bold: true; font.pixelSize: Math.round(chip.h * 0.5); text: chip.text
        }
    }

    // A panel over the page with one Close button; it holds the keys while open.
    component Panel: Item {
        id: pn
        property var pg
        property string title: ""
        default property alias body: pcol.data
        visible: false
        anchors.fill: parent
        z: 40
        function open() { visible = true }
        function close() { visible = false }
        KeyHold { holder: pn; on: pn.visible }
        MouseArea { anchors.fill: parent; onClicked: pn.visible = false }
        Rectangle {
            anchors.centerIn: parent
            width: Math.round(Math.min(parent.width - 80 * pn.pg.u, 1300 * pn.pg.u))
            height: Math.round(pc.implicitHeight + 100 * pn.pg.u)
            color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
            radius: Math.round(16 * pn.pg.u); antialiasing: true
            MouseArea { anchors.fill: parent }
            Column {
                id: pc
                x: Math.round(50 * pn.pg.u); y: Math.round(50 * pn.pg.u)
                width: parent.width - 2 * x
                spacing: Math.round(30 * pn.pg.u)
                Label { visible: pn.title !== ""; text: pn.title; font.bold: true; font.pixelSize: Math.round(Theme.title * pn.pg.u) }
                Column { id: pcol; width: parent.width; spacing: Math.round(24 * pn.pg.u) }
                Btn { anchors.right: parent.right; u: pn.pg.u; text: "Close"; strong: true; onClicked: pn.visible = false }
            }
        }
    }
}
