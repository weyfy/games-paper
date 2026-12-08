import QtQuick
import "../../shell"

// Dominosa. A tap on a number chooses it (a blue frame, thick black with colour off); a tap on a neighbour lays a
// domino on the two, or takes it away when it lies there. A laid domino is a white bar with a black frame round
// its two numbers; one that lies twice is light red (grey) with a thick red (black) frame and a cross between its
// numbers. The list of the set at the side shows each domino found with a thick frame and light green fill.
// Hint frames one number green (thick black) and says why. Each number, domino and list entry reads its own
// entry of the view: only what changed draws again (docs/refresh.md).
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int rows: v ? v.rows : 5
    readonly property int cols: v ? v.cols : 6
    readonly property int k: v ? v.set : 4
    readonly property int toolsW: land ? Math.round(740 * u) : 0
    readonly property int toolsH: land ? 0 : listH + Math.round(260 * u) // the list, then the buttons with the line beside them
    // The list: upright k+1 rows of entries, as high as wide allows, at most 90 a row. On its side the column is
    // narrow and high: the set stands as a list, 0-0 first, down 2 to 4 columns, with the highest entries the room
    // under the bar allows (above the buttons and four lines of the line under them).
    readonly property int listW: land ? toolsW - Math.round(40 * u) : width - Math.round(80 * u)
    readonly property int gapL: Math.round(10 * u)
    readonly property int kindsN: (k + 1) * (k + 2) / 2
    readonly property int listRoom: height - bar.height - Math.round(80 * u) - 2 * Math.round(24 * u) - tools.height - 4 * sayFont.lineSpacing
    function flowH(c) {
        const r = Math.ceil(kindsN / c)
        return Math.min(Math.round(120 * u), Math.floor((listRoom - (r - 1) * gapL) / r), Math.floor((listW - (c - 1) * gapL) / c * 0.55))
    }
    readonly property int flowCols: [2, 3, 4].reduce((best, c) => flowH(c) >= flowH(best) ? c : best, 2)
    readonly property int flowRows: Math.ceil(kindsN / flowCols)
    readonly property int entryW: land ? Math.floor((listW - (flowCols - 1) * gapL) / flowCols) : Math.floor((listW - k * gapL) / (k + 1))
    readonly property int entryH: land ? flowH(flowCols) : Math.min(Math.round(90 * u), Math.round(entryW * 0.55))
    readonly property int listH: land ? flowRows * entryH + (flowRows - 1) * gapL : (k + 1) * entryH + k * gapL
    FontMetrics { id: sayFont; font.family: Theme.sans; font.pixelSize: Math.round(Theme.body * page.u) }
    readonly property int cell: Math.min(Math.round(300 * u),
        Math.floor((width - toolsW - 60 * u) / cols),
        Math.floor((height - bar.height - toolsH - 50 * u) / rows))
    readonly property int hplaces: rows * (cols - 1)
    property int sel: -1  // the chosen number
    property int down: -1 // the number under the finger
    readonly property bool done: !!v && v.solved
    readonly property var levelNames: ({ easy: Levels.name(1, 2), hard: Levels.name(2, 2) })
    readonly property var setNames: ({ 3: "Double three", 4: "Double four", 6: "Double six" })
    onVChanged: if (!v || v.solved) sel = -1
    // The line under the board: the hint's reason, or the puzzle and the mistakes.
    readonly property string say: !v ? "" : v.hint >= 0 ? "Hint, the framed number: " + v.why
        : (v.day !== "" ? "Today's puzzle, " : "") + (setNames[v.set] || "") + ", " + (levelNames[v.level] || "") + ". Mistakes: " + v.mistakes + "."

    // The place of two cells side by side, or -1.
    function placeOf(a, b) {
        if (a > b) { const t = a; a = b; b = t }
        if (b === a + 1 && a % cols !== cols - 1) return Math.floor(a / cols) * (cols - 1) + a % cols
        if (b === a + cols) return hplaces + a
        return -1
    }
    function tap(i) {
        if (!v || done) return
        if (sel < 0 || sel === i) { sel = sel === i ? -1 : i; return }
        const q = placeOf(sel, i)
        if (q < 0) { sel = i; return }
        sel = -1
        app.act({ pair: q })
    }

    Bar {
        id: bar
        app: page.app; title: "Dominosa"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Rectangle {
        id: board
        width: page.cols * page.cell + 2 * Theme.outline; height: page.rows * page.cell + 2 * Theme.outline
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.grey1
        radius: Math.round(12 * page.u); antialiasing: true
        border.width: Theme.outline; border.color: Theme.ink
        // The laid dominoes: a bar round two numbers.
        Repeater {
            model: page.v ? page.v.marks.length : 0
            Rectangle {
                readonly property bool on: page.v.marks[index] === 1
                readonly property bool twice: page.v.twice[index]
                readonly property bool across: index < page.hplaces
                readonly property int a: across ? Math.floor(index / (page.cols - 1)) * page.cols + index % (page.cols - 1) : index - page.hplaces
                readonly property int gap: Math.round(page.cell * 0.06)
                visible: on
                x: Theme.outline + (a % page.cols) * page.cell + gap
                y: Theme.outline + Math.floor(a / page.cols) * page.cell + gap
                width: (across ? 2 : 1) * page.cell - 2 * gap
                height: (across ? 1 : 2) * page.cell - 2 * gap
                radius: Math.round(page.cell * 0.2); antialiasing: true
                color: twice ? Theme.badFill : Theme.paper
                border.width: twice ? Math.max(8, Math.round(page.cell * 0.07)) : Math.max(4, Math.round(page.cell * 0.035))
                border.color: twice ? Theme.bad : Theme.ink
                // The line between the two halves.
                Rectangle {
                    color: parent.border.color
                    x: parent.across ? Math.round(parent.width / 2 - width / 2) : Math.round(parent.width * 0.2)
                    y: parent.across ? Math.round(parent.height * 0.2) : Math.round(parent.height / 2 - height / 2)
                    width: parent.across ? Theme.line * 2 : Math.round(parent.width * 0.6)
                    height: parent.across ? Math.round(parent.height * 0.6) : Theme.line * 2
                }
                Sign {
                    visible: parent.twice
                    width: Math.round(page.cell * 0.26); height: width
                    x: Math.round(parent.width / 2 - width / 2); y: Math.round(parent.height / 2 - height / 2)
                    kind: "cross"; colour: Theme.bad
                }
            }
        }
        // The numbers.
        Repeater {
            model: page.rows * page.cols
            Item {
                id: sq
                x: Theme.outline + (index % page.cols) * page.cell
                y: Theme.outline + Math.floor(index / page.cols) * page.cell
                width: page.cell; height: page.cell
                Rectangle {
                    readonly property bool chosen: page.sel === index
                    readonly property bool hinted: !!page.v && page.v.hint === index
                    anchors.centerIn: parent
                    width: Math.round(page.cell * 0.66); height: width; radius: Math.round(width * 0.2); antialiasing: true
                    visible: chosen || hinted || (page.down === index && !page.app.calm)
                    color: page.down === index && !page.app.calm ? Theme.pressed : Theme.paper
                    border.width: Math.max(7, Math.round(page.cell * 0.07))
                    border.color: chosen ? Theme.select : Theme.good
                }
                Label {
                    anchors.centerIn: parent
                    font.bold: true; font.pixelSize: Math.round(page.cell * 0.46)
                    color: page.down === index && !page.app.calm ? Theme.paper : Theme.ink
                    text: page.v ? page.v.nums[index] : ""
                }
            }
        }
        MouseArea {
            anchors.fill: parent; anchors.margins: Theme.outline
            enabled: !!page.v && !page.done
            function at(m) {
                const c = Math.floor(m.x / page.cell), r = Math.floor(m.y / page.cell)
                return c >= 0 && c < page.cols && r >= 0 && r < page.rows ? r * page.cols + c : -1
            }
            onPressed: (m) => page.down = at(m)
            onCanceled: page.down = -1
            onReleased: (m) => {
                const i = at(m), was = page.down
                page.down = -1
                if (i >= 0 && i === was) page.tap(i)
            }
        }
    }

    Column {
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : board.y + board.height + Math.round(30 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        spacing: Math.round(24 * page.u)
        // The set: upright row a holds a-a to a-k, each under its high number; on its side a list down the columns.
        Item {
            width: page.listW; height: page.listH
            Repeater {
                model: page.v ? page.v.kinds.length : 0
                Rectangle {
                    readonly property var kd: page.v.kinds[index]
                    readonly property int step: page.entryW + Math.round(10 * page.u)
                    x: page.land ? Math.floor(index / page.flowRows) * step : kd.b * step
                    y: (page.land ? index % page.flowRows : kd.a) * (page.entryH + page.gapL)
                    width: page.entryW; height: page.entryH
                    radius: Math.round(height * 0.25); antialiasing: true
                    color: kd.count > 1 ? Theme.badFill : kd.count === 1 ? Theme.goodFill : Theme.paper
                    border.width: kd.count > 0 ? Math.max(5, Math.round(6 * page.u)) : Theme.line
                    border.color: kd.count > 1 ? Theme.bad : kd.count === 1 ? Theme.ink : Theme.grey2
                    Label {
                        anchors.centerIn: parent
                        font.bold: kd.count > 0; font.pixelSize: Math.round(parent.height * 0.5)
                        color: kd.count > 0 ? Theme.ink : Theme.grey3
                        text: kd.a + " " + kd.b + (kd.count > 1 ? " ×" + kd.count : "")
                    }
                    Rectangle { // the line between the halves
                        visible: kd.count < 2
                        anchors.centerIn: parent; width: Theme.line; height: Math.round(parent.height * 0.5)
                        color: kd.count > 0 ? Theme.ink : Theme.grey2
                    }
                }
            }
        }
        Row {
            id: tools
            spacing: Math.round(24 * page.u)
            Btn { id: undoBtn; u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: { page.sel = -1; page.app.act({ undo: true }) } }
            Btn { id: hintBtn; u: page.u; text: "Hint"; enabled: !!page.v && !page.done; onClicked: { page.sel = -1; page.app.act({ hint: true }) } }
            // Upright the line stands beside the buttons, so the board keeps its room.
            Label {
                visible: !page.land
                width: page.listW - undoBtn.width - hintBtn.width - 2 * tools.spacing
                anchors.verticalCenter: parent.verticalCenter
                wrapMode: Text.Wrap; maximumLineCount: 3
                font.pixelSize: Math.round(Theme.body * page.u)
                text: page.say
            }
        }
        Label {
            visible: page.land
            width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 4
            font.pixelSize: Math.round(Theme.body * page.u)
            text: page.say
        }
    }

    EndCard {
        app: page.app
        result: page.done ? "win" : ""
        winWord: "Solved"
        text: !page.v ? "" : "All " + page.v.kinds.length + " dominoes found. "
            + (page.v.mistakes === 0 ? "No mistake." : page.v.mistakes === 1 ? "One mistake." : page.v.mistakes + " mistakes.")
            + (page.v.hints > 0 ? " Hints count as mistakes." : "")
        onAgain: page.app.newGame({ set: page.v.set, level: page.v.level })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New puzzle"
        onOk: { page.sel = -1; page.app.newGame({ set: st.value, level: lv.value, today: which.value }) }
        onVisibleChanged: if (visible && page.v) { st.value = page.v.set; lv.value = page.v.level }
        Choice {
            id: st; width: parent.width; u: page.u; title: "Set"; value: 4
            options: [[3, "Double three: 10 dominoes"], [4, "Double four: 15"], [6, "Double six: 28"]]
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
