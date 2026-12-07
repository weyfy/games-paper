import QtQuick
import ".."
import "../../games/patience"

// The table of a patience of the pack (kit/solo): Spider, Free cells, Golf, Pyramid, Yukon, Clock patience.
// The cards, the frames and the touch are those of games/patience (Solitaire). A game's Page.qml gives only
// the card size and where each pile lies (`lay`); the view (kit/solo View) gives the piles by index.
// Touch: tap cards to send them to their best place; hold until a heavy frame shows, then tap a pile; or drag.
// A tap on the stock deals. Frames: the places that take the chosen cards (blue with colour), the hint (green
// with colour), the place under a drag (black, heavy). The words under the tools say the same without colour.
// Long columns: a face-up card shows at least 0.24 of its height (its rank and suit), a face-down one 0.04;
// only cards in the middle of a run of one suit go closer (0.1), since their ranks follow from the run's ends.
Item {
    id: t
    property var app
    property string title: ""
    readonly property real u: app.u
    readonly property var v: app.view && app.view.piles ? app.view : null
    readonly property bool land: app.landscape
    // Geometry: the page sets the card size; the board is the free space under the bar, left of the tools.
    readonly property int gap: Math.round(18 * u)
    readonly property int toolsW: land ? Math.round(460 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(150 * u)
    readonly property int topY: bar.height + gap
    readonly property int boardW: width - toolsW
    readonly property int boardH: height - topY - toolsH - gap
    property int cw: Math.round(200 * u)
    readonly property int ch: Math.round(cw * 1.4)
    // lay(name, view) -> { x, y, mode, h } or null: mode "col" (a fanned column, h high), "fan" (the top three
    // side by side), "top" (the top card), "stock" (a back with the number left), "blank" (a place with no frame).
    property var lay: function (name, view) { return null }
    property var placeName: function (p) { return p }
    property var emptyText: function (p) { return "" }
    property var levels: []           // [[level, text], ...]; empty: no level choice
    property string levelTitle: "Level"
    property bool numbered: false     // the New sheet takes a deal number
    property bool tapChooses: false   // a tap on cards with more than one place chooses them (Pyramid)
    property string finishText: "Finish"
    property string help: "To choose the place: hold a card, then tap a pile, or drag it."
    property string lossWord: "No way out"
    property string dealHint: "Hint: deal from the stock."
    property var sureLevels: []
    property int toolsTop: 0          // on its side: room kept above the tools for piles (Spider's stock)

    function idx(name) { return v ? v.names.indexOf(name) : -1 }
    function pileOf(name) { const i = idx(name); return i < 0 ? null : v.piles[i] }

    // Choosing: a hold, a press, the hint.
    property string selFrom: ""
    property int selN: 0
    onVChanged: { selFrom = ""; selN = 0 }
    property string pressFrom: ""
    property int pressN: 0
    property bool dragging: false
    property string hoverPlace: ""
    function endPress() { pressFrom = ""; pressN = 0; dragging = false; hoverPlace = "" }
    readonly property var targetPlaces: !v ? [] : selFrom !== "" ? (v.targets[selFrom + ":" + selN] || [])
        : dragging && pressN > 0 ? (v.targets[pressFrom + ":" + pressN] || []) : []
    readonly property var hint: v ? v.hint : null
    function frameOf(place, i, len) {
        if (pressFrom === place && pressN > 0 && i >= len - pressN) return Theme.pressed
        if (selFrom === place && i >= len - selN) return app.calm ? Theme.select : Theme.pressed
        return Theme.good
    }
    function picked(place, i, len) {
        return (pressFrom === place && pressN > 0 && i >= len - pressN) || (selFrom === place && i >= len - selN)
            || (!!hint && hint.from === place && hint.n > 0 && i >= len - hint.n)
    }
    function hintText() {
        if (!hint) return ""
        if (hint.from === "s") return dealHint
        if (hint.to === "o") return "Hint: take out " + placeName(hint.from) + "."
        if (v.kind === "pyramid") return "Hint: take out " + placeName(hint.from) + " with " + placeName(hint.to) + "."
        return "Hint: " + (hint.n > 1 ? hint.n + " cards" : "the card") + " from " + placeName(hint.from) + " to " + placeName(hint.to) + "."
    }

    // Column offsets: the y of each card from the top of the column, so that the column fits in h.
    // With room the steps grow, so the columns fill the paper from the deal: a face-up card shows up to
    // stepMax of its height, a back up to 0.75 (never more than a face above it). The steps grow and shrink in a
    // few fixed sizes, so one more or one less card moves the others only when the column crosses a size.
    property real stepMax: 0.5
    readonly property var upSteps: [stepMax, 0.4, 0.3].filter((k, i, a) => i === 0 || k < a[0])
    readonly property var downSteps: [0.75, 0.6, 0.45, 0.3, 0.2, 0.12]
    function colYs(cards, h) {
        const n = cards.length
        let d = 0
        while (d < n && cards[d] < 0) d++
        const up = n - d, room = h - ch
        let od = Math.round(ch * 0.12), ou = Math.round(ch * 0.3)
        grow: for (const ku of upSteps) {
            const su = Math.floor(ch * ku)
            if (Math.max(0, up - 1) * su + d * od > room) continue
            for (const kd of downSteps) {
                const sd = Math.round(ch * kd)
                if ((up > 1 && sd > su) || d * sd + Math.max(0, up - 1) * su > room) continue
                od = sd; ou = su
                break grow
            }
        }
        const minD = Math.max(2, Math.round(ch * 0.04)), minU = Math.round(ch * 0.24), minIn = Math.round(ch * 0.1)
        const inner = []
        for (let j = 0; j < n; j++) inner.push(false)
        if (d * od + Math.max(0, up - 1) * ou > room) {
            od = minD
            if (up > 1) ou = Math.max(minU, Math.floor((room - d * od) / (up - 1)))
            if (d > 0 && d * od + Math.max(0, up - 1) * ou < room)
                od = Math.min(Math.round(ch * 0.12), Math.floor((room - Math.max(0, up - 1) * ou) / d))
        }
        let inU = ou
        if (d * od + Math.max(0, up - 1) * ou > room) {
            // Cards in the middle of a run of one suit: their ranks follow from its ends.
            const run = (a, b) => a >= 0 && b >= 0 && Math.floor(a / 13) === Math.floor(b / 13) && a % 13 === b % 13 + 1
            let m = 0
            for (let j = d + 1; j < n - 1; j++) if (run(cards[j - 1], cards[j]) && run(cards[j], cards[j + 1])) { inner[j] = true; m++ }
            if (m > 0) inU = Math.max(minIn, Math.floor((room - d * od - (up - 1 - m) * ou) / m))
            if (d * od + (up - 1 - m) * ou + m * inU > room) { // the last way out: all closer, ranks may hide
                const k = room / Math.max(1, d * od + (up - 1 - m) * ou + m * inU)
                od = Math.floor(od * k); ou = Math.floor(ou * k); inU = Math.floor(inU * k)
            }
        }
        const ys = []
        let y = 0
        for (let j = 0; j < n; j++) {
            ys.push(y)
            y += j < d ? od : inner[j + 1] ? inU : ou
        }
        return ys
    }

    // The rectangle where cards land on a place, in page coordinates.
    function placeRect(p) {
        const i = idx(p)
        if (i < 0) return null
        const L = lay(p, v)
        if (!L) return null
        const pv = v.piles[i]
        if (L.mode === "col") {
            const ys = colYs(pv.cards, L.h)
            return Qt.rect(L.x, L.y + (ys.length > 0 ? ys[ys.length - 1] : 0), cw, ch)
        }
        if (L.mode === "fan") return Qt.rect(L.x + Math.max(0, pv.cards.length - 1) * fanStep, L.y, cw, ch)
        return Qt.rect(L.x, L.y, cw, ch)
    }
    readonly property int fanStep: Math.round(cw * 0.32)
    // The place under a point: the one whose area holds it, else the nearest within half a card.
    function placeAt(px, py) {
        if (!v) return ""
        let best = "", bd = cw * 0.5
        for (let i = v.names.length - 1; i >= 0; i--) {
            const p = v.names[i], L = lay(p, v)
            if (!L) continue
            const w = L.mode === "fan" ? cw + 2 * fanStep : cw, h = L.mode === "col" ? L.h : ch
            const dx = Math.max(L.x - px, 0, px - L.x - w), dy = Math.max(L.y - py, 0, py - L.y - h)
            if (dx === 0 && dy === 0) return p
            if (dx + dy < bd) { bd = dx + dy; best = p }
        }
        return best
    }

    function send(a) { selFrom = ""; selN = 0; app.act(a) }
    function tapAt(place, n) {
        if (!v || app.busy) return
        if (selFrom !== "") {
            if (selFrom === place) send({ from: selFrom, n: selN })
            else send({ from: selFrom, n: selN, to: place })
            return
        }
        if (n <= 0) { send({ from: place, n: 1 }); return } // refused with a word: every tap gets an answer
        if (tapChooses && (v.targets[place + ":" + n] || []).length > 1) { hold(place, n); return }
        send({ from: place, n: n })
    }
    function hold(place, n) { if (n > 0) { selFrom = place; selN = n } }

    Bar {
        id: bar
        app: t.app; title: t.title; width: parent.width
        status: !t.v ? "" : (t.numbered ? "Deal " + t.v.deal + ". " : "") + t.v.status + (t.v.hints > 0 ? " Hints: " + t.v.hints + "." : "")
        Btn { u: t.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    // The piles, in the view's order: later piles lie on earlier ones (the pyramid's lower rows on the upper).
    Repeater {
        model: t.v ? t.v.piles.length : 0
        Item {
            id: pile
            readonly property string name: t.v ? t.v.names[index] || "" : ""
            readonly property var pv: t.v ? t.v.piles[index] : null
            readonly property var spot: t.v && pv ? t.lay(name, t.v) : null
            readonly property string mode: spot ? spot.mode : ""
            readonly property var cards: pv ? (mode === "top" ? pv.cards.slice(-1) : mode === "stock" ? [] : pv.cards) : []
            readonly property var ys: mode === "col" ? t.colYs(pv.cards, spot.h) : []
            visible: !!spot
            x: spot ? spot.x : 0; y: spot ? spot.y : 0
            width: mode === "fan" ? t.cw + 2 * t.fanStep : t.cw
            height: mode === "col" ? spot.h : t.ch
            // An empty place: a frame with a word (K, a suit, an hour), none in the pyramid.
            Rectangle {
                visible: !!pile.pv && pile.pv.n === 0 && pile.mode !== "blank"
                width: t.cw; height: t.ch; antialiasing: true; radius: Math.round(t.cw * 0.07)
                color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
                Label {
                    anchors.centerIn: parent; text: t.emptyText(pile.name); color: Theme.ink
                    font.pixelSize: Math.round(t.ch * (text.length > 2 ? 0.12 : 0.25))
                }
            }
            // The stock: a back with the number of cards left on it.
            Card {
                visible: pile.mode === "stock" && !!pile.pv && pile.pv.n > 0
                width: t.cw; height: t.ch; u: t.u; up: false
                picked: (!!t.hint && t.hint.from === "s" && pile.name === "s") || (t.pressFrom === pile.name && t.pressN > 0)
                frame: t.pressFrom === pile.name ? Theme.pressed : Theme.good
                Label {
                    anchors.centerIn: parent
                    text: pile.pv ? pile.pv.n : ""
                    font.pixelSize: Math.round(Math.min(Theme.big * t.u, t.cw * 0.3)); font.bold: true
                    Rectangle { z: -1; anchors.centerIn: parent; width: parent.width + 24 * t.u; height: parent.height + 8 * t.u; color: Theme.paper; antialiasing: true; radius: 6 * t.u }
                }
            }
            // Kept rows (docs/refresh.md, rule 1): the model is a row per card that grows and shrinks only at its
            // end, so a move makes new only the cards that came and drops only those that went; the cards that
            // stay are not made new and do not draw. A card whose face changes in place (a turned card, the next
            // top card) draws from black once (Clean in Card.qml). A count model (items.length) would make the
            // whole pile new whenever its length changes.
            Repeater {
                id: cardRep; readonly property var items: pile.cards
                readonly property int n: items.length
                onNChanged: fit()
                Component.onCompleted: fit()
                function fit() {
                    while (rows.count > n) rows.remove(rows.count - 1)
                    while (rows.count < n) rows.append({ row: rows.count })
                }
                model: ListModel { id: rows }
                Card {
                    readonly property var modelData: cardRep.items[index]
                    x: pile.mode === "fan" ? index * t.fanStep : 0
                    y: pile.mode === "col" ? pile.ys[index] || 0 : 0
                    width: t.cw; height: t.ch; u: t.u
                    c: Math.max(0, modelData || 0); up: modelData >= 0
                    picked: t.picked(pile.name, index, pile.cards.length) && (pile.mode !== "fan" || index === pile.cards.length - 1)
                    frame: t.frameOf(pile.name, index, pile.cards.length)
                }
            }
            // The card under the finger: in a column the last one whose top lies above the tap; else the top card.
            function nAt(m) {
                if (!pv || pv.n === 0) return 0
                if (mode === "stock") return 1
                if (mode !== "col") return 1
                let j = -1
                for (let k = 0; k < cards.length; k++) if (ys[k] <= m.y) j = k
                if (j < 0 || m.y > ys[cards.length - 1] + t.ch) return 0
                return cards[j] < 0 ? 0 : cards.length - j
            }
            Grab {
                x: pile.mode === "fan" ? Math.max(0, pile.cards.length - 1) * t.fanStep : 0
                width: t.cw; height: parent.height
                place: pile.name; stock: pile.mode === "stock"
                count: (m) => pile.nAt(m)
            }
        }
    }

    Repeater {
        id: targetRep; readonly property var items: t.targetPlaces
        model: items.length
        PlaceFrame { readonly property var modelData: targetRep.items[index]; place: modelData; colour: t.app.calm ? Theme.target : Theme.pressed }
    }
    PlaceFrame { place: t.hint && t.hint.from !== "s" ? t.hint.to : ""; colour: Theme.good }
    PlaceFrame { place: t.dragging ? t.hoverPlace : ""; colour: Theme.pressed; heavy: true }

    component PlaceFrame: Rectangle {
        property string place: ""
        property bool heavy: false
        property color colour: Theme.ink
        readonly property rect r: t.placeRect(place) || Qt.rect(0, 0, 0, 0)
        visible: place !== "" && r.width > 0
        readonly property int pad: Math.round(t.gap * 0.4)
        x: r.x - pad; y: r.y - pad; width: r.width + 2 * pad; height: r.height + 2 * pad
        antialiasing: true; radius: Math.round(t.cw * 0.09)
        color: "transparent"; border.color: colour
        border.width: Math.round(t.gap * (heavy ? 0.5 : 0.35))
        z: 20
    }

    // Touch on cards: a tap sends them to their best place; hold, then tap a pile; or drag them onto a pile.
    component Grab: MouseArea {
        property string place
        property bool stock: false
        property var count
        property point from
        property bool moved: false
        property bool skip: false
        onPressed: (m) => { from = Qt.point(m.x, m.y); moved = false; skip = false; t.pressFrom = place; t.pressN = count(m) }
        onPositionChanged: (m) => {
            if (stock) return
            if (!moved && Math.abs(m.x - from.x) + Math.abs(m.y - from.y) > t.cw / 3) { moved = true; t.dragging = t.pressN > 0 }
            if (t.dragging) { const q = mapToItem(t, m.x, m.y); const p = t.placeAt(q.x, q.y); if (p !== t.hoverPlace) t.hoverPlace = p }
        }
        onCanceled: t.endPress()
        onReleased: (m) => {
            const n = t.pressN, to = t.hoverPlace, drag = t.dragging
            t.endPress()
            if (!moved) return
            skip = m.x >= 0 && m.y >= 0 && m.x < width && m.y < height
            if (drag && to !== "" && to !== place) t.send({ from: place, n: n, to: to })
        }
        onClicked: (m) => {
            if (skip) { skip = false; return }
            if (stock) { t.send({ deal: true }); return }
            t.tapAt(place, count(m))
        }
        onPressAndHold: (m) => { t.endPress(); if (!stock) t.hold(place, count(m)) }
    }

    EndCard {
        app: t.app
        result: !t.v ? "" : t.v.won ? "win" : t.v.over ? "loss" : ""
        lossWord: t.lossWord
        text: !t.v ? "" : t.v.status + (t.v.hints > 0 ? " Hints: " + t.v.hints + "." : "")
        onAgain: t.app.newGame({ level: t.v.level, sure: t.v.sure })
    }

    // The tools: upright a row of buttons with the help words beside them (two lines at most); on the side the
    // buttons two by two with the words under them.
    Item {
        x: t.land ? t.width - t.toolsW + Math.round(20 * t.u) : t.gap
        y: t.land ? t.topY + t.toolsTop : t.height - t.toolsH + Math.round(20 * t.u)
        width: t.land ? t.toolsW - Math.round(40 * t.u) : t.width - 2 * t.gap
        Grid {
            id: btns
            columns: t.land ? 2 : 4
            spacing: Math.round(20 * t.u)
            Btn { u: t.u; text: "Undo"; enabled: !!t.v && t.v.canUndo; onClicked: t.send({ undo: true }) }
            Btn { u: t.u; text: "Hint"; enabled: !!t.v && !t.v.won && !t.v.over; onClicked: t.send({ hint: true }) }
            Btn { u: t.u; text: t.finishText; strong: true; visible: !!t.v && t.v.canEnd; onClicked: t.send({ finish: true }) }
            Btn { u: t.u; text: "New game"; onClicked: newSheet.open() }
        }
        Label {
            x: t.land ? 0 : btns.width + Math.round(30 * t.u)
            y: t.land ? btns.height + Math.round(30 * t.u) : 0
            width: t.land ? parent.width : parent.width - x
            height: t.land ? implicitHeight : Math.round(Theme.touch * t.u)
            verticalAlignment: Text.AlignVCenter
            wrapMode: Text.WordWrap; maximumLineCount: t.land ? 6 : 2; elide: Text.ElideRight
            font.pixelSize: Math.round(Theme.small * t.u); color: Theme.ink
            font.bold: !!t.hint && t.selFrom === ""
            text: t.selFrom !== "" ? "Now tap the place for the cards." : t.hint ? t.hintText() : t.help
        }
    }

    Sheet {
        id: newSheet
        app: t.app; pic: t.app.gameId; title: "New game"
        onOk: {
            const o = {}
            if (t.levels.length > 0) o.level = lvl.value
            if (t.sureLevels.indexOf(lvl.value) >= 0) o.sure = sure.value
            if (t.numbered && pad.value !== "") o.deal = Number(pad.value)
            t.app.newGame(o)
            pad.value = ""
        }
        Choice {
            id: lvl; visible: t.levels.length > 1; width: parent.width; u: t.u; title: t.levelTitle
            value: t.v ? t.v.level : (t.levels.length > 0 ? t.levels[0][0] : 1); options: t.levels
        }
        Choice {
            id: sure; visible: t.sureLevels.indexOf(lvl.value) >= 0 && pad.value === ""; width: parent.width; u: t.u
            title: "Deals"; value: t.v ? t.v.sure : true
            options: [[true, "Winnable deals only"], [false, "Any deal"]]
        }
        NumberPad { id: pad; visible: t.numbered; u: t.u; width: parent.width; title: "Deal number (empty: a new one)" }
    }
}
