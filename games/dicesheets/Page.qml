import QtQuick
import "../../shell"

// Dice sheets: three dice a round for everyone; tap a die and a free cell of your 4 x 4 sheet to write its
// number. Each full row and column shows its points at its end. Upright the dice stand above the sheet and the
// pattern key below it; on its side the sheet takes the left and the dice, the other player and the key the
// right. At the end both sheets stand side by side. The helper and the room hold every rule (dicesheets.go);
// the other sheet comes in the view only at the end.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property var lk: v && v.link ? v.link : null
    readonly property bool together: !!lk && !!lk.together
    readonly property bool linked: !!v && v.mode === "linked"
    readonly property bool tablet: !!v && v.mode === "tablet"
    readonly property bool over: !!v && v.over
    readonly property bool waiting: !!v && v.in           // I wrote; the other still chooses
    readonly property string other: tablet ? "The tablet" : together ? lk.with : "The other player"
    readonly property string otherShort: tablet ? "Tablet" : together ? lk.with : "Other"
    readonly property var dice: v ? v.dice : [0, 0, 0]
    readonly property var names: ["", "Pair", "Run of 3", "Three alike", "Run of 4", "Four alike"]
    property int die: -1        // the chosen die, 0..2
    property int cell: -1       // the chosen cell, 0..15
    property int lastCell: -1   // my number of the round: framed until the next roll
    readonly property int round: v ? v.round : 0
    property int seenRound: -1  // the round of the last view: a new round clears the choice
    onVChanged: {
        if (v && v.round !== seenRound) { seenRound = v.round; die = -1; cell = -1; lastCell = -1 }
        pickOne()
    }

    // Three equal dice leave one number: it is chosen at once. It reads the view itself: the bindings above may
    // still hold the last roll while this handler runs.
    function pickOne() {
        if (!v || v.over || v.in || die >= 0) return
        const d = v.dice
        if (d[0] === d[1] && d[1] === d[2]) die = 0
    }
    function tapDie(i) {
        if (!v || over || waiting) return
        die = die === i ? -1 : i
        tryWrite()
    }
    function tapCell(c) {
        if (!v || over || waiting || v.mine.cells[c] !== 0) return
        cell = cell === c ? -1 : c
        tryWrite()
    }
    function tryWrite() {
        if (die < 0 || cell < 0) return
        if (linked && !card.free) { app.notice("Wait: the game room is busy.", false); return }
        lastCell = cell
        app.act({ write: { cell: cell, n: dice[die] } })
        die = -1; cell = -1
    }
    function status() {
        if (!v) return ""
        if (over) return "Sheet full. Your total: " + v.mine.total + "."
        const r = "Round " + (round + 1) + " of 16. "
        if (waiting) return r + "You wrote. " + other + " still chooses."
        if (v.mode === "") return r + "Tap a die, then a free cell."
        return r + (v.otherIn ? other + " wrote." : other + " chooses.") + " Tap a die, then a cell."
    }

    readonly property int margin: Math.round(40 * u)
    readonly property int gap: Math.round(30 * u)

    Bar {
        id: bar
        app: page.app; title: "Dice sheets"; width: parent.width
        status: card.note !== "" ? card.note : page.status()
        Btn { u: page.u; quiet: true; text: "Code"; visible: card.hidden && card.st === "waiting"; onClicked: card.show() }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }
    PointHandler { onActiveChanged: if (active) card.wake() }

    // One sheet: 4 x 4 cells, the row points at the right, the column points below. `open` cells take taps.
    component Sheet4: Item {
        id: sh
        property var s: null           // a sheet of the view: cells, lines, total
        property real cellW: 200
        property bool open: false
        property string title: ""
        readonly property real ptsW: Math.round(cellW * 0.75)   // room for "Four alike" under the points
        readonly property real headH: title === "" ? 0 : Math.round(Theme.big * page.u * 1.6)
        width: 4 * cellW + ptsW
        height: headH + 4 * cellW + ptsW
        Label {
            visible: sh.title !== ""
            width: parent.width; elide: Text.ElideRight
            text: sh.title; font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
        }
        Grid {
            y: sh.headH
            columns: 4
            Repeater {
                model: 16
                Rectangle {
                    readonly property int n: sh.s ? sh.s.cells[index] : 0
                    readonly property bool picked: sh.open && page.cell === index
                    readonly property bool mine: sh.open && page.lastCell === index && n !== 0
                    width: sh.cellW; height: sh.cellW
                    color: picked || tap.pressed ? Theme.selectFill : Theme.paper
                    border.width: picked || mine ? Theme.outline * 2 : Theme.line
                    border.color: picked || mine ? Theme.select : Theme.ink
                    Label {
                        anchors.centerIn: parent; text: parent.n > 0 ? parent.n : ""
                        font.pixelSize: Math.round(sh.cellW * 0.5); font.bold: true
                    }
                    // A free cell shows a small grey dot: a place to write.
                    Rectangle {
                        visible: sh.open && parent.n === 0 && !parent.picked
                        anchors.centerIn: parent; width: Math.round(sh.cellW * 0.08); height: width; radius: width / 2
                        color: Theme.grey2; antialiasing: true
                    }
                    MouseArea { id: tap; anchors.fill: parent; enabled: sh.open && parent.n === 0; onClicked: page.tapCell(index) }
                }
            }
        }
        // Line points: rows at the right, columns below. An open line shows nothing.
        Repeater {
            model: 4
            Pts { cellW: sh.cellW; x: 4 * sh.cellW; y: sh.headH + index * sh.cellW + (sh.cellW - height) / 2; w: sh.ptsW; k: sh.s ? sh.s.lines[index] : -1 }
        }
        Repeater {
            model: 4
            Pts { cellW: sh.cellW; x: index * sh.cellW; y: sh.headH + 4 * sh.cellW + Math.round(sh.cellW * 0.06); w: sh.cellW; k: sh.s ? sh.s.lines[4 + index] : -1 }
        }
        // The total in the corner.
        Label {
            x: 4 * sh.cellW; y: sh.headH + 4 * sh.cellW + Math.round(sh.cellW * 0.06)
            width: sh.ptsW; horizontalAlignment: Text.AlignHCenter
            text: sh.s ? sh.s.total : ""
            font.pixelSize: Math.round(sh.cellW * 0.34); font.bold: true; font.underline: true
        }
    }

