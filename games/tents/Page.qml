import QtQuick
import "../../shell"

// Tents. The two buttons Tent and Grass pick what a tap does; a second tap of the same kind takes the mark away.
// A tree is a round crown (light green with colour) on a black trunk; a tent is a black triangle with a white
// door; grass is a small grey dot. Tents that touch stand on light red (grey) with a thick red (black) frame and
// a cross. The numbers above and left say how many tents each column and row holds: a number whose line has
// that many tents gets a light green box (grey) and a check; one with too many a light red box with a thick
// frame. Hint marks one cell, framed green (thick black), and says why. Each cell and number reads its own entry
// of the view: only what changed draws again (docs/refresh.md).
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int n: v ? v.size : 6
    readonly property int toolsW: land ? Math.round(480 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(300 * u)
    readonly property int cell: Math.min(Math.round(240 * u),
        Math.floor((width - toolsW - 60 * u) / (n + 1)),
        Math.floor((height - bar.height - toolsH - 50 * u) / (n + 1)))
    property string mode: "tent"
    property int down: -1
    readonly property bool done: !!v && v.solved
    readonly property var levelNames: ({ easy: Levels.name(1, 3), medium: Levels.name(2, 3), hard: Levels.name(3, 3) })

    Bar {
        id: bar
        app: page.app; title: "Tents"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    // A count of a row or a column: plain, met (a check), or over (a thick frame).
    component Count: Rectangle {
        property int want: 0
        property int have: 0
        readonly property bool met: have === want
        readonly property bool over: have > want
        width: Math.round(page.cell * 0.8); height: width
        radius: Math.round(width * 0.22); antialiasing: true
        color: over ? Theme.badFill : met ? Theme.goodFill : Theme.paper
        border.width: over ? Math.max(7, Math.round(page.cell * 0.07)) : 0
        border.color: Theme.bad
        Label {
            anchors.centerIn: parent
            font.bold: true; font.pixelSize: Math.round(page.cell * 0.46)
            color: parent.met ? Theme.grey3 : Theme.ink; text: parent.want
        }
        Sign {
            visible: parent.met
            x: Math.round(parent.width * 0.62); y: Math.round(parent.height * 0.6)
            width: Math.round(parent.width * 0.34); height: width
            kind: "check"; colour: Theme.good
        }
    }

    Item {
        id: board
        readonly property int gx: page.cell // the grid starts right of the row counts
        readonly property int gy: page.cell // and below the column counts
        width: (page.n + 1) * page.cell + 2 * Theme.outline; height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        Repeater {
            model: page.n
            Count {
                x: board.gx + Theme.outline + index * page.cell + Math.round((page.cell - width) / 2)
                y: Math.round((page.cell - height) / 2)
                want: page.v ? page.v.cols[index] : 0
                have: page.v ? page.v.colHave[index] : 0
            }
        }
        Repeater {
            model: page.n
            Count {
                x: Math.round((page.cell - width) / 2)
                y: board.gy + Theme.outline + index * page.cell + Math.round((page.cell - height) / 2)
                want: page.v ? page.v.rows[index] : 0
                have: page.v ? page.v.rowHave[index] : 0
            }
        }
        Rectangle {
            id: grid
            x: board.gx; y: board.gy
            width: page.n * page.cell + 2 * Theme.outline; height: width
            color: Theme.ink
            radius: Math.round(12 * page.u); antialiasing: true
            Repeater {
                model: page.n * page.n
                Item {
                    id: sq
                    readonly property int c: page.v ? page.v.cells[index] : 0
                    readonly property bool touch: c === 1 && !!page.v && page.v.touch.indexOf(index) >= 0
                    x: Theme.outline + (index % page.n) * page.cell
                    y: Theme.outline + Math.floor(index / page.n) * page.cell
                    width: page.cell; height: page.cell
                    Rectangle {
                        x: 1; y: 1; width: parent.width - 2; height: parent.height - 2
                        antialiasing: true; radius: Math.round(page.cell * 0.1)
                        color: page.down === index && !page.app.calm ? Theme.pressed : sq.touch ? Theme.badFill : Theme.paper
                        border.width: sq.touch ? Math.max(7, Math.round(page.cell * 0.07))
                            : page.v && page.v.hint === index ? Math.max(8, Math.round(page.cell * 0.09)) : 0
                        border.color: sq.touch ? Theme.bad : Theme.good
                    }
                    // Grass: a small grey dot.
                    Sign {
                        visible: sq.c === 2
                        anchors.centerIn: parent; width: Math.round(page.cell * 0.2); height: width
                        kind: "dot"; colour: Theme.grey3
                    }
                    // A tree: a trunk and a round crown of three discs.
                    Item {
                        visible: sq.c === 3
                        anchors.centerIn: parent
                        width: Math.round(page.cell * 0.74); height: width
                        Rectangle {
                            x: Math.round(parent.width * 0.42); y: Math.round(parent.height * 0.5)
                            width: Math.round(parent.width * 0.16); height: Math.round(parent.height * 0.5)
                            color: Theme.ink
                        }
                        Repeater {
                            model: [[0.06, 0.2, 0.5], [0.44, 0.2, 0.5], [0.2, 0.0, 0.6]]
                            Rectangle {
                                x: Math.round(modelData[0] * parent.width); y: Math.round(modelData[1] * parent.height)
                                width: Math.round(modelData[2] * parent.width); height: width; radius: width / 2
                                antialiasing: true; color: Theme.goodFill
                                border.width: Math.max(3, Math.round(page.cell * 0.035)); border.color: Theme.ink
                            }
                        }
                        // The crown's inside over the inner lines of its three discs.
                        Rectangle {
                            x: Math.round(parent.width * 0.2); y: Math.round(parent.height * 0.24)
                            width: Math.round(parent.width * 0.6); height: Math.round(parent.height * 0.3); radius: height / 2
                            antialiasing: true; color: Theme.goodFill
                        }
                    }
                    // A tent: a triangle with a door, on a ground line.
                    Item {
                        id: tent
                        visible: sq.c === 1
                        readonly property int w: Math.round(page.cell * 0.7)
                        readonly property int h: Math.round(page.cell * 0.56) // taller than a flat half square
                        readonly property int ground: Math.max(4, Math.round(page.cell * 0.05))
                        anchors.horizontalCenter: parent.horizontalCenter
                        y: Math.round((page.cell - h - ground) / 2)
                        width: w; height: h + ground
                        Item {
                            width: tent.w; height: Math.round(tent.w / 2); clip: true
                            transform: Scale { yScale: tent.h / Math.round(tent.w / 2) }
                            Rectangle {
                                width: Math.round(tent.w / Math.SQRT2); height: width
                                x: Math.round((tent.w - width) / 2); y: Math.round(tent.w / 2 - width / 2)
                                rotation: 45; antialiasing: true; color: Theme.ink
                            }
                            Item {
                                width: Math.round(tent.w * 0.4); height: Math.round(width / 2); clip: true
                                x: Math.round((tent.w - width) / 2); y: parent.height - height
                                Rectangle {
                                    width: Math.round(parent.width / Math.SQRT2); height: width
                                    x: Math.round((parent.width - width) / 2); y: Math.round(parent.width / 2 - width / 2)
                                    rotation: 45; antialiasing: true; color: sq.touch ? Theme.badFill : Theme.paper
                                }
                            }
                        }
                        Rectangle {
                            y: tent.h - Math.round(tent.ground / 2); x: -Math.round(page.cell * 0.04)
                            width: tent.w + Math.round(page.cell * 0.08); height: tent.ground
                            radius: height / 2; antialiasing: true; color: Theme.ink
                        }
                    }
                    Sign {
                        visible: sq.touch
                        x: Math.round(page.cell * 0.66); y: Math.round(page.cell * 0.66)
                        width: Math.round(page.cell * 0.24); height: width
                        kind: "cross"; colour: Theme.bad
                    }
                    Clean { look: String(sq.c) }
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
                    if (i < 0 || i !== was) return
                    if (page.v.cells[i] === 3) { page.app.notice("A tree stands there."); return }
                    page.app.act(page.mode === "tent" ? { tent: i } : { grass: i })
                }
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
            Btn { u: page.u; text: "Tent"; on: page.mode === "tent"; onClicked: page.mode = "tent" }
            Btn { u: page.u; text: "Grass"; on: page.mode === "grass"; onClicked: page.mode = "grass" }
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
        text: !page.v ? "" : "Every tree has its tent. "
            + (page.v.mistakes === 0 ? "No mistake." : page.v.mistakes === 1 ? "One mistake." : page.v.mistakes + " mistakes.")
            + (page.v.hints > 0 ? " Hints count as mistakes." : "")
        onAgain: page.app.newGame({ size: page.v.size, level: page.v.level })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New puzzle"
        onOk: { page.mode = "tent"; page.app.newGame({ size: sz.value, level: lv.value, today: which.value }) }
        onVisibleChanged: if (visible && page.v) { sz.value = page.v.size; lv.value = page.v.level }
        Choice {
            id: sz; width: parent.width; u: page.u; title: "Size"; value: 6
            options: [[6, "6 × 6"], [8, "8 × 8"], [10, "10 × 10"]]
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
