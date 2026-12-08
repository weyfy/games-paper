import QtQuick
import "../../shell"

// Ludo. The tablet lies in the middle of the table; each player sits at the side of their yard. The board is
// square; each player's band and dice entry lie at that player's side, turned to face the player.
// After the die, the pieces that may move carry a ring; a tap on one (or on its target) moves it.
// While the finger is down, the touched piece turns black and a black ring shows where it will go.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property var players: v ? v.players : []
    readonly property var cur: v && players.length > v.turn ? players[v.turn] : null
    readonly property bool personRolls: !!v && !v.over && v.roll && !!cur && (!cur.tablet || v.dice === "real")
    readonly property bool personMoves: !!v && !v.over && v.die > 0 && !!cur && !cur.tablet && !app.thinking

    // The helper writes {0}, {1} … for the players; the screen puts in the colour (or with colour off the sign).
    function say(t) {
        return String(t || "").replace(/\{(\d)\}/g, (m, i) => players[i] ? Theme.seatName(players[i].colour) : "?")
    }
    function playerAt(side) {
        for (let i = 0; i < players.length; i++) if (players[i].side === side) return i
        return -1
    }

    Bar {
        id: bar
        app: page.app; title: "Ludo"; width: parent.width
        status: page.v ? page.say(page.v.text) : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: setup.openWith(page.players, page.v ? page.v.dice : "real") }
    }

    TableArea {
        id: area
        u: page.u
        anchors.top: bar.bottom; anchors.left: parent.left; anchors.right: parent.right; anchors.bottom: parent.bottom
        sides: page.players.map(p => p.side)
        strip: Math.round(300 * page.u)

        Rectangle {
            id: board
            // Whole-pixel fields: the board is 11 whole cells wide.
            readonly property int cell: Math.floor(area.boardSize / 11)
            x: area.bx + Math.floor((area.boardSize - width) / 2); y: area.by + Math.floor((area.boardSize - height) / 2)
            width: cell * 11; height: width
            color: Theme.tableBoard
            border.width: Theme.outline; border.color: Theme.ink
            radius: Math.round(12 * page.u); antialiasing: true
            function cx(c) { return (c % 11 + 0.5) * cell }
            function cy(c) { return (Math.floor(c / 11) + 0.5) * cell }

            // The four yards: a frame in the corner of each side, in that player's light colour.
            Repeater {
                id: rep1; readonly property var items: page.v ? page.v.yards : []
                model: items.length
                Rectangle {
                    readonly property var modelData: rep1.items[index]
                    readonly property int who: page.playerAt(["near", "left", "far", "right"][index])
                    readonly property var cs: modelData
                    x: Math.round(Math.min(board.cx(cs[0]), board.cx(cs[3])) - board.cell * 0.46)
                    y: Math.round(Math.min(board.cy(cs[0]), board.cy(cs[3])) - board.cell * 0.46)
                    width: Math.round(board.cell * 1.92); height: width
                    radius: Math.round(board.cell * 0.3); antialiasing: true
                    color: who >= 0 ? Theme.seatFill(page.players[who].colour) : Theme.paper
                    border.width: Theme.outline; border.color: who >= 0 ? Theme.ink : Theme.grey2
                }
            }
            // The last move: a square under the field it came from and the field it went to.
            Repeater {
                id: rep2; readonly property var items: page.v && page.v.last.length === 3 ? [page.v.last[1], page.v.last[2]] : []
                model: items.length
                Rectangle {
                    readonly property var modelData: rep2.items[index]
                    x: Math.round(board.cx(modelData) - width / 2); y: Math.round(board.cy(modelData) - height / 2)
                    width: Math.round(board.cell * 0.98); height: width
                    color: index === 1 ? Theme.lastFill : "transparent"
                    border.width: Math.max(4, Math.round(board.cell * 0.05)); border.color: Theme.ink
                }
            }
            // The fields: the ring, each start field in its player's colour, the home rows.
            Repeater {
                id: rep3; readonly property var items: page.v ? page.v.ring : []
                model: items.length
                Rectangle {
                    readonly property var modelData: rep3.items[index]
                    readonly property int who: index % 10 === 0 ? page.playerAt(["near", "left", "far", "right"][index / 10]) : -1
                    x: Math.round(board.cx(modelData) - width / 2); y: Math.round(board.cy(modelData) - height / 2)
                    width: Math.round(board.cell * 0.82); height: width; radius: width / 2; antialiasing: true
                    color: who >= 0 ? Theme.seatFill(page.players[who].colour) : Theme.paper
                    border.width: who >= 0 ? Math.max(6, Math.round(board.cell * 0.08)) : Math.max(3, Math.round(board.cell * 0.04))
                    border.color: Theme.ink
                    // With colour off, the owner's sign names the field.
                    Sign {
                        visible: parent.who >= 0 && !Theme.on
                        anchors.centerIn: parent; width: Math.round(parent.width * 0.42); height: width
                        kind: parent.who >= 0 ? Theme.seatSigns[page.players[parent.who].colour] : "dot"
                    }
                }
            }
            Repeater {
                id: rep4; readonly property var items: page.v ? [].concat(page.v.homes[0], page.v.homes[1], page.v.homes[2], page.v.homes[3]) : []
                model: items.length
                Rectangle {
                    readonly property var modelData: rep4.items[index]
                    readonly property int who: page.playerAt(["near", "left", "far", "right"][Math.floor(index / 4)])
                    x: Math.round(board.cx(modelData) - width / 2); y: Math.round(board.cy(modelData) - height / 2)
                    width: Math.round(board.cell * 0.82); height: width; radius: Math.round(width * 0.18); antialiasing: true
                    color: who >= 0 ? Theme.seatFill(page.players[who].colour) : Theme.paper
                    border.width: Math.max(3, Math.round(board.cell * 0.04)); border.color: Theme.ink
                    // With colour off, the owner's sign names the field.
                    Sign {
                        visible: parent.who >= 0 && !Theme.on
                        anchors.centerIn: parent; width: Math.round(parent.width * 0.42); height: width
                        kind: parent.who >= 0 ? Theme.seatSigns[page.players[parent.who].colour] : "dot"
                    }
                }
            }
            Repeater { // the empty yard places
                id: rep5; readonly property var items: page.v ? [].concat(page.v.yards[0], page.v.yards[1], page.v.yards[2], page.v.yards[3]) : []
                model: items.length
                Rectangle {
                    readonly property var modelData: rep5.items[index]
                    x: Math.round(board.cx(modelData) - width / 2); y: Math.round(board.cy(modelData) - height / 2)
                    width: Math.round(board.cell * 0.82); height: width; radius: width / 2; antialiasing: true
                    color: Theme.paper; border.width: Math.max(3, Math.round(board.cell * 0.04)); border.color: Theme.ink
                }
            }
            // The middle: the goal.
            Rectangle {
                x: Math.round(board.cell * 5.1); y: x; width: Math.round(board.cell * 0.8); height: width
                color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
                Sign { anchors.centerIn: parent; width: Math.round(parent.width * 0.6); height: width; kind: "cross" }
            }
            // The target of the piece under the finger.
            Rectangle {
                readonly property var pc: board.pressedK >= 0 ? page.cur.pieces[board.pressedK] : null
                visible: !!pc && pc.to >= 0
                x: pc ? Math.round(board.cx(pc.to) - width / 2) : 0; y: pc ? Math.round(board.cy(pc.to) - height / 2) : 0
                width: Math.round(board.cell * 0.96); height: width; radius: width / 2; antialiasing: true
                color: "transparent"; border.width: Math.max(7, Math.round(board.cell * 0.1)); border.color: Theme.pressed
                z: 3
            }
            // The pieces.
            Repeater {
                id: rep6; readonly property var items: page.players
                model: items.length
                Repeater {
                    readonly property var modelData: rep6.items[index]
                    readonly property int who: index
                    id: rep7; readonly property var items: modelData.pieces
                    model: items.length
                    Piece {
                        readonly property var modelData: rep7.items[index]
                        z: 2
                        x: Math.round(board.cx(modelData.cell) - width / 2); y: Math.round(board.cy(modelData.cell) - height / 2)
                        size: board.cell; seat: page.players[who].colour
                        marked: modelData.can && page.personMoves
                        pressed: tap.pressed && who === page.v.turn && board.pressedK === index
                        calm: page.app.calm
                    }
                }
            }
            // A tap on a marked piece, or on the field it would go to.
            readonly property int pressedK: tap.pressed ? pieceAt(tap.downCell) : -1
            // The piece of the player to move at this cell, or the one piece that would go there; else -1.
            function pieceAt(cell) {
                if (!page.personMoves) return -1
                const ps = page.cur.pieces
                for (let k = 0; k < ps.length; k++) if (ps[k].can && ps[k].cell === cell) return k
                let hit = -1, n = 0
                for (let k = 0; k < ps.length; k++) if (ps[k].can && ps[k].to === cell) { hit = k; n++ }
                return n === 1 ? hit : -1
            }
            MouseArea {
                id: tap
                anchors.fill: parent
                enabled: page.personMoves
                property int downCell: -1
                function cellAt(m) { return Math.floor(m.y / board.cell) * 11 + Math.floor(m.x / board.cell) }
                onPressed: (m) => downCell = cellAt(m)
                onReleased: (m) => {
                    const k = board.pieceAt(cellAt(m))
                    if (k >= 0 && cellAt(m) === downCell) page.app.act({ move: k })
                }
            }
        }

        // One band per player at the player's side.
        Repeater {
            id: rep8; readonly property var items: page.players
            model: items.length
            SeatBand {
                readonly property var modelData: rep8.items[index]
                app: page.app
                readonly property bool mine: !!page.v && page.v.turn === index && !page.v.over
                place: area.slot(modelData.side, 0, 1, Math.round(8 * page.u), Math.round(114 * page.u))
                seat: modelData.colour
                name: Theme.seatName(modelData.colour) + (modelData.tablet ? " · tablet, " + Levels.seat(modelData.level, 3) : "")
                score: modelData.home + " home"
                current: mine
                line: mine ? page.say(page.v.prompt) : ""
                showUndo: !modelData.tablet
                canUndo: !!page.v && page.v.canUndo
                onUndo: page.app.act({ undo: true })
            }
        }
        DicePad {
            id: pad
            app: page.app
            visible: page.personRolls && !page.app.busy
            place: page.cur ? area.slot(page.cur.side, 0, 1, Math.round(130 * page.u), Math.round(162 * page.u)) : null
            roll: !!page.v && page.v.dice === "tablet"
            onEntered: (d) => page.app.act({ roll: d[0] })
            onRolled: page.app.act({ roll: 0 })
        }
        // The die in play, where the pad was, turned to the player who moves.
        Item {
            readonly property var place: page.cur ? area.slot(page.cur.side, 0, 1, Math.round(130 * page.u), Math.round(162 * page.u)) : null
            visible: !!page.v && page.v.die > 0 && !page.v.over && !!place
            x: place ? place.x : 0; y: place ? place.y : 0
            width: place ? place.w : 0; height: place ? place.h : 0
            rotation: place ? place.r : 0
            DieFace {
                anchors.centerIn: parent
                size: Math.round(130 * page.u); value: page.v ? page.v.die : 0; chosen: true
            }
        }
    }

    EndCard {
        app: page.app
        result: page.v && page.v.over ? "win" : ""
        facing: page.v && page.v.over ? area.facing(page.players[page.v.won].side) : 0
        winWord: page.v && page.v.over ? page.say("{" + page.v.won + "}") + " wins" : ""
        text: page.v && page.v.over ? page.v.rank.map((p, i) => (i + 1) + ". " + Theme.seatName(page.players[p].colour)
            + " (" + page.players[p].home + " home)").join("\n") : ""
        onAgain: page.app.newGame({ players: page.players.map(p => ({ side: p.side, colour: p.colour, tablet: p.tablet, level: p.level })),
            dice: page.v.dice, capture: page.v.capture, noJump: page.v.noJump })
    }

    TableSetup {
        id: setup
        app: page.app
        minPlayers: 2; maxPlayers: 4; perSide: 1
        onOk: page.app.newGame({ players: setup.seats, dice: setup.diceValue, capture: capture.value, noJump: noJump.value })
        onVisibleChanged: if (visible && page.v) { capture.value = page.v.capture; noJump.value = page.v.noJump }
        Choice { id: capture; width: parent.width; u: page.u; title: "A capture is"; value: false; options: [[false, "Free"], [true, "Compulsory"]] }
        Choice { id: noJump; width: parent.width; u: page.u; title: "In the home row, a piece may jump over own pieces"; value: false; options: [[false, "Yes"], [true, "No"]] }
    }
}
