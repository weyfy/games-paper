import QtQuick
import "../../shell"

// Galaxies. A tap near the side of a cell draws a wall there or takes it away. A wall is a thick black line;
// the grid is thin grey. A dot is a white disc with a black ring; when its galaxy is done (one dot, no wall
// inside, the same after a half turn round the dot), the disc turns black and the galaxy's cells fill light
// green (light grey with colour off). Hint sets the sides of one cell, framed green (thick black), and says why.
// Each cell, wall and dot reads its own entry of the view: only what changed draws again (docs/refresh.md).
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int n: v ? v.size : 7
    readonly property int toolsW: land ? Math.round(480 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(300 * u)
    readonly property int cell: Math.min(Math.round(220 * u),
        Math.floor((width - toolsW - 60 * u) / n),
        Math.floor((height - bar.height - toolsH - 50 * u) / n))
    readonly property int wallT: Math.max(8, Math.round(cell * 0.1))
    readonly property int frame: Math.max(Theme.outline, Math.round(wallT / 2)) // the board's edge is a wall too
    property int down: -1 // the wall under the finger
    readonly property bool done: !!v && v.solved
    readonly property var levelNames: ({ easy: Levels.name(1, 2), hard: Levels.name(2, 2) })

    // The wall nearest to a point of the board, or -1 near a cell's middle or at the frame.
    function wallAt(px, py) {
        const c = Math.floor(px / cell), r = Math.floor(py / cell)
        if (c < 0 || c >= n || r < 0 || r >= n) return -1
        const fx = px / cell - c, fy = py / cell - r
        const d = [fy, 1 - fx, 1 - fy, fx] // north, east, south, west
        let s = 0
        for (let k = 1; k < 4; k++) if (d[k] < d[s]) s = k
        if (d[s] > 0.34) return -1
        if (s === 0) return r > 0 ? n * (n - 1) + (r - 1) * n + c : -1
        if (s === 1) return c < n - 1 ? r * (n - 1) + c : -1
        if (s === 2) return r < n - 1 ? n * (n - 1) + r * n + c : -1
        return c > 0 ? r * (n - 1) + c - 1 : -1
    }

    Bar {
        id: bar
        app: page.app; title: "Galaxies"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Rectangle {
        id: board
        width: page.n * page.cell + 2 * page.frame; height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.ink
        radius: Math.round(12 * page.u); antialiasing: true
        // The cells: paper, or filled when their galaxy is done.
        Repeater {
            model: page.n * page.n
            Rectangle {
                id: sq
                readonly property bool fill: !!page.v && page.v.fill[index]
                x: page.frame + (index % page.n) * page.cell
                y: page.frame + Math.floor(index / page.n) * page.cell
                width: page.cell; height: page.cell
                color: Theme.grey2 // the thin grid line
                Rectangle {
                    x: 1; y: 1; width: parent.width - 2; height: parent.height - 2
                    color: sq.fill ? Theme.goodFill : Theme.paper
                    radius: Math.round(page.cell * 0.06); antialiasing: true
                }
                Clean { look: sq.fill ? "fill" : "" }
            }
        }
        // The walls: a thick line on the side between two cells.
        Repeater {
            model: 2 * page.n * (page.n - 1)
            Rectangle {
                readonly property bool down: page.down === index && !page.app.calm
                readonly property bool on: !!page.v && page.v.walls[index] === 1
                readonly property bool upright: index < page.n * (page.n - 1)
                readonly property int k: upright ? index : index - page.n * (page.n - 1)
                readonly property int r: upright ? Math.floor(k / (page.n - 1)) : Math.floor(k / page.n)
                readonly property int c: upright ? k % (page.n - 1) : k % page.n
                visible: on || down
                color: down ? Theme.pressed : Theme.ink
                radius: Math.round(page.wallT / 2); antialiasing: true
                // A wall that meets the board's edge ends in the frame, not past it.
                readonly property int half: Math.round(page.wallT / 2)
                readonly property int lo: (upright ? r : c) === 0 ? 0 : page.frame + (upright ? r : c) * page.cell - half
                readonly property int hi: (upright ? r : c) === page.n - 1 ? board.width : page.frame + ((upright ? r : c) + 1) * page.cell + half
                x: upright ? page.frame + (c + 1) * page.cell - half : lo
                y: upright ? lo : page.frame + (r + 1) * page.cell - half
                width: upright ? page.wallT : hi - lo
                height: upright ? hi - lo : page.wallT
            }
        }
        // The hint: one frame inside the walls of the cell it names, drawn over them.
        Rectangle {
            readonly property int h: page.v ? page.v.hint : -1
            readonly property int inset: Math.round(page.wallT / 2) + 2
            visible: h >= 0
            x: page.frame + (h % page.n) * page.cell + inset
            y: page.frame + Math.floor(h / page.n) * page.cell + inset
            width: page.cell - 2 * inset; height: width
            color: "transparent"; radius: Math.round(page.cell * 0.1); antialiasing: true
            border.width: Math.max(8, Math.round(page.cell * 0.09)); border.color: Theme.good
        }
        // The dots: a white disc with a ring; black when the galaxy is done.
        Repeater {
            model: page.v ? page.v.dots.length : 0
            Rectangle {
                readonly property var d: page.v.dots[index]
                width: Math.max(28, Math.round(page.cell * 0.34)); height: width; radius: width / 2
                antialiasing: true
                x: page.frame + Math.round(d.x * page.cell / 2 - width / 2)
                y: page.frame + Math.round(d.y * page.cell / 2 - width / 2)
                color: d.done ? Theme.ink : Theme.paper
                border.width: Math.max(4, Math.round(width * 0.16)); border.color: Theme.ink
            }
        }
        MouseArea {
            anchors.fill: parent; anchors.margins: page.frame
            enabled: !!page.v && !page.done
            onPressed: (m) => page.down = page.wallAt(m.x, m.y)
            onCanceled: page.down = -1
            onReleased: (m) => {
                const k = page.wallAt(m.x, m.y), was = page.down
                page.down = -1
                if (k >= 0 && k === was) page.app.act({ wall: k })
                else if (k < 0) page.app.notice("Tap near the side of a cell to draw a wall.")
            }
        }
    }

    Column {
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : board.y + board.height + Math.round(30 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        spacing: Math.round(24 * page.u)
        Flow {
            width: parent.width
            spacing: Math.round(24 * page.u)
            Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; text: "Hint"; enabled: !!page.v && !page.done; onClicked: page.app.act({ hint: true }) }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: !page.v ? "" : page.v.hint >= 0 ? "Hint, the framed cell: " + page.v.why
                : (page.v.day !== "" ? "Today's puzzle, " : "") + (page.levelNames[page.v.level] || "")
                  + ". Mistakes: " + page.v.mistakes + "."
        }
    }

    EndCard {
        app: page.app
        result: page.done ? "win" : ""
        winWord: "Solved"
        text: !page.v ? "" : "All " + page.v.dots.length + " galaxies turn round their dots. "
            + (page.v.mistakes === 0 ? "No mistake." : page.v.mistakes === 1 ? "One mistake." : page.v.mistakes + " mistakes.")
            + (page.v.hints > 0 ? " Hints count as mistakes." : "")
        onAgain: page.app.newGame({ size: page.v.size, level: page.v.level })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New puzzle"
        onOk: page.app.newGame({ size: sz.value, level: lv.value, today: which.value })
        onVisibleChanged: if (visible && page.v) { sz.value = page.v.size; lv.value = page.v.level }
        Choice {
            id: sz; width: parent.width; u: page.u; title: "Size"; value: 7
            options: [[7, "7 × 7"], [10, "10 × 10"]]
        }
        Choice {
            id: lv; width: parent.width; u: page.u; title: "Level"; value: "easy"
            options: [["easy", Levels.name(1, 2)], ["hard", Levels.name(2, 2)]]
        }
        Choice {
            id: which; width: parent.width; u: page.u; title: "Puzzle"; value: false
            options: [[false, "A new one"], [true, "Today's: the same all day"]]
        }
    }
}
