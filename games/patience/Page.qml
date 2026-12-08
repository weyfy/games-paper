import QtQuick
import "../../shell"

// Solitaire (Klondike patience). Tap the stock to draw. Tap a card to send it to its best place.
// To choose the place: hold a card until it shows a heavy frame, then tap the pile it should go to;
// or press a card and drag it onto a pile. Frames mark the piles that take the chosen cards (blue with colour).
// Hint shows one useful move with green frames. Red suits are red with colour, hollow without.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    property string selFrom: ""
    property int selN: 0
    onVChanged: { selFrom = ""; selN = 0 }
    // The touch answer: the cards under the finger, and while dragging the place under it.
    property string pressFrom: ""
    property int pressN: 0
    property bool dragging: false
    property string hoverPlace: ""
    function endPress() { pressFrom = ""; pressN = 0; dragging = false; hoverPlace = "" }
    // Where the chosen (or dragged) cards may go, from the helper's list.
    readonly property var targetPlaces: !v ? [] : selFrom !== "" ? (v.targets[selFrom + ":" + selN] || [])
        : dragging && pressN > 0 ? (v.targets[pressFrom + ":" + pressN] || []) : []
    readonly property var hint: v ? v.hint : null
    function frameOf(place, idx, len) { // the frame colour of a card: pressed, chosen or hinted
        if (pressFrom === place && pressN > 0 && idx >= len - pressN) return Theme.pressed
        if (selFrom === place && idx >= len - selN) return app.calm ? Theme.select : Theme.pressed
        return Theme.good
    }
    function picked(place, idx, len) {
        return (pressFrom === place && pressN > 0 && idx >= len - pressN) || (selFrom === place && idx >= len - selN)
            || (!!hint && hint.from === place && hint.n > 0 && idx >= len - hint.n)
    }
    function placeName(p) {
        if (p === "s") return "the stock"
        if (p === "w") return "the waste"
        if (p[0] === "f") return "its foundation"
        return "pile " + (Number(p.slice(1)) + 1)
    }
    function hintText() {
        if (!hint) return ""
        if (hint.from === "s") return "Hint: draw from the stock."
        return "Hint: " + (hint.n > 1 ? hint.n + " cards" : "the card") + " from " + placeName(hint.from) + " to " + placeName(hint.to) + "."
    }
    // The rectangle of a place where cards land, in page coordinates.
    function placeRect(p) {
        if (!v || p === "") return null
        if (p === "s") return Qt.rect(colX(0), y0, cw, ch)
        if (p === "w") return Qt.rect(colX(1) + Math.max(0, v.waste.length - 1) * waste.fan, y0, cw, ch)
        const i = Number(p.slice(1))
        if (p[0] === "f") return Qt.rect(colX(3 + i), y0, cw, ch)
        const n = v.tab[i].length
        return Qt.rect(colX(i), tabY + (n > 0 ? cardY(i, n - 1) : 0), cw, ch)
    }
    // The place under a point of the page.
    function placeAt(px, py) {
        const col = Math.max(0, Math.min(6, Math.floor((px - x0 + gap / 2) / (cw + gap))))
        if (py < tabY - gap) return col === 0 ? "s" : col < 3 ? "w" : "f" + (col - 3)
        return "t" + col
    }

    readonly property int gap: Math.round(22 * u)
    readonly property int toolsW: land ? Math.round(420 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(150 * u)
    readonly property int cw: Math.min(Math.round(205 * u), Math.floor((width - toolsW - 8 * gap) / 7))
    readonly property int ch: Math.round(cw * 1.4)
    readonly property int x0: Math.round((width - toolsW - 7 * cw - 6 * gap) / 2)
    readonly property int y0: bar.height + gap
    readonly property int tabY: y0 + ch + 2 * gap
    readonly property int tabH: height - tabY - toolsH - gap

    function colX(i) { return x0 + i * (cw + gap) }
    // Offsets of a pile: face-down cards close, face-up cards wide enough to read; squeezed when a pile is long.
    function offsets(i) {
        const n = v.tab[i].length, d = v.down[i]
        let od = Math.round(ch * 0.13), ou = Math.round(ch * 0.3)
        const need = d * od + Math.max(0, n - d - 1) * ou + ch
        if (need > tabH) { const k = (tabH - ch) / (need - ch); od = Math.floor(od * k); ou = Math.floor(ou * k) }
        return [od, ou]
    }
    function cardY(i, j) {
        const o = offsets(i), d = v.down[i]
        return Math.min(j, d) * o[0] + Math.max(0, j - d) * o[1]
    }

    function send(a) { selFrom = ""; selN = 0; app.act(a) }
    // A tap on a pile, a card or a foundation.
    function tapAt(place, n) {
        if (!v || app.busy) return
        if (selFrom !== "") {
            if (selFrom === place) send({ from: selFrom, n: selN })
            else send({ from: selFrom, n: selN, to: place })
            return
        }
        if (n > 0) send({ from: place, n: n })
    }
    function hold(place, n) { if (n > 0) { selFrom = place; selN = n } }

    Bar {
        id: bar
        app: page.app; title: "Solitaire"; width: parent.width
        status: !page.v ? "" : page.v.status + (page.v.hints > 0 ? " Hints: " + page.v.hints + "." : "")
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    // Stock: the number left shows on its back.
    Item {
        x: page.colX(0); y: page.y0; width: page.cw; height: page.ch
        Rectangle {
            anchors.fill: parent; antialiasing: true; radius: Math.round(page.cw * 0.07)
            visible: !!page.v && page.v.stock === 0
            color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
            Label { anchors.centerIn: parent; text: "↻"; color: Theme.ink; font.pixelSize: Math.round(page.ch * 0.3) }
        }
        Card {
            anchors.fill: parent; u: page.u; up: false
            visible: !!page.v && page.v.stock > 0
            picked: stockTouch.pressed || (!!page.hint && page.hint.from === "s")
            frame: stockTouch.pressed ? Theme.pressed : Theme.good
            Label {
                anchors.centerIn: parent
                text: page.v ? page.v.stock : ""
                font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
                Rectangle { z: -1; anchors.centerIn: parent; width: parent.width + 24 * page.u; height: parent.height + 8 * page.u; color: Theme.paper; antialiasing: true; radius: 6 * page.u }
            }
        }
        MouseArea { id: stockTouch; anchors.fill: parent; onClicked: page.send({ draw: true }) }
    }

    // Waste: with "draw three" the last three fan out to the right; only the top one plays.
    Item {
        id: waste
        x: page.colX(1); y: page.y0; width: page.cw * 1.8; height: page.ch
        readonly property int fan: Math.round(page.cw * 0.32)
        Repeater {
            id: rep1; readonly property var items: page.v ? page.v.waste : []
            readonly property int n: items.length
            onNChanged: fit(); Component.onCompleted: fit()
            function fit() { while (rows1.count > n) rows1.remove(rows1.count - 1); while (rows1.count < n) rows1.append({ row: rows1.count }) }
            model: ListModel { id: rows1 }
            Card {
                readonly property var modelData: rep1.items[index]
                x: index * waste.fan; width: page.cw; height: page.ch; u: page.u; c: modelData
                picked: page.picked("w", index, page.v.waste.length) && index === page.v.waste.length - 1
                frame: page.frameOf("w", index, page.v.waste.length)
            }
        }
        Grab {
            x: page.v && page.v.waste.length > 0 ? (page.v.waste.length - 1) * waste.fan : 0
            width: page.cw; height: page.ch
            place: "w"; count: (m) => page.v.wasteN > 0 ? 1 : 0
        }
    }

    // Foundations, one per suit, in the last four columns.
    Repeater {
        model: 4
        Item {
            x: page.colX(3 + index); y: page.y0; width: page.cw; height: page.ch
            readonly property int topCard: page.v ? page.v.found[index] : -1
            Rectangle {
                anchors.fill: parent; antialiasing: true; radius: Math.round(page.cw * 0.07)
                color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
                Suit { anchors.centerIn: parent; width: Math.round(page.cw * 0.4); height: width; s: index; opacity: 0.35 }
            }
            Card {
                visible: parent.topCard >= 0
                anchors.fill: parent; u: page.u; c: Math.max(0, parent.topCard)
                picked: page.picked("f" + index, 0, 1)
                frame: page.frameOf("f" + index, 0, 1)
            }
            Grab {
                id: fg
                readonly property int topCard: parent.topCard
                anchors.fill: parent
                place: "f" + index; count: (m) => fg.topCard >= 0 ? 1 : 0
            }
        }
    }

    // The seven piles.
    Repeater {
        model: 7
        Item {
            id: pile
            readonly property int i: index
            readonly property var cards: page.v ? page.v.tab[index] : []
            readonly property int down: page.v ? page.v.down[index] : 0
            x: page.colX(index); y: page.tabY; width: page.cw; height: page.tabH
            Rectangle {
                visible: pile.cards.length === 0
                width: page.cw; height: page.ch; antialiasing: true; radius: Math.round(page.cw * 0.07)
                color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
                Label { anchors.centerIn: parent; text: "K"; color: Theme.ink; font.pixelSize: Math.round(page.ch * 0.25) }
            }
            Repeater {
                id: rep2; readonly property var items: pile.cards
                readonly property int n: items.length
                onNChanged: fit(); Component.onCompleted: fit()
                function fit() { while (rows2.count > n) rows2.remove(rows2.count - 1); while (rows2.count < n) rows2.append({ row: rows2.count }) }
                model: ListModel { id: rows2 }
                Card {
                    readonly property var modelData: rep2.items[index]
                    y: page.cardY(pile.i, index); width: page.cw; height: page.ch; u: page.u
                    c: modelData; up: index >= pile.down
                    picked: page.picked("t" + pile.i, index, pile.cards.length)
                    frame: page.frameOf("t" + pile.i, index, pile.cards.length)
                }
            }
            // The card under the finger: the last one whose top lies above the tap.
            function nAt(my) {
                let j = -1
                for (let k = 0; k < cards.length; k++) if (page.cardY(i, k) <= my) j = k
                if (j < 0 || my > page.cardY(i, cards.length - 1) + page.ch) return 0
                return j < down ? 0 : cards.length - j
            }
            Grab { anchors.fill: parent; place: "t" + pile.i; count: (m) => pile.nAt(m.y) }
        }
    }

    // Frames: the places that take the chosen cards (blue), the hint's place (green), the place under a drag (black).
    Repeater {
        id: rep3; readonly property var items: page.targetPlaces
        model: items.length
        PlaceFrame { readonly property var modelData: rep3.items[index]; place: modelData; colour: page.app.calm ? Theme.target : Theme.pressed }
    }
    PlaceFrame { place: page.hint && page.hint.from !== "s" ? page.hint.to : ""; colour: Theme.good }
    PlaceFrame { place: page.dragging ? page.hoverPlace : ""; colour: Theme.pressed; heavy: true }

    component PlaceFrame: Rectangle {
        property string place: ""
        property bool heavy: false
        property color colour: Theme.ink
        readonly property rect r: page.placeRect(place) || Qt.rect(0, 0, 0, 0)
        visible: place !== "" && r.width > 0
        x: r.x - pad; y: r.y - pad; width: r.width + 2 * pad; height: r.height + 2 * pad
        readonly property int pad: Math.round(page.gap * 0.4)
        antialiasing: true; radius: Math.round(page.cw * 0.09)
        color: "transparent"; border.color: colour
        border.width: Math.round(page.gap * (heavy ? 0.5 : 0.35))
    }

    // Touch on cards: a tap sends them to their best place; hold, then tap a pile; or drag them onto a pile.
    component Grab: MouseArea {
        id: g
        property string place
        property var count // (mouse) => the number of cards under the finger
        property point from
        property bool moved: false
        property bool skip: false
        onPressed: (m) => { from = Qt.point(m.x, m.y); moved = false; skip = false; page.pressFrom = place; page.pressN = count(m) }
        onPositionChanged: (m) => {
            if (!moved && Math.abs(m.x - from.x) + Math.abs(m.y - from.y) > page.cw / 3) { moved = true; page.dragging = page.pressN > 0 }
            if (page.dragging) { const q = mapToItem(page, m.x, m.y); const p = page.placeAt(q.x, q.y); if (p !== page.hoverPlace) page.hoverPlace = p }
        }
        onCanceled: page.endPress()
        onReleased: (m) => {
            const n = page.pressN, to = page.hoverPlace, drag = page.dragging
            page.endPress()
            if (!moved) return // a tap: onClicked
            skip = m.x >= 0 && m.y >= 0 && m.x < width && m.y < height // a click follows inside the area
            if (drag && to !== "" && to !== place) page.send({ from: place, n: n, to: to })
        }
        onClicked: (m) => { if (skip) { skip = false; return } page.tapAt(place, count(m)) }
        onPressAndHold: (m) => { page.endPress(); page.hold(place, count(m)) }
    }

    EndCard {
        app: page.app
        result: page.v && page.v.won ? "win" : ""
        text: !page.v ? "" : page.v.status + (page.v.hints > 0 ? " Hints: " + page.v.hints + "." : "")
        onAgain: page.app.newGame({ draw: page.v.draw, sure: page.v.sure })
    }

    Flow {
        x: page.land ? page.width - page.toolsW + Math.round(20 * page.u) : page.x0
        y: page.land ? page.tabY : page.height - page.toolsH + Math.round(20 * page.u)
        width: page.land ? page.toolsW - Math.round(60 * page.u) : page.width - 2 * page.x0
        spacing: Math.round(20 * page.u)
        Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.send({ undo: true }) }
        Btn { u: page.u; text: "Hint"; enabled: !!page.v && !page.v.won; onClicked: page.send({ hint: true }) }
        Btn { u: page.u; text: "Finish"; strong: true; visible: !!page.v && page.v.canEnd; onClicked: page.send({ finish: true }) }
        Btn { u: page.u; text: "New game"; onClicked: newSheet.open() }
        Label {
            height: Math.round(Theme.touch * page.u); verticalAlignment: Text.AlignVCenter
            width: page.land ? parent.width : implicitWidth
            wrapMode: Text.WordWrap
            // The hint stands here in black, beside the green frames it explains.
            font.pixelSize: Math.round(Theme.small * page.u); color: Theme.ink
            font.bold: !!page.hint && page.selFrom === ""
            text: page.selFrom !== "" ? "Now tap the pile for the cards."
                : page.hint ? page.hintText() : "To choose the place: hold a card, then tap a pile, or drag it."
        }
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New game"
        onOk: page.app.newGame({ draw: drawN.value, sure: sure.value })
        Choice { id: drawN; width: parent.width; u: page.u; title: "Draw from the stock"; value: page.v ? page.v.draw : 1; options: [[1, "One card"], [3, "Three cards"]] }
        Choice {
            id: sure; width: parent.width; u: page.u; title: "Deals"; value: page.v ? page.v.sure : true
            options: [[true, "Winnable deals only"], [false, "Any deal"]]
        }
    }
}
