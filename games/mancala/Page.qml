import QtQuick
import "../../shell"

// Mancala. Tap one of your pits; its seeds go one by one counter-clockwise, past the other side's store. Each pit
// shows its seeds as dots and their number. The near row and the right store are the first player's, the far row
// and the left store the second player's; against the tablet as the second player the board turns, so the own row
// is near. The pits you may sow show a blue frame after the calm wait; a hint is a green double frame.
// The last sowing: its pit carries a ring, the place of its last seed a yellow fill, a captured pit a red cross.
// Each mark has its own shape. The players' discs differ by a heavy rim, so colour off reads too.
// While the finger is down, a black frame marks the pit under it.
// Two players across the table (Prefs.faceToFace, upright only): the far player's line, numbers and buttons turn round.
// On two devices (v.duo, kit/duo) the game room checks each sowing; this tablet plays one side only, near.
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
    readonly property bool flip: !!v && (duo ? duo.side === 1 : v.mode === "tablet" && v.human === 2)

    // The players and buttons lie under the board: upright in a column, in landscape in one row, so that the
    // board takes the whole width (O6).
    readonly property int toolsW: 0
    function countText(who) {
        var n = v ? v.pits[who === 1 ? 6 : 13] : 0
        return n + (n === 1 ? " seed in the store" : " seeds in the store")
    }
    readonly property int sideH: Math.round(300 * u)
    readonly property int toolsH: land ? Math.round(200 * u) : ftf ? 2 * sideH : Math.round(400 * u)
    readonly property int pad: Math.round(24 * u)
    readonly property int gap: Math.round(16 * u)  // between pits
    readonly property int band: Math.round(76 * u) // the numbers above and below the rows
    // The board: 8 columns (a store, 6 pits, a store); a row is 1.25 columns high.
    readonly property int col: Math.floor(Math.min((Math.min(land ? width : 1500 * u, width - toolsW - 60 * u) - 2 * pad) / 8,
        (height - bar.height - toolsH - 60 * u - 2 * pad - 2 * band - gap) / 2.5))
    readonly property int rowH: Math.round(col * 1.25)
    function ev(x) { return 2 * Math.round(x / 2) }

    property int pend: -1 // the pit under the finger

    function colourName(p) { return Theme.on ? (p === 1 ? "Red" : "Blue") : (p === 1 ? "Black" : "White") }
    function named(s) { return s.replace(/\{1\}/g, colourName(1)).replace(/\{2\}/g, colourName(2)) }
    function playerName(p) {
        if (!v) return ""
        if (duo) return (p - 1 === duo.side ? "You, " : duoThey + ", ") + colourName(p).toLowerCase()
        if (v.mode === "tablet") return p === v.human ? "You" : "Tablet, " + Levels.seat(v.level, 4)
        return colourName(p)
    }
    function discColour(p) { return p === 1 ? Theme.player1 : Theme.player2 }
    function rim(p, size) { return p === 2 ? Math.max(5, Math.round(size * 0.12)) : Math.max(3, Math.round(5 * u)) }

    // Where place i (0..13, see mancala.go) sits: column 0..7 and row 0 (far) or 1 (near); a store spans both rows.
    function shown(i) { return flip ? (i + 7) % 14 : i }
    function colOf(i) { const k = shown(i); return k === 6 ? 7 : k === 13 ? 0 : k < 6 ? k + 1 : 13 - k }
    function rowOf(i) { const k = shown(i); return k < 6 ? 1 : 0 }
    function isStore(i) { return i === 6 || i === 13 }
    function ownerOf(i) { return i <= 6 ? 1 : 2 }

    function tap(i) {
        if (i < 0 || !myTurn) return
        if (v.legal.indexOf(i) >= 0) { app.act({ sow: i }); return }
        app.notice(isStore(i) || ownerOf(i) !== v.turn ? "Sow from one of your own pits" : "This pit is empty")
    }

    // Dots in a box: the largest dot whose grid holds n seeds.
    function dotSize(n, w, h) {
        for (let d = ev(col * 0.2); d > 12; d -= 2) {
            const s = Math.round(d * 1.3)
            if (Math.floor(w / s) * Math.floor(h / s) >= n) return d
        }
        return 12
    }

    Bar {
        id: bar
        app: page.app; title: "Mancala"; width: parent.width
        status: page.duo ? (card.note !== "" ? card.note : duoEnd.line + (page.duo.mine ? " " + page.named(page.v.status) : ""))
            : page.lk ? card.note : page.v ? page.named(page.v.status) : ""
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    Rectangle {
        id: board
        width: 8 * page.col + 2 * page.pad; height: 2 * page.rowH + page.gap + 2 * page.band + 2 * page.pad
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: page.ftf ? bar.height + page.sideH + Math.round((page.height - bar.height - 2 * page.sideH - height) / 2)
            : bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.board
        border.width: Theme.outline; border.color: Theme.ink
        radius: Math.round(24 * page.u); antialiasing: true

        Repeater {
            model: 14
            Item {
                id: place
                readonly property int n: page.v ? page.v.pits[index] : 0
                readonly property bool store: page.isStore(index)
                readonly property int c: page.colOf(index)
                readonly property int r: page.rowOf(index)
                readonly property bool target: !!page.v && page.app.calm && page.myTurn && page.v.legal.indexOf(index) >= 0
                readonly property bool hinted: !!page.v && page.v.hint === index
                readonly property bool from: !!page.v && page.v.from === index
                readonly property bool to: !!page.v && page.v.to === index
                readonly property bool caught: !!page.v && page.v.caught === index
                // the far row's numbers stand above it, the near row's below; a store's on its owner's side
                readonly property bool numAbove: store ? page.shown(index) === 13 : r === 0
                x: page.pad + c * page.col + Math.round(page.gap / 2)
                y: page.pad + page.band + (store ? 0 : r * (page.rowH + page.gap))
                width: page.col - page.gap
                height: store ? 2 * page.rowH + page.gap : page.rowH

                Rectangle {
                    id: pit
                    anchors.fill: parent
                    radius: Math.round(Math.min(width, height) * (place.store ? 0.4 : 0.3)); antialiasing: true
                    color: place.to ? Theme.lastFill : Theme.paper
                    border.width: Theme.outline; border.color: Theme.ink
                }
                Grid {
                    id: dots
                    readonly property int d: page.dotSize(place.n, place.width - 2 * page.gap, place.height - 2 * page.gap)
                    readonly property int s: Math.round(d * 1.3)
                    anchors.centerIn: parent
                    columns: Math.max(1, Math.min(place.n, Math.floor((place.width - 2 * page.gap) / s)))
                    spacing: s - d
                    Repeater {
                        model: place.n
                        Rectangle { width: dots.d; height: width; radius: width / 2; antialiasing: true; color: Theme.ink }
                    }
                }
                // The pit of the last sowing: a ring.
                Rectangle {
                    visible: place.from && place.n === 0
                    anchors.centerIn: parent
                    width: page.ev(place.width * 0.5); height: width; radius: width / 2; antialiasing: true
                    color: "transparent"; border.width: Math.max(5, Math.round(9 * page.u)); border.color: Theme.lastMark
                }
                // A pit emptied by the capture: a cross.
                Repeater {
                    model: place.caught ? 2 : 0
                    Rectangle {
                        anchors.centerIn: parent
                        width: page.ev(place.width * 0.6); height: page.ev(Math.max(6, 10 * page.u)); antialiasing: true
                        rotation: index === 0 ? 45 : -45; color: Theme.bad
                    }
                }
                // A pit the player may sow, after the calm wait: a frame inside it.
                Rectangle {
                    visible: place.target
                    anchors.fill: parent; anchors.margins: Math.round(10 * page.u)
                    radius: Math.max(0, pit.radius - anchors.margins); antialiasing: true
                    color: "transparent"; border.width: Math.max(6, Math.round(9 * page.u)); border.color: Theme.target
                }
                // A hint: a double frame.
                Repeater {
                    model: place.hinted ? 2 : 0
                    Rectangle {
                        anchors.fill: parent; anchors.margins: Math.round((index === 0 ? 26 : 42) * page.u)
                        radius: Math.max(0, pit.radius - anchors.margins); antialiasing: true
                        color: "transparent"; border.width: Math.max(4, Math.round(6 * page.u)); border.color: Theme.good
                    }
                }
                // The pit under the finger.
                Rectangle {
                    visible: page.pend === index
                    anchors.fill: parent; anchors.margins: Math.round(4 * page.u)
                    radius: Math.max(0, pit.radius - anchors.margins); antialiasing: true
                    color: "transparent"; border.width: Math.max(6, Math.round(10 * page.u)); border.color: Theme.pressed
                }
                // The number, and at a store its owner's disc.
                Row {
                    spacing: Math.round(10 * page.u)
                    rotation: page.ftf && place.numAbove ? 180 : 0
                    anchors.horizontalCenter: parent.horizontalCenter
                    y: place.numAbove ? -Math.round((page.band + height) / 2) : place.height + Math.round((page.band - height) / 2)
                    Rectangle {
                        visible: place.store
                        anchors.verticalCenter: parent.verticalCenter
                        width: page.ev(36 * page.u); height: width; radius: width / 2; antialiasing: true
                        color: page.discColour(page.ownerOf(index))
                        border.width: page.rim(page.ownerOf(index), width); border.color: Theme.ink
                    }
                    Label {
                        anchors.verticalCenter: parent.verticalCenter
                        font.pixelSize: Math.round(Theme.big * page.u); font.bold: place.store
                        text: place.n
                    }
                }
                MouseArea {
                    anchors.fill: parent
                    enabled: page.myTurn
                    onPressed: page.pend = index
                    onCanceled: page.pend = -1
                    onReleased: { const hit = containsMouse; page.pend = -1; if (hit) page.tap(index) }
                }
            }
        }
    }

    // One player's line: disc, name, store, and in face-to-face play their own status and buttons.
    component Side: Item {
        id: side
        property int who: 1
        property bool own: false
        readonly property bool toMove: !!page.v && !page.v.over && page.v.turn === side.who
        height: sideCol.implicitHeight
        Column {
            id: sideCol
            width: parent.width
            spacing: Math.round(14 * page.u)
            Row {
                spacing: Math.round(32 * page.u)
                Rectangle {
                    anchors.verticalCenter: parent.verticalCenter
                    width: page.ev(56 * page.u); height: width; radius: width / 2; antialiasing: true
                    color: page.discColour(side.who)
                    border.width: page.rim(side.who, width); border.color: Theme.ink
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

    Grid {
        id: tools
        visible: !page.ftf
        columns: page.land ? 3 : 1
        readonly property int cell: page.land ? Math.floor((width - 2 * columnSpacing) / 3) : width
        x: Math.round(40 * page.u)
        y: board.y + board.height + Math.round(36 * page.u)
        width: page.width - 2 * x
        rowSpacing: Math.round(24 * page.u); columnSpacing: Math.round(40 * page.u)
        Side { who: page.flip ? 1 : 2; width: tools.cell }
        Side { who: page.flip ? 2 : 1; width: tools.cell }
        Flow {
            width: tools.cell
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.thinking; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; visible: !page.duo; text: "Hint"; enabled: page.myTurn; onClicked: page.app.act({ hint: true }) }
            Btn { u: page.u; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
            Btn { u: page.u; text: "New game"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
        }
    }

    EndCard {
        app: page.app
        result: !page.v || !page.v.over || page.duo ? "" : page.v.winner === 0 ? "draw"
            : page.v.mode === "two" || page.v.winner === page.v.human ? "win" : "loss"
        winWord: page.v && page.v.mode === "two" ? page.colourName(page.v.winner) + " wins" : "You win"
        text: page.v ? page.named(page.v.status) : ""
        onAgain: page.app.newGame({ mode: page.v.mode, human: page.v.human, level: page.v.level })
    }

    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Mancala"; onNewGame: newSheet.open() }


    // New: "Who plays?" and the game's own rows (shell/WhoSheet.qml); two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "mancala"; lk: page.lk
        current: page.v && !page.duo ? page.v.mode : "tablet"
        linkOpts: ({ mode: "linked" })
        onStart: (way) => { Prefs.faceToFace = ftfChoice.value; page.app.newGame({ mode: way, human: plays.value, level: lv.value }) }
        onOpening: ftfChoice.value = Prefs.faceToFace
        Choice { id: plays; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "You play"; value: page.v && !page.duo ? page.v.human : 1; options: [[1, "First"], [2, "Second"]] }
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level (1 for children, 4 strong)"; value: page.v && !page.duo ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"], [4, "4"]] }
        Choice { id: ftfChoice; visible: newSheet.way === "two"; width: parent.width; u: page.u; title: "Two players across the table: the far line turns round"; options: [[false, "No"], [true, "Yes"]] }
    }
}
