import QtQuick
import "../../shell"

// Pairs. The tablet lies in the middle of the table with the cards face down; each player sits at a side.
// A tap turns a card. A pair goes to the player, who turns again; a miss stays face up for all to see until
// the next card is turned. Taken cards leave an empty place with the sign of the player who took them; the
// last pair taken stays face up on the last-move fill.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property var players: v ? v.players : []
    readonly property bool personTurns: !!v && !v.over && players.length > v.turn && !players[v.turn].tablet && !app.thinking

    // The helper writes {0}, {1} … for the players; the screen puts in the colour (or with colour off the sign).
    function say(t) {
        return String(t || "").replace(/\{(\d)\}/g, (m, i) => players[i] ? Theme.seatName(players[i].colour) : "?")
    }
    function winText() {
        if (!v || !v.over) return ""
        if (v.winners.length === 1) return say("{" + v.winners[0] + "}") + " wins"
        return v.winners.map(w => say("{" + w + "}")).join(" and ") + " share the win"
    }

    Bar {
        id: bar
        app: page.app; title: "Pairs"; width: parent.width
        status: page.v ? page.say(page.v.text) : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: setup.openWith(page.players, "real") }
    }

    TableArea {
        id: area
        u: page.u
        anchors.top: bar.bottom; anchors.left: parent.left; anchors.right: parent.right; anchors.bottom: parent.bottom
        sides: page.players.map(p => p.side)
        strip: Math.round(140 * page.u)

        Item {
            id: board
            readonly property int cols: page.v ? page.v.cols : 4
            readonly property int rows: page.v ? page.v.rows : 4
            readonly property int cw: Math.floor(area.boardSize / cols)
            readonly property int ch: Math.floor(area.boardSize / rows)
            readonly property int gap: Math.max(8, Math.round(Math.min(cw, ch) * 0.07))
            x: area.bx + Math.floor((area.boardSize - cols * cw) / 2); y: area.by + Math.floor((area.boardSize - rows * ch) / 2)
            width: cols * cw; height: rows * ch

            Repeater {
                model: page.v ? page.v.cards : []
                Rectangle {
                    id: cardBox
                    readonly property bool last: page.v.last.indexOf(index) >= 0
                    readonly property bool shown: modelData.up || last
                    readonly property bool down: tap.pressed && tap.k === index
                    x: (index % board.cols) * board.cw + Math.floor(board.gap / 2)
                    y: Math.floor(index / board.cols) * board.ch + Math.floor(board.gap / 2)
                    width: board.cw - board.gap; height: board.ch - board.gap
                    radius: Math.round(Math.min(width, height) * 0.1); antialiasing: true
                    color: down ? Theme.pressed : last ? Theme.lastFill : modelData.taken >= 0 || shown ? Theme.paper : Theme.cardBack
                    border.color: modelData.taken >= 0 && !last ? Theme.grey2 : Theme.ink
                    border.width: modelData.up ? Math.max(6, Math.round(width * 0.04)) : Theme.outline
                    // The back: a paper frame inside the card's colour.
                    Rectangle {
                        visible: modelData.pic < 0 && !cardBox.down
                        anchors.fill: parent; anchors.margins: Math.round(Math.min(parent.width, parent.height) * 0.1)
                        radius: Math.round(Math.min(width, height) * 0.08); antialiasing: true
                        color: "transparent"; border.width: Theme.outline; border.color: Theme.paper
                    }
                    Picture {
                        visible: cardBox.shown
                        anchors.centerIn: parent
                        width: Math.round(Math.min(parent.width, parent.height) * 0.78); height: width
                        kind: Math.max(0, modelData.pic)
                    }
                    // A taken card: the sign of the player who took it.
                    Sign {
                        visible: modelData.taken >= 0 && !cardBox.last
                        anchors.centerIn: parent
                        width: Math.round(Math.min(parent.width, parent.height) * 0.3); height: width
                        kind: modelData.taken >= 0 ? Theme.seatSigns[page.players[modelData.taken].colour] : "dot"
                        colour: Theme.grey3
                    }
                }
            }
            MouseArea {
                id: tap
                anchors.fill: parent
                enabled: page.personTurns
                property int k: -1
                function at(m) {
                    const i = Math.floor(m.y / board.ch) * board.cols + Math.floor(m.x / board.cw)
                    return page.v && i >= 0 && i < page.v.cards.length && page.v.cards[i].can ? i : -1
                }
                onPressed: (m) => k = at(m)
                onReleased: (m) => { if (k >= 0 && at(m) === k) page.app.act({ flip: k }); k = -1 }
                onCanceled: k = -1
            }
        }

        // One band per player at the player's side.
        Repeater {
            model: page.players
            SeatBand {
                app: page.app
                readonly property bool mine: !!page.v && page.v.turn === index && !page.v.over
                place: area.slot(modelData.side, 0, 1, Math.round(8 * page.u), Math.round(124 * page.u))
                seat: modelData.colour
                name: Theme.seatName(modelData.colour) + (modelData.tablet ? " · tablet " + modelData.level : "")
                score: modelData.pairs === 1 ? "1 pair" : modelData.pairs + " pairs"
                current: mine
                line: mine ? page.say(page.v.prompt) : ""
                showUndo: !modelData.tablet
                canUndo: !!page.v && page.v.canUndo
                onUndo: page.app.act({ undo: true })
            }
        }
    }

    EndCard {
        app: page.app
        result: page.v && page.v.over ? "win" : ""
        facing: page.v && page.v.over ? area.facing(page.players[page.v.winners[0]].side) : 0
        winWord: page.winText()
        text: page.v && page.v.over ? page.v.rank.map((p, i) => (i + 1) + ". " + Theme.seatName(page.players[p].colour)
            + " " + page.players[p].pairs + (page.players[p].pairs === 1 ? " pair" : " pairs")).join("\n") : ""
        onAgain: page.app.newGame({ players: page.players.map(p => ({ side: p.side, colour: p.colour, tablet: p.tablet, level: p.level })),
            size: page.v.size })
    }

    TableSetup {
        id: setup
        app: page.app
        minPlayers: 2; maxPlayers: 4; perSide: 1; dice: false
        onOk: page.app.newGame({ players: setup.seats, size: size.value })
        onVisibleChanged: if (visible && page.v) size.value = page.v.size
        Choice {
            id: size; width: parent.width; u: page.u; title: "Cards"; value: 12
            options: [[8, "16: a small table"], [12, "24"], [18, "36: a large table"]]
        }
    }
}
