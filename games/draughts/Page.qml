import QtQuick
import "../../shell"

// Draughts. Tap a piece, then the square it goes to; a capture of several pieces goes square by square, or straight
// to its end square when only one way leads there. Kings carry an inner ring.
// Colour on: red and blue pieces; the last move yellow squares; captured pieces a red cross; the chosen piece a
// blue ring, its targets blue rings with a dot; a forced capture frames the pieces that must take. Each mark has its
// own shape; the second player's pieces have a heavy rim. Colour off: English rules play black against white, black first; German rules white first.
// While the finger is down, a black ring marks the square under it.
// Two players across the table (Prefs.faceToFace, upright only): the far player's line and buttons turn round.
// On two devices (v.duo, kit/duo) the game room checks each move; this tablet plays one colour only.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var lk: app.view && app.view.link ? app.view.link : null
    readonly property var v: app.view && (!lk || app.view.duo) ? app.view : null
    readonly property var duo: v && v.duo ? v.duo : null
    // At a table of two tablets the band names the other person; with a code it says "They".
    readonly property string duoThey: lk && lk.together && lk.with ? lk.with : "They"
    readonly property bool land: app.landscape
    readonly property bool ftf: !!v && v.mode === "two" && Prefs.faceToFace && !land
    readonly property bool myTurn: !!v && !v.over && !(app.thinking && !lk) && !app.busy
        && (duo ? duo.mine && card.free : v.mode === "two" || v.turn === v.human)
    readonly property bool german: !v || v.rules === "german"
    // Against the tablet or on two devices as the second player, the board turns so the own pieces are below.
    readonly property bool flip: !!v && (duo ? duo.side === 1 : v.mode === "tablet" && v.human === 2)

    readonly property int toolsW: land ? Math.round(560 * u) : 0
    function countText(who) {
        var n = v ? v.count[who - 1] : [0, 0]
        return n[0] + (n[0] === 1 ? " man" : " men") + ", " + n[1] + (n[1] === 1 ? " king" : " kings")
    }
    readonly property int sideH: Math.round(300 * u)
    readonly property int toolsH: land ? 0 : ftf ? 2 * sideH : Math.round(400 * u)
    readonly property int pad: Math.round(24 * u) // the frame round the squares keeps them off its round corners
    readonly property int cell: Math.floor(Math.min(1500 * u, width - toolsW - 60 * u - 2 * pad,
        height - bar.height - toolsH - 60 * u - 2 * pad) / 8)
    function ev(x) { return 2 * Math.round(x / 2) }

    property var pre: [] // the squares of the turn chosen so far: the piece, then its stops
    property int pend: -1 // the square under the finger
    onVChanged: pre = []

    function colourName(p) {
        if (Theme.on) return p === 1 ? "Red" : "Blue"
        return (p === 1) === german ? "White" : "Black"
    }
    function named(s) { return s.replace(/\{1\}/g, colourName(1)).replace(/\{2\}/g, colourName(2)) }
    function playerName(p) {
        if (!v) return ""
        if (duo) return (p - 1 === duo.side ? "You, " : duoThey + ", ") + colourName(p).toLowerCase()
        if (v.mode === "tablet") return p === v.human ? "You" : "Tablet, " + Levels.seat(v.level, 4)
        return colourName(p)
    }
    function discColour(p) {
        if (Theme.on) return p === 1 ? Theme.player1 : Theme.player2
        return (p === 1) === german ? Theme.paper : Theme.ink
    }
    function ownerOf(c) { return c > 2 ? c - 2 : c }
    function startsWith(m, pre) {
        if (m.length <= pre.length) return false
        for (let i = 0; i < pre.length; i++) if (m[i] !== pre[i]) return false
        return true
    }
    function candidates() { return v ? v.moves.filter(m => startsWith(m, pre)) : [] }
    function nextSquares() {
        if (!pre.length) return []
        return candidates().map(m => m[pre.length])
    }
    function canMove(sq) { return !!v && v.moves.some(m => m[0] === sq) }
    function tap(sq) {
        if (sq < 0 || !myTurn) return
        const c = v.cells[sq]
        if (c > 0 && ownerOf(c) === v.turn && pre.length <= 1) {
            if (pre.length === 1 && pre[0] === sq) pre = []
            else if (canMove(sq)) pre = [sq]
            else app.notice(v.capture ? "A capture is compulsory: take with a framed piece" : "This piece cannot move")
            return
        }
        if (!pre.length) return
        const ms = candidates()
        const ext = ms.filter(m => m[pre.length] === sq)
        if (ext.length) {
            const np = pre.concat([sq])
            if (ext.length === 1 && ext[0].length === np.length) { pre = []; app.act({ move: ext[0] }); return }
            pre = np
            return
        }
        const ends = ms.filter(m => m[m.length - 1] === sq)
        if (ends.length === 1) { pre = []; app.act({ move: ends[0] }); return }
        if (ends.length > 1) { app.notice("Two ways lead there: tap the squares one by one"); return }
        pre = []
    }
    function squareAt(x, y) {
        const c = Math.floor((x - pad) / cell), r = Math.floor((y - pad) / cell)
        if (c < 0 || c > 7 || r < 0 || r > 7) return -1
        const sq = flip ? 63 - (r * 8 + c) : r * 8 + c
        return (Math.floor(sq / 8) + sq % 8) % 2 === 1 ? sq : -1
    }

    Bar {
        id: bar
        app: page.app; title: "Draughts"; width: parent.width
        status: page.duo ? (card.note !== "" ? card.note : duoEnd.line + (page.duo.mine ? " " + page.named(page.v.status) : ""))
            : page.lk ? card.note : page.v ? page.named(page.v.status) : ""
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    Rectangle {
        id: board
        width: 8 * page.cell + 2 * page.pad; height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: page.ftf ? bar.height + page.sideH + Math.round((page.height - bar.height - 2 * page.sideH - height) / 2)
            : bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.board
        border.width: Theme.outline; border.color: Theme.ink
        radius: Math.round(16 * page.u); antialiasing: true

        Rectangle { // the frame of the squares
            x: page.pad - Theme.line; y: x; width: 8 * page.cell + 2 * Theme.line; height: width
            color: "transparent"; border.width: Theme.line; border.color: Theme.ink
        }
        Repeater {
            model: 64
            Item {
                id: sqItem
                readonly property int sq: page.flip ? 63 - index : index
                readonly property bool isDark: (Math.floor(sq / 8) + sq % 8) % 2 === 1
                readonly property int c: page.v ? page.v.cells[sq] : 0
                readonly property int who: page.ownerOf(c)
                readonly property bool last: !!page.v && page.v.last.length > 0 && (page.v.last[0] === sq || page.v.last[page.v.last.length - 1] === sq)
                readonly property bool via: !!page.v && page.v.last.length > 2 && page.v.last.indexOf(sq) > 0 && page.v.last.indexOf(sq) < page.v.last.length - 1
                readonly property bool caught: !!page.v && page.v.caught.indexOf(sq) >= 0
                readonly property bool chosen: page.pre.length > 0 && page.pre[0] === sq
                readonly property bool stop: page.pre.indexOf(sq) > 0
                readonly property bool target: page.app.calm && page.nextSquares().indexOf(sq) >= 0
                readonly property bool must: !!page.v && page.v.capture && page.myTurn && !page.pre.length && page.canMove(sq)
                readonly property bool hinted: !!page.v && page.v.hint.length > 0 && (page.v.hint[0] === sq || page.v.hint[page.v.hint.length - 1] === sq)
                readonly property int d: page.ev(page.cell * 0.78)
                x: page.pad + (index % 8) * page.cell; y: page.pad + Math.floor(index / 8) * page.cell
                width: page.cell; height: page.cell
                Rectangle {
                    anchors.fill: parent
                    color: sqItem.last && sqItem.isDark ? Theme.lastFill : sqItem.isDark ? (Theme.on ? Theme.chessDark : Theme.grey2) : Theme.board
                }
                // The last move: an open square where it started, small dots where it stopped on the way.
                Rectangle {
                    visible: sqItem.last && sqItem.c === 0
                    anchors.centerIn: parent
                    width: page.ev(page.cell * 0.36); height: width
                    color: "transparent"; border.width: Math.max(4, Math.round(7 * page.u)); border.color: Theme.lastMark
                }
                Rectangle {
                    visible: sqItem.via && sqItem.c === 0
                    anchors.centerIn: parent
                    width: page.ev(page.cell * 0.2); height: width; radius: width / 2; antialiasing: true
                    color: Theme.lastMark
                }
                // A piece: men plain, kings with an inner ring.
                Rectangle {
                    visible: sqItem.c > 0
                    anchors.centerIn: parent
                    width: sqItem.d; height: width; radius: width / 2; antialiasing: true
                    color: page.discColour(sqItem.who)
                    border.width: sqItem.who === 2 ? Math.max(6, Math.round(11 * page.u)) : Math.max(3, Math.round(5 * page.u)); border.color: Theme.ink
                    Rectangle {
                        visible: sqItem.c > 2
                        anchors.centerIn: parent
                        width: page.ev(parent.width * 0.56); height: width; radius: width / 2; antialiasing: true
                        color: "transparent"; border.width: Math.max(6, Math.round(10 * page.u))
                        border.color: Qt.colorEqual(parent.color, Theme.paper) ? Theme.ink : Theme.paper
                    }
                    // The piece that moved last: a dot in its middle.
                    Rectangle {
                        visible: sqItem.last
                        anchors.centerIn: parent
                        width: page.ev(parent.width * 0.2); height: width; radius: width / 2; antialiasing: true
                        color: Qt.colorEqual(parent.color, Theme.paper) ? Theme.ink : Theme.paper
                    }
                }
                // A piece captured in the last turn: a cross.
                Repeater {
                    model: sqItem.caught && sqItem.c === 0 ? 2 : 0
                    Rectangle {
                        anchors.centerIn: parent
                        width: page.ev(page.cell * 0.6); height: page.ev(Math.max(6, 10 * page.u)); antialiasing: true
                        rotation: index === 0 ? 45 : -45; color: Theme.bad
                    }
                }
                // A piece that must capture: a square frame inside its square.
                Rectangle {
                    visible: sqItem.must
                    anchors.fill: parent; anchors.margins: Math.round(4 * page.u)
                    color: "transparent"; border.width: Math.max(6, Math.round(9 * page.u))
                    border.color: page.app.calm ? Theme.bad : Theme.pressed
                }
                // The chosen piece and the stops chosen so far.
                Rectangle {
                    visible: sqItem.chosen
                    anchors.centerIn: parent
                    width: page.ev(page.cell * 0.96); height: width; radius: width / 2; antialiasing: true
                    color: "transparent"; border.width: Math.max(8, Math.round(12 * page.u))
                    border.color: page.app.calm ? Theme.select : Theme.pressed
                }
                Rectangle {
                    visible: sqItem.stop
                    anchors.centerIn: parent
                    width: page.ev(page.cell * 0.34); height: width; radius: width / 2; antialiasing: true
                    color: page.app.calm ? Theme.select : Theme.pressed
                }
                // A square the chosen piece may go to next.
                Rectangle {
                    visible: sqItem.target
                    anchors.centerIn: parent
                    width: page.ev(page.cell * 0.46); height: width; radius: width / 2; antialiasing: true
                    color: Theme.paper; border.width: Math.max(7, Math.round(11 * page.u)); border.color: Theme.target
                    Rectangle {
                        anchors.centerIn: parent
                        width: page.ev(parent.width * 0.3); height: width; radius: width / 2; antialiasing: true
                        color: Theme.target
                    }
                }
                // A hint: a double ring on the start and the end.
                Repeater {
                    model: sqItem.hinted ? 2 : 0
                    Rectangle {
                        anchors.centerIn: parent
                        width: page.ev(page.cell * (index === 0 ? 0.98 : 0.84)); height: width; radius: width / 2; antialiasing: true
                        color: "transparent"; border.width: Math.max(4, Math.round(6 * page.u)); border.color: Theme.good
                    }
                }
                // The square under the finger.
                Rectangle {
                    visible: page.pend === sqItem.sq
                    anchors.centerIn: parent
                    width: page.ev(page.cell * 0.9); height: width; radius: width / 2; antialiasing: true
                    color: "transparent"; border.width: Math.max(6, Math.round(10 * page.u)); border.color: Theme.pressed
                }
            }
        }
        MouseArea {
            anchors.fill: parent
            enabled: page.myTurn
            onPressed: (e) => page.pend = page.squareAt(e.x, e.y)
            onPositionChanged: (e) => { const s = page.squareAt(e.x, e.y); if (s !== page.pend) page.pend = s }
            onCanceled: page.pend = -1
            onReleased: (e) => { const s = page.squareAt(e.x, e.y); page.pend = -1; page.tap(s) }
        }
    }

    // One player's line: piece, name, count, and in face-to-face play their own status and buttons.
    component Side: Item {
        id: side
        property int who: 1
        property bool own: false
        readonly property bool toMove: !!page.v && !page.v.over && page.v.turn === side.who
        height: col.implicitHeight
        Column {
            id: col
            width: parent.width
            spacing: Math.round(14 * page.u)
            Row {
                spacing: Math.round(32 * page.u)
                Rectangle {
                    anchors.verticalCenter: parent.verticalCenter
                    width: page.ev(56 * page.u); height: width; radius: width / 2; antialiasing: true
                    color: page.discColour(side.who)
                    border.width: side.who === 2 ? Math.max(5, Math.round(9 * page.u)) : Math.max(3, Math.round(5 * page.u)); border.color: Theme.ink
                }
                Column {
                    anchors.verticalCenter: parent.verticalCenter
                    Label { font.pixelSize: Math.round(Theme.body * page.u); font.bold: side.toMove; text: page.playerName(side.who) }
                    Rectangle { width: parent.width; height: Math.round(5 * page.u); color: Theme.ink; visible: side.toMove }
                }
                Label {
                    visible: !page.land
                    anchors.verticalCenter: parent.verticalCenter
                    font.pixelSize: Math.round(Theme.body * page.u)
                    text: page.countText(side.who)
                }
            }
            // On its side the line is narrow: the count goes under the name.
            Label {
                visible: page.land
                leftPadding: page.ev(56 * page.u) + Math.round(32 * page.u)
                font.pixelSize: Math.round(Theme.body * page.u)
                text: page.countText(side.who)
            }
            Label {
                visible: side.own
                width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2
                font.pixelSize: Math.round(Theme.body * page.u); font.bold: side.toMove
                text: !page.v ? "" : page.v.over || side.toMove ? page.named(page.v.status) : "Wait: " + page.colourName(3 - side.who) + " is to move."
            }
            Flow {
                visible: side.own
                width: parent.width; spacing: Math.round(16 * page.u)
                Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.thinking; onClicked: page.app.act({ undo: true }) }
                Btn { u: page.u; text: "Hint"; enabled: side.toMove && page.myTurn; onClicked: page.app.act({ hint: true }) }
            }
        }
    }

    Side {
        visible: page.ftf
        who: 2; own: true; rotation: 180
        x: Math.round(40 * page.u); width: page.width - 2 * x
        y: bar.height + Math.round((page.sideH - height) / 2)
    }
    Side {
        visible: page.ftf
        who: 1; own: true
        x: Math.round(40 * page.u); width: page.width - 2 * x
        y: page.height - page.sideH + Math.round((page.sideH - height) / 2)
    }

    Column {
        visible: !page.ftf
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : board.y + board.height + Math.round(36 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        spacing: Math.round(24 * page.u)
        // The player at the far side of the board first.
        Side { who: page.flip ? 1 : 2; width: parent.width }
        Side { who: page.flip ? 2 : 1; width: parent.width }
        Flow {
            width: parent.width
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.thinking; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; visible: !page.duo; text: "Hint"; enabled: page.myTurn; onClicked: page.app.act({ hint: true }) }
            Btn { u: page.u; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
            Btn { u: page.u; text: "New game"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: page.german ? "German rules: kings fly; take the most pieces you can."
                : "English rules: kings step one square; any capture, but finish it."
        }
    }

    EndCard {
        app: page.app
        result: !page.v || !page.v.over || page.duo ? "" : page.v.winner === 0 ? "draw"
            : page.v.mode === "two" || page.v.winner === page.v.human ? "win" : "loss"
        winWord: page.v && page.v.mode === "two" ? page.colourName(page.v.winner) + " wins" : "You win"
        text: page.v ? page.named(page.v.status) : ""
        onAgain: page.app.newGame({ mode: page.v.mode, human: page.v.human, level: page.v.level, rules: page.v.rules })
    }

    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Draughts"; onNewGame: newSheet.open() }


    // New: "Who plays?" and the game's own rows (shell/WhoSheet.qml); two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "draughts"; lk: page.lk
        current: page.v && !page.duo ? page.v.mode : "tablet"
        linkOpts: ({ mode: "linked", rules: rules.value })
        onStart: (way) => { Prefs.faceToFace = ftfChoice.value; page.app.newGame({ mode: way, human: plays.value, level: lv.value, rules: rules.value }) }
        onOpening: ftfChoice.value = Prefs.faceToFace
        Choice { id: rules; width: parent.width; u: page.u; title: "Rules"; value: page.v ? page.v.rules : "german"; options: [["german", "German"], ["english", "English"]] }
        Choice { id: plays; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "You play"; value: page.v && !page.duo ? page.v.human : 1; options: [[1, "First"], [2, "Second"]] }
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level (1 for children, 4 strong)"; value: page.v && !page.duo ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"], [4, "4"]] }
        Choice { id: ftfChoice; visible: newSheet.way === "two"; width: parent.width; u: page.u; title: "Two players across the table: the far line turns round"; options: [[false, "No"], [true, "Yes"]] }
    }
}
