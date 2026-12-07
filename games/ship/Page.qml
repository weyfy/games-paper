import QtQuick
import "../../shell"
import "../../shell/dice"

// Ship, captain and crew (ship.go holds the rules). The board has four places: the ship (a 6), the captain (a 5),
// the crew (a 4) and the cargo. A place that is filled shows its die framed; an empty one an empty die and what it
// needs. The game takes the 6, 5 and 4 aboard by itself, in that order. With all three aboard the other two dice
// are the cargo: Keep the cargo ends the turn, or Roll throws the two again while throws are left.
// The bands show each player's rounds won and this round's cargo.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: f.v

    PointHandler { onActiveChanged: if (active) card.wake() }

    function scoreOf(i) { const p = f.players[i]; return p ? p.score + (p.score === 1 ? " round" : " rounds") : "" }
    function lineOf(i) {
        const c = f.v && f.v.cargo ? f.v.cargo[i] : -1
        return c < 0 ? "This round: not yet" : c === 0 ? "This round: no cargo" : "This round: cargo " + c
    }
    function winWord(w) { return f.name(w) + " wins" }
    function again() { page.app.newGame({ players: f.players.map(p => ({ colour: p.colour, tablet: p.tablet, level: p.level })), dice: v.dice, goal: v.goal }) }

    DiceFrame {
        id: f
        anchors.fill: parent
        app: page.app; host: page; card: card
        title: "Ship, captain and crew"
        bankText: page.v ? "Keep the cargo: " + page.v.total : "Keep the cargo"
        hint: !page.v || page.v.over ? "" : "Round " + page.v.round + " of " + page.v.goal + " · throws left: " + Math.max(0, 3 - page.v.rolls)
            + (page.v.best >= 0 ? " · cargo to beat: " + page.v.best : "")
        onNewGame: page.openNew()

        Row {
            id: places
            anchors.centerIn: parent
            spacing: Math.round(24 * page.u)
            readonly property int w: Math.floor(Math.min((f.boardW - 3 * spacing) / 4, 420 * page.u))
            readonly property int h: Math.min(Math.round(w * 1.8), f.boardH)
            Repeater {
                model: [["Ship", 6], ["Captain", 5], ["Crew", 4]]
                Rectangle {
                    id: spot
                    readonly property bool aboard: !!page.v && page.v.kept > index
                    width: places.w; height: places.h
                    radius: Math.round(18 * page.u); antialiasing: true
                    color: spot.aboard ? (Theme.on ? Theme.sky : Theme.grey1) : Theme.paper
                    border.width: spot.aboard ? Math.round(8 * page.u) : Theme.line * 2; border.color: Theme.ink
                    Column {
                        anchors.centerIn: parent
                        spacing: Math.round(14 * page.u)
                        Label { anchors.horizontalCenter: parent.horizontalCenter; font.bold: true; font.pixelSize: Math.round(Theme.big * page.u); text: modelData[0] }
                        DieFace { anchors.horizontalCenter: parent.horizontalCenter; size: Math.round(Math.min(places.w * 0.62, places.h * 0.42)); value: spot.aboard ? modelData[1] : 0; held: spot.aboard }
                        Label {
                            anchors.horizontalCenter: parent.horizontalCenter
                            font.pixelSize: Math.round(Theme.small * page.u)
                            text: spot.aboard ? "aboard ✓" : "needs a " + modelData[1]
                        }
                    }
                }
            }
            Rectangle {
                id: cargoBox
                readonly property bool on: !!page.v && page.v.kept === 3 && page.v.rolls > 0
                width: places.w; height: places.h
                radius: Math.round(18 * page.u); antialiasing: true
                color: on ? (Theme.on ? Theme.yellow : Theme.grey1) : Theme.paper
                border.width: on ? Math.round(8 * page.u) : Theme.line * 2; border.color: Theme.ink
                Column {
                    anchors.centerIn: parent
                    spacing: Math.round(14 * page.u)
                    Label { anchors.horizontalCenter: parent.horizontalCenter; font.bold: true; font.pixelSize: Math.round(Theme.big * page.u); text: "Cargo" }
                    Label { anchors.horizontalCenter: parent.horizontalCenter; font.bold: true; font.pixelSize: Math.round(Theme.title * 1.6 * page.u); text: cargoBox.on ? String(page.v.total) : "–" }
                    Label { anchors.horizontalCenter: parent.horizontalCenter; font.pixelSize: Math.round(Theme.small * page.u); text: "the other two dice" }
                }
            }
        }
    }

    LinkCard { id: card; app: page.app; game: "Ship, captain and crew"; onNewGame: page.openNew() }

    function openNew() { seats.fill(!!f.lk); seats.filled = true; setup.open() }

    // New: who plays (the seats), then the rounds and the dice. Two tablets: two people, one on each.
    WhoSheet {
        id: setup
        app: page.app; game: "ship"; lk: f.lk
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
            width: parent.width; u: page.u; title: "Rounds"; value: 5
            options: [[3, "3 rounds"], [5, "5 rounds"], [9, "9 rounds"]]
        }
        Choice {
            id: dice
            width: parent.width; u: page.u; title: "Dice"; value: "real"
            options: [["real", "Real dice: tap the numbers"], ["tablet", "The tablet rolls"]]
        }
    }
}
