import QtQuick
import "../../shell"

// Snakes and ladders. The tablet lies in the middle of the table; the players sit round it, two at a side at
// most. The board of 100 squares is drawn anew for each game from the helper's links: a ladder carries a piece
// up, a snake carries it down. A player rolls the real die and taps the number; the piece moves by itself.
// The square it came from carries a frame, the square it ended on the last-move fill.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property var players: v ? v.players : []
    readonly property var cur: v && players.length > v.turn ? players[v.turn] : null

    // The helper writes {0}, {1} … for the players; the screen puts in the colour (or with colour off the sign).
    function say(t) {
        return String(t || "").replace(/\{(\d)\}/g, (m, i) => players[i] ? Theme.seatName(players[i].colour) : "?")
    }
    function slotOf(i) {
        const side = players[i].side
        let k = 0, n = 0
        for (let j = 0; j < players.length; j++) if (players[j].side === side) { if (j < i) k++; n++ }
        return area.slot(side, k, n, Math.round(8 * u), Math.round(114 * u))
    }
    // The players on square n, in seat order, and the place of player p among them.
    function onSquare(n) { return players.filter(p => p.at === n).length }
    function placeOn(p) {
        let k = 0
        for (let j = 0; j < p; j++) if (players[j].at === players[p].at) k++
        return k
    }

    Bar {
        id: bar
        app: page.app; title: "Snakes and ladders"; width: parent.width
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
            // A rounded frame; the square cells sit inside its margin, so no corner pokes out.
            readonly property int margin: Math.round(18 * page.u)
            readonly property int cell: Math.floor((area.boardSize - 2 * margin) / 10)
            x: area.bx + Math.floor((area.boardSize - width) / 2); y: area.by + Math.floor((area.boardSize - height) / 2)
            width: cell * 10 + 2 * margin; height: width
            color: Theme.paper
            border.width: Theme.outline; border.color: Theme.ink
            radius: Math.round(16 * page.u); antialiasing: true
            // Square n (1 to 100): row 0 at the bottom, the rows run left to right and back.
            function col(n) { const r = Math.floor((n - 1) / 10), c = (n - 1) % 10; return r % 2 === 0 ? c : 9 - c }
            function row(n) { return 9 - Math.floor((n - 1) / 10) }
            function cx(n) { return margin + (col(n) + 0.5) * cell }
            function cy(n) { return margin + (row(n) + 0.5) * cell }

            Repeater {
                model: 100
                Rectangle {
                    readonly property int n: index + 1
                    x: board.margin + board.col(n) * board.cell; y: board.margin + board.row(n) * board.cell
                    width: board.cell; height: board.cell
                    color: page.v && page.v.last.length === 4 && page.v.last[3] === n ? Theme.lastFill
                        : (board.col(n) + board.row(n)) % 2 === 0 ? Theme.tableBoard : Theme.paper
                    border.width: Theme.line; border.color: Theme.ink
                }
            }
            // The snakes and ladders, painted once per board and size.
            Canvas {
                id: links
                x: 0; y: 0; width: board.width; height: board.height
                z: 1
                readonly property var list: page.v ? page.v.board : []
                readonly property color body: Theme.badFill
                readonly property color rail: Theme.ink
                onListChanged: requestPaint()
                onBodyChanged: requestPaint()
                onWidthChanged: requestPaint()
                onPaint: {
                    const c = getContext("2d"), s = board.cell
                    c.reset()
                    c.lineCap = "round"; c.lineJoin = "round"
                    for (const l of list) {
                        const x1 = board.cx(l.from), y1 = board.cy(l.from), x2 = board.cx(l.to), y2 = board.cy(l.to)
                        const dx = x2 - x1, dy = y2 - y1, len = Math.sqrt(dx * dx + dy * dy)
                        const nx = -dy / len, ny = dx / len // across the link
                        if (l.to > l.from) {
                            // A ladder: two rails with rungs, on a white ground so it reads on any square.
                            const w = s * 0.17
                            c.strokeStyle = Theme.paper; c.lineWidth = w * 2 + s * 0.16
                            c.beginPath(); c.moveTo(x1, y1); c.lineTo(x2, y2); c.stroke()
                            c.strokeStyle = rail; c.lineWidth = Math.max(4, s * 0.06)
                            for (const side of [-1, 1]) {
                                c.beginPath(); c.moveTo(x1 + side * nx * w, y1 + side * ny * w); c.lineTo(x2 + side * nx * w, y2 + side * ny * w); c.stroke()
                            }
                            c.lineWidth = Math.max(3, s * 0.04)
                            const rungs = Math.max(2, Math.round(len / (s * 0.4)))
                            for (let i = 1; i < rungs; i++) {
                                const t = i / rungs, px = x1 + dx * t, py = y1 + dy * t
                                c.beginPath(); c.moveTo(px - nx * w, py - ny * w); c.lineTo(px + nx * w, py + ny * w); c.stroke()
                            }
                        } else {
                            // A snake: a winding body with an outline, the head on the square that sends you down.
                            const amp = s * 0.32, waves = Math.max(1, Math.round(len / (s * 2.2)))
                            const pts = []
                            for (let i = 0; i <= 48; i++) {
                                const t = i / 48, off = Math.sin(t * Math.PI * 2 * waves) * amp * Math.min(1, t * 6)
                                pts.push([x1 + dx * t + nx * off, y1 + dy * t + ny * off])
                            }
                            const path = () => { c.beginPath(); c.moveTo(pts[0][0], pts[0][1]); for (const p of pts) c.lineTo(p[0], p[1]) }
                            c.strokeStyle = rail; c.lineWidth = s * 0.24 + 8; path(); c.stroke()
                            c.strokeStyle = body; c.lineWidth = s * 0.24; path(); c.stroke()
                            // The head: a black disc with two white eyes.
                            const r = s * 0.2
                            c.fillStyle = rail; c.beginPath(); c.arc(x1, y1, r, 0, Math.PI * 2); c.fill()
                            c.fillStyle = Theme.paper
                            for (const side of [-1, 1]) {
                                c.beginPath(); c.arc(x1 + side * nx * r * 0.45 + dx / len * r * 0.3, y1 + side * ny * r * 0.45 + dy / len * r * 0.3, r * 0.22, 0, Math.PI * 2); c.fill()
                            }
                        }
                    }
                }
            }
            // The square the last piece came from: a heavy frame.
            Rectangle {
                readonly property int n: page.v && page.v.last.length === 4 ? page.v.last[1] : 0
                visible: n > 0
                z: 2
                x: n > 0 ? board.margin + board.col(n) * board.cell : 0; y: n > 0 ? board.margin + board.row(n) * board.cell : 0
                width: board.cell; height: board.cell
                color: "transparent"; border.width: Math.max(6, Math.round(board.cell * 0.07)); border.color: Theme.ink
            }
            // The numbers, above the drawing.
            Repeater {
                model: 100
                Label {
                    readonly property int n: index + 1
                    z: 2
                    x: board.margin + board.col(n) * board.cell + Math.round(board.cell * 0.08)
                    y: board.margin + board.row(n) * board.cell + Math.round(board.cell * 0.04)
                    text: n
                    font.pixelSize: Math.max(Math.round(Theme.small * page.u), Math.round(board.cell * 0.26))
                    font.bold: n === 100
                }
            }
            // The pieces; several on one square share it.
            Repeater {
                id: rep1; readonly property var items: page.players
                model: items.length
                Piece {
                    readonly property var modelData: rep1.items[index]
                    readonly property int m: page.onSquare(modelData.at)
                    readonly property int k: page.placeOn(index)
                    readonly property int cols: m === 1 ? 1 : m <= 4 ? 2 : 3
                    readonly property real share: m === 1 ? 0.64 : m <= 4 ? 0.46 : 0.33
                    visible: modelData.at > 0
                    z: 3
                    size: Math.round(board.cell * share)
                    x: visible ? Math.round(board.margin + board.col(modelData.at) * board.cell + (board.cell - cols * size) / 2 + (k % cols) * size) : 0
                    y: visible ? Math.round(board.margin + board.row(modelData.at) * board.cell + (board.cell - Math.ceil(m / cols) * size) / 2
                        + Math.floor(k / cols) * size + (m === 1 ? board.cell * 0.08 : 0)) : 0
                    seat: modelData.colour
                    calm: page.app.calm
                }
            }
        }

        // One band per player at the player's side.
        Repeater {
            id: rep2; readonly property var items: page.players
            model: items.length
            SeatBand {
                readonly property var modelData: rep2.items[index]
                app: page.app
                readonly property bool mine: !!page.v && page.v.turn === index && !page.v.over
                place: page.slotOf(index)
                seat: modelData.colour
                name: Theme.seatName(modelData.colour) + (modelData.tablet ? " · tablet" : "")
                score: modelData.at === 0 ? "Start" : "Square " + modelData.at
                current: mine
                line: mine ? page.say(page.v.prompt) : ""
                showUndo: !modelData.tablet || (!!page.v && page.v.dice === "real")
                canUndo: !!page.v && page.v.canUndo
                onUndo: page.app.act({ undo: true })
            }
        }
        DicePad {
            app: page.app
            visible: !!page.v && page.v.roll && !page.app.busy
            place: page.cur ? area.slot(page.cur.side, 0, 1, Math.round(130 * page.u), Math.round(162 * page.u)) : null
            roll: !!page.v && page.v.dice === "tablet"
            onEntered: (d) => page.app.act({ roll: d[0] })
            onRolled: page.app.act({ roll: 0 })
        }
    }

    EndCard {
        app: page.app
        result: page.v && page.v.over ? "win" : ""
        facing: page.v && page.v.over ? area.facing(page.players[page.v.won].side) : 0
        winWord: page.v && page.v.over ? page.say("{" + page.v.won + "}") + " wins" : ""
        text: page.v && page.v.over ? page.v.rank.map((p, i) => (i + 1) + ". " + Theme.seatName(page.players[p].colour)
            + " (" + (page.players[p].at === 0 ? "start" : "square " + page.players[p].at) + ")").join("\n") : ""
        // Again: the same players on the same board.
        onAgain: page.app.newGame({ players: page.players.map(p => ({ side: p.side, colour: p.colour, tablet: p.tablet, level: p.level })),
            dice: page.v.dice, finish: page.v.finish, board: page.v.board })
    }

    TableSetup {
        id: setup
        app: page.app
        minPlayers: 2; maxPlayers: 6; perSide: 2; levels: false
        onOk: page.app.newGame({ players: setup.seats, dice: setup.diceValue, finish: finish.value })
        onVisibleChanged: if (visible && page.v) finish.value = page.v.finish
        Choice {
            id: finish; width: parent.width; u: page.u; title: "To reach square 100"; value: "exact"
            options: [["exact", "Exact roll"], ["bounce", "Bounce back"], ["any", "Any roll"]]
        }
    }
}
