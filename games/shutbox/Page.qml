import QtQuick
import "../../shell"
import "../../shell/dice"

// Shut the box (shutbox.go holds the rules). The box stands in the board: nine tiles, 1 to 9. An open tile stands
// up white with a big number; a shut tile lies flat, grey, with a small number and a bar across, so open and shut
// differ in grey too. After a throw a tap chooses open tiles (blue frame and fill, a tick); Shut shuts them when
// they add up to the throw. The bands show each player's score: the open tiles left at the end of the turn.
// The tiles take the board's height; the dice box is low (DiceFrame lowDice).
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: f.v
    readonly property var open: v && v.open ? v.open : []
    property var chosen: []
    readonly property int chosenSum: chosen.reduce((a, b) => a + b, 0)
    onVChanged: if (chosen.length && (!v || !v.choose)) chosen = []

    PointHandler { onActiveChanged: if (active) card.wake() }

    function scoreOf(i) { const p = f.players[i]; return !p || p.last < 0 ? "–" : String(p.last) }
    function lineOf(i) {
        const p = f.players[i], v = f.v
        if (!p || !v) return ""
        if (v.over) return p.last === 0 ? "Shut the box" : p.last < 0 ? "" : "Tiles left: " + p.last
        if (v.turn === i) return "Open now: " + v.total
        return p.last < 0 ? "Not yet" : p.last === 0 ? "Shut the box" : "Score"
    }
    function winWord(w) { return f.players.length === 1 ? (f.players[0].last === 0 ? "Box shut!" : "Score " + f.players[0].last) : f.name(w) + " wins" }
    function again() { page.app.newGame({ players: f.players.map(p => ({ colour: p.colour, tablet: p.tablet, level: p.level })), dice: v.dice }) }
    function tap(t) {
        if (!f.free || !v.choose || open.indexOf(t) < 0) return
        chosen = chosen.indexOf(t) >= 0 ? chosen.filter(x => x !== t) : chosen.concat([t]).sort((a, b) => a - b)
    }

    DiceFrame {
        id: f
        anchors.fill: parent
        app: page.app; host: page; card: card
        lowDice: true
        title: "Shut the box"
        chooseText: "Shut"
        chooseOk: page.chosen.length > 0 && !!page.v && page.chosenSum === page.v.sum
        hint: !page.v || page.v.over ? "" : page.v.choose ? "Chosen: " + (page.chosen.length ? page.chosen.join(" + ") + " = " + page.chosenSum : "none") + " of " + page.v.sum
            : page.v.target > 0 ? "To beat: " + page.v.target + ". Lowest score wins; 0 shuts the box." : "Lowest score wins; 0 shuts the box."
        onChoose: page.app.act({ shut: page.chosen })
        onNewGame: page.openNew()

        // The box.
        Rectangle {
            id: box
            readonly property int gap: Math.round(14 * page.u)
            readonly property int tw: Math.floor(Math.min((f.boardW - 2 * pad - 8 * gap) / 9, 200 * page.u))
            readonly property int th: Math.min(Math.round(tw * 5.5), f.boardH - 2 * pad - Math.round(90 * page.u))
            readonly property int pad: Math.round(28 * page.u)
            width: 9 * tw + 8 * gap + 2 * pad; height: th + 2 * pad + Math.round(70 * page.u)
            anchors.centerIn: parent
            radius: Math.round(22 * page.u); antialiasing: true
            color: Theme.on ? Theme.wood : Theme.grey1
            border.width: Theme.outline; border.color: Theme.ink
            Label {
                x: box.pad; y: Math.round(14 * page.u)
                font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
                text: page.v ? "Open: " + page.v.total : ""
            }
            Repeater {
                model: 9
                Rectangle {
                    id: tile
                    readonly property int n: index + 1
                    readonly property bool up: page.open.indexOf(n) >= 0
                    readonly property bool picked: page.chosen.indexOf(n) >= 0
                    readonly property bool can: up && f.free && !!page.v && page.v.choose
                    x: box.pad + index * (box.tw + box.gap)
                    y: box.height - box.pad - height
                    width: box.tw; height: up ? box.th : Math.round(box.th * 0.42)
                    radius: Math.round(14 * page.u); antialiasing: true
                    color: tileTap.pressed && can ? Theme.pressed : picked ? Theme.selectFill : up ? Theme.paper : Theme.grey2
                    border.width: picked ? Math.round(10 * page.u) : up ? Theme.outline : Theme.line * 2
                    border.color: picked ? Theme.select : Theme.ink
                    Label {
                        anchors.horizontalCenter: parent.horizontalCenter
                        y: tile.up ? Math.round((parent.height - height) / 2) : Math.round(parent.height * 0.12)
                        font.bold: true
                        font.pixelSize: Math.round((tile.up ? Theme.title * 1.6 : Theme.body) * page.u)
                        color: tileTap.pressed && tile.can ? Theme.paper : Theme.ink
                        text: String(tile.n)
                    }
                    // A chosen tile: a tick under the number.
                    Label {
                        visible: tile.picked
                        anchors.horizontalCenter: parent.horizontalCenter
                        y: parent.height - height - Math.round(16 * page.u)
                        font.bold: true; font.pixelSize: Math.round(Theme.title * page.u)
                        text: "✓"
                    }
                    // A shut tile: a bar across, under its number.
                    Rectangle {
                        visible: !tile.up
                        y: Math.round(parent.height * 0.72)
                        x: Math.round(10 * page.u); width: parent.width - 2 * x; height: Math.round(6 * page.u)
                        color: Theme.ink; opacity: 0.5
                    }
                    MouseArea {
                        id: tileTap
                        anchors.fill: parent; anchors.margins: -Math.round(6 * page.u)
                        enabled: tile.can
                        onClicked: page.tap(tile.n)
                    }
                }
            }
        }
    }

    LinkCard { id: card; app: page.app; game: "Shut the box"; onNewGame: page.openNew() }

    function openNew() { seats.fill(!!f.lk); seats.filled = true; setup.open() }

    // New: who plays (the seats), then the dice. Two tablets: two people, one on each.
    WhoSheet {
        id: setup
        app: page.app; game: "shutbox"; lk: f.lk
        cards: false
        seatWay: seats.remote ? "tablets" : "two"
        linkOpts: ({ mode: "linked", dice: seats.remote ? dice.value : "tablet" })
        onStart: (way) => page.app.newGame({ players: seats.players(), dice: dice.value })
        onOpening: (w) => { seats.opening(w); if (page.v && !f.duo) dice.value = page.v.dice; if (seats.remote) dice.value = "tablet" }
        // Two tablets: the tablet rolls unless a person chooses real dice (a typed throw cannot be checked).
        DiceSeats {
            id: seats; app: page.app; min: 1; max: 4; current: f.players
            diceWay: dice.value; onRemoteChanged: dice.value = remote ? "tablet" : "real"
        }
        Choice {
            id: dice
            width: parent.width; u: page.u; title: "Dice"; value: "real"
            options: [["real", "Real dice: tap the numbers"], ["tablet", "The tablet rolls"]]
        }
    }
}
