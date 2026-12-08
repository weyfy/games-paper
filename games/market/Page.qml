import QtQuick
import "../../shell"

// Harbour market: an own trading game round an oval harbour of 28 places. The helper holds every rule
// (market.go); the page draws the view and sends plot numbers. Upright, the ring fills the page and its middle
// is the working area: the season, the place card or the dice, the choices, the last lines of play. On its side,
// the ring stands left with the card inside; the seats, the choices and the dice stand in a column on the right.
// Nothing moves by itself: no animation and no timer. Colour off: goods by drawn sign, owners by piece sign.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property var lk: v && v.link ? v.link : null
    readonly property bool ready: !!v && !!v.seats && v.seats.length >= 2 && !!v.places && v.places.length === 28
    readonly property var seats: ready ? v.seats : []
    readonly property var places: ready ? v.places : []
    readonly property var can: ready ? v.can : null
    readonly property int me: can ? can.seat : -1
    readonly property bool linkedUp: !lk || lk.state === "play" || lk.state === "away"
    // The page may send a choice now.
    readonly property bool free: ready && !v.over && linkedUp && !(lk && lk.pending) && !app.busy && !(app.thinking && !lk)
    readonly property var goodNames: ["Fish", "Salt", "Wool", "Timber", "Wine", "Spice"]
    readonly property var stepNames: ["", "stall", "warehouse", "trading house"]
    readonly property int gap: Math.round(20 * u)

    PointHandler { onActiveChanged: if (active) linkCard.wake() }

    function goodColour(k) { return Theme.on ? [Theme.sky, Theme.grey1, Theme.lilac, Theme.wood, Theme.rose, Theme.yellow][k] || Theme.paper : Theme.paper }
    function seatName(i) { return seats[i] ? Theme.seatName(seats[i].colour) : "?" }
    // The helper writes {0}, {1} … for the seats; the screen puts in the colour (with colour off the sign).
    function say(t) { return String(t || "").replace(/\{(\d)\}/g, (m, i) => seatName(+i)) }
    function plotName(i) { return places[i] ? places[i].name.replace(" quay", "") : "" }
    function plotList(xs) { return xs && xs.length ? xs.map(plotName).join(", ") : "no plot" }
    function has(xs, x) { return !!xs && xs.indexOf(x) >= 0 }
    function emblemOf(p) { return !p ? "sea" : p.kind === "quay" ? "good" + p.good : p.kind }
    function kindText(p) {
        if (!p) return ""
        return { quay: goodNames[p.good] + " quay · set of three", light: "Lighthouse", pier: "Ferry pier: the ferry takes you across",
                 sea: "Open water: draw a sea event", office: "The start: landing here pays the pilot fee" }[p.kind] || ""
    }
    function rentText(p) {
        if (!p) return ""
        if (p.kind === "quay") return "Rent " + p.rents[0] + " alone, " + p.rents[1] + " with the set; " + p.rents[2] + ", " + p.rents[3] + ", "
            + p.rents[4] + " with a stall, warehouse, trading house."
        if (p.kind === "light") return "Rent " + p.rents[0] + " with one light, " + p.rents[1] + " with both."
        return ""
    }
    function ownerText(i) {
        const p = places[i]
        if (!p || (p.kind !== "quay" && p.kind !== "light")) return ""
        let t = p.owner < 0 ? "Free, price " + p.price : "Owner " + seatName(p.owner) + ", rent now " + p.rent
        if (p.loaned) t += ". Under loan: no rent; repay " + p.repay
        const st = p.kind === "quay" ? v.steps[p.good] : 0
        if (st > 0) t += ". Built: " + stepNames[st]
        return t + "."
    }
    function plotsText(s) {
        const n = [0, 0, 0, 0, 0, 0]
        let lights = 0
        for (let i = 0; i < places.length; i++) {
            if (places[i].owner !== s) continue
            if (places[i].kind === "quay") n[places[i].good]++
            else lights++
        }
        // Up to three goods by name; more would not fit the band (P6): then the plots and goods are counted.
        const parts = []
        let kinds = 0, plots = 0
        for (let k = 0; k < 6; k++) if (n[k] > 0) { kinds++; plots += n[k]; parts.push(goodNames[k] + " " + n[k]) }
        if (kinds > 3) parts.splice(0, parts.length, plots + " quays of " + kinds + " goods")
        if (lights > 0) parts.push(lights === 1 ? "1 light" : "2 lights")
        return parts.length ? parts.join(", ") : "no plots"
    }
    function seasonText() {
        if (!ready) return ""
        if (v.over) return "The game is over."
        // Two set lines, so a wrap never leaves one word alone (P6).
        const head = "Season " + v.season + (v.long ? "" : " of " + v.seasons) + ", " + v.seasonName + "."
        return head + "\nRound " + v.roundIn + " of 4." + (v.long ? " On until one seat is left." : " " + v.roundsLeft + (v.roundsLeft === 1 ? " round left." : " rounds left."))
    }
    function prompt() {
        if (!ready || v.over) return ""
        const due = v.due
        if (app.thinking && seats[due] && seats[due].tablet) return seatName(due) + " (tablet) thinks …"
        if (!can || can.seat < 0) {
            if (can && can.withdraw) return "Your offer waits for " + seatName(v.offer.to) + "."
            return lk ? seatName(due) + " plays on the other tablet." : seatName(due) + " plays."
        }
        const s = seatName(can.seat)
        if (can.answer) return s + ": answer the offer of " + seatName(v.offer.from) + "."
        if (v.auction) return "Auction of " + places[v.auction.place].name + ". " + (v.auction.high >= 0 ? "High bid " + v.auction.bid
            + " by " + seatName(v.auction.high) + ". " : "No bid yet. ") + s + " bids or passes."
        if (can.roll && !!seats[can.seat] && seats[can.seat].tablet) return "Roll the real dice for " + s + " (tablet) and tap them."
        if (can.roll) return s + ": roll the dice" + (v.dice === "real" ? " and tap them." : ".")
        if (can.pass) return s + ": buy " + places[v.to].name + " for " + places[v.to].price + ", or send it to auction."
        if (can.end) return s + ": trade, tap a quay to build or take a loan, or end the turn."
        return s + "."
    }
    function linkText() {
        if (!lk) return ""
        if (lk.state === "away") return lk.together ? lk.text : "The other player is gone for now."
        if (lk.note !== "") return lk.note
        if (lk.pending) return "Sending …"
        if (lk.trying) return "The room does not answer. Trying again."
        return ""
    }

    Bar {
        id: bar
        app: page.app; title: "Harbour market"; width: parent.width
        status: page.linkText() !== "" ? page.linkText() : page.ready && page.v.log.length ? page.say(page.v.log[page.v.log.length - 1]) : ""
        Btn { u: page.u; quiet: true; text: "Code"; visible: !!page.lk && linkCard.hidden && page.lk.state === "waiting"; onClicked: linkCard.hidden = false }
        Btn { u: page.u; quiet: true; text: "Signs"; onClicked: signs.open() }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: setup.openNew() }
    }

    // ---- Geometry: the ring box, the 28 places on an oval at equal steps, the working area inside. ----
    readonly property int bandH: Math.round(118 * u)
    readonly property int rows: Math.ceil(Math.max(2, seats.length) / 2)
    readonly property var ringBox: {
        const top = bar.height + Math.round(gap / 2)
        if (land) {
            const h = height - top - gap
            const w = Math.round(Math.min(h * 0.92, width - 800 * u - 3 * gap))
            return { x: gap, y: top, w: w, h: h }
        }
        // Below the ring: the bands, a gap above each and one below the last, clear of the screen's edge.
        return { x: gap, y: top, w: width - 2 * gap, h: height - top - rows * (bandH + gap) - gap }
    }
    // The column at the right on its side.
    readonly property var side: ({ x: ringBox.x + ringBox.w + gap, y: ringBox.y, w: width - ringBox.x - ringBox.w - 2 * gap, h: ringBox.h })
    readonly property var geo: ringGeo(ringBox)
    function ringGeo(b) {
        const out = Math.round(30 * u), inward = Math.round(40 * u), most = Math.round(170 * u)
        let d = most
        for (let k = 0; k < 4; k++) {
            const a = (b.w - d) / 2 - out, c = (b.h - d) / 2 - out
            const per = Math.PI * (3 * (a + c) - Math.sqrt((3 * a + c) * (a + 3 * c)))
            d = Math.max(Math.round(60 * u), Math.min(most, Math.floor(per / 28 - 8 * u)))
        }
        const a = (b.w - d) / 2 - out, c = (b.h - d) / 2 - out
        const cx = b.x + b.w / 2, cy = b.y + b.h / 2
        // Place 0 at the bottom; the ring runs clockwise as seen: left, up, right.
        const n = 1440, pts = [], acc = [0]
        for (let i = 0; i <= n; i++) { const t = 2 * Math.PI * i / n; pts.push([cx - a * Math.sin(t), cy + c * Math.cos(t)]) }
        for (let i = 1; i <= n; i++) acc.push(acc[i - 1] + Math.hypot(pts[i][0] - pts[i - 1][0], pts[i][1] - pts[i - 1][1]))
        const spots = []
        let j = 0
        for (let p = 0; p < 28; p++) {
            const want = acc[n] * p / 28
            while (acc[j] < want) j++
            const x = pts[j][0], y = pts[j][1]
            let nx = (x - cx) / (a * a), ny = (y - cy) / (c * c)
            const l = Math.hypot(nx, ny)
            spots.push({ x: Math.round(x), y: Math.round(y), nx: nx / l, ny: ny / l })
        }
        // The working area: a box inside the inner edge of the ring and its pieces.
        const ai = a - d / 2 - inward, ci = c - d / 2 - inward, th = 42 * Math.PI / 180
        const w = Math.floor(2 * ai * Math.cos(th)), h = Math.floor(2 * ci * Math.sin(th))
        return { d: d, spots: spots, inner: { x: Math.round(cx - w / 2), y: Math.round(cy - h / 2), w: w, h: h } }
    }
    // Upright: season, slot (card, offer or dice pad), choices, log, all inside the ring. On its side: season,
    // card and log inside the ring; the choices and the dice pad in the right column below the seats.
    readonly property int seasonH: Math.round(Theme.body * 2.7 * u)
    readonly property int slotH: Math.round((land ? 0 : 380) * u)
    readonly property int controlsH: Math.round(270 * u)
    readonly property var inner: geo.inner
    readonly property var seasonBox: ({ x: inner.x, y: inner.y, w: inner.w, h: seasonH })
    readonly property var slotBox: land ? { x: inner.x, y: inner.y + seasonH + gap, w: inner.w, h: inner.h - seasonH - 2 * gap - Math.round(140 * u) }
                                        : { x: inner.x, y: inner.y + seasonH + gap, w: inner.w, h: slotH }
    readonly property var controlsBox: land ? { x: side.x, y: side.y + seats.length * (bandH + gap), w: side.w, h: controlsH }
                                            : { x: inner.x, y: slotBox.y + slotBox.h + gap, w: inner.w, h: controlsH }
    readonly property var padBox: land ? { x: side.x, y: controlsBox.y + controlsH + gap, w: side.w, h: Math.round(360 * u) } : slotBox
    readonly property var logBox: { const y = (land ? slotBox.y + slotBox.h : controlsBox.y + controlsBox.h) + gap
                                    return { x: inner.x, y: y, w: inner.w, h: inner.y + inner.h - y } }
    readonly property bool padOn: free && !!can && can.roll && v.dice === "real"

    // ---- The ring ----
    Item {
        id: ring
        anchors.fill: parent
        visible: page.ready
        readonly property int d: page.geo.d

        // Where the last move came from (a frame) and went to (a fill), under the places.
        Repeater {
            id: rep1; readonly property var items: page.ready ? [page.v.from, page.v.to] : []
            model: items.length
            Rectangle {
                readonly property var modelData: rep1.items[index]
                readonly property var sp: modelData >= 0 && modelData < 28 ? page.geo.spots[modelData] : null
                visible: !!sp && !(index === 0 && page.v.from === page.v.to)
                width: ring.d + Math.round(30 * page.u); height: width; radius: width / 2; antialiasing: true
                x: sp ? Math.round(sp.x - width / 2) : 0; y: sp ? Math.round(sp.y - height / 2) : 0
                color: index === 1 ? Theme.lastFill : "transparent"
                border.width: Math.round((index === 1 ? 3 : 8) * page.u); border.color: Theme.ink
            }
        }
        Repeater {
            model: page.ready ? 28 : 0
            Rectangle {
                id: disc
                readonly property var sp: page.geo.spots[index]
                readonly property var pl: page.places[index]
                readonly property int steps: pl.kind === "quay" ? page.v.steps[pl.good] : 0
                width: ring.d; height: width; radius: width / 2; antialiasing: true
                x: Math.round(sp.x - width / 2); y: Math.round(sp.y - height / 2)
                color: placeTap.pressed ? Theme.pressed : pl.kind === "quay" ? page.goodColour(pl.good) : Theme.paper
                border.width: Math.max(2, Math.round(3 * page.u)); border.color: Theme.ink
                Emblem {
                    x: Math.round((parent.width - width) / 2); y: Math.round(parent.height * (disc.steps > 0 ? 0.14 : 0.2))
                    width: Math.round(parent.width * 0.58); height: width
                    kind: page.emblemOf(disc.pl); struck: disc.pl.loaned
                }
                // The building steps: one bar for each.
                Row {
                    visible: disc.steps > 0
                    x: Math.round((parent.width - width) / 2); y: Math.round(parent.height * 0.74)
                    spacing: Math.round(ring.d * 0.05)
                    Repeater {
                        model: disc.steps
                        Rectangle { width: Math.round(ring.d * 0.13); height: Math.round(ring.d * 0.08); color: Theme.ink }
                    }
                }
                MouseArea { id: placeTap; anchors.fill: parent; onClicked: placeCard.show(index) }
            }
        }
        // The owner's mark sits on the outer edge of a place.
        Repeater {
            model: page.ready ? 28 : 0
            Piece {
                readonly property var sp: page.geo.spots[index]
                readonly property int owner: page.places[index].owner
                visible: owner >= 0
                size: Math.round(ring.d * 0.38); seat: owner >= 0 ? page.seats[owner].colour : 0
                x: Math.round(sp.x + sp.nx * ring.d * 0.5 - size / 2); y: Math.round(sp.y + sp.ny * ring.d * 0.5 - size / 2)
            }
        }
        // The seats' pieces stand on the inner edge, side by side when several share a place.
        Repeater {
            id: rep2; readonly property var items: page.seats
            model: items.length
            Piece {
                readonly property var modelData: rep2.items[index]
                readonly property int at: modelData.pos
                readonly property var sp: page.geo.spots[at]
                readonly property var here: page.seats.map((s, i) => i).filter(i => !page.seats[i].out && page.seats[i].pos === at)
                readonly property real shift: (here.indexOf(index) - (here.length - 1) / 2) * size * 0.8
                visible: !modelData.out
                z: 2
                size: Math.round(ring.d * 0.46); seat: modelData.colour
                marked: !!page.v && page.v.due === index && !page.v.over
                calm: page.app.calm
                x: Math.round(sp.x - sp.nx * ring.d * 0.55 - sp.ny * shift - size / 2)
                y: Math.round(sp.y - sp.ny * ring.d * 0.55 + sp.nx * shift - size / 2)
            }
        }
    }

    // ---- The working area ----
    Label {
        visible: page.ready
        x: page.seasonBox.x; y: page.seasonBox.y; width: page.seasonBox.w
        wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight; horizontalAlignment: Text.AlignHCenter
        font.bold: true; font.pixelSize: Math.round(Theme.body * page.u)
        text: page.seasonText()
    }
    // The slot: an open offer, else the card of the place in play.
    Item {
        id: slot
        visible: page.ready && !(page.padOn && !page.land)
        x: page.slotBox.x; y: page.slotBox.y; width: page.slotBox.w; height: page.slotBox.h
        readonly property int shown: !page.ready ? 0 : page.v.auction ? page.v.auction.place : page.v.to >= 0 ? page.v.to : page.seats[page.v.due].pos
        PlaceInfo {
            visible: !page.v || !page.v.offer
            anchors.fill: parent
            pg: page; at: slot.shown
            dice: page.ready && page.v.roll[0] > 0 ? page.v.roll : []
            event: page.ready && page.v.event >= 0 ? page.v.eventName + ". " + page.v.eventText : ""
        }
        Rectangle {
            visible: !!page.v && !!page.v.offer
            anchors.fill: parent
            radius: Math.round(14 * page.u); antialiasing: true
            color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
            readonly property var o: page.v && page.v.offer ? page.v.offer : null
            Column {
                x: Math.round(24 * page.u); y: x; width: parent.width - 2 * x
                spacing: Math.round(12 * page.u)
                Label {
                    width: parent.width; wrapMode: Text.Wrap; font.bold: true; font.pixelSize: Math.round(Theme.big * page.u)
                    text: parent.parent.o ? (parent.parent.o.counter ? "Counter offer: " : "Offer: ") + page.seatName(parent.parent.o.from) + " to " + page.seatName(parent.parent.o.to) : ""
                }
                Repeater {
                    id: rep3; readonly property var items: parent.parent.o ? [parent.parent.o.from, parent.parent.o.to] : []
                    model: items.length
                    Row {
                        readonly property var modelData: rep3.items[index]
                        readonly property var o: page.v.offer
                        readonly property var plots: index === 0 ? o.give : o.get
                        readonly property int pays: index === 0 ? Math.max(0, o.coins) : Math.max(0, -o.coins)
                        spacing: Math.round(16 * page.u)
                        Piece { size: Math.round(64 * page.u); seat: page.seats[modelData].colour }
                        Label {
                            anchors.verticalCenter: parent.verticalCenter
                            width: slot.width - Math.round(130 * page.u); wrapMode: Text.Wrap
                            font.pixelSize: Math.round(Theme.body * page.u)
                            text: page.seatName(modelData) + " gives " + page.plotList(parent.plots) + (parent.pays > 0 ? " and " + parent.pays + " coins" : "") + "."
                        }
                    }
                }
            }
        }
    }
    // The choices of the seat the game waits for.
    Column {
        id: controls
        visible: page.ready && !page.v.over
        x: page.controlsBox.x; y: page.controlsBox.y; width: page.controlsBox.w
        spacing: Math.round(14 * page.u)
        Label {
            width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
            font.pixelSize: Math.round(Theme.body * page.u); text: page.prompt()
        }
        Flow {
            width: parent.width; spacing: Math.round(14 * page.u)
            readonly property bool on: page.free && !!page.can
            Btn { u: page.u; strong: true; text: "Roll"; visible: parent.on && page.can.roll && page.v.dice === "tablet"; onClicked: page.app.act({ roll: [] }) }
            Btn { u: page.u; strong: true; text: "Buy for " + (page.ready && page.v.to >= 0 ? page.places[page.v.to].price : 0); visible: parent.on && page.can.buy; onClicked: page.app.act({ buy: true }) }
            Btn { u: page.u; text: "Auction"; visible: parent.on && page.can.pass; onClicked: page.app.act({ buy: false }) }
            Repeater {
                id: rep4; readonly property var items: parent.on && page.v.auction ? page.can.bid : []
                model: items.length
                Btn { readonly property var modelData: rep4.items[index]; u: page.u; strong: index === 0; text: "Bid " + modelData; onClicked: page.app.act({ bid: modelData }) }
            }
            Btn { u: page.u; text: "Pass"; visible: parent.on && !!page.v.auction && page.can.seat >= 0; onClicked: page.app.act({ bid: 0 }) }
            Btn { u: page.u; strong: true; text: "Yes"; visible: parent.on && page.can.answer; onClicked: page.app.act({ answer: "yes" }) }
            Btn { u: page.u; text: "No"; visible: parent.on && page.can.answer; onClicked: page.app.act({ answer: "no" }) }
            Btn { u: page.u; text: "Counter …"; visible: parent.on && page.can.counter; onClicked: trade.openCounter() }
            Btn { u: page.u; text: "Take back the offer"; visible: parent.on && page.can.withdraw; onClicked: page.app.act({ withdraw: true }) }
            Btn { u: page.u; text: "Trade …"; visible: parent.on && page.can.offer; onClicked: trade.openOffer() }
            Btn { u: page.u; strong: true; text: "End turn"; visible: parent.on && page.can.end; onClicked: page.app.act({ end: true }) }
        }
    }
    DicePad {
        app: page.app
        visible: page.padOn && !page.app.busy
        place: ({ x: page.padBox.x, y: page.padBox.y, w: page.padBox.w, h: page.padBox.h, r: 0 })
        count: 2
        onEntered: (d) => page.app.act({ roll: d })
    }
    // The last lines of play.
    Column {
        visible: page.ready
        x: page.logBox.x; y: page.logBox.y; width: page.logBox.w; height: page.logBox.h
        clip: true
        spacing: Math.round(4 * page.u)
        readonly property int lines: Math.max(1, Math.floor(page.logBox.h / (Theme.small * 1.45 * page.u)))
        Repeater {
            id: rep5; readonly property var items: page.ready ? page.v.log.slice(-parent.lines) : []
            model: items.length
            Label {
                readonly property var modelData: rep5.items[index]
                width: parent.width; elide: Text.ElideRight
                font.pixelSize: Math.round(Theme.small * page.u)
                font.bold: index === parent.lines - 1 || index === page.v.log.length - 1
                text: page.say(modelData)
            }
        }
    }

    // ---- The seats ----
    Repeater {
        id: rep6; readonly property var items: page.seats
        model: items.length
        SeatBand {
            readonly property var modelData: rep6.items[index]
            app: page.app
            readonly property int col: index % 2
            readonly property int row: Math.floor(index / 2)
            readonly property int bw: Math.floor((page.width - 3 * page.gap) / 2)
            place: page.land ? { x: page.side.x, y: page.side.y + index * (page.bandH + page.gap), w: page.side.w, h: page.bandH, r: 0 }
                             : { x: page.gap + col * (bw + page.gap), y: page.ringBox.y + page.ringBox.h + page.gap + row * (page.bandH + page.gap), w: bw, h: page.bandH, r: 0 }
            seat: modelData.colour
            name: Theme.seatName(modelData.colour) + (modelData.tablet ? " · tablet, " + Levels.seat(modelData.level, 3) : "")
                + (page.v.you === index ? " · you" : "") + (modelData.out ? " · out" : "")
            score: String(modelData.coins)
            current: !page.v.over && page.v.due === index
            line: modelData.out ? "Broke" : "Worth " + modelData.worth + " · " + page.plotsText(index)
        }
    }

    // ---- Waiting for the first view ----
    Label {
        visible: !page.ready && !page.lk
        x: page.gap * 2; y: bar.height + page.gap * 2; width: page.width - 4 * page.gap
        wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.big * page.u)
        text: "Tap New to set up a game: two to four seats, people or the tablet, at one tablet or on two."
    }

    EndCard {
        app: page.app
        together: !!page.lk && !!page.lk.together
        readonly property bool on: page.ready && page.v.over && !(page.lk && page.lk.state === "ended")
        result: !on ? "" : page.v.tie ? "draw" : page.lk ? (page.v.won === page.v.you ? "win" : "loss") : "win"
        winWord: on && !page.lk ? page.seatName(page.v.won) + " wins" : "You win"
        lossWord: on ? page.seatName(page.v.won) + " wins" : "You lose"
        drawWord: "Equal worth"
        text: on ? page.v.rank.map((s, i) => (i + 1) + ". " + page.seatName(s) + ": worth " + page.seats[s].worth
            + (page.seats[s].out ? " (broke)" : "")).join("\n") : ""
        onAgain: {
            if (page.lk) setup.openNew()
            else page.app.newGame({ mode: "here", players: page.seats.map(s => ({ colour: s.colour, tablet: s.tablet, level: s.level })),
                dice: page.v.dice, length: page.v.length })
        }
    }

    LinkCard { id: linkCard; app: page.app; game: "Harbour market"; waitButton: "Wait here"; onNewGame: setup.openNew() }

    // ---- The card of one place: a tap on it. The owner builds, sells, takes a loan or repays here. ----
    Panel {
        id: placeCard
        pg: page; title: ""
        property int at: 0
        function show(i) { at = i; open() }
        readonly property var pl: page.places[at]
        readonly property bool on: page.free && !!page.can && page.can.seat >= 0 && !!pl && pl.owner === page.can.seat
        PlaceInfo { pg: page; at: placeCard.at; width: parent.width; height: Math.round(400 * page.u) }
        Label {
            visible: !!placeCard.pl && placeCard.pl.kind === "quay"
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.small * page.u)
            text: placeCard.pl && placeCard.pl.kind === "quay" ? "Building on the whole set of " + page.goodNames[placeCard.pl.good].toLowerCase()
                + " quays costs " + placeCard.pl.build + " a quay for each step: stall, warehouse, trading house. A loan pays " + placeCard.pl.loan + "." : ""
        }
        Flow {
            width: parent.width; spacing: Math.round(14 * page.u)
            readonly property var pl: placeCard.pl
            readonly property int good: pl && pl.kind === "quay" ? pl.good : -1
            readonly property int st: good >= 0 ? page.v.steps[good] : 0
            Btn {
                u: page.u; strong: true; visible: placeCard.on && parent.good >= 0 && page.has(page.can.build, parent.good)
                text: "Build " + (parent.st < 3 ? page.stepNames[parent.st + 1] + "s" : "") + " (" + (parent.pl ? 3 * parent.pl.build : 0) + ")"
                onClicked: { placeCard.close(); page.app.act({ build: parent.good }) }
            }
            Btn {
                u: page.u; visible: placeCard.on && parent.good >= 0 && page.has(page.can.sell, parent.good)
                text: "Sell a step (+" + (parent.pl ? Math.floor(3 * parent.pl.build / 2) : 0) + ")"
                onClicked: { placeCard.close(); page.app.act({ sell: parent.good }) }
            }
            Btn {
                u: page.u; visible: placeCard.on && page.has(page.can.loan, placeCard.at)
                text: "Loan (+" + (parent.pl ? parent.pl.loan : 0) + ")"
                onClicked: { placeCard.close(); page.app.act({ loan: placeCard.at }) }
            }
            Btn {
                u: page.u; visible: placeCard.on && page.has(page.can.repay, placeCard.at)
                text: "Repay (" + (parent.pl ? parent.pl.repay : 0) + ")"
                onClicked: { placeCard.close(); page.app.act({ repay: placeCard.at }) }
            }
        }
    }

    // ---- The signs: what each drawing means ----
    Panel {
        id: signs
        pg: page; title: "Signs"
        Grid {
            columns: page.land ? 5 : 4
            spacing: Math.round(18 * page.u)
            readonly property int cell: Math.floor((parent.width - (columns - 1) * spacing) / columns)
            Repeater {
                model: [["good0", 0, "Fish"], ["good1", 1, "Salt"], ["good2", 2, "Wool"], ["good3", 3, "Timber"], ["good4", 4, "Wine"],
                        ["good5", 5, "Spice"], ["office", -1, "Harbour office"], ["pier", -1, "Ferry pier"], ["light", -1, "Lighthouse"], ["sea", -1, "Open water"]]
                Row {
                    width: parent.cell; spacing: Math.round(12 * page.u)
                    Rectangle {
                        width: Math.round(110 * page.u); height: width; radius: width / 2; antialiasing: true
                        color: modelData[1] >= 0 ? page.goodColour(modelData[1]) : Theme.paper
                        border.width: Math.max(2, Math.round(3 * page.u)); border.color: Theme.ink
                        Emblem { anchors.centerIn: parent; width: Math.round(parent.width * 0.62); height: width; kind: modelData[0] }
                    }
                    Label {
                        anchors.verticalCenter: parent.verticalCenter; width: parent.width - Math.round(122 * page.u); wrapMode: Text.Wrap
                        font.pixelSize: Math.round(Theme.small * page.u); text: modelData[2]
                    }
                }
            }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.small * page.u)
            text: "A small piece on the outer edge of a place is its owner. The seats' pieces stand on the inner edge. "
                + "A frame marks where the last move came from, a fill where it ended. Bars on a quay are its buildings: one "
                + "for a stall, two for a warehouse, three for a trading house. A line across the sign: the plot is under loan."
        }
    }

    // ---- The trade sheet: tap your plots, the other seat's plots, set the coins, then Offer. ----
    Sheet {
        id: trade
        app: page.app
        property bool counter: false
        property int other: -1
        property var give: []
        property var get: []
        property int coins: 0     // what you pay; below 0 the other seat pays
        title: counter ? "Counter offer" : "Trade"
        okText: counter ? "Counter" : "Offer"
        readonly property var others: page.seats.map((s, i) => i).filter(i => i !== page.me && !page.seats[i].out)
        function tradeable(s) {
            const r = []
            for (let i = 0; i < page.places.length; i++) {
                const p = page.places[i]
                if (p.owner === s && !(p.kind === "quay" && page.v.steps[p.good] > 0)) r.push(i)
            }
            return r
        }
        function openOffer() { counter = false; other = others.length ? others[0] : -1; give = []; get = []; coins = 0; open() }
        function openCounter() {
            const o = page.v.offer
            counter = true; other = o.from; give = o.get.slice(); get = o.give.slice(); coins = -o.coins; open()
        }
        function flip(list, i) { return list.indexOf(i) >= 0 ? list.filter(x => x !== i) : list.concat([i]) }
        function addCoins(n) {
            const mine = page.seats[page.me] ? page.seats[page.me].coins : 0, theirs = page.seats[other] ? page.seats[other].coins : 0
            coins = Math.max(-theirs, Math.min(mine, coins + n))
        }
        onOk: {
            if (give.length + get.length === 0) { page.app.notice("Tap at least one plot."); open(); return }
            const o = { to: other, give: give, get: get, coins: coins }
            page.app.act(counter ? { counter: o } : { offer: o })
        }
        Choice {
            visible: !trade.counter
            width: parent.width; u: page.u; title: "Trade with"
            value: trade.other
            options: trade.others.map(i => [i, page.seatName(i)])
            onValueChanged: if (value !== trade.other) { trade.other = value; trade.get = []; trade.coins = 0 }
        }
        Repeater {
            id: rep7; readonly property var items: [page.me, trade.other]
            model: items.length
            Column {
                readonly property var modelData: rep7.items[index]
                width: parent.width; spacing: Math.round(12 * page.u)
                readonly property int who: modelData
                Label {
                    font.bold: true; font.pixelSize: Math.round(Theme.body * page.u)
                    text: index === 0 ? "You give (" + page.seatName(parent.who) + ")" : "You get (" + page.seatName(parent.who) + ")"
                }
                Flow {
                    width: parent.width; spacing: Math.round(12 * page.u)
                    Repeater {
                        id: rep8; readonly property var items: parent.parent.who >= 0 ? trade.tradeable(parent.parent.who) : []
                        model: items.length
                        Btn {
                            readonly property var modelData: rep8.items[index]
                            readonly property bool mine: index >= 0 && parent.parent.who === page.me
                            u: page.u; quiet: true; text: page.plotName(modelData)
                            on: (mine ? trade.give : trade.get).indexOf(modelData) >= 0
                            onClicked: if (mine) trade.give = trade.flip(trade.give, modelData); else trade.get = trade.flip(trade.get, modelData)
                        }
                    }
                    Label { visible: parent.parent.who >= 0 && trade.tradeable(parent.parent.who).length === 0; font.pixelSize: Math.round(Theme.small * page.u); text: "No plot to trade." }
                }
            }
        }
        Row {
            spacing: Math.round(14 * page.u)
            Btn { u: page.u; text: "−100"; onClicked: trade.addCoins(-100) }
            Btn { u: page.u; text: "−10"; onClicked: trade.addCoins(-10) }
            Label {
                anchors.verticalCenter: parent.verticalCenter; width: Math.round(380 * page.u); horizontalAlignment: Text.AlignHCenter
                font.bold: true; font.pixelSize: Math.round(Theme.body * page.u)
                text: trade.coins > 0 ? "You pay " + trade.coins : trade.coins < 0 ? page.seatName(trade.other) + " pays " + (-trade.coins) : "No coins"
            }
            Btn { u: page.u; text: "+10"; onClicked: trade.addCoins(10) }
            Btn { u: page.u; text: "+100"; onClicked: trade.addCoins(100) }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.small * page.u)
            text: page.seatName(page.me) + " gives " + page.plotList(trade.give) + (trade.coins > 0 ? " and " + trade.coins + " coins" : "") + ". "
                + page.seatName(trade.other) + " gives " + page.plotList(trade.get) + (trade.coins < 0 ? " and " + (-trade.coins) + " coins" : "") + "."
        }
    }

    // ---- New game: the seats say who plays (shell/WhoSheet.qml with cards off), then the length and the dice. ----
    // A seat is "A person" at this tablet, "The tablet, Fair", or for the second seat "The other tablet": then
    // the game goes to the other tablet through the lobby (or with a code), the first seat is "This tablet",
    // and seats three and four can only be the tablet.
    WhoSheet {
        id: setup
        app: page.app; game: "market"; lk: page.lk
        cards: false
        seatWay: seatList.length > 1 && seatList[1].remote ? "tablets" : "two"
        linkOpts: ({ mode: "linked", players: setup.linkedSeats(), length: length.value })
        onStart: (way) => page.app.newGame({ mode: "here", players: seatList.map(p => ({ colour: p.colour, tablet: p.tablet, level: p.level })),
            dice: dice.value, length: length.value })
        property var seatList: []
        readonly property bool linked: seatWay === "tablets"
        // fill sets the seats from the game on screen; remote: the second seat is the other tablet.
        function fill(remote) {
            const cur = page.ready ? page.seats.map(s => ({ colour: s.colour, tablet: s.tablet, level: s.level })) : []
            const ps = cur.length >= 2 ? cur : [{ colour: 0, tablet: false, level: 0 }, { colour: 1, tablet: true, level: 2 }]
            ps.forEach((p, i) => {
                p.remote = remote && i === 1
                if (remote && i < 2) { p.tablet = false; p.level = 0 }
                else if (remote && !p.tablet) { p.tablet = true; p.level = 1 }
            })
            seatList = ps
            if (page.ready) { length.value = page.v.length; dice.value = page.v.dice }
        }
        property bool filled: false
        function openNew() { fill(!!page.lk); filled = true; open() }
        // A tap on the list chose two tablets (app.startWay): the second seat is the other tablet.
        onOpening: (w) => { if (!filled) fill(w === "tablets"); filled = false }
        // Linked, the first two seats are the two tablets; seats three and four can only be the tablet.
        function linkedSeats() {
            return seatList.map((p, i) => i < 2 ? { colour: p.colour, tablet: false, level: 0 } : { colour: p.colour, tablet: true, level: Math.max(1, p.level) })
        }
        function setCount(n) {
            const ps = seatList.slice(0, n)
            while (ps.length < n) ps.push({ colour: freeColour(ps, -1, 5), tablet: true, level: 2 })
            seatList = ps
        }
        function freeColour(list, skip, from) {
            for (let k = 1; k <= 6; k++) {
                const c = (from + k) % 6
                if (!list.some((p, i) => i !== skip && p.colour === c)) return c
            }
            return from
        }
        // A tap on a seat's who: A person, the tablet at levels 1 to 3, the other tablet (second seat only), again.
        function change(i, what) {
            const ps = seatList.map(p => Object.assign({}, p)), p = ps[i]
            if (what === "colour") p.colour = freeColour(ps, i, p.colour)
            else if (p.remote) { p.remote = false; p.tablet = false; p.level = 0 }
            else if (!p.tablet) { p.tablet = true; p.level = 1 }
            else if (p.level < 3) p.level++
            else if (i === 1) { p.remote = true; p.tablet = false; p.level = 0 }
            else if (linked && i >= 2) p.level = 1
            else { p.tablet = false; p.level = 0 }
            if (i === 1 && p.remote) for (let k = 0; k < ps.length; k++) {
                if (k === 0) { ps[k].tablet = false; ps[k].level = 0 }
                else if (k >= 2 && !ps[k].tablet) { ps[k].tablet = true; ps[k].level = 1 }
            }
            seatList = ps
        }
        // The shared seat words (shell/TableSetup.qml): A person, The tablet, Fair (shell/Levels.qml), The other tablet, This tablet.
        function whoText(i, p) {
            if (linked && i === 0) return "This tablet"
            if (p.remote) return "The other tablet"
            return p.tablet ? "The tablet, " + Levels.seat(Math.max(1, p.level), 3) : "A person"
        }
        Choice {
            width: parent.width; u: page.u; title: "Seats"
            value: setup.seatList.length
            options: [[2, "2"], [3, "3"], [4, "4"]]
            onValueChanged: if (value !== setup.seatList.length) setup.setCount(value)
        }
        Column {
            width: parent.width; spacing: Math.round(14 * page.u)
            Repeater {
                id: rep9; readonly property var items: setup.seatList
                model: items.length
                Row {
                    readonly property var modelData: rep9.items[index]
                    spacing: Math.round(14 * page.u)
                    Rectangle {
                        width: Math.round(400 * page.u); height: Math.round(Theme.touch * page.u)
                        radius: Math.round(10 * page.u); antialiasing: true
                        border.width: Theme.line * 2 - 1; border.color: Theme.ink
                        color: colTap.pressed ? Theme.pressed : Theme.paper
                        Piece {
                            x: Math.round(10 * page.u); anchors.verticalCenter: parent.verticalCenter
                            size: Math.round(80 * page.u); seat: modelData.colour; pressed: colTap.pressed
                        }
                        Label {
                            x: Math.round(104 * page.u); anchors.verticalCenter: parent.verticalCenter
                            width: parent.width - x - Math.round(10 * page.u); elide: Text.ElideRight
                            font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
                            color: colTap.pressed ? Theme.paper : Theme.ink
                            text: Theme.seatColourNames[modelData.colour] + " " + Theme.seatSignNames[modelData.colour].toLowerCase()
                        }
                        MouseArea { id: colTap; anchors.fill: parent; onClicked: setup.change(index, "colour") }
                    }
                    Btn {
                        u: page.u; quiet: true; width: Math.round(520 * page.u)
                        enabled: !(setup.linked && index === 0)
                        text: setup.whoText(index, modelData); onClicked: setup.change(index, "who")
                    }
                }
            }
        }
        Choice {
            id: length
            width: parent.width; u: page.u; title: "Length"; value: "normal"
            options: [["short", "Short, 6 seasons (about 20 min)"], ["normal", "Normal, 12 seasons (about 45 min)"], ["long", "Long: until one seat is left"]]
        }
        Choice {
            id: dice
            visible: !setup.linked
            width: parent.width; u: page.u; title: "Dice"; value: "real"
            options: [["real", "Real dice: tap the numbers"], ["tablet", "The tablet rolls"]]
        }
    }

    // ---- Parts ----

    // A panel over the page with one Close button.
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

    // The card of one place: its sign large, name, kind, owner and rents; the dice and a sea event when given.
    component PlaceInfo: Rectangle {
        id: pi
        property var pg
        property int at: 0
        property var dice: []
        property string event: ""
        readonly property var p: pg.places[at] || null
        readonly property int m: Math.round(22 * pg.u)
        readonly property int big: Math.round(Math.min(height - 2 * m, width * 0.32))
        radius: Math.round(14 * pg.u); antialiasing: true
        color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
        Rectangle {
            x: pi.m; y: pi.m; width: pi.big; height: width; radius: width / 2; antialiasing: true
            color: pi.p && pi.p.kind === "quay" ? pi.pg.goodColour(pi.p.good) : Theme.paper
            border.width: Math.max(2, Math.round(4 * pi.pg.u)); border.color: Theme.ink
            Emblem { anchors.centerIn: parent; width: Math.round(parent.width * 0.62); height: width; kind: pi.pg.emblemOf(pi.p); struck: !!pi.p && pi.p.loaned }
        }
        Row {
            visible: pi.dice.length === 2
            anchors.right: parent.right; anchors.rightMargin: pi.m; y: pi.m
            spacing: Math.round(10 * pi.pg.u)
            DieFace { size: Math.round(76 * pi.pg.u); value: pi.dice.length === 2 ? pi.dice[0] : 0 }
            DieFace { size: Math.round(76 * pi.pg.u); value: pi.dice.length === 2 ? pi.dice[1] : 0 }
        }
        Column {
            x: pi.m * 2 + pi.big; y: pi.m
            width: pi.width - x - pi.m
            spacing: Math.round(8 * pi.pg.u)
            Label {
                width: parent.width - (pi.dice.length === 2 ? Math.round(180 * pi.pg.u) : 0); wrapMode: Text.Wrap
                font.bold: true; font.pixelSize: Math.round(Theme.big * pi.pg.u); text: pi.p ? pi.p.name : ""
            }
            Label { width: parent.width - (pi.dice.length === 2 ? Math.round(180 * pi.pg.u) : 0); wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.small * pi.pg.u); text: pi.pg.kindText(pi.p) }
            Label { visible: text !== ""; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.small * pi.pg.u); font.bold: true; text: pi.pg.ownerText(pi.at) }
            Label { visible: text !== "" && pi.event === ""; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.small * pi.pg.u); text: pi.pg.rentText(pi.p) }
            Label { visible: pi.event !== ""; width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * pi.pg.u); font.bold: true; text: "Sea event: " + pi.event }
        }
    }

    // The drawn signs: six goods and the four other kinds of place, in a unit square; `struck` adds the loan line.
    // Painted once and again only when the kind, the line or the size change.
    component Emblem: Canvas {
        id: em
        property string kind: "sea"
        property bool struck: false
        readonly property string look: kind + (struck ? " struck " : " ") + width + "x" + height
        onLookChanged: requestPaint()
        onPaint: {
            const c = getContext("2d"), s = Math.min(width, height)
            c.reset()
            if (s <= 0) return
            c.translate(Math.round((width - s) / 2), Math.round((height - s) / 2))
            c.scale(s, s)
            c.lineWidth = Math.max(2, s * 0.05) / s
            c.lineJoin = "round"; c.lineCap = "round"
            c.fillStyle = Theme.paper; c.strokeStyle = Theme.ink
            const poly = (pts) => { c.beginPath(); c.moveTo(pts[0][0], pts[0][1]); for (const q of pts) c.lineTo(q[0], q[1]); c.closePath() }
            const disc = (x, y, r) => { c.beginPath(); c.arc(x, y, r, 0, 2 * Math.PI); c.closePath() }
            const both = () => { c.fill(); c.stroke() }
            const line = (x1, y1, x2, y2) => { c.beginPath(); c.moveTo(x1, y1); c.lineTo(x2, y2); c.stroke() }
            switch (kind) {
            case "good0": // fish: an oval body and a tail
                poly([[0.66, 0.5], [0.94, 0.28], [0.94, 0.72]]); both()
                c.save(); c.translate(0.44, 0.5); c.scale(1, 0.6); disc(0, 0, 0.34); c.restore(); both()
                c.fillStyle = Theme.ink; disc(0.26, 0.45, 0.045); c.fill(); break
            case "good1": // salt: a heap on a line
                poly([[0.5, 0.18], [0.86, 0.74], [0.14, 0.74]]); both()
                line(0.06, 0.84, 0.94, 0.84); break
            case "good2": // wool: a ball with two curves
                disc(0.5, 0.5, 0.38); both()
                c.beginPath(); c.moveTo(0.18, 0.36); c.quadraticCurveTo(0.5, 0.56, 0.84, 0.36); c.stroke()
                c.beginPath(); c.moveTo(0.2, 0.68); c.quadraticCurveTo(0.5, 0.42, 0.8, 0.7); c.stroke(); break
            case "good3": // timber: three log ends in a stack
                for (const q of [[0.3, 0.66], [0.7, 0.66], [0.5, 0.32]]) { disc(q[0], q[1], 0.19); both(); disc(q[0], q[1], 0.07); c.stroke() }
                break
            case "good4": // wine: a cup on a foot
                c.beginPath(); c.moveTo(0.22, 0.12); c.lineTo(0.78, 0.12); c.quadraticCurveTo(0.78, 0.56, 0.5, 0.56)
                c.quadraticCurveTo(0.22, 0.56, 0.22, 0.12); c.closePath(); both()
                line(0.5, 0.56, 0.5, 0.84); line(0.28, 0.88, 0.72, 0.88); break
            case "good5": { // spice: a star of six points
                const pts = []
                for (let i = 0; i < 12; i++) { const r = i % 2 ? 0.22 : 0.45, a = -Math.PI / 2 + i * Math.PI / 6; pts.push([0.5 + r * Math.cos(a), 0.52 + r * Math.sin(a)]) }
                poly(pts); both(); break
            }
            case "office": // the harbour office: a house with a door
                poly([[0.22, 0.46], [0.78, 0.46], [0.78, 0.88], [0.22, 0.88]]); both()
                poly([[0.12, 0.48], [0.5, 0.14], [0.88, 0.48]]); both()
                poly([[0.43, 0.64], [0.57, 0.64], [0.57, 0.88], [0.43, 0.88]]); c.stroke(); break
            case "pier": // the ferry: a hull and a cabin
                poly([[0.3, 0.32], [0.64, 0.32], [0.64, 0.56], [0.3, 0.56]]); both()
                poly([[0.06, 0.56], [0.94, 0.56], [0.78, 0.8], [0.22, 0.8]]); both()
                line(0.72, 0.2, 0.72, 0.56); break
            case "light": // the lighthouse: a tower, its lamp and two beams
                poly([[0.36, 0.9], [0.64, 0.9], [0.57, 0.36], [0.43, 0.36]]); both()
                poly([[0.4, 0.2], [0.6, 0.2], [0.6, 0.36], [0.4, 0.36]]); both()
                poly([[0.37, 0.2], [0.5, 0.08], [0.63, 0.2]]); both()
                line(0.66, 0.26, 0.92, 0.16); line(0.66, 0.32, 0.92, 0.42); line(0.34, 0.26, 0.08, 0.16); line(0.34, 0.32, 0.08, 0.42); break
            default: // open water: three waves
                for (const y of [0.3, 0.52, 0.74]) {
                    c.beginPath(); c.moveTo(0.08, y)
                    c.quadraticCurveTo(0.22, y - 0.12, 0.36, y); c.quadraticCurveTo(0.5, y + 0.12, 0.64, y); c.quadraticCurveTo(0.78, y - 0.12, 0.92, y)
                    c.stroke()
                }
            }
            if (struck) { c.lineWidth = Math.max(4, s * 0.1) / s; line(0.08, 0.92, 0.92, 0.08) }
        }
    }
}
