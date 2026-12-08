import QtQuick
import "../../shell"

// Sudoku. Tap a cell, then a number. "Notes" makes the numbers small notes. Given numbers are bold black serif,
// your numbers plain (blue with colour on); a corner marks a number that repeats (red); a wrong number is crossed
// out (red): at once with "Show wrong entries" on, else after Check. Cells with the chosen cell's number get a
// light fill (yellow). Hint fills the chosen cell, or the cell a person would find next; Undo takes it back.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    property int sel: -1
    property bool notes: false

    readonly property int barH: Math.round((Theme.touch + 40) * u)
    readonly property int padH: Math.round(380 * u)
    readonly property int cell: land
        ? Math.floor(Math.min(height - barH - 40 * u, width - 700 * u) / 9)
        : Math.floor(Math.min(width - 60 * u, height - barH - padH - 60 * u) / 9)

    // Wrong numbers that show: all mistakes with Prefs.markWrong, else only after Check.
    readonly property var wrongs: !v ? [] : (Prefs.markWrong ? v.mistakes : v.wrong)
    readonly property int selVal: sel >= 0 ? val(sel) : 0
    onVChanged: if (v && v.hint >= 0) sel = v.hint
    function val(i) { return !v ? 0 : (v.givens[i] || v.cells[i]) }
    function press(n) {
        if (!v || sel < 0 || v.givens[sel] !== 0 || v.solved) return
        if (notes && n > 0 && v.cells[sel] === 0) app.act({ note: { I: sel, N: n } })
        else app.act({ set: { I: sel, N: v.cells[sel] === n ? 0 : n } })
    }

    Bar {
        id: bar
        app: page.app; title: "Sudoku"; width: parent.width
        status: !page.v ? "" : page.v.status + (page.v.hints > 0 ? " Hints: " + page.v.hints + "." : "")
            + (Prefs.markWrong && page.v.mistakes.length > 0 && !page.v.checked ? " Wrong: " + page.v.mistakes.length + "." : "")
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Item {
        id: grid
        width: 9 * page.cell; height: width
        x: page.land ? Math.round(30 * page.u) : Math.round((page.width - width) / 2)
        y: bar.height + Math.round(page.land ? (page.height - bar.height - height) / 2 : 30 * page.u)
        Repeater {
            model: 81
            Item {
                id: c
                readonly property int at: index // the cell, for the notes inside (their own index is the note)
                readonly property int n: page.val(index)
                readonly property bool given: !!page.v && page.v.givens[index] !== 0
                readonly property bool wrong: page.wrongs.indexOf(index) >= 0
                // The same number as the chosen cell: drawn after the touch, in colour.
                readonly property bool same: Theme.on && page.app.calm && n !== 0 && n === page.selVal && page.sel !== index
                x: (index % 9) * page.cell; y: Math.floor(index / 9) * page.cell
                width: page.cell; height: page.cell
                Rectangle {
                    anchors.fill: parent
                    color: page.sel === index ? Theme.selectFill : c.same ? Theme.lastFill : Theme.paper
                    border.width: 1; border.color: Theme.grey2
                }
                Label {
                    anchors.centerIn: parent
                    visible: c.n !== 0
                    font.family: c.given ? Theme.serif : Theme.sans
                    font.bold: c.given
                    font.pixelSize: Math.round(page.cell * 0.62)
                    color: c.given ? Theme.ink : c.wrong ? Theme.bad : Theme.own
                    text: c.n
                }
                // Notes: a small 3 x 3 of numbers.
                Grid {
                    visible: c.n === 0 && !!page.v && page.v.notes[index] !== 0
                    anchors.centerIn: parent
                    columns: 3
                    Repeater {
                        model: 9
                        Label {
                            width: Math.floor(page.cell / 3.3); height: width
                            horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                            font.pixelSize: Math.round(page.cell * 0.24)
                            color: Theme.ink
                            text: page.v && (page.v.notes[c.at] & (1 << (index + 1))) ? index + 1 : ""
                        }
                    }
                }
                // A repeated number: a black corner.
                Canvas {
                    visible: !!page.v && page.v.clash.indexOf(index) >= 0
                    width: Math.round(page.cell * 0.28); height: width
                    anchors.right: parent.right; anchors.top: parent.top
                    property color fill: Theme.bad
                    readonly property string look: fill + " " + width + "x" + height
                    onLookChanged: requestPaint()
                    onPaint: { const g = getContext("2d"); g.reset(); g.fillStyle = fill; g.beginPath(); g.moveTo(0, 0); g.lineTo(width, 0); g.lineTo(width, height); g.closePath(); g.fill() }
                }
                // A wrong number: a heavy diagonal line.
                Rectangle {
                    visible: c.wrong
                    anchors.centerIn: parent; width: page.cell * 1.1; height: Math.round(8 * page.u)
                    rotation: -45; color: Theme.bad
                }
                // The chosen cell: a heavy frame, black while the finger is down, then blue.
                Rectangle {
                    visible: page.sel === index
                    anchors.fill: parent; color: "transparent"; border.width: Math.round(8 * page.u)
                    border.color: page.app.calm ? Theme.select : Theme.pressed
                }
            }
        }
        // Box lines.
        Repeater {
            model: 4
            Rectangle { x: index * 3 * page.cell - 3; y: -3; width: 6; height: grid.height + 6; color: Theme.ink }
        }
        Repeater {
            model: 4
            Rectangle { y: index * 3 * page.cell - 3; x: -3; height: 6; width: grid.width + 6; color: Theme.ink }
        }
        MouseArea {
            anchors.fill: parent
            onPressed: (m) => {
                const i = Math.floor(m.y / page.cell) * 9 + Math.floor(m.x / page.cell)
                if (i >= 0 && i < 81) page.sel = i
            }
        }
    }

    // The number keys and the tools.
    Item {
        id: pad
        x: page.land ? grid.x + grid.width + Math.round(50 * page.u) : Math.round(30 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : grid.y + grid.height + Math.round(40 * page.u)
        width: page.land ? page.width - x - Math.round(30 * page.u) : page.width - 2 * x
        height: page.land ? page.height - y - Math.round(30 * page.u) : page.height - y - Math.round(20 * page.u)
        Grid {
            id: numKeys
            columns: page.land ? 3 : 9
            spacing: Math.round(14 * page.u)
            readonly property int kw: Math.floor((pad.width - (columns - 1) * spacing) / columns)
            Repeater {
                model: 9
                Btn {
                    width: numKeys.kw; height: Math.round((page.land ? 170 : 140) * page.u); u: page.u
                    textSize: 64
                    quiet: !!page.v && page.v.complete.indexOf(index + 1) >= 0
                    text: index + 1
                    keys: "" + (index + 1)
                    onClicked: page.press(index + 1)
                }
            }
        }
        Flow {
            anchors.top: numKeys.bottom; anchors.topMargin: Math.round(24 * page.u)
            width: pad.width
            spacing: Math.round(14 * page.u)
            Btn { u: page.u; text: "Notes"; on: page.notes; onClicked: page.notes = !page.notes }
            Btn { u: page.u; text: "Erase"; onClicked: page.press(0) }
            Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; text: "Check"; visible: !Prefs.markWrong; onClicked: page.app.act({ check: true }) }
            Btn { u: page.u; text: "Hint"; enabled: !!page.v && !page.v.solved; onClicked: page.app.act({ hint: page.sel >= 0 ? page.sel : -1 }) }
        }
    }

    EndCard {
        app: page.app
        result: page.v && page.v.solved ? "win" : ""
        winWord: "Solved"
        text: !page.v ? "" : page.v.hints > 0 ? "With " + page.v.hints + (page.v.hints === 1 ? " hint." : " hints.") : "Without a hint."
        onAgain: { page.sel = -1; page.app.newGame({ level: page.v.level }) }
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New Sudoku"
        onOk: { page.sel = -1; page.app.newGame({ level: lv.value }) }
        Choice { id: lv; width: parent.width; u: page.u; title: "Level"; value: "easy"; options: [["easy", "Easy"], ["medium", "Medium"], ["hard", "Hard"]] }
    }
}
