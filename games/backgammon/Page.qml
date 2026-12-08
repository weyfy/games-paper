import QtQuick
import "../../shell"

// Backgammon. The tablet lies between the two players; the board turns so that the first player's home board
// is at their right hand. Each player's band and dice lie at their side. After the roll the checkers that may
// move carry a ring; a tap on one shows where it may go (rings on the points, a frame on the tray); a tap
// there moves it. One tap moves one checker by one die. Marks at the edge show the last turn: a filled mark
// where a checker arrived, an open one where it left.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property var players: v ? v.players : []
    readonly property var cur: v && players.length > v.turn ? players[v.turn] : null
    readonly property bool personMoves: !!v && !v.over && v.moves.length > 0 && !app.thinking
    property int sel: -1 // the chosen point: 1..24, 25 the bar
    onVChanged: sel = -1

    function say(t) {
        return String(t || "").replace(/\{(\d)\}/g, (m, i) => players[i] ? Theme.seatName(players[i].colour) : "?")
    }
    function froms() { return v ? v.moves.map(m => m[0]) : [] }
    function targets() { return v && sel >= 0 ? v.moves.filter(m => m[0] === sel).map(m => m[1]) : [] }
    // In landscape a player's band and dice lie side by side in one low strip: the board grows into the
    // free width (O6). Upright the dice lie between the band and the board.
    readonly property bool land: app.landscape
    function bandPlace(side) {
        return land ? area.span(side, 0, 1, 5, Math.round(8 * u), Math.round(150 * u)) : area.slot(side, 0, 1, Math.round(8 * u), Math.round(124 * u))
    }
    function dicePlace(side) {
        return land ? area.span(side, 2, 4, 5, Math.round(8 * u), Math.round(150 * u)) : area.slot(side, 0, 1, Math.round(140 * u), Math.round(150 * u))
    }
    function scoreOf(p) { return p.pips + " pips" + (p.off > 0 ? " · " + p.off + " off" : "") }

    Bar {
        id: bar
        app: page.app; title: "Backgammon"; width: parent.width
        status: page.v ? page.say(page.v.text) : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: setup.openWith(page.players, page.v ? page.v.dice : "real") }
    }

    TableArea {
        id: area
        u: page.u
        anchors.top: bar.bottom; anchors.left: parent.left; anchors.right: parent.right; anchors.bottom: parent.bottom
        sides: page.players.map(p => p.side)
        strip: Math.round((page.land ? 166 : 300) * page.u)

        Rectangle {
            id: board
            // Seen from player 0: points 12..7, the bar, points 6..1, the tray at the bottom; 13..18, the bar,
            // 19..24, the tray at the top. All sizes are whole pixels.
            // The board is wider than tall where there is room: its long side runs along the players' sides.
            readonly property bool turned: rotation === 90 || rotation === 270
            readonly property int roomX: area.width - area.th("left") - area.th("right")
            readonly property int roomY: area.height - area.th("near") - area.th("far")
            readonly property int bh: Math.max(0, Math.min(roomX, roomY))
            readonly property int bw: Math.min(turned ? roomY : roomX, Math.round(bh * 1.45))
            readonly property int c: Math.floor((width - 2 * side) / 14.2)
            readonly property int side: Math.round(10 * page.u)
            readonly property int edge: Math.round(c * 0.42)   // the margin for the last-move marks
            readonly property int mid: Math.round(c * 0.6)
            readonly property int h: Math.floor((height - 2 * edge - mid) / 2)
            readonly property int trayX: side + 13 * c + Math.round(c * 0.2)
            readonly property int d: c - 4                        // a checker
            x: Math.round(area.th("left") + (roomX - width) / 2)
            y: Math.round(area.th("far") + (roomY - height) / 2)
            width: bw; height: bh
            rotation: page.players.length ? area.facing(page.players[0].side) : 0
            radius: Math.round(16 * page.u); antialiasing: true
            color: Theme.tableBoard; border.width: Theme.outline; border.color: Theme.ink

            // Column 0..11 of board point b, and its row (true: the bottom row).
            function col(b) { return b <= 12 ? 12 - b : b - 13 }
            function low(b) { return b <= 12 }
            function colX(k) { return side + (k < 6 ? k : k + 1) * c }
            // The place of the k-th checker (0 at the edge) on point b holding n.
            function step(n) { return n <= 1 ? c : Math.min(c, Math.floor((h - d) / (n - 1))) }
            function px(b) { return colX(col(b)) + 2 }
            function py(b, k, n) {
                const s = step(Math.max(n, k + 1))
                return low(b) ? height - edge - d - k * s : edge + k * s
            }
            // The bar: player 0's checkers below the middle, player 1's above.
            function barX() { return side + 6 * c + 2 }
            function barY(p, k, n) {
                const s = Math.min(c, Math.floor((h - d) / Math.max(1, n - 1)))
                return p === 0 ? Math.round(height / 2 + mid / 2) + k * s : Math.round(height / 2 - mid / 2) - d - k * s
            }
            // A spot from a touch: 1..24, 25 the bar, 0 the tray; -1 elsewhere.
            function spotAt(x, y) {
                const low = y > height / 2
                if (x >= trayX) return 0
                const k = Math.floor((x - side) / c)
                if (k < 0 || k > 12) return -1
                if (k === 6) return 25
                const cc = k < 6 ? k : k - 1
                return low ? 12 - cc : 13 + cc
            }

            // The 24 points, the bar and the tray: painted once.
            Canvas {
                id: points
                anchors.fill: parent
                readonly property color fillA: Theme.paper
                readonly property color fillB: Theme.grey1
                readonly property string look: fillA + " " + fillB + " " + width + "x" + height
                onLookChanged: requestPaint()
                onPaint: {
                    const g = getContext("2d"), c = board.c, h = board.h
                    g.reset()
                    g.lineWidth = Theme.line; g.strokeStyle = Theme.ink; g.lineJoin = "round"
                    for (let b = 1; b <= 24; b++) {
                        const x = board.colX(board.col(b)), low = board.low(b)
                        const y0 = low ? board.height - board.edge : board.edge
                        const y1 = low ? y0 - h : y0 + h
                        g.beginPath(); g.moveTo(x + 1, y0); g.lineTo(x + c / 2, y1); g.lineTo(x + c - 1, y0); g.closePath()
                        g.fillStyle = (board.col(b) % 2 === 0) !== low ? fillA : fillB
                        g.fill(); g.stroke()
                    }
                    // The bar and the edges of the playing field.
                    g.fillStyle = Theme.grey1
                    g.beginPath(); g.rect(board.side + 6 * c, board.edge, c, board.height - 2 * board.edge); g.fill(); g.stroke()
                    g.beginPath(); g.rect(board.side, board.edge, 13 * c, board.height - 2 * board.edge); g.stroke()
                }
            }
            // The tray: each player's borne-off checkers, player 0's below.
            Repeater {
                model: 2
                Rectangle {
                    readonly property int p: index
                    readonly property bool last: !!page.v && page.v.lastBy === p && page.v.last.some(s => s[1] === 0)
                    readonly property bool target: p === (page.v ? page.v.turn : -1) && page.targets().indexOf(0) >= 0
                    x: board.trayX; width: board.width - board.side - x
                    y: p === 0 ? Math.round(board.height / 2 + board.mid / 2) : board.edge
                    height: board.h
                    radius: Math.round(8 * page.u); antialiasing: true
                    color: tap.down === 0 && target ? Theme.pressed : last ? Theme.lastFill : Theme.paper
                    border.width: target ? Math.max(7, Math.round(board.c * 0.08)) : Theme.line
                    border.color: target ? (page.app.calm ? Theme.target : Theme.pressed) : Theme.ink
                    Repeater {
                        model: page.players.length > parent.p ? page.players[parent.p].off : 0
                        Rectangle {
                            readonly property int sh: Math.max(6, Math.floor((board.h - 16) / 15) - 3)
                            x: 6; width: parent.width - 12; height: sh
                            y: parent.p === 0 ? parent.height - 8 - (index + 1) * (sh + 3) : 8 + index * (sh + 3)
                            radius: Math.round(sh / 3); antialiasing: true
                            color: Theme.seatColour(page.players[parent.p].colour)
                            border.width: Theme.line; border.color: Theme.ink
                        }
                    }
                }
            }
            // The marks of the last turn at the base of each point: filled where a checker arrived.
            Repeater {
                id: rep1; readonly property var items: page.v ? page.v.last : []
                model: items.length
                Item {
                    readonly property var modelData: rep1.items[index]
                    readonly property int from: modelData[0]
                    readonly property int to: modelData[1]
                    Repeater {
                        model: [parent.from, parent.to]
                        Rectangle {
                            readonly property bool arrive: index === 1
                            readonly property bool alsoArrive: page.v.last.some(s => s[1] === modelData)
                            visible: modelData >= 1 && modelData <= 24 && (arrive || !alsoArrive)
                            x: board.colX(board.col(Math.max(1, Math.min(24, modelData)))) + Math.round(board.c * 0.15)
                            width: board.c - 2 * Math.round(board.c * 0.15)
                            height: Math.round(board.edge * 0.6)
                            y: board.low(modelData) ? board.height - board.edge + Math.round(board.edge * 0.15)
                                : Math.round(board.edge * 0.25)
                            radius: Math.round(height / 2); antialiasing: true
                            color: arrive ? Theme.lastFill : Theme.paper
                            border.width: arrive ? Theme.outline : Theme.line; border.color: Theme.ink
                        }
                    }
                }
            }
            // The chosen point: a frame round it.
            Rectangle {
                visible: page.sel >= 1 && page.sel <= 24
                readonly property int b: Math.max(1, Math.min(24, page.sel))
                x: board.colX(board.col(b)) - 2; width: board.c + 4
                y: board.low(b) ? board.height - board.edge - board.h - 4 : board.edge - 4
                height: board.h + 8
                radius: Math.round(10 * page.u); antialiasing: true
                color: "transparent"; border.width: Math.max(6, Math.round(board.c * 0.06)); border.color: Theme.select
            }
            // The chosen bar: a frame round the mover's half of it.
            Rectangle {
                visible: page.sel === 25 && !!page.v
                x: board.side + 6 * board.c - 2; width: board.c + 4
                y: page.v && page.v.turn === 1 ? board.edge - 4 : Math.round(board.height / 2 + board.mid / 2) - 4
                height: board.h + 8
                radius: Math.round(10 * page.u); antialiasing: true
                color: "transparent"; border.width: Math.max(6, Math.round(board.c * 0.06)); border.color: Theme.select
            }

            // The checkers on the points.
            Repeater {
                id: rep2; readonly property var items: page.v ? page.v.points : []
                model: items.length
                Item {
                    readonly property var modelData: rep2.items[index]
                    readonly property int b: index + 1
                    readonly property int n: modelData.n
                    readonly property bool own: page.v.turn === modelData.who
                    readonly property bool can: page.personMoves && own && page.froms().indexOf(b) >= 0
                    Repeater {
                        model: parent.n
                        Piece {
                            readonly property bool outer: index === parent.n - 1
                            x: board.px(parent.b); y: board.py(parent.b, index, parent.n)
                            size: board.d; seat: page.players[parent.who] ? page.players[parent.who].colour : 0
                            marked: outer && parent.can
                            pressed: outer && parent.can && tap.down === parent.b
                            calm: page.app.calm
                        }
                    }
                    readonly property int who: modelData.who
                    // More than five: the number on the outer checker, turned to the player at that end.
                    Rectangle {
                        visible: parent.n > 5
                        readonly property int k: Math.max(0, parent.n - 1)
                        width: Math.round(board.d * 0.56); height: width; radius: width / 2; antialiasing: true
                        x: board.px(parent.b) + Math.round((board.d - width) / 2)
                        y: board.py(parent.b, k, parent.n) + Math.round((board.d - height) / 2)
                        rotation: board.low(parent.b) ? 0 : 180
                        color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
                        Label {
                            anchors.centerIn: parent; font.bold: true
                            font.pixelSize: Math.round(Theme.body * page.u); text: parent.parent.n
                        }
                    }
                }
            }
            // The checkers on the bar.
            Repeater {
                model: page.players.length
                Item {
                    readonly property int p: index
                    readonly property int n: page.players[p].bar
                    readonly property bool can: page.personMoves && page.v.turn === p && page.froms().indexOf(25) >= 0
                    Repeater {
                        model: parent.n
                        Piece {
                            x: board.barX(); y: board.barY(parent.p, index, parent.n)
                            size: board.d; seat: page.players[parent.p].colour
                            marked: index === parent.n - 1 && parent.can
                            pressed: index === parent.n - 1 && parent.can && tap.down === 25
                            calm: page.app.calm
                        }
                    }
                }
            }
            // Where the chosen checker may go: a ring at its place on the point.
            Repeater {
                id: rep3; readonly property var items: page.targets().filter(t => t >= 1 && t <= 24)
                model: items.length
                Rectangle {
                    readonly property var modelData: rep3.items[index]
                    readonly property var pt: page.v.points[modelData - 1]
                    readonly property int k: pt.who === page.v.turn ? pt.n : 0
                    x: board.px(modelData); y: board.py(modelData, Math.min(k, 5), Math.max(pt.n, k + 1))
                    width: board.d; height: width; radius: width / 2; antialiasing: true
                    color: tap.down === modelData ? Theme.pressed : "transparent"
                    border.width: Math.max(7, Math.round(board.d * 0.1))
                    border.color: page.app.calm ? Theme.target : Theme.pressed
                }
            }
            MouseArea {
                id: tap
                anchors.fill: parent
                enabled: page.personMoves
                property int down: -1
                // The spot a touch may act on: a movable checker, or a place the chosen one may go.
                function useful(s) { return s >= 0 && (page.froms().indexOf(s) >= 0 || page.targets().indexOf(s) >= 0) }
                onPressed: (m) => { const s = board.spotAt(m.x, m.y); down = useful(s) ? s : -1 }
                onReleased: (m) => {
                    const s = board.spotAt(m.x, m.y)
                    const was = down
                    down = -1
                    if (s !== was || s < 0) return
                    if (page.sel >= 0 && page.targets().indexOf(s) >= 0) {
                        const from = page.sel
                        page.sel = -1
                        page.app.act({ move: [from, s] })
                    } else if (page.froms().indexOf(s) >= 0) {
                        page.sel = page.sel === s ? -1 : s
                    } else page.sel = -1
                }
                onCanceled: down = -1
            }
        }

        // Each player's band and, on the turn, the dice.
        Repeater {
            id: rep4; readonly property var items: page.players
            model: items.length
            SeatBand {
                readonly property var modelData: rep4.items[index]
                app: page.app
                readonly property bool mine: !!page.v && page.v.turn === index && !page.v.over
                place: page.bandPlace(modelData.side)
                seat: modelData.colour
                name: Theme.seatName(modelData.colour) + (modelData.tablet ? " · tablet, " + Levels.seat(modelData.level, 3) : "")
                score: page.scoreOf(modelData)
                current: mine
                line: mine ? page.say(page.v.prompt) : ""
                showUndo: !modelData.tablet || page.v.dice === "real"
                canUndo: !!page.v && page.v.canUndo
                onUndo: page.app.act({ undo: true })
            }
        }
        DicePad {
            id: pad
            app: page.app
            visible: !!page.v && page.v.roll && !page.app.busy
            onVisibleChanged: clear()
            place: page.cur ? page.dicePlace(page.cur.side) : null
            count: 2
            roll: !!page.v && page.v.dice === "tablet"
            onEntered: (d) => page.app.act({ dice: d })
            onRolled: page.app.act({ roll: true })
        }
        // The dice of the turn while the checkers move; played ones are pale.
        Rectangle {
            visible: !!page.v && page.v.faces.length > 0 && !pad.visible
            readonly property var place: page.cur ? page.dicePlace(page.cur.side) : null
            x: place ? place.x : 0; y: place ? place.y : 0
            width: place ? place.w : 0; height: place ? place.h : 0
            rotation: place ? place.r : 0
            radius: Math.round(16 * page.u); antialiasing: true
            color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
            Row {
                anchors.centerIn: parent
                spacing: Math.round(20 * page.u)
                Repeater {
                    id: rep5; readonly property var items: page.v ? page.v.faces : []
                    model: items.length
                    DieFace {
                        readonly property var modelData: rep5.items[index]
                        size: Math.round(110 * page.u); value: modelData
                        opacity: page.v.used[index] ? 0.3 : 1
                    }
                }
            }
        }
    }

    EndCard {
        app: page.app
        result: page.v && page.v.over ? "win" : ""
        facing: page.v && page.v.over ? area.facing(page.players[page.v.won].side) : 0
        winWord: page.v && page.v.over ? page.say("{" + page.v.won + "}") + " wins" : ""
        text: page.v && page.v.over ? ["", "A single game.", "A gammon: the other player bore off no checker.",
            "A backgammon: the other player still had a checker on the bar or in the winner's home board."][page.v.result] : ""
        onAgain: page.app.newGame({ players: page.players.map(p => ({ side: p.side, colour: p.colour, tablet: p.tablet, level: p.level })),
            dice: page.v.dice, begins: page.v.begins })
    }

    TableSetup {
        id: setup
        app: page.app
        minPlayers: 2; maxPlayers: 2; perSide: 1
        onOk: {
            const b = setup.seats.some(p => p.colour === begins.value) ? begins.value : -1
            page.app.newGame({ players: setup.seats, dice: setup.diceValue, begins: b })
        }
        onVisibleChanged: if (visible && page.v) begins.value = page.v.begins
        Choice {
            id: begins; width: parent.width; u: page.u; title: "Who begins"; value: -1
            options: [[-1, "Chance"]].concat(setup.seats.map(p => [p.colour, Theme.seatName(p.colour)]))
        }
    }
}
