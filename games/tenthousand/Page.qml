import QtQuick
import "../../shell"
import "../../shell/dice"

// Ten thousand (tenthousand.go holds the rules, score.go the table). The board shows the turn: its points, the
// dice set aside since the last six were thrown (framed), and the table of what scores. After a throw a tap
// chooses dice (blue fill and frame); the line under the dice says what they score, and Keep sets them aside.
// Then Roll throws the rest, or Stop writes the turn. The bands show each player's score and last turn.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: f.v
    readonly property int mask: f.picked.reduce((m, i) => m | (1 << i), 0)
    readonly property int keepPoints: v && v.takes && v.takes.length > mask && mask > 0 ? v.takes[mask] : -1

    PointHandler { onActiveChanged: if (active) card.wake() }

    function scoreOf(i) { const p = f.players[i]; return p ? String(p.score) : "" }
    function lineOf(i) {
        const p = f.players[i], v = f.v
        if (!p || !v) return ""
        if (v.final === i && !v.over) return "Reached " + v.goal
        return p.last < 0 ? "Goal " + v.goal : "Last turn: " + p.last
    }
    function winWord(w) { return f.name(w) + " wins" }
    function again() { page.app.newGame({ players: f.players.map(p => ({ colour: p.colour, tablet: p.tablet, level: p.level })), dice: v.dice, goal: v.goal }) }

    DiceFrame {
        id: f
        anchors.fill: parent
        app: page.app; host: page; card: card
        title: "Ten thousand"
        bankText: page.v ? "Stop: write " + page.v.total : "Stop"
        chooseText: "Keep"
        chooseOk: page.keepPoints > 0
        pickDice: true
        hint: !page.v || page.v.over ? "" : page.v.choose ? (page.mask === 0 ? "Tap the dice that score." : page.keepPoints > 0 ? "These dice score " + page.keepPoints + "." : "Every die you keep must score.")
            : page.v.pass > 0 && page.v.turn >= 0 ? "Last round: " + page.v.pass + " points in this turn pass the leader." : ""
        onChoose: page.app.act({ keep: f.picked })
        onNewGame: page.openNew()

        Column {
            id: turnCol
            width: f.boardW
            spacing: Math.round(20 * page.u)
            // The turn: its points and the dice set aside.
            // It takes the height the table and the note leave, so the page has no empty band.
            Rectangle {
                width: parent.width
                height: Math.max(Math.round(200 * page.u), (f.boardH - tableBox.height - note.height - 2 * turnCol.spacing))
                radius: Math.round(18 * page.u); antialiasing: true
                color: Theme.paper; border.width: Theme.line * 2; border.color: Theme.ink
                Column {
                    x: Math.round(24 * page.u); anchors.verticalCenter: parent.verticalCenter
                    width: Math.round(380 * page.u)
                    Label { font.pixelSize: Math.round(Theme.body * page.u); text: "This turn" }
                    Label { font.bold: true; font.pixelSize: Math.round(Theme.title * 2 * page.u); text: page.v ? String(page.v.total) : "" }
                    Label { font.pixelSize: Math.round(Theme.small * page.u); text: page.v ? "Dice to throw: " + page.v.left : "" }
                }
                // The dice set aside: as large as the box allows, up to 260u. Six fit either in one row or in two rows
                // of three, whichever gives the larger dice, so the layout stays the same while dice are added.
                Item {
                    id: keptBox
                    x: Math.round(430 * page.u); y: Math.round(20 * page.u)
                    width: parent.width - x - Math.round(24 * page.u); height: parent.height - 2 * y
                    readonly property int sp: Math.round(18 * page.u)
                    function faceFor(cols) {
                        const rows = Math.ceil(6 / cols)
                        return Math.floor(Math.min(260 * page.u, (width - (cols - 1) * sp) / cols, (height - (rows - 1) * sp) / rows))
                    }
                    readonly property int cols: faceFor(3) > faceFor(6) ? 3 : 6
                    readonly property int face: faceFor(cols)
                    Label {
                        visible: !page.v || !page.v.kept || page.v.kept.length === 0
                        anchors.verticalCenter: parent.verticalCenter
                        font.pixelSize: Math.round(Theme.body * page.u)
                        text: "No dice set aside yet."
                    }
                    Grid {
                        anchors.verticalCenter: parent.verticalCenter
                        columns: keptBox.cols; spacing: keptBox.sp
                        Repeater {
                            id: keptRep
                            readonly property var items: page.v && page.v.kept ? page.v.kept : []
                            model: items.length
                            DieFace { size: keptBox.face; value: keptRep.items[index] || 0; held: true }
                        }
                    }
                }
            }
            // What scores: one line per combination, three columns.
            Rectangle {
                id: tableBox
                width: parent.width; height: scoreGrid.height + Math.round(36 * page.u)
                radius: Math.round(18 * page.u); antialiasing: true
                color: Theme.on ? Theme.goodFill : Theme.paper; border.width: Theme.line; border.color: Theme.ink
                Grid {
                    id: scoreGrid
                    x: Math.round(24 * page.u); y: Math.round(18 * page.u)
                    width: parent.width - 2 * x
                    columns: f.boardW > 1500 * page.u ? 3 : 2
                    columnSpacing: Math.round(30 * page.u); rowSpacing: Math.round(6 * page.u)
                    Repeater {
                        model: ["A 1: 100", "A 5: 50", "Three 1s: 1000", "Three 2s to 6s: 200 to 600", "Four alike: 1000",
                            "Five alike: 2000", "Six alike: 3000", "Three pairs: 1500", "1 2 3 4 5 6: 2500"]
                        Label {
                            width: Math.floor((scoreGrid.width - (scoreGrid.columns - 1) * scoreGrid.columnSpacing) / scoreGrid.columns)
                            elide: Text.ElideRight
                            font.pixelSize: Math.round(Theme.small * page.u)
                            text: modelData
                        }
                    }
                }
            }
            Label {
                id: note
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.small * page.u)
                text: "Count only the dice of one throw together. A throw that scores nothing loses the turn. All six scored: throw all six again."
            }
        }
    }

    LinkCard { id: card; app: page.app; game: "Ten thousand"; onNewGame: page.openNew() }

    function openNew() { seats.fill(!!f.lk); seats.filled = true; setup.open() }

    // New: who plays (the seats), then the goal and the dice. Two tablets: two people, one on each.
    WhoSheet {
        id: setup
        app: page.app; game: "tenthousand"; lk: f.lk
        cards: false
        seatWay: seats.remote ? "tablets" : "two"
        linkOpts: ({ mode: "linked", dice: seats.remote ? dice.value : "tablet", goal: goal.value })
        onStart: (way) => page.app.newGame({ players: seats.players(), dice: dice.value, goal: goal.value })
        onOpening: (w) => { seats.opening(w); if (page.v && !f.duo) { dice.value = page.v.dice; goal.value = page.v.goal }; if (seats.remote) dice.value = "tablet" }
        // Two tablets: the tablet rolls unless a person chooses real dice (a typed throw cannot be checked).
        DiceSeats {
            id: seats; app: page.app; min: 2; max: 4; current: f.players
            diceWay: dice.value; onRemoteChanged: dice.value = remote ? "tablet" : "real"
        }
        Choice {
            id: goal
            width: parent.width; u: page.u; title: "Goal"; value: 10000
            options: [[10000, "10000 points"], [5000, "5000: a shorter game"]]
        }
        Choice {
            id: dice
            width: parent.width; u: page.u; title: "Dice"; value: "real"
            options: [["real", "Real dice: tap the numbers"], ["tablet", "The tablet rolls"]]
        }
    }
}
