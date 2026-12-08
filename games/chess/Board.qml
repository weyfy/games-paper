import QtQuick
import "../../shell"

// The chess board: 8 x 8 squares of `sq` pixels, a1 at the bottom left unless `flipped`.
// Moving: tap a piece, then tap a target; or press a piece, drag, and lift on the target. No piece follows
// the pen (e-ink): the square under the pen gets a frame instead. Marks: dots on free targets, corners on
// captures, a heavy frame on the chosen piece, a thin frame on the last move, a ring round a king in check.
// Colour on: the last move's squares turn yellow, targets and the chosen frame blue, captures and check red.
// The marks of a choice are black while the finger is down (fast draw), then take their colour (app.calm).
// The pieces stay black and white. The edge letters lie on top of every mark.
Item {
    id: b
    property var app
    property var view
    property int sq: 200
    property bool flipped: false
    property bool turnBlack: false // face to face: black's pieces look to the far side
    property string style: "hatch" // hatch | grey | green
    property bool active: true      // the player may move now
    signal move(string uci)
    width: 8 * sq; height: 8 * sq

    property string sel: ""
    property string hover: ""
    property bool dropSel: false
    readonly property var targets: sel !== "" && view && view.legal[sel] ? view.legal[sel] : []
    readonly property var last: view ? view.last : []

    function nameAt(x, y) {
        const c = Math.floor(x / sq), r = Math.floor(y / sq)
        if (c < 0 || c > 7 || r < 0 || r > 7) return ""
        const f = flipped ? 7 - c : c, k = flipped ? r : 7 - r
        return "abcdefgh"[f] + (k + 1)
    }
    function canStart(name) { return active && view && !!view.legal[name] }
    // Colour off keeps 0.1.0's fast mode while a piece is chosen; colour on uses it only while the finger is down.
    function choose(name) { sel = name; hover = ""; if (!Theme.on) b.app.inkMethod = "Fast" }
    function clear() { sel = ""; hover = ""; b.app.inkMethod = "" }
    onViewChanged: clear()

    readonly property color darkColour: style === "green" ? Theme.chessDark : (style === "grey" ? Theme.chessGrey : Theme.paper)
    readonly property color lightColour: style === "green" ? Theme.chessLight : Theme.paper
    readonly property color markColour: b.app.calm ? Theme.target : Theme.pressed

    Repeater {
        model: 64
        Item {
            id: cell
            readonly property int col: index % 8
            readonly property int row: Math.floor(index / 8)
            readonly property int file: b.flipped ? 7 - col : col
            readonly property int rank: b.flipped ? row : 7 - row
            readonly property string name: "abcdefgh"[file] + (rank + 1)
            readonly property bool dark: (file + rank) % 2 === 0
            readonly property string piece: b.view ? b.view.board[rank * 8 + file] : ""
            readonly property bool target: b.targets.indexOf(name) >= 0
            x: col * b.sq; y: row * b.sq; width: b.sq; height: b.sq

            Rectangle { anchors.fill: parent; color: cell.dark ? b.darkColour : b.lightColour }
            Image {
                anchors.fill: parent; visible: cell.dark && b.style === "hatch"
                source: "pieces/hatch.png"; fillMode: Image.Tile; smooth: false
            }
            // Last move: a thin frame inside the square; with colour, a yellow square too.
            Rectangle {
                visible: b.last.indexOf(cell.name) >= 0
                anchors.fill: parent; anchors.margins: 3
                color: Theme.on ? Theme.lastFill : "transparent"; border.width: 6; border.color: Theme.ink
            }
            // Check: a ring round the king.
            Rectangle {
                visible: b.view && b.view.check === cell.name
                anchors.centerIn: parent; width: b.sq - 8; height: b.sq - 8; antialiasing: true; radius: width / 2
                color: Theme.on ? Theme.badFill : Theme.paper; border.width: 10; border.color: Theme.bad
            }
            Image {
                visible: cell.piece !== ""
                anchors.centerIn: parent
                width: Math.round(b.sq * 0.9); height: width
                source: cell.piece === "" ? "" : "pieces/" + (cell.piece === cell.piece.toUpperCase() ? "w" : "b") + cell.piece.toUpperCase() + ".png"
                smooth: true; mipmap: false
                rotation: b.turnBlack && cell.piece !== "" && cell.piece !== cell.piece.toUpperCase() ? 180 : 0
            }
            // The chosen piece: a heavy frame.
            Rectangle {
                visible: b.sel === cell.name
                anchors.fill: parent; color: "transparent"; border.width: 14; border.color: b.markColour
            }
            // The square under the pen while dragging.
            Rectangle {
                visible: b.hover === cell.name && cell.target
                anchors.fill: parent; anchors.margins: 6; color: "transparent"; border.width: 10; border.color: Theme.pressed
            }
            // A free target: a dot with a white ring (shows on hatched squares too).
            Rectangle {
                visible: cell.target && cell.piece === ""
                anchors.centerIn: parent; width: Math.round(b.sq * 0.3); height: width; antialiasing: true; radius: width / 2
                color: b.markColour; border.width: 5; border.color: Theme.paper
            }
            // A capture: black corners; with colour, red.
            Repeater {
                model: cell.target && cell.piece !== "" ? 4 : 0
                Canvas {
                    readonly property color fill: b.app.calm ? Theme.bad : Theme.pressed
                    readonly property string look: fill + " " + index + " " + width
                    onLookChanged: requestPaint()
                    width: Math.round(b.sq * 0.26); height: width
                    x: index % 2 === 0 ? 0 : b.sq - width
                    y: index < 2 ? 0 : b.sq - height
                    onPaint: {
                        const c = getContext("2d"), w = width
                        c.reset(); c.fillStyle = fill; c.beginPath()
                        const pts = [[[0, 0], [w, 0], [0, w]], [[w, 0], [w, w], [0, 0]], [[0, w], [0, 0], [w, w]], [[w, w], [0, w], [w, 0]]][index]
                        c.moveTo(pts[0][0], pts[0][1]); c.lineTo(pts[1][0], pts[1][1]); c.lineTo(pts[2][0], pts[2][1]); c.closePath(); c.fill()
                    }
                }
            }
            // Coordinates inside the edge squares: the board keeps its full size. Last in the cell: no mark covers them.
            Rectangle {
                visible: cell.col === 0
                x: 4; y: 4; width: rl.implicitWidth + 10; height: rl.implicitHeight + 2; color: Theme.paper
                Label { id: rl; anchors.centerIn: parent; font.pixelSize: Math.round(b.sq * 0.15); font.bold: true; text: cell.rank + 1 }
            }
            Rectangle {
                visible: cell.row === 7
                anchors.right: parent.right; anchors.bottom: parent.bottom; anchors.margins: 4
                width: fl.implicitWidth + 10; height: fl.implicitHeight + 2; color: Theme.paper
                Label { id: fl; anchors.centerIn: parent; font.pixelSize: Math.round(b.sq * 0.15); font.bold: true; text: "abcdefgh"[cell.file] }
            }
        }
    }
    Rectangle { anchors.fill: parent; color: "transparent"; border.width: Theme.outline; border.color: Theme.ink }

    MouseArea {
        anchors.fill: parent
        enabled: b.active
        property string down: ""
        onPressed: (m) => {
            const n = b.nameAt(m.x, m.y)
            down = n
            b.dropSel = false
            if (b.sel !== "" && b.targets.indexOf(n) >= 0) return // a tap on a target: the move comes on release
            if (n === b.sel) { b.dropSel = true; return }      // a second tap on the chosen piece lets it go
            if (b.canStart(n)) b.choose(n); else b.clear()
        }
        onPositionChanged: (m) => {
            const n = b.nameAt(m.x, m.y)
            if (b.sel !== "" && n !== b.hover) b.hover = b.targets.indexOf(n) >= 0 ? n : ""
        }
        onReleased: (m) => {
            const n = b.nameAt(m.x, m.y)
            b.hover = ""
            if (b.sel === "") return
            if (b.targets.indexOf(n) >= 0) { const f = b.sel; b.sel = ""; b.move(f + n); return }
            if (n === b.sel && b.dropSel && down === n) b.clear()
        }
    }
}
