import QtQuick
import "../../shell"
import "../../shell/cards"

// War with a hand of three: my hand at the bottom, their hand as backs at the top, and the cards of the last
// battle between them. A tap on a card of my hand lays it face down; when both have chosen, both turn.
// Two on one tablet: the hand of the player who chooses shows, player 1 first; the other looks away.
// The helper holds every rule; this page draws the view and sends taps.
CardTable {
    id: t
    gameId: "war"
    title: "War"
    levels: 3
    levelNote: "Gentle lays any card. Fair keeps its high card for a war. Strong counts the cards shown."
    allowSame: true
    // The hand of three takes a third of the page in large cards; at the end there is no hand and the battle
    // takes the page (the widest white band stays under 15 % of the height, upright and on its side).
    handMax: 480 * u
    handShare: land ? 0.34 : 0.30
    showHand: playing
    readonly property var vv: v || ({})
    readonly property bool same: vv.mode === "same"
    readonly property bool playing: !!v && vv.phase !== "over"
    readonly property string handWho: same ? "Player " + ((vv.handSide || 0) + 1) : "You"

    picked: vv.iChose >= 0 ? [vv.iChose] : []
    theirText: (vv.theyChose && playing ? "Has chosen a card. " : "") + "Pile " + (vv.theirPile || 0) + ", taken " + (vv.theirWon || 0) + "."
    myText: !playing ? "" : (same ? handWho + "'s hand" : "Your hand") + ". Pile " + (same && vv.handSide === 1 ? vv.theirPile : vv.myPile)
        + ", taken " + (same && vv.handSide === 1 ? vv.theirWon : vv.myWon) + "."
    endText: vv.phase === "over" ? "After " + (vv.battles || 0) + " battles: " + (same ? "player 1 took " : "you took ") + (vv.myWon || 0)
        + ", " + (same ? "player 2 " : theirIn + " ") + (vv.theirWon || 0) + " cards. Games won: " + won[0] + " to " + won[1] + "." : ""

    onHandTapped: (i, face) => {
        if (!playing) { app.notice("The game is over."); return }
        if (!same && vv.iChose >= 0) { app.notice("Waiting for the other player."); return }
        if (!canAct) { app.notice("Wait a moment."); return }
        app.act(same ? { turn: true, card: i, side: vv.handSide } : { turn: true, card: i })
    }

    Item {
        id: table
        // At the end there is no hand and no line over it: the battle takes that row too.
        width: parent.width; height: parent.height + (t.playing ? 0 : t.actH + t.gap)
        readonly property int pad: Math.round(20 * t.u)
        // On its side the two sides lie next to each other while a hand is shown; at the end above each other.
        readonly property bool across: t.land && t.playing
        readonly property int sayH: Math.round(Theme.touch * 1.6 * t.u)
        // Upright the two sides lie above each other with the words between; on its side they lie next to each
        // other under the words, so the cards keep their size. The cards are as large as the height allows and
        // a side's width lets three of them overlap before its line; the room left over is spread evenly.
        readonly property int sideW: table.across ? Math.floor((width - pad) / 2) : width
        readonly property int ch: Math.max(0, Math.round(Math.min(table.across ? height - sayH - 3 * pad : (height - sayH - 4 * pad) / 2 - 2 * pad,
            sideW * (table.across ? 0.3 : 0.24) * 1.42)))
        readonly property int cw: Math.round(ch / 1.42)
        readonly property int sideH: ch + 2 * pad
        readonly property int sp: Math.max(pad, Math.floor((height - (table.across ? sayH + sideH : 2 * sideH + sayH)) / (table.across ? 3 : 4)))
        readonly property int y0: sp

        // One side of the last battle: the cards turned face up, and how many lay face down.
        component Side: Rectangle {
            id: side
            property var up: []
            property int down: 0
            property bool took: false
            property bool mine: false
            property string who: ""
            width: table.sideW; height: table.sideH
            radius: Math.round(16 * t.u); antialiasing: true
            color: took ? (side.mine ? Theme.player1Fill : Theme.player2Fill) : Theme.paper
            border.width: took ? Theme.outline * 2 : Theme.line; border.color: took ? Theme.ink : Theme.grey2
            Row {
                id: ups
                x: table.pad; anchors.verticalCenter: parent.verticalCenter
                spacing: -Math.round(table.cw * 0.45)
                Repeater {
                    id: rep1; readonly property var items: side.up
                    readonly property int n: items.length
                    onNChanged: fit(); Component.onCompleted: fit()
                    function fit() { while (rows.count > n) rows.remove(rows.count - 1); while (rows.count < n) rows.append({ row: rows.count }) }
                    model: ListModel { id: rows }
                    Card { readonly property var modelData: rep1.items[index]; u: t.u; width: table.cw; height: table.ch; face: modelData }
                }
            }
            Label { // after the cards, so that three cards of a war never lie under the words
                anchors.left: ups.right; anchors.leftMargin: table.pad
                anchors.right: parent.right; anchors.rightMargin: table.pad; anchors.verticalCenter: parent.verticalCenter
                wrapMode: Text.Wrap; horizontalAlignment: Text.AlignRight
                font.pixelSize: Math.round(Theme.body * t.u)
                text: side.up.length === 0 ? side.who + ": no card yet." : side.took
                    ? side.who + (side.who === "You" || side.who === "They" ? " take" : " takes") + " the cards." + (side.down > 0 ? " " + side.down + " face down." : "")
                    : side.who + (side.down > 0 ? ": " + side.down + " face down." : ".")
            }
        }

        Side {
            x: table.across ? table.width - table.sideW : 0; y: table.across ? table.y0 + table.sayH + table.sp : table.y0
            up: t.vv.theirUp || []; down: t.vv.theirDown || 0; took: t.vv.took === 2
            who: t.same ? "Player 2" : t.theirName
        }
        Label {
            y: table.across ? table.y0 : table.y0 + table.sideH + table.sp
            width: parent.width; height: table.sayH; verticalAlignment: Text.AlignVCenter
            horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
            font.bold: true; font.pixelSize: Math.round(Theme.big * t.u)
            text: t.vv.said ? t.say(t.vv.said) : t.playing ? t.say(t.vv.status) : ""
        }
        Side {
            y: table.across ? table.y0 + table.sayH + table.sp : table.y0 + table.sideH + table.sayH + 2 * table.sp
            up: t.vv.myUp || []; down: t.vv.myDown || 0; took: t.vv.took === 1; mine: true
            who: t.same ? "Player 1" : "You"
        }
    }
}
