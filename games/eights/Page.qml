import QtQuick
import "../../shell"
import "../../shell/cards"

// Crazy eights: the stock and the pile in the middle, the suit to follow beside them, the own hand below.
// A tap on a card that fits plays it; an eight first asks for the suit to name. A tap on the stock draws.
// Cards that do not fit are pale. The helper holds every rule; this page draws the view and sends taps.
CardTable {
    id: t
    gameId: "eights"
    title: "Crazy eights"
    levelNote: "Level 1 plays at random. Level 3 keeps its eights and watches your passes."
    readonly property var vv: v || ({})
    property string eight: "" // an eight waiting for its suit
    onVChanged: eight = ""

    readonly property var suitWords: ["spades", "hearts", "diamonds", "clubs"]
    dims: {
        const out = [], ok = vv.playable || []
        for (let i = 0; i < handCards.length; i++)
            if (ok.indexOf(i) < 0) out.push(i)
        return out
    }
    picked: {
        if (eight === "") return []
        const i = handCards.indexOf(eight)
        return i >= 0 ? [i] : []
    }
    theirText: vv.theirs ? "Last move: " + vv.theirs : ""
    endText: vv.phase === "over" ? (vv.points ? "Points this deal: " + vv.points + ". " : "")
        + "Score: you " + won[0] + ", " + theirIn + " " + won[1] + "." : ""

    onHandTapped: (i, face) => {
        if (!canAct) return
        if ((vv.playable || []).indexOf(i) < 0) {
            app.notice(vv.drawn >= 0 ? "That card does not fit. Play another, or pass." : "That card does not fit. Match the suit or the rank, or play an eight.")
            return
        }
        if (face.charAt(0) === "8") { eight = face; return }
        app.act({ play: face })
    }

    actions: [
        Btn { u: t.u; text: "Draw"; strong: !!t.vv.canDraw && (t.vv.playable || []).length === 0; visible: !!t.vv.canDraw && t.eight === ""; enabled: t.canAct; onClicked: t.app.act({ draw: true }) },
        Btn { u: t.u; text: "Pass"; strong: true; visible: !!t.vv.canPass && t.eight === ""; enabled: t.canAct; onClicked: t.app.act({ pass: true }) }
    ]

    // The middle: stock, pile, and the suit to follow; or, at the end, the other hand face up.
    Item {
        id: table
        anchors.fill: parent
        readonly property bool over: t.vv.phase === "over"
        readonly property int cw: Math.round(Math.min(width * (t.land ? 0.16 : 0.24), (height - 90 * t.u) / 1.42, 260 * t.u))
        readonly property int ch: Math.round(cw * 1.42)

        Row {
            visible: !table.over && t.eight === ""
            anchors.centerIn: parent
            spacing: Math.round(50 * t.u)
            // The stock: a back with the count under it; a tap draws.
            Column {
                spacing: Math.round(10 * t.u)
                Card {
                    u: t.u; width: table.cw; height: table.ch
                    face: ""; visible: (t.vv.stockCount || 0) > 0
                    pressed: stockTap.pressed
                    MouseArea { id: stockTap; anchors.fill: parent; enabled: t.canAct && !!t.vv.canDraw; onClicked: t.app.act({ draw: true }) }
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
            // The pile: its top card.
            Column {
                spacing: Math.round(10 * t.u)
                Card {
                    u: t.u; width: table.cw; height: table.ch
                    face: t.vv.top || ""
                    last: !!t.vv.myTurn && !!t.vv.theirs && t.vv.theirs.indexOf("played") === 0
                }
                Label {
                    anchors.horizontalCenter: parent.horizontalCenter
                    font.pixelSize: Math.round(Theme.small * t.u)
                    text: "Pile " + (t.vv.pileCount || 0)
                }
            }
            // The suit to follow, large; after an eight with a frame and the word "named".
            Rectangle {
                anchors.verticalCenter: parent.verticalCenter
                width: Math.round(table.cw * 0.95); height: Math.round(table.ch * 0.8)
                radius: Math.round(16 * t.u); antialiasing: true
                color: Theme.paper
                border.width: t.vv.named ? Theme.outline * 2 : Theme.line; border.color: Theme.ink
                Column {
                    anchors.centerIn: parent
                    spacing: Math.round(8 * t.u)
                    Label { anchors.horizontalCenter: parent.horizontalCenter; font.pixelSize: Math.round(Theme.small * t.u); text: t.vv.named ? "Named" : "Follow" }
                    Suit { anchors.horizontalCenter: parent.horizontalCenter; width: Math.round(table.cw * 0.5); height: width; s: t.vv.suit || 0 }
                    Label { anchors.horizontalCenter: parent.horizontalCenter; font.bold: true; font.pixelSize: Math.round(Theme.body * t.u); text: t.suitWords[t.vv.suit || 0] }
                }
            }
        }

        // My last move, under the piles.
        Label {
            visible: !table.over && t.eight === "" && !!t.vv.mine
            anchors.bottom: parent.bottom; anchors.horizontalCenter: parent.horizontalCenter
            width: parent.width; horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * t.u)
            text: "You " + (t.vv.mine || "") + "."
        }

        // An eight was tapped: the four suits to name, large.
        Column {
            visible: !table.over && t.eight !== ""
            anchors.centerIn: parent
            spacing: Math.round(24 * t.u)
            Label { anchors.horizontalCenter: parent.horizontalCenter; font.bold: true; font.pixelSize: Math.round(Theme.big * t.u); text: "Name a suit for the eight" }
            Grid {
                anchors.horizontalCenter: parent.horizontalCenter
                columns: t.land ? 4 : 2
                spacing: Math.round(24 * t.u)
                Repeater {
                    model: 4
                    Rectangle {
                        width: Math.round(250 * t.u); height: Math.round(200 * t.u)
                        radius: Math.round(18 * t.u); antialiasing: true
                        color: pick.pressed ? Theme.selectFill : Theme.paper
                        border.width: pick.pressed ? Theme.outline * 2 : Theme.outline; border.color: pick.pressed ? Theme.pressed : Theme.ink
                        Column {
                            anchors.centerIn: parent
                            spacing: Math.round(6 * t.u)
                            Suit { anchors.horizontalCenter: parent.horizontalCenter; width: Math.round(100 * t.u); height: width; s: index }
                            Label { anchors.horizontalCenter: parent.horizontalCenter; font.bold: true; font.pixelSize: Math.round(Theme.body * t.u); text: t.suitWords[index] }
                        }
                        MouseArea { id: pick; anchors.fill: parent; onClicked: t.app.act({ play: t.eight, suit: index }) }
                    }
                }
            }
            Btn { anchors.horizontalCenter: parent.horizontalCenter; u: t.u; quiet: true; text: "Keep the eight"; onClicked: t.eight = "" }
        }

        // The end: the other hand, face up.
        Column {
            visible: table.over
            anchors.fill: parent
            spacing: Math.round(16 * t.u)
            Label {
                font.bold: true; font.pixelSize: Math.round(Theme.body * t.u)
                text: (t.vv.shown || []).length === 0 ? t.theirName + ": no cards left" : t.theirName + " held:"
            }
            Hand {
                width: parent.width; height: Math.round(parent.height - 80 * t.u)
                u: t.u; maxCard: 170 * t.u
                cards: t.vv.shown || []
                active: false
            }
        }
    }
}
