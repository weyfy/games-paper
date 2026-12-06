import QtQuick
import "../../shell"

// Patience (Klondike). Tap the stock to draw. Tap a card to send it to its best place.
// To choose the place: hold a card until it shows a heavy frame, then tap the pile it should go to.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    property string selFrom: ""
    property int selN: 0
    onVChanged: { selFrom = ""; selN = 0 }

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
        app: page.app; title: "Patience"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    // Stock: the number left shows on its back.
    Item {
        x: page.colX(0); y: page.y0; width: page.cw; height: page.ch
        Rectangle {
            anchors.fill: parent; radius: Math.round(page.cw * 0.07)
            visible: !!page.v && page.v.stock === 0
            color: Theme.paper; border.width: Theme.line; border.color: Theme.grey2
            Label { anchors.centerIn: parent; text: "↻"; color: Theme.grey3; font.pixelSize: Math.round(page.ch * 0.3) }
        }
        Card {
            anchors.fill: parent; u: page.u; up: false
            visible: !!page.v && page.v.stock > 0
            Label {
                anchors.centerIn: parent
                text: page.v ? page.v.stock : ""
                font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
                Rectangle { z: -1; anchors.centerIn: parent; width: parent.width + 24 * page.u; height: parent.height + 8 * page.u; color: Theme.paper; radius: 6 * page.u }
            }
        }
        MouseArea { anchors.fill: parent; onClicked: page.send({ draw: true }) }
    }

    // Waste: with "draw three" the last three fan out to the right; only the top one plays.
    Item {
        id: waste
        x: page.colX(1); y: page.y0; width: page.cw * 1.8; height: page.ch
        readonly property int fan: Math.round(page.cw * 0.32)
        Repeater {
            model: page.v ? page.v.waste : []
            Card {
                x: index * waste.fan; width: page.cw; height: page.ch; u: page.u; c: modelData
                picked: page.selFrom === "w" && index === page.v.waste.length - 1
            }
        }
        MouseArea {
            x: page.v && page.v.waste.length > 0 ? (page.v.waste.length - 1) * waste.fan : 0
            width: page.cw; height: page.ch
            onClicked: page.tapAt("w", page.v.wasteN > 0 ? 1 : 0)
            onPressAndHold: page.hold("w", page.v.wasteN > 0 ? 1 : 0)
        }
    }

    // Foundations, one per suit, in the last four columns.
    Repeater {
        model: 4
        Item {
            x: page.colX(3 + index); y: page.y0; width: page.cw; height: page.ch
            readonly property int topCard: page.v ? page.v.found[index] : -1
            Rectangle {
                anchors.fill: parent; radius: Math.round(page.cw * 0.07)
                color: Theme.paper; border.width: Theme.line; border.color: Theme.grey2
                Suit { anchors.centerIn: parent; width: Math.round(page.cw * 0.4); height: width; s: index; opacity: 0.35 }
            }
            Card {
                visible: parent.topCard >= 0
                anchors.fill: parent; u: page.u; c: Math.max(0, parent.topCard)
                picked: page.selFrom === "f" + index
            }
            MouseArea {
                anchors.fill: parent
                onClicked: page.tapAt("f" + index, parent.topCard >= 0 ? 1 : 0)
                onPressAndHold: page.hold("f" + index, parent.topCard >= 0 ? 1 : 0)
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
                width: page.cw; height: page.ch; radius: Math.round(page.cw * 0.07)
                color: Theme.paper; border.width: Theme.line; border.color: Theme.grey2
                Label { anchors.centerIn: parent; text: "K"; color: Theme.grey2; font.pixelSize: Math.round(page.ch * 0.25) }
            }
            Repeater {
                model: pile.cards
                Card {
                    y: page.cardY(pile.i, index); width: page.cw; height: page.ch; u: page.u
                    c: modelData; up: index >= pile.down
                    picked: page.selFrom === "t" + pile.i && index >= pile.cards.length - page.selN
                }
            }
            // The card under the finger: the last one whose top lies above the tap.
            function nAt(my) {
                let j = -1
                for (let k = 0; k < cards.length; k++) if (page.cardY(i, k) <= my) j = k
                if (j < 0 || my > page.cardY(i, cards.length - 1) + page.ch) return 0
                return j < down ? 0 : cards.length - j
            }
            MouseArea {
                anchors.fill: parent
                onClicked: (m) => page.tapAt("t" + pile.i, pile.nAt(m.y))
                onPressAndHold: (m) => page.hold("t" + pile.i, pile.nAt(m.y))
            }
        }
    }

    Flow {
        x: page.land ? page.width - page.toolsW + Math.round(20 * page.u) : page.x0
        y: page.land ? page.tabY : page.height - page.toolsH + Math.round(20 * page.u)
        width: page.land ? page.toolsW - Math.round(60 * page.u) : page.width - 2 * page.x0
        spacing: Math.round(20 * page.u)
        Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.send({ undo: true }) }
        Btn { u: page.u; text: "Finish"; strong: true; visible: !!page.v && page.v.canEnd; onClicked: page.send({ finish: true }) }
        Btn { u: page.u; text: "New game"; onClicked: newSheet.open() }
        Label {
            height: Math.round(Theme.touch * page.u); verticalAlignment: Text.AlignVCenter
            width: page.land ? parent.width : implicitWidth
            wrapMode: Text.WordWrap
            font.pixelSize: Math.round(Theme.small * page.u); color: Theme.grey3
            text: page.selFrom !== "" ? "Now tap the pile for the cards." : "To choose the place: hold a card, then tap a pile."
        }
    }

    Sheet {
        id: newSheet
        app: page.app; title: "New game"
        onOk: page.app.newGame({ draw: drawN.value })
        Choice { id: drawN; width: parent.width; u: page.u; title: "Draw from the stock"; value: page.v ? page.v.draw : 1; options: [[1, "One card"], [3, "Three cards"]] }
    }
}
