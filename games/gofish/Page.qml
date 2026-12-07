import QtQuick
import "../../shell"
import "../../shell/cards"

// Go fish: the stock in the middle, both rows of books beside it, what was asked last, and the own hand below.
// A tap on a card asks for its rank. Cards that just came into the hand carry the yellow mark. The helper
// holds every rule; this page draws the view and sends taps.
CardTable {
    id: t
    gameId: "gofish"
    title: "Go fish"
    levelNote: "Level 1 asks at random. Level 3 remembers every ask and every go fish."
    readonly property var vv: v || ({})
    readonly property string letters: "A23456789TJQK"
    readonly property var words: ["aces", "twos", "threes", "fours", "fives", "sixes", "sevens", "eights", "nines", "tens", "jacks", "queens", "kings"]
    readonly property var freshFaces: vv.fresh || []

    handLasts: {
        const out = []
        for (let i = 0; i < handCards.length; i++)
            if (freshFaces.indexOf(handCards[i]) >= 0) out.push(i)
        return out
    }
    theirText: vv.theirs ? "Last: " + vv.theirs : ""
    myText: handCards.length + (handCards.length === 1 ? " card" : " cards") + ", " + (vv.asks || []).length + ((vv.asks || []).length === 1 ? " rank" : " ranks") + " to ask for"
    endText: vv.phase === "over" ? "Books: you " + (vv.books || []).length + ", " + theirIn + " " + (vv.theirBooks || []).length
        + ". Games won: you " + won[0] + ", " + theirIn + " " + won[1] + "." : ""

    onHandTapped: (i, face) => {
        if (!canAct) {
            app.notice(vv.phase === "over" ? "The game is over." : "Wait for your turn.")
            return
        }
        const r = letters.indexOf(face.charAt(0)) + 1
        app.notice("You ask for " + words[r - 1] + ".")
        app.act({ ask: r })
    }

    // The middle: the stock, the last ask, and both rows of books.
    Item {
        id: table
        anchors.fill: parent
        readonly property int cw: Math.round(Math.min(width * (t.land ? 0.12 : 0.18), (height - 90 * t.u) / 3, 200 * t.u))
        readonly property int ch: Math.round(cw * 1.42)
        readonly property int bw: Math.round(Math.min((width - 40 * t.u) / 14, 96 * t.u)) // a book card: 13 fit in a row
        readonly property int bh: Math.round(bw * 1.42)

        Column {
            anchors.centerIn: parent
            width: parent.width
            spacing: Math.round(26 * t.u)

            Row {
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: Math.round(40 * t.u)
                Column {
                    spacing: Math.round(10 * t.u)
                    Card {
                        u: t.u; width: table.cw; height: table.ch
                        face: ""; visible: (t.vv.stockCount || 0) > 0
                    }
                    Rectangle {
                        visible: (t.vv.stockCount || 0) === 0
                        width: table.cw; height: table.ch; radius: Math.round(table.cw * 0.09); antialiasing: true
                        color: "transparent"; border.width: Theme.line; border.color: Theme.grey2
                        Label { anchors.centerIn: parent; text: "empty"; color: Theme.grey2; font.pixelSize: Math.round(Theme.small * t.u) }
                    }
                    Label {
                        anchors.horizontalCenter: parent.horizontalCenter
                        font.pixelSize: Math.round(Theme.small * t.u)
                        text: "Stock " + (t.vv.stockCount || 0)
                    }
                }
                // What I did last: the answer to my tap.
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    width: Math.round(Math.min(table.width * 0.55, 620 * t.u))
                    wrapMode: Text.Wrap
                    font.pixelSize: Math.round(Theme.body * t.u)
                    text: t.vv.phase === "over" ? "" : t.vv.mine ? "You " + t.vv.mine + "." : t.vv.myTurn ? "Tap a card in your hand to ask for its rank." : ""
                }
            }

            Repeater {
                id: rep1; readonly property var items: [{ who: "Your books", list: t.vv.books || [], mine: true },
                        { who: t.theirName + "'s books", list: t.vv.theirBooks || [], mine: false }]
                model: items.length
                Column {
                    readonly property var modelData: rep1.items[index]
                    width: table.width
                    spacing: Math.round(8 * t.u)
                    Label {
                        font.bold: true; font.pixelSize: Math.round(Theme.small * t.u)
                        text: modelData.who + ": " + modelData.list.length
                    }
                    Rectangle {
                        width: parent.width; height: table.bh + Math.round(20 * t.u)
                        radius: Math.round(16 * t.u); antialiasing: true
                        color: modelData.mine ? Theme.player1Fill : Theme.paper
                        border.width: Theme.line; border.color: Theme.grey2
                        Label {
                            visible: modelData.list.length === 0
                            anchors.centerIn: parent; color: Theme.grey3
                            font.pixelSize: Math.round(Theme.small * t.u); text: "no books yet"
                        }
                        Row {
                            anchors.centerIn: parent
                            spacing: Math.round(Math.min(8 * t.u, (parent.width - 13 * table.bw) / 14))
                            Repeater {
                                id: rep2; readonly property var items: modelData.list
                                model: items.length
                                Card { readonly property var modelData: rep2.items[index]; u: t.u; width: table.bw; height: table.bh; face: t.letters.charAt(modelData - 1) + "H" }
                            }
                        }
                    }
                }
            }
        }
    }
}
