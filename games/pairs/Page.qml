import QtQuick
import "../../shell"

// Pairs. The tablet lies in the middle of the table with the cards face down on a wooden table; each player sits
// at a side. A tap turns a card. A pair goes to the player, who turns again; a miss stays face up for all to see
// until the next card is turned. A taken pair stays on the table, face up on the taker's colour with the taker's
// sign; the last pair taken lies on the last-move fill.
//
// The screen (docs/refresh.md): the card Repeater counts the cards and each card reads its own entry, so a new
// view redraws only the cards that changed. A card the finger presses turns black and stays black until the
// helper's answer is on screen, so its face draws from black, with no ghost. A press while a miss is on show
// blackens the two miss cards too. A card that changes by itself (the tablet turns it, undo) gets one black
// step (Clean.qml).
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property var players: v ? v.players : []
    readonly property bool personTurns: !!v && !v.over && players.length > v.turn && !players[v.turn].tablet && !app.thinking
    // The pictures, in the helper's order (games/pairs/art/animals/<nn>-<name>.svg).
    readonly property var names: ["cat", "rabbit", "owl", "fish", "snail", "turtle", "ladybird", "bee", "butterfly",
        "frog", "mouse", "elephant", "duck", "pig", "hedgehog", "whale", "crab", "sheep"]
    readonly property string set: "animals"
    // The cards face up now; two of them are a miss on show.
    readonly property var upCards: v ? v.cards.map((c, i) => c.up ? i : -1).filter(i => i >= 0) : []
    readonly property bool missOn: upCards.length === 2
    // The cards that wait black for the helper's answer to a tap.
    property var pend: []
    onVChanged: { pend = []; pendMax.stop() }
    Timer { id: pendMax; interval: 2000; onTriggered: page.pend = [] } // no answer (an error): show the cards again

    // The helper writes {0}, {1} … for the players; the screen puts in the colour (or with colour off the sign).
    function say(t) {
        return String(t || "").replace(/\{(\d)\}/g, (m, i) => players[i] ? Theme.seatName(players[i].colour) : "?")
    }
    function winText() {
        if (!v || !v.over) return ""
        if (v.winners.length === 1) return say("{" + v.winners[0] + "}") + " wins"
        return v.winners.map(w => say("{" + w + "}")).join(" and ") + " share the win"
    }
    // The picture file of picture k at a drawn size: art/<set>/<nn>-<name>-<size>[-grey].png.
    function art(k, size) {
        const name = k < 0 ? "back" : (k < 10 ? "0" : "") + k + "-" + names[k]
        return "art/" + set + "/" + name + "-" + size + (Theme.on ? "" : "-grey") + ".png"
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

        // The table under the cards.
        Rectangle {
            x: board.x; y: board.y; width: board.width; height: board.height
            radius: board.gap * 2; antialiasing: true
            color: Theme.tableBoard
            border.width: Theme.on ? 0 : Theme.line; border.color: Theme.grey2
        }

        Item {
            id: board
            readonly property int cols: page.v ? page.v.cols : 4
            readonly property int rows: page.v ? page.v.rows : 4
            readonly property int cw: Math.floor(area.boardSize / cols)
            readonly property int ch: Math.floor(area.boardSize / rows)
            readonly property int gap: Math.max(12, Math.round(Math.min(cw, ch) * 0.08))
            readonly property int cardW: cw - gap
            readonly property int cardH: ch - gap
            // The pictures are drawn at these sizes (tools/make-pictures.sh): the largest that fits shows, unscaled.
            readonly property int picSize: {
                const room = Math.min(cardW, cardH) * 0.84
                for (const s of [280, 232, 184, 152]) if (s <= room) return s
                return 152
            }
            x: area.bx + Math.floor((area.boardSize - cols * cw) / 2); y: area.by + Math.floor((area.boardSize - rows * ch) / 2)
            width: cols * cw; height: rows * ch

            Repeater {
                // A count, not the list: the cards stay when a view comes, and only a changed card draws again.
                model: page.v ? page.v.cards.length : 0
                Rectangle {
                    id: cardBox
                    readonly property var card: page.v && index < page.v.cards.length ? page.v.cards[index] : ({ pic: -1, taken: -1, up: false, can: false })
                    readonly property bool last: !!page.v && page.v.last.indexOf(index) >= 0
                    readonly property bool taken: card.taken >= 0
                    readonly property bool miss: card.up && page.missOn // white with the thick frame, as a card in play
                    readonly property bool faceUp: card.pic >= 0
                    readonly property bool black: (tap.pressed && tap.k >= 0 && (tap.k === index || miss)) || page.pend.indexOf(index) >= 0
                    x: (index % board.cols) * board.cw + Math.floor(board.gap / 2)
                    y: Math.floor(index / board.cols) * board.ch + Math.floor(board.gap / 2)
                    width: board.cardW; height: board.cardH
                    radius: Math.round(Math.min(width, height) * 0.09); antialiasing: true
                    color: !faceUp ? Theme.cardBack
                        : card.up ? Theme.paper
                        : last ? Theme.lastFill
                        : taken ? Theme.seatFill(page.players[card.taken].colour)
                        : Theme.paper
                    border.color: taken && !last ? (Theme.on ? Theme.ink : Theme.grey2) : Theme.ink
                    border.width: card.up || last ? Math.max(6, Math.round(Math.min(width, height) * 0.035)) : Theme.outline
                    // The back: a paper frame inside the card's colour, the emblem in the middle.
                    Rectangle {
                        visible: !cardBox.faceUp
                        anchors.fill: parent; anchors.margins: Math.round(Math.min(parent.width, parent.height) * 0.08)
                        radius: Math.round(Math.min(width, height) * 0.08); antialiasing: true
                        color: "transparent"; border.width: Theme.outline; border.color: Theme.paper
                    }
                    Image {
                        readonly property int s: board.picSize
                        x: Math.floor((cardBox.width - s) / 2); y: Math.floor((cardBox.height - s) / 2)
                        width: s; height: s
                        smooth: false; mipmap: false; asynchronous: false
                        source: page.art(cardBox.card.pic, s)
                    }
                    // A taken pair: the sign of the player who took it, in the corner.
                    Rectangle {
                        visible: cardBox.taken
                        readonly property int d: Math.round(Math.min(cardBox.width, cardBox.height) * 0.22)
                        x: cardBox.width - width - Math.round(d / 4); y: Math.round(d / 4)
                        width: d; height: d; radius: d / 2; antialiasing: true
                        color: Theme.seatColour(cardBox.taken ? page.players[cardBox.card.taken].colour : 0)
                        border.width: Theme.line; border.color: Theme.ink
                        Sign {
                            anchors.centerIn: parent
                            width: Math.round(parent.width * 0.6); height: width
                            kind: cardBox.taken ? Theme.seatSigns[page.players[cardBox.card.taken].colour] : "dot"
                            colour: Theme.seatSignInk(cardBox.taken ? page.players[cardBox.card.taken].colour : 0)
                        }
                    }
                    Clean { look: String(cardBox.card.pic); black: cardBox.black }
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
                onReleased: (m) => {
                    if (k >= 0 && at(m) === k) {
                        page.pend = [k].concat(page.missOn ? page.upCards : [])
                        pendMax.restart()
                        page.app.act({ flip: k })
                    }
                    k = -1
                }
                onCanceled: k = -1
            }
        }

        // One band per player at the player's side.
        Repeater {
            model: page.players.length
            SeatBand {
                readonly property var p: page.players[index]
                app: page.app
                readonly property bool mine: !!page.v && page.v.turn === index && !page.v.over
                place: area.slot(p.side, 0, 1, Math.round(8 * page.u), Math.round(124 * page.u))
                seat: p.colour
                name: Theme.seatName(p.colour) + (p.tablet ? " · tablet, " + Levels.seat(p.level, 3) : "")
                score: p.pairs === 1 ? "1 pair" : p.pairs + " pairs"
                current: mine
                line: mine ? page.say(page.v.prompt) : ""
                showUndo: !p.tablet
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
