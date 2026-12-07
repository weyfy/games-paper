import QtQuick
import "../../shell"

// Mines. The switch beside the field picks what a tap does: Open or Flag. Open on a hidden cell opens it; on an
// open number with as many flags round it, it opens the other hidden cells round it. Flag sets or takes a flag.
// Hidden cells are light green (grey with colour off); open cells are white with their number. A flag is a
// banner on a pole (red with colour); a mine is a black disc with spikes, the one that went off on a light red
// (grey) cell with a thick frame. Hint opens one cell the numbers prove safe, framed green (thick black), or takes a wrong flag away.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int gw: v ? v.w : 9
    readonly property int gh: v ? v.h : 9
    readonly property int toolsW: land ? Math.round(440 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(230 * u)
    readonly property int cell: Math.min(Math.round(170 * u),
        Math.floor((width - toolsW - 60 * u) / gw),
        Math.floor((height - bar.height - toolsH - 60 * u) / gh))
    property string mode: "open" // what a tap does: open or flag
    property int down: -1        // the cell under the finger
    readonly property bool done: !!v && (v.won || v.lost)

    function numColour(c) {
        if (!Theme.on) return Theme.ink
        return ({ "1": Theme.blue, "2": Theme.green, "3": Theme.red, "4": Theme.violet })[c] || Theme.ink
    }
    function tap(i) {
        if (!v || done) return
        const c = v.cells[i]
        if (mode === "flag") { page.app.act({ flag: i }); return }
        if (c === "f") { page.app.notice("A flag guards this cell. Switch to Flag to take it away."); return }
        page.app.act({ open: i })
    }

    Bar {
        id: bar
        app: page.app; title: "Mines"; width: parent.width
        status: !page.v ? "" : page.v.status + (page.v.hint >= 0 ? " Hint: the framed cell." : "")
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Rectangle {
        id: board
        width: page.gw * page.cell + 2 * Theme.outline; height: page.gh * page.cell + 2 * Theme.outline
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.ink
        Repeater {
            model: page.gw * page.gh
            Rectangle {
                id: sq
                readonly property string c: page.v ? page.v.cells[index] : "."
                readonly property bool hidden: c === "." || c === "f" || c === "x"
                readonly property bool isMine: c === "*" || c === "!"
                readonly property bool isFlag: c === "f" || c === "x"
                readonly property bool pressedHere: page.down === index && !page.app.calm
                x: Theme.outline + (index % page.gw) * page.cell
                y: Theme.outline + Math.floor(index / page.gw) * page.cell
                width: page.cell; height: page.cell
                color: Theme.ink // the grid line between cells
                Rectangle {
                    // The face of the cell, one line inside, with round corners.
                    x: Theme.line; y: Theme.line
                    width: parent.width - 2 * Theme.line; height: parent.height - 2 * Theme.line
                    antialiasing: true; radius: Math.round(page.cell * 0.12)
                    color: sq.pressedHere ? Theme.pressed
                        : sq.c === "!" ? Theme.badFill
                        : sq.hidden ? (Theme.on ? Theme.mint : Theme.grey1) : Theme.paper
                    border.width: sq.c === "!" ? Math.max(7, Math.round(page.cell * 0.08))
                        : page.v && page.v.hint === index ? Math.max(7, Math.round(page.cell * 0.09)) : 0
                    border.color: sq.c === "!" ? Theme.bad : Theme.good
                }
                // An open number.
                Label {
                    visible: sq.c >= "1" && sq.c <= "8"
                    anchors.centerIn: parent
                    font.bold: true; font.pixelSize: Math.round(page.cell * 0.56)
                    color: page.numColour(sq.c); text: sq.c
                }
                // A flag: a pole, a foot and a banner.
                Item {
                    visible: sq.isFlag
                    readonly property int s: Math.round(page.cell * 0.62)
                    width: s; height: s
                    x: Math.round((page.cell - s) / 2); y: Math.round((page.cell - s) / 2)
                    Rectangle { x: Math.round(parent.s * 0.30); y: 0; width: Math.max(4, Math.round(parent.s * 0.09)); height: parent.s; color: Theme.ink }
                    Rectangle { x: Math.round(parent.s * 0.12); y: parent.s - height; width: Math.round(parent.s * 0.62); height: Math.max(4, Math.round(parent.s * 0.1)); color: Theme.ink; radius: 2; antialiasing: true }
                    Rectangle {
                        x: Math.round(parent.s * 0.30); y: 0
                        width: Math.round(parent.s * 0.62); height: Math.round(parent.s * 0.44)
                        color: Theme.on ? Theme.bad : Theme.ink; border.width: Theme.line; border.color: Theme.ink
                        radius: Math.round(parent.s * 0.06); antialiasing: true
                    }
                }
                // A wrong flag at the end: a cross over it.
                Sign {
                    visible: sq.c === "x"
                    anchors.centerIn: parent; width: Math.round(page.cell * 0.8); height: width
                    kind: "cross"; colour: Theme.bad
                }
                // A mine: a disc with spikes, a white spot.
                Item {
                    visible: sq.isMine
                    anchors.centerIn: parent; width: Math.round(page.cell * 0.7); height: width
                    Sign { anchors.fill: parent; kind: "plus" }
                    Sign { anchors.centerIn: parent; width: Math.round(parent.width * 0.82); height: width; kind: "cross" }
                    Rectangle {
                        anchors.centerIn: parent; width: Math.round(parent.width * 0.62); height: width; radius: width / 2
                        antialiasing: true; color: Theme.ink
                        Rectangle {
                            x: Math.round(parent.width * 0.22); y: x; width: Math.round(parent.width * 0.24); height: width
                            radius: width / 2; antialiasing: true; color: Theme.paper
                        }
                    }
                }
            }
        }
        MouseArea {
            anchors.fill: parent; anchors.margins: Theme.outline
            enabled: !!page.v && !page.done
            function cellAt(m) {
                const c = Math.floor(m.x / page.cell), r = Math.floor(m.y / page.cell)
                return c >= 0 && c < page.gw && r >= 0 && r < page.gh ? r * page.gw + c : -1
            }
            onPressed: (m) => page.down = cellAt(m)
            onCanceled: page.down = -1
            onReleased: (m) => {
                const i = cellAt(m), was = page.down
                page.down = -1
                if (i >= 0 && i === was) page.tap(i)
            }
        }
    }

    // The tools: the switch Open / Flag, the count of mines left, Undo and Hint.
    Item {
        id: tools
        x: page.land ? page.width - page.toolsW : Math.round(30 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : page.height - page.toolsH + Math.round(16 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        // The switch: two halves of one frame; the chosen half is filled black.
        Rectangle {
            id: modeSwitch
            width: page.land ? tools.width : Math.round(620 * page.u); height: Math.round(120 * page.u)
            radius: Math.round(16 * page.u); antialiasing: true
            color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
            Repeater {
                model: [["open", "Open"], ["flag", "Flag"]]
                Rectangle {
                    readonly property bool on: page.mode === modelData[0]
                    x: Theme.outline + index * Math.floor((modeSwitch.width - 2 * Theme.outline) / 2)
                    y: Theme.outline
                    width: Math.floor((modeSwitch.width - 2 * Theme.outline) / 2); height: modeSwitch.height - 2 * Theme.outline
                    radius: Math.round(12 * page.u); antialiasing: true
                    color: on ? Theme.ink : Theme.paper
                    Row {
                        anchors.centerIn: parent
                        spacing: Math.round(16 * page.u)
                        // The sign of the mode: an open square, or a small flag.
                        Item {
                            width: Math.round(48 * page.u); height: width; anchors.verticalCenter: parent.verticalCenter
                            Rectangle {
                                visible: index === 0
                                anchors.fill: parent; radius: Math.round(8 * page.u); antialiasing: true
                                color: Theme.paper; border.width: Theme.outline; border.color: parent.parent.parent.on ? Theme.paper : Theme.ink
                            }
                            Rectangle { visible: index === 1; x: Math.round(parent.width * 0.25); width: Math.round(6 * page.u); height: parent.height; color: parent.parent.parent.on ? Theme.paper : Theme.ink }
                            Rectangle {
                                visible: index === 1; x: Math.round(parent.width * 0.25); width: Math.round(parent.width * 0.65); height: Math.round(parent.height * 0.5)
                                radius: Math.round(4 * page.u); antialiasing: true
                                color: Theme.on ? Theme.bad : (parent.parent.parent.on ? Theme.paper : Theme.ink)
                                border.width: Theme.line; border.color: parent.parent.parent.on ? Theme.paper : Theme.ink
                            }
                        }
                        Label {
                            anchors.verticalCenter: parent.verticalCenter
                            font.bold: true; font.pixelSize: Math.round(Theme.big * page.u)
                            color: parent.parent.on ? Theme.paper : Theme.ink; text: modelData[1]
                        }
                    }
                    MouseArea { anchors.fill: parent; onClicked: page.mode = modelData[0] }
                }
            }
        }
        Label {
            id: leftLabel
            x: page.land ? 0 : modeSwitch.width + Math.round(40 * page.u)
            y: page.land ? modeSwitch.height + Math.round(30 * page.u) : Math.round((modeSwitch.height - height) / 2)
            font.bold: true; font.pixelSize: Math.round(Theme.big * page.u)
            text: page.v ? "Mines left: " + page.v.left : ""
        }
        Flow {
            x: page.land ? 0 : leftLabel.x + leftLabel.width + Math.round(40 * page.u)
            y: page.land ? leftLabel.y + leftLabel.height + Math.round(40 * page.u) : Math.round((modeSwitch.height - Math.round(Theme.touch * page.u)) / 2)
            width: page.land ? tools.width : tools.width - x
            spacing: Math.round(20 * page.u)
            Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; text: "Hint"; enabled: !!page.v && page.v.started && !page.done; onClicked: page.app.act({ hint: true }) }
        }
    }

    EndCard {
        app: page.app
        result: !page.v ? "" : page.v.won ? "win" : page.v.lost ? "loss" : ""
        winWord: "Field cleared"
        lossWord: "A mine went off"
        text: !page.v ? "" : page.v.lost ? "Undo takes the tap back. Look at the board to see the mines."
            : (page.v.hints > 0 ? "With " + page.v.hints + (page.v.hints === 1 ? " hint" : " hints") : "Without a hint")
              + (page.v.undos > 0 ? " and " + page.v.undos + (page.v.undos === 1 ? " undo." : " undos.") : ".")
        onAgain: page.app.newGame({ size: page.v.size })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New field"
        onOk: { page.mode = "open"; page.app.newGame({ size: sz.value }) }
        onVisibleChanged: if (visible && page.v) sz.value = page.v.size
        Choice {
            id: sz; width: parent.width; u: page.u; title: "Size"; value: "small"
            options: [["small", "Small: 9 × 9, 10 mines"], ["medium", "Medium: 12 × 12, 24 mines"], ["large", "Large: 16 × 14, 44 mines"]]
        }
    }
}