// The points of one line and its pattern.
    component Pts: Column {
        id: pt
        property int k: -1
        property real w: 100
        property real cellW: 200
        width: w
        Label {
            width: pt.w; horizontalAlignment: Text.AlignHCenter
            text: pt.k < 0 ? "" : page.v ? page.v.points[pt.k] : ""
            font.pixelSize: Math.round(pt.cellW * 0.3); font.bold: pt.k >= 3
        }
        Label {
            width: pt.w; horizontalAlignment: Text.AlignHCenter; elide: Text.ElideRight
            text: pt.k < 0 ? "" : pt.k === 0 ? "none" : page.names[pt.k]
            font.pixelSize: Math.round(Theme.small * page.u * Math.min(1, pt.cellW / 200)); color: Theme.grey3
        }
    }
    // The three dice of the round.
    component Dice3: Row {
        property real size: 170
        spacing: Math.round(size * 0.3)
        Repeater {
            model: 3
            DieFace {
                size: parent.size
                value: page.over ? 0 : page.dice[index]
                chosen: page.die === index
                pressed: dieTap.pressed
                MouseArea { id: dieTap; anchors.fill: parent; anchors.margins: -Math.round(10 * page.u); onClicked: page.tapDie(index) }
            }
        }
    }

    // The key of the patterns: what a full line can score.
    component Key: Column {
        id: key
        property real w: 600
        property int cols: 1
        spacing: Math.round(8 * page.u)
        Label { text: "A full line scores its best pattern:"; font.pixelSize: Math.round(Theme.body * page.u); font.bold: true; width: key.w; wrapMode: Text.Wrap }
        Grid {
            columns: key.cols; columnSpacing: Math.round(40 * page.u); rowSpacing: Math.round(6 * page.u)
            Repeater {
                model: 5
                Row {
                    spacing: Math.round(14 * page.u)
                    width: Math.floor((key.w - (key.cols - 1) * 40 * page.u) / key.cols)
                    Label { width: Math.round(70 * page.u); horizontalAlignment: Text.AlignRight; text: page.v ? page.v.points[index + 1] : ""; font.pixelSize: Math.round(Theme.body * page.u); font.bold: true }
                    Label { text: page.names[index + 1] + ["  (2 2)", "  (3 4 5)", "  (6 6 6)", "  (1 2 3 4)", "  (5 5 5 5)"][index]; font.pixelSize: Math.round(Theme.body * page.u) }
                }
            }
        }
    }

    // The other player's line in play: a tick when they wrote.
    component OtherLine: Row {
        visible: !!page.v && page.v.mode !== "" && !page.over
        spacing: Math.round(16 * page.u)
        Rectangle {
            width: Math.round(56 * page.u); height: width; radius: Math.round(10 * page.u)
            color: page.v && page.v.otherIn ? Theme.good : Theme.paper
            border.width: Theme.outline; border.color: Theme.ink
            Label { anchors.centerIn: parent; text: page.v && page.v.otherIn ? "✓" : ""; color: Theme.paper; font.bold: true; font.pixelSize: Math.round(Theme.big * page.u) }
        }
        Label {
            anchors.verticalCenter: parent.verticalCenter
            text: !page.v ? "" : page.v.otherIn ? page.other + " wrote this round." : page.other + " chooses."
            font.pixelSize: Math.round(Theme.body * page.u)
        }
    }

    Item {
        id: area
        x: page.margin; y: bar.height + Math.round(24 * page.u)
        width: page.width - 2 * page.margin; height: page.height - y - Math.round(30 * page.u)

        // In play, upright: dice, the other's line, the sheet, the key.
        Column {
            visible: !page.over && !page.land
            width: area.width
            spacing: page.gap
            Dice3 { anchors.horizontalCenter: parent.horizontalCenter; size: Math.round(190 * page.u) }
            OtherLine { anchors.horizontalCenter: parent.horizontalCenter }
            Sheet4 {
                id: upSheet
                anchors.horizontalCenter: parent.horizontalCenter
                s: page.v ? page.v.mine : null; open: !page.waiting
                cellW: Math.floor(Math.min(area.width / 4.75, (area.height - Math.round(190 * page.u) - Math.round(56 * page.u) - 4 * page.gap - Math.round(260 * page.u)) / 4.75))
            }
            Key { anchors.horizontalCenter: parent.horizontalCenter; w: Math.round(1300 * page.u); cols: 2 }
        }

        // In play, on its side: the sheet at the left; dice, the other's line and the key at the right.
        Row {
            visible: !page.over && page.land
            spacing: Math.round(60 * page.u)
            Sheet4 {
                id: sideSheet
                s: page.v ? page.v.mine : null; open: !page.waiting
                // The right column keeps room for three dice in a row.
                cellW: Math.floor(Math.min(area.height, area.width - Math.round(700 * page.u)) / 4.75)
            }
            Column {
                spacing: Math.round(50 * page.u)
                width: area.width - sideSheet.width - Math.round(60 * page.u)
                Dice3 { size: Math.floor(Math.min(180 * page.u, parent.width / 3.7)) }
                OtherLine { }
                Label {
                    width: parent.width; wrapMode: Text.Wrap
                    text: "Round " + (page.round + 1) + " of 16."
                    font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
                }
                Key { w: parent.width; cols: 1 }
            }
        }

        // The end: both sheets (side by side or one above the other), or mine alone with the key.
        Item {
            visible: page.over
            anchors.fill: parent
            readonly property bool two: !!page.v && page.v.mode !== ""
            readonly property real headH: Math.round(Theme.big * page.u * 1.6)
            // Two sheets side by side, or one above the other: whichever gives the larger cells.
            readonly property real cwSide: Math.floor(Math.min((area.width - 2 * page.gap) / 2 / 4.75, (area.height - headH) / 4.75))
            readonly property real cwStack: Math.floor(Math.min(area.width / 4.75, (area.height - 2 * headH - 2 * page.gap) / 9.5))
            readonly property bool stack: two && cwStack > cwSide
            readonly property real cw: two ? Math.max(cwSide, cwStack)
                                           : Math.floor(Math.min(area.width / 4.75, (area.height - 400 * page.u) / 4.75))
            Grid {
                anchors.horizontalCenter: parent.horizontalCenter
                columns: parent.stack ? 1 : 2
                spacing: 2 * page.gap
                Sheet4 { s: page.v ? page.v.mine : null; cellW: parent.parent.cw; title: "You: " + (page.v ? page.v.mine.total : "") }
                Sheet4 { visible: parent.parent.two; s: page.v ? page.v.theirs : null; cellW: parent.parent.cw; title: page.otherShort + ": " + (page.v ? page.v.theirs.total : "") }
            }
            Key { visible: !parent.stack; anchors.bottom: parent.bottom; anchors.horizontalCenter: parent.horizontalCenter; w: Math.round(1300 * page.u); cols: 2 }
        }
    }

    EndCard {
        app: page.app
        result: !page.v || !page.over || (page.lk && page.lk.state === "ended") ? "" : page.v.mode === "" ? "win" : page.v.result
        together: page.together
        winWord: !page.v || page.v.mode === "" ? "Sheet full" : "You win"
        lossWord: page.tablet ? "The tablet wins" : page.together ? page.other + " wins" : "They win"
        againWaits: !page.together && page.linked && !!page.v.again && !page.v.theyAgain
        text: !page.v ? "" : "Your total: " + page.v.mine.total + "."
            + (page.v.mode === "" ? "" : " " + page.otherShort + ": " + page.v.theirs.total + ".")
            + (page.together || !page.linked ? "" : page.v.theyAgain && !page.v.again ? " The other player wants another game."
                : page.v.again && !page.v.theyAgain ? " Waiting for the other player." : "")
        onAgain: page.app.act({ again: true })
    }

    LinkCard { id: card; app: page.app; lk: page.lk; game: "Dice sheets"; onNewGame: newSheet.open() }

    // New: "Who plays?" (shell/WhoSheet.qml). Against the tablet with level "Alone" plays for a record.
    WhoSheet {
        id: newSheet
        app: page.app; game: "dicesheets"; lk: page.lk
        current: page.v && page.v.mode !== "linked" ? "tablet" : ""
        linkOpts: ({ mode: "linked" })
        onStart: (way) => page.app.newGame({ mode: lv.value === 0 ? "alone" : "tablet", level: lv.value })
        Choice {
            id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level"
            value: page.v ? page.v.level : 0
            options: [[0, "Alone"], [1, "1"], [2, "2"], [3, "3"]]
        }
    }
}
