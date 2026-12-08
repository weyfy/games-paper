import QtQuick
import "../../shell"
import "../../shell/cards"

// Old maid: the other player's fan at the top (backs only), the pairs and the last draw in the middle, the own
// fan at the bottom. A tap on a back takes that card; Mix puts the own fan in a new order. Big cards and few
// words: a child of six can play it. The helper holds every rule; this page draws the view and sends taps.
CardTable {
    id: t
    gameId: "oldmaid"
    title: "Old maid"
    levels: 0
    showThem: false
    keptHand: true
    keptFill: false
    handMax: 330 * u
    handActive: false
    handEmpty: v ? "No cards left" : ""
    readonly property var vv: v || ({})
    readonly property bool playing: !!v && vv.phase !== "over"
    readonly property int theirN: vv.theirCount || 0

    myText: (vv.iHaveQueen ? "You have the old maid" : "Your cards: " + handCards.length)
    endText: vv.phase !== "over" ? "" : vv.result === "loss" ? "You laid down " + Math.floor((vv.myPairs || []).length / 2) + " pairs. The old maid only chose you this time!"
        : "Pairs: you " + Math.floor((vv.myPairs || []).length / 2) + ", " + theirIn + " " + Math.floor((vv.theirPairs || []).length / 2) + "."

    function take(i) {
        if (vv.phase === "over") { app.notice("The round is over."); return }
        if (!canAct) { app.notice("Wait: " + theirIn + " takes a card."); return }
        app.act({ draw: true, at: i })
    }

    actions: [
        Btn { u: t.u; text: "Mix"; visible: t.playing && t.handCards.length > 1; onClicked: t.app.act({ mix: true }) }
    ]

    // The other fan as backs. Each back keeps an id while it stays: the one taken leaves, the others do not draw.
    property var fan: []
    property int nextId: 0
    onTheirNChanged: fitFan()
    Component.onCompleted: fitFan()
    function fitFan() {
        const f = fan.slice()
        if (theirN === f.length - 1 && vv.lastWho === 1 && vv.lastAt >= 0 && vv.lastAt < f.length) f.splice(vv.lastAt, 1)
        if (theirN > f.length + 1) f.length = 0 // a new deal
        while (f.length > theirN) f.pop()
        while (f.length < theirN) f.push("b" + (nextId++))
        fan = f
    }

    // Pairs that lie down, as one card each, in one row that only grows (kept rows): a new pair draws one card.
    // Cards stand over each other when the row is full, so each corner stays in sight.
    component Pairs: Rectangle {
        id: box
        property var list: []
        property bool mine: false
        property string who: ""
        readonly property int n: Math.floor(list.length / 2)
        readonly property int cardY: Math.round(56 * t.u)
        readonly property int bh: Math.max(10, height - cardY - Math.round(12 * t.u))
        readonly property int bw: Math.round(Math.min(bh / 1.42, 150 * t.u))
        // Room for 13 pairs side by side; a 14th lays the row out once more, tighter (25 pairs at most).
        readonly property real step: Math.min(bw + 6 * t.u, (width - 40 * t.u - bw) / (n > 13 ? 24 : 12))
        radius: Math.round(16 * t.u); antialiasing: true
        color: mine ? Theme.player1Fill : Theme.player2Fill
        border.width: Theme.line; border.color: Theme.grey2
        onNChanged: fit()
        Component.onCompleted: fit()
        function fit() {
            while (rows.count > n) rows.remove(rows.count - 1)
            while (rows.count < n) rows.append({ row: rows.count })
        }
        Label {
            x: Math.round(20 * t.u); y: Math.round(10 * t.u)
            font.bold: true; font.pixelSize: Math.round(Theme.body * t.u)
            text: box.who + ": " + box.n + (box.n === 1 ? " pair" : " pairs")
        }
        Repeater {
            id: rep
            readonly property var items: box.list
            model: ListModel { id: rows }
            Card {
                u: t.u; z: index
                x: Math.round(20 * t.u + index * box.step); y: box.cardY
                width: box.bw; height: Math.round(box.bw * 1.42); face: rep.items[2 * index + 1] || ""
            }
        }
    }

    Item {
        id: table
        anchors.fill: parent
        readonly property int pad: Math.round(20 * t.u)
        // The fan comes first: a third of the height; the last draw a fifth; the two rows of pairs share the rest.
        readonly property int fanH: Math.round(height * 0.34)
        readonly property int lastH: Math.round(height * 0.2)
        readonly property int pairsH: Math.floor((height - fanH - lastH - 3 * pad) / 2)

        Label {
            id: fanLabel
            width: parent.width; horizontalAlignment: Text.AlignHCenter
            font.bold: true; font.pixelSize: Math.round(Theme.big * t.u)
            text: t.theirName + ": " + t.theirN + (t.theirN === 1 ? " card" : " cards") + (t.canAct ? ". Tap one!" : "")
        }
        KeptHand {
            id: fanItem
            y: fanLabel.height + table.pad
            width: parent.width; height: table.fanH - fanLabel.height - table.pad
            u: t.u; backs: true; emptyText: t.v ? "No cards left" : ""
            cards: t.fan
            active: t.canAct
            onTapped: (i, f) => t.take(i)
        }

        // The last draw: the card taken, big, and what it did.
        Rectangle {
            id: last
            y: table.fanH + table.pad
            width: parent.width; height: table.lastH
            radius: Math.round(16 * t.u); antialiasing: true
            color: t.vv.lastQueen ? Theme.selectFill : Theme.paper
            border.width: t.vv.lastQueen ? Theme.outline : Theme.line; border.color: t.vv.lastQueen ? Theme.ink : Theme.grey2
            readonly property int cw: Math.round((height - 2 * table.pad) / 1.42)
            Card {
                id: lastCard
                x: table.pad; anchors.verticalCenter: parent.verticalCenter
                width: last.cw; height: Math.round(last.cw * 1.42); u: t.u
                visible: (t.vv.lastWho || 0) > 0
                face: t.vv.lastCard || ""
            }
            Label {
                anchors.left: lastCard.visible ? lastCard.right : parent.left; anchors.leftMargin: table.pad * 2
                anchors.right: parent.right; anchors.rightMargin: table.pad
                anchors.verticalCenter: parent.verticalCenter
                wrapMode: Text.Wrap; font.bold: true; font.pixelSize: Math.round(Theme.title * t.u)
                text: t.say(t.vv.status || "")
            }
        }

        // Upright the two rows of pairs stand one over the other; on its side they stand next to each other.
        Pairs {
            y: last.y + last.height + table.pad
            width: t.land ? (parent.width - table.pad) / 2 : parent.width
            height: t.land ? 2 * table.pairsH + table.pad : table.pairsH
            list: t.vv.theirPairs || []; who: t.theirName
        }
        Pairs {
            x: t.land ? (parent.width + table.pad) / 2 : 0
            y: last.y + last.height + table.pad + (t.land ? 0 : table.pad + table.pairsH)
            width: t.land ? (parent.width - table.pad) / 2 : parent.width
            height: t.land ? 2 * table.pairsH + table.pad : table.pairsH
            list: t.vv.myPairs || []; mine: true; who: "You"
        }
    }
}
