import QtQuick
import "../../shell"
import "../../shell/dice"

// Hundred (dicecore/hold.go holds the rules). The board is a race to the goal (shell/dice/RaceTrack.qml): a lane per
// player, the score in the seat's colour and the turn so far framed after it. Roll throws the two dice, or a person
// taps what the real dice show; Hold writes the turn. The bands show each player's score and last turn.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: f.v

    PointHandler { onActiveChanged: if (active) card.wake() }

    function scoreOf(i) { const p = f.players[i]; return p ? String(p.score) : "" }
    function lineOf(i) { const p = f.players[i], v = f.v; return !p || !v ? "" : p.last < 0 ? "Goal " + v.goal : p.last === 0 ? "Last turn: lost" : "Last turn: " + p.last }
    function winWord(w) { return f.name(w) + " wins" }
    function again() { page.app.newGame({ players: f.players.map(p => ({ colour: p.colour, tablet: p.tablet, level: p.level })), dice: v.dice, goal: v.goal }) }

    DiceFrame {
        id: f
        anchors.fill: parent
        app: page.app; host: page; card: card
        lowDice: true
        title: "Hundred"
        bankText: page.v ? "Hold: write " + page.v.total : "Hold"
        onNewGame: page.openNew()
        RaceTrack { frame: f; rule: "A 1 loses the turn, two 1s lose the whole score." }
    }

    LinkCard { id: card; app: page.app; game: "Hundred"; onNewGame: page.openNew() }

    function openNew() { seats.fill(!!f.lk); seats.filled = true; setup.open() }

    // New: who plays (the seats), then the goal and the dice. Two tablets: two people, one on each.
    WhoSheet {
        id: setup
        app: page.app; game: "hundred"; lk: f.lk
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
            width: parent.width; u: page.u; title: "Goal"; value: 100
            options: [[100, "100 points"], [50, "50: a shorter game"]]
        }
        Choice {
            id: dice
            width: parent.width; u: page.u; title: "Dice"; value: "real"
            options: [["real", "Real dice: tap the numbers"], ["tablet", "The tablet rolls"]]
        }
    }
}
