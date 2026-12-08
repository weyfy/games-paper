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
    levelNote: "Gentle asks at random. Strong remembers every ask and every go fish."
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

    // The hand has room below the books: its cards may grow up to this width.
    handMax: 340 * u

    onHandTapped: (i, face) => {
        if (!canAct) {
            app.notice(vv.phase === "over" ? "The game is over." : "Wait for your turn.")
            return
        }
        const r = letters.indexOf(face.charAt(0)) + 1
        app.notice("You ask for " + words[r - 1] + ".")
        app.act({ ask: r })
    }

    // The middle: the stock, the last ask, and both rows of books. A book is a small stack of its four cards with
    // the rank on top, for each player in a frame of its own.
    Item {
        id: table
        anchors.fill: parent
        readonly property int sp: Math.round(26 * t.u)
        // Upright the stock and the last answer stand over the books; on its side they stand left of them.
        readonly property int stockW: t.land ? Math.round(Math.min(width * 0.22, 380 * t.u)) : 0
        readonly property int cw: Math.round(Math.min(width * (t.land ? 0.12 : 0.16), (height - 90 * t.u) / (t.land ? 2.4 : 3.4), 150 * t.u))
        readonly property int ch: Math.round(cw * 1.42)
        // A book's stack: its cards step 0.18 of a card to the right, so the four read as a pile.
        readonly property real fan: 0.18
        readonly property int bookSp: Math.round(14 * t.u)
        readonly property int most: Math.max(6, (t.vv.books || []).length, (t.vv.theirBooks || []).length)
        readonly property int head: Math.round(Theme.small * t.u * 1.3)
        readonly property int booksW: t.land ? width - stockW - sp : width
        readonly property int booksH: t.land ? height : height - ch - 2 * head - sp
        readonly property int bw: Math.max(20, Math.floor(Math.min(170 * t.u,
            (booksW - 40 * t.u - (most - 1) * bookSp) / most / (1 + 3 * fan),
            (booksH - 2 * (head + Math.round(8 * t.u) + Math.round(28 * t.u)) - sp) / 2 / 1.42)))
        readonly property int bh: Math.round(bw * 1.42)

        Grid {
            anchors.centerIn: parent
            columns: t.land ? 2 : 1
            spacing: table.sp
            verticalItemAlignment: Grid.AlignVCenter; horizontalItemAlignment: Grid.AlignHCenter

            Grid {
                columns: t.land ? 1 : 2
                columnSpacing: Math.round(40 * t.u); rowSpacing: Math.round(20 * t.u)
                verticalItemAlignment: Grid.AlignVCenter; horizontalItemAlignment: Grid.AlignHCenter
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
                    width: t.land ? table.stockW : Math.round(Math.min(table.width * 0.55, 620 * t.u))
                    wrapMode: Text.Wrap
                    horizontalAlignment: t.land ? Text.AlignHCenter : Text.AlignLeft
                    font.pixelSize: Math.round(Theme.body * t.u)
                    text: t.vv.phase === "over" ? "" : t.vv.mine ? "You " + t.vv.mine + "." : t.vv.myTurn ? "Tap a card in your hand to ask for its rank." : ""
                }
            }

            Column {
                width: table.booksW
                spacing: table.sp
                Repeater {
                    id: rep1; readonly property var items: [{ who: "Your books", list: t.vv.books || [], mine: true },
                            { who: t.theirName + "'s books", list: t.vv.theirBooks || [], mine: false }]
                    model: items.length
                    Column {
                        readonly property var modelData: rep1.items[index]
                        width: table.booksW
                        spacing: Math.round(8 * t.u)
                        Label {
                            height: table.head; verticalAlignment: Text.AlignVCenter
                            font.bold: true; font.pixelSize: Math.round(Theme.small * t.u)
                            text: modelData.who + ": " + modelData.list.length
                        }
                        Rectangle {
                            width: parent.width; height: table.bh + Math.round(28 * t.u)
                            radius: Math.round(16 * t.u); antialiasing: true
                            color: modelData.mine ? Theme.player1Fill : Theme.player2Fill
                            border.width: Theme.line; border.color: Theme.grey2
                            Label {
                                visible: modelData.list.length === 0
                                anchors.centerIn: parent; color: Theme.grey3
                                font.pixelSize: Math.round(Theme.small * t.u); text: "no books yet"
                            }
                            Row {
                                anchors.centerIn: parent
                                spacing: table.bookSp
                                Repeater {
                                    id: rep2; readonly property var items: modelData.list
                                    model: items.length
                                    // One book: the four suits of its rank, spades at the bottom, clubs on top.
                                    Item {
                                        readonly property var modelData: rep2.items[index]
                                        readonly property string rank: t.letters.charAt(modelData - 1)
                                        width: Math.round(table.bw * (1 + 3 * table.fan)); height: table.bh
                                        Repeater {
                                            model: 4
                                            Card {
                                                u: t.u; width: table.bw; height: table.bh
                                                x: Math.round(index * table.bw * table.fan)
                                                face: parent.rank + "SHDC".charAt(index)
                                            }
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}
