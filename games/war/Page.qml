import QtQuick
import "../../shell"
import "../../shell/cards"

// War: two face-down piles, theirs at the top and mine at the bottom, and the cards of the last battle between
// them. A tap on my pile, or on Turn, turns my top card. Two on one tablet: each player taps the own pile.
// There is no hand and no choice; the helper holds every rule, this page draws the view and sends taps.
CardTable {
    id: t
    gameId: "war"
    title: "War"
    levels: 0
    allowSame: true
    showHand: false
    showThem: false
    readonly property var vv: v || ({})
    readonly property bool same: vv.mode === "same"
    readonly property bool playing: !!v && vv.phase !== "over"

    myText: playing ? "Battle " + ((vv.battles || 0) + 1) + " of " + (vv.maxBattles || 150) : ""
    endText: vv.phase === "over" ? "After " + (vv.battles || 0) + " battles: " + (same ? "player 1 " : "you ") + (vv.myCount || 0)
        + ", " + (same ? "player 2 " : theirIn + " ") + (vv.theirCount || 0) + " cards. Games won: "
        + won[0] + " to " + won[1] + "." : ""

    // side: 0 my pile (player 1 on one tablet), 1 their pile (player 2 on one tablet).
    function turn(side) {
        if (vv.phase === "over") { app.notice("The game is over."); return }
        if (side === 1 && !same) { app.notice("That is " + theirIn + "'s pile. Tap your own."); return }
        const done = side === 0 ? vv.iTurned : vv.theyTurned
        if (done) { app.notice(same ? "Player " + (side + 1) + " has turned. Now the other player." : "Waiting for the other player."); return }
        if (!canAct) { app.notice("Wait a moment."); return }
        app.act(same ? { turn: true, side: side } : { turn: true })
    }

    actions: [
        Btn { u: t.u; text: t.same ? "Player 1 turns" : "Turn a card"; strong: true; visible: t.playing && !t.vv.iTurned; onClicked: t.turn(0) },
        Btn { u: t.u; text: "Player 2 turns"; strong: true; visible: t.playing && t.same && !t.vv.theyTurned; onClicked: t.turn(1) }
    ]

    Item {
        id: table
        anchors.fill: parent
        readonly property int cw: Math.round(Math.min(width * (t.land ? 0.11 : 0.16), height / 4.6, 190 * t.u))
        readonly property int ch: Math.round(cw * 1.42)
        readonly property int pad: Math.round(20 * t.u)

        // A pile: a face-down card to tap, its count, and whether it has turned for this battle.
        component Pile: Row {
            id: pile
            property int side: 0
            property int count: 0
            property bool turned: false
            property string who: ""
            spacing: Math.round(30 * t.u)
            Item {
                width: table.cw; height: table.ch
                Card {
                    anchors.fill: parent; u: t.u; face: ""
                    visible: pile.count > 0
                    pressed: tap.pressed
                    dim: pile.turned
                }
                Rectangle {
                    visible: pile.count === 0
                    anchors.fill: parent; radius: Math.round(table.cw * 0.09); antialiasing: true
                    color: "transparent"; border.width: Theme.line; border.color: Theme.grey2
                    Label { anchors.centerIn: parent; text: "empty"; color: Theme.grey2; font.pixelSize: Math.round(Theme.small * t.u) }
                }
                MouseArea {
                    id: tap
                    anchors.fill: parent; anchors.margins: -Math.round(20 * t.u)
                    onClicked: t.turn(pile.side)
                }
            }
            Column {
                anchors.verticalCenter: parent.verticalCenter
                spacing: Math.round(8 * t.u)
                Label { font.bold: true; font.pixelSize: Math.round(Theme.big * t.u); text: pile.who + ": " + pile.count + (pile.count === 1 ? " card" : " cards") }
                Label {
                    font.pixelSize: Math.round(Theme.body * t.u)
                    visible: t.playing
                    text: pile.turned ? "Turned, ready for the battle." : pile.side === 0 || t.same ? "Tap the pile to turn." : "Not turned yet."
                }
            }
        }

        // One side of the last battle: the cards turned face up, and how many lay face down.
        component Side: Rectangle {
            id: side
            property var up: []
            property int down: 0
            property bool took: false
            property string who: ""
            width: table.width; height: table.ch + 2 * table.pad
            radius: Math.round(16 * t.u); antialiasing: true
            color: took ? (side.mine ? Theme.player1Fill : Theme.player2Fill) : Theme.paper
            border.width: took ? Theme.outline * 2 : Theme.line; border.color: took ? Theme.ink : Theme.grey2
            property bool mine: false
            Row {
                x: table.pad; anchors.verticalCenter: parent.verticalCenter
                spacing: -Math.round(table.cw * 0.45)
                Repeater {
                    id: rep1; readonly property var items: side.up
                    model: items.length
                    Card { readonly property var modelData: rep1.items[index]; u: t.u; width: table.cw; height: table.ch; face: modelData }
                }
            }
            Label {
                anchors.right: parent.right; anchors.rightMargin: table.pad; anchors.verticalCenter: parent.verticalCenter
                width: Math.round(parent.width * 0.42); wrapMode: Text.Wrap; horizontalAlignment: Text.AlignRight
                font.pixelSize: Math.round(Theme.body * t.u)
                text: side.up.length === 0 ? "" : side.took
                    ? side.who + (side.who === "You" ? " take" : " takes") + " the cards." + (side.down > 0 ? " " + side.down + " face down." : "")
                    : side.who + (side.down > 0 ? ": " + side.down + " face down." : ".")
            }
        }

        Column {
            anchors.centerIn: parent
            width: parent.width
            spacing: Math.round(24 * t.u)
            Pile {
                side: 1; count: t.vv.theirCount || 0; turned: !!t.vv.theyTurned
                who: t.theirName
            }
            Side {
                up: t.vv.theirUp || []; down: t.vv.theirDown || 0; took: t.vv.took === 2
                who: t.theirName
            }
            Label {
                width: parent.width; height: Math.round(Theme.touch * t.u); verticalAlignment: Text.AlignVCenter
                horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap
                font.bold: true; font.pixelSize: Math.round(Theme.big * t.u)
                text: t.vv.said ? t.say(t.vv.said) : t.playing ? t.say(t.vv.status) : ""
            }
            Side {
                up: t.vv.myUp || []; down: t.vv.myDown || 0; took: t.vv.took === 1; mine: true
                who: t.same ? "Player 1" : "You"
            }
            Pile {
                side: 0; count: t.vv.myCount || 0; turned: !!t.vv.iTurned
                who: t.same ? "Player 1" : "Your pile"
            }
        }
    }
}
