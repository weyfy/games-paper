import QtQuick
import "../../shell"

// Sudoku race: the same puzzle on both sides, against the tablet or linked through the game room with a second
// tablet (v.link, link/remote.go). The helper holds every rule; a view holds only my own grid and the other
// side's count of filled cells. From the top: two count bars (mine blue with colour, theirs grey; each with
// its name and number), the grid as in Sudoku, then the number keys, Notes and Erase.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property var lk: v && v.link ? v.link : null
    readonly property string phase: v && v.phase ? v.phase : ""
    readonly property bool linkedUp: !lk || lk.state === "play" || lk.state === "away"
    readonly property bool tablet: !!v && v.mode === "tablet"
    readonly property string other: tablet ? "the tablet" : lk && lk.together ? lk.with : "the other player"
    // Races won: at a table of two tablets the evening's count from the lobby (each Again is a new table), as in
    // the band; else the game's own.
    readonly property var won: lk && lk.together && lk.wins ? [lk.wins[lk.seat] || 0, lk.wins[1 - lk.seat] || 0] : v ? [v.myWins, v.theirWins] : [0, 0]
    property int sel: -1
    property bool notes: false
    property int round: 0
    onVChanged: if (v && v.round !== round) { round = v.round; sel = -1 }

    readonly property int gap: Math.round(30 * u)
    readonly property int barH: Math.round((Theme.touch + 40) * u)
    readonly property int rowH: Math.round(64 * u)
    readonly property int progH: 2 * rowH + Math.round(16 * u)
    readonly property int padH: Math.round(380 * u)
    readonly property int cell: land
        ? Math.floor(Math.min(height - barH - 40 * u, width - 700 * u) / 9)
        : Math.floor(Math.min(width - 60 * u, height - barH - progH - padH - 100 * u) / 9)

    function val(i) { return !v || !v.givens ? 0 : (v.givens[i] || v.cells[i]) }
    readonly property int selVal: sel >= 0 ? val(sel) : 0
    function press(n) {
        if (!v || !v.givens) return
        if (phase !== "race") { app.notice("The race is over."); return }
        if (!linkedUp) { app.notice("The game has not started yet."); return }
        if (lk && lk.pending) { app.notice("One moment."); return }
        if (sel < 0) { app.notice("Tap a cell first."); return }
        if (v.givens[sel] !== 0) { app.notice("That number is given."); return }
        if (notes && n > 0 && v.cells[sel] === 0) app.act({ note: { i: sel, n: n } })
        else app.act({ set: { i: sel, n: v.cells[sel] === n ? 0 : n } })
    }

    Bar {
        id: bar
        app: page.app; title: "Sudoku race"; width: parent.width
        status: roomCard.busyText !== "" ? roomCard.busyText : page.v && page.v.status ? Theme.namedLine(page.v.status, page.lk && page.lk.together ? page.lk.with : "") : ""
        Btn { u: page.u; quiet: true; text: "Code"; visible: !!page.lk && roomCard.hidden && page.lk.state === "waiting"; onClicked: roomCard.show() }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    // ---- The counts: how many cells each side has filled. The bars hold no numbers of the other grid. ----
    Column {
        id: prog
        visible: page.phase !== ""
        x: page.land ? pad.x : page.gap
        y: bar.height + Math.round(20 * page.u)
        width: page.land ? pad.width : page.width - 2 * page.gap
        spacing: Math.round(16 * page.u)
        Count { who: "You"; n: page.v ? page.v.mine : 0; fill: Theme.own }
        Count { who: page.tablet ? "Tablet" : "Other"; n: page.v ? page.v.theirs : 0; fill: Theme.grey3 }
    }

    component Count: Row {
        id: cr
        property string who
        property int n
        property color fill
        readonly property int total: page.v ? page.v.empty : 0
        spacing: Math.round(20 * page.u)
        height: page.rowH
        Label {
            width: Math.round(150 * page.u); anchors.verticalCenter: parent.verticalCenter
            font.bold: true; font.pixelSize: Math.round(Theme.body * page.u); text: cr.who
        }
        Rectangle {
            id: track
            anchors.verticalCenter: parent.verticalCenter
            width: prog.width - Math.round(150 * page.u) - Math.round(260 * page.u) - 2 * cr.spacing
            height: Math.round(40 * page.u)
            radius: Math.round(height / 2); antialiasing: true
            color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
            Rectangle {
                visible: cr.n > 0
                x: Theme.line; anchors.verticalCenter: parent.verticalCenter
                height: parent.height - 2 * Theme.line
                width: Math.max(height, Math.round((parent.width - 2 * Theme.line) * Math.min(cr.n, cr.total) / Math.max(cr.total, 1)))
                radius: Math.round(height / 2); antialiasing: true
                color: cr.fill
            }
        }
        Label {
            width: Math.round(260 * page.u); anchors.verticalCenter: parent.verticalCenter
            font.pixelSize: Math.round(Theme.body * page.u); text: cr.n + " of " + cr.total
        }
    }

    // ---- The grid: my own numbers and notes on the puzzle ----
    Item {
        id: grid
        visible: page.phase !== ""
        width: 9 * page.cell; height: width
        x: page.land ? Math.round(30 * page.u) : Math.round((page.width - width) / 2)
        y: page.land ? bar.height + Math.round((page.height - bar.height - height) / 2) : prog.y + page.progH + Math.round(40 * page.u)
        Repeater {
            model: 81
            Item {
                id: c
                readonly property int at: index // the cell, for the notes inside (their own index is the note)
                readonly property int n: page.val(index)
                readonly property bool given: !!page.v && !!page.v.givens && page.v.givens[index] !== 0
                readonly property bool wrong: !!page.v && !!page.v.wrong && page.v.wrong.indexOf(index) >= 0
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
                    visible: c.n === 0 && !!page.v && !!page.v.notes && page.v.notes[index] !== 0
                    anchors.centerIn: parent
                    columns: 3
                    Repeater {
                        model: 9
                        Label {
                            width: Math.floor(page.cell / 3.3); height: width
                            horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                            font.pixelSize: Math.round(page.cell * 0.24)
                            color: Theme.ink
                            text: page.v && page.v.notes && (page.v.notes[c.at] & (1 << (index + 1))) ? index + 1 : ""
                        }
                    }
                }
                // A repeated number: a corner.
                Canvas {
                    visible: !!page.v && !!page.v.clash && page.v.clash.indexOf(index) >= 0
                    width: Math.round(page.cell * 0.28); height: width
                    anchors.right: parent.right; anchors.top: parent.top
                    property color fill: Theme.bad
                    readonly property string look: fill + " " + width + "x" + height
                    onLookChanged: requestPaint()
                    onPaint: { const g = getContext("2d"); g.reset(); g.fillStyle = fill; g.beginPath(); g.moveTo(0, 0); g.lineTo(width, 0); g.lineTo(width, height); g.closePath(); g.fill() }
                }
                // A wrong number, after the race: a heavy diagonal line.
                Rectangle {
                    visible: c.wrong
                    anchors.centerIn: parent; width: page.cell * 1.1; height: Math.round(8 * page.u)
                    rotation: -45; color: Theme.bad; antialiasing: true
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

    // ---- The number keys and the tools; after the race, the next race ----
    Item {
        id: pad
        visible: page.phase !== ""
        x: page.land ? grid.x + grid.width + Math.round(50 * page.u) : Math.round(30 * page.u)
        y: page.land ? prog.y + page.progH + Math.round(40 * page.u) : grid.y + grid.height + Math.round(40 * page.u)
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
                    width: numKeys.kw; height: Math.round((page.land ? 150 : 140) * page.u); u: page.u
                    textSize: 64
                    quiet: !!page.v && !!page.v.complete && page.v.complete.indexOf(index + 1) >= 0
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
            Btn { u: page.u; text: "Notes"; on: page.notes; visible: page.phase === "race"; onClicked: page.notes = !page.notes }
            Btn { u: page.u; text: "Erase"; visible: page.phase === "race"; onClicked: page.press(0) }
            Btn {
                u: page.u; strong: enabled; visible: page.phase === "over"
                enabled: !!page.v && !page.v.next && page.linkedUp
                text: "Next race"
                onClicked: page.app.act({ next: true })
            }
            Label {
                visible: page.phase === "over" && !!page.v && page.v.next && !page.v.theyNext
                height: Math.round(Theme.touch * page.u); verticalAlignment: Text.AlignVCenter
                font.pixelSize: Math.round(Theme.body * page.u)
                text: "Waiting for " + page.other + "."
            }
        }
    }

    EndCard {
        app: page.app
        together: !!page.lk && !!page.lk.together
        result: !page.v || page.phase !== "over" || (page.lk && page.lk.state === "ended") ? "" : page.v.result
        winWord: "You win the race"
        lossWord: page.tablet ? "The tablet wins" : page.lk && page.lk.together ? page.other + " wins the race" : "They win the race"
        text: !page.v || !page.v.phase ? "" : (page.v.next && !page.v.theyNext ? "Waiting for " + page.other + ". " : "")
            + "Filled: you " + page.v.mine + ", " + page.other + " " + page.v.theirs + " of " + page.v.empty
            + ". Races won: you " + page.won[0] + ", " + page.other + " " + page.won[1] + "."
        onAgain: {
            // "Try level N?" (shell/EndCard.qml): a new race with the tablet one speed faster, on a puzzle of the
            // same kind. The level here is the tablet's speed (pace); the puzzle's kind stays.
            if (page.app.nextLevel > 0) {
                const n = page.app.nextLevel
                page.app.nextLevel = 0
                page.app.newGame({ mode: "tablet", level: page.v.level, pace: n })
            } else page.app.act({ next: true })
        }
    }

    // New: "Who plays?" and the game's own rows (shell/WhoSheet.qml); two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "sudokurace"; lk: page.lk
        current: page.v && page.v.mode === "tablet" ? "tablet" : ""
        linkOpts: ({ mode: "linked", level: puzzle.value })
        onStart: (way) => page.app.newGame({ mode: way, level: puzzle.value, pace: lv.value })
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level: the tablet's speed"; value: page.v && page.v.pace ? page.v.pace : 2; options: [[1, "1"], [2, "2"], [3, "3"]] }
        Choice {
            id: puzzle; width: parent.width; u: page.u; title: "Puzzle"
            value: page.v && page.v.level ? page.v.level : "easy"
            options: [["easy", "Easy"], ["medium", "Medium"], ["hard", "Hard"]]
        }
    }

    LinkCard {
        id: roomCard
        app: page.app; lk: page.lk; game: "Sudoku race"
        onNewGame: newSheet.open()
    }
}
