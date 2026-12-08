import QtQuick
import "../../shell"

// Pipes. A tap turns one piece a quarter to the right. The source in the middle is a large disc. A piece connected
// to the source has thick arms (blue with colour); the others have thin grey arms. An end piece has a small
// square in its middle. Hint turns one piece the right way, framed green (thick black), and says why below.
// Each cell reads its own entry of the view: only the turned piece and the pieces whose connected state changed
// draw again, each from black once (docs/refresh.md).
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int n: v ? v.size : 5
    readonly property int toolsW: land ? Math.round(480 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(300 * u)
    readonly property int cell: Math.min(Math.round(300 * u),
        Math.floor((width - toolsW - 60 * u) / n),
        Math.floor((height - bar.height - toolsH - 50 * u) / n))
    property int down: -1
    readonly property bool done: !!v && v.solved
    readonly property var levelNames: ({ easy: Levels.name(1, 3), medium: Levels.name(2, 3), hard: Levels.name(3, 3) })

    Bar {
        id: bar
        app: page.app; title: "Pipes"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Rectangle {
        id: board
        width: page.n * page.cell + 2 * Theme.outline; height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.ink
        radius: Math.round(12 * page.u); antialiasing: true
        Repeater {
            model: page.n * page.n
            Rectangle {
                id: sq
                readonly property int m: page.v ? page.v.cells[index] : 0
                readonly property bool on: !!page.v && page.v.joined[index]
                readonly property bool src: !!page.v && page.v.source === index
                readonly property bool end: m === 1 || m === 2 || m === 4 || m === 8
                readonly property int arm: on ? Math.max(8, Math.round(page.cell * 0.24)) : Math.max(4, Math.round(page.cell * 0.1))
                readonly property color armColour: on ? Theme.own : Theme.grey3
                x: Theme.outline + (index % page.n) * page.cell + 1
                y: Theme.outline + Math.floor(index / page.n) * page.cell + 1
                width: page.cell - 2; height: page.cell - 2
                antialiasing: true; radius: Math.round(page.cell * 0.1)
                color: page.down === index && !page.app.calm ? Theme.pressed : Theme.paper
                border.width: page.v && page.v.hint === index ? Math.max(8, Math.round(page.cell * 0.08)) : 0
                border.color: Theme.good
                // The arms: north, east, south, west, each from the middle to the side.
                Rectangle {
                    visible: (sq.m & 1) !== 0; color: sq.armColour; width: sq.arm
                    x: Math.round((sq.width - width) / 2); y: -1; height: Math.round(sq.height / 2) + Math.round(width / 2) + 1
                }
                Rectangle {
                    visible: (sq.m & 2) !== 0; color: sq.armColour; height: sq.arm
                    y: Math.round((sq.height - height) / 2); x: Math.round((sq.width - height) / 2); width: sq.width - x + 1
                }
                Rectangle {
                    visible: (sq.m & 4) !== 0; color: sq.armColour; width: sq.arm
                    x: Math.round((sq.width - width) / 2); y: Math.round((sq.height - width) / 2); height: sq.height - y + 1
                }
                Rectangle {
                    visible: (sq.m & 8) !== 0; color: sq.armColour; height: sq.arm
                    y: Math.round((sq.height - height) / 2); x: -1; width: Math.round(sq.width / 2) + Math.round(height / 2) + 1
                }
                // An end: a small square in the middle.
                Rectangle {
                    visible: sq.end && !sq.src
                    anchors.centerIn: parent; width: Math.round(page.cell * 0.36); height: width
                    radius: Math.round(width * 0.18); antialiasing: true
                    color: sq.on ? Theme.own : Theme.paper; border.width: Theme.line * 2; border.color: sq.armColour
                }
                // The source: a large disc with a white ring.
                Rectangle {
                    visible: sq.src
                    anchors.centerIn: parent; width: Math.round(page.cell * 0.56); height: width; radius: width / 2
                    antialiasing: true; color: Theme.ink
                    Rectangle {
                        anchors.centerIn: parent; width: Math.round(parent.width * 0.5); height: width; radius: width / 2
                        antialiasing: true; color: Theme.paper
                    }
                }
                Clean { look: sq.m + (sq.on ? "j" : "") }
            }
        }
        MouseArea {
            anchors.fill: parent; anchors.margins: Theme.outline
            enabled: !!page.v && !page.done
            function at(m) {
                const c = Math.floor(m.x / page.cell), r = Math.floor(m.y / page.cell)
                return c >= 0 && c < page.n && r >= 0 && r < page.n ? r * page.n + c : -1
            }
            onPressed: (m) => page.down = at(m)
            onCanceled: page.down = -1
            onReleased: (m) => {
                const i = at(m), was = page.down
                page.down = -1
                if (i >= 0 && i === was) page.app.act({ turn: i })
            }
        }
    }

    // The tools: Undo, Hint, the puzzle's level and day, and the reason of the last hint.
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
            text: !page.v ? "" : page.v.hint >= 0 ? "Hint, the framed piece: " + page.v.why
                : (page.v.day !== "" ? "Today's puzzle, " : "") + (page.levelNames[page.v.level] || "")
                  + ". Mistakes: " + page.v.mistakes + "."
        }
    }

    EndCard {
        app: page.app
        result: page.done ? "win" : ""
        winWord: "Solved"
        text: !page.v ? "" : "One net connects all " + page.n * page.n + " pieces. "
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
            id: sz; width: parent.width; u: page.u; title: "Size"; value: 5
            options: [[5, "5 × 5"], [7, "7 × 7"], [9, "9 × 9"]]
        }
        Choice {
            id: lv; width: parent.width; u: page.u; title: "Level"; value: "easy"
            options: [["easy", Levels.name(1, 3)], ["medium", Levels.name(2, 3)], ["hard", Levels.name(3, 3)]]
        }
        Choice {
            id: which; width: parent.width; u: page.u; title: "Puzzle"; value: false
            options: [[false, "A new one"], [true, "Today's: the same all day"]]
        }
    }
}
