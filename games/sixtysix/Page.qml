import QtQuick
import "../../shell"
import "../../shell/cards"

// Sixty-six: the stock with the trump card beside it, the open trick, the last trick and the points in the
// middle; the own hand below. A tap on a card plays it; a king or queen that can show a marriage first asks.
// "Take trump card" and "Close" sit in the action row while they are allowed; closing asks once more.
// The helper holds every rule; this page draws the view and sends taps.
CardTable {
    id: t
    gameId: "sixtysix"
    title: "Sixty-six"
    levelNote: "Level 1 plays at random. Level 3 counts the cards still out and closes the stock when it can."
    readonly property var vv: v || ({})
    property string marry: "" // a king or queen waiting: show the marriage or not
    property bool closing: false
    onVChanged: { marry = ""; closing = false }

    readonly property var suitWords: ["spades", "hearts", "diamonds", "clubs"]
    readonly property bool asking: marry !== "" || closing
    dims: {
        const out = [], ok = vv.playable || []
        for (let i = 0; i < handCards.length; i++)
            if (ok.indexOf(i) < 0) out.push(i)
        return out
    }
    picked: {
        if (marry === "") return []
        const i = handCards.indexOf(marry)
        return i >= 0 ? [i] : []
    }
    theirText: vv.theirs ? "Last move: " + vv.theirs : ""
    endTogether: named && !!vv.matchOver // the deals of a match stay on this table; Again after the match asks anew
    endText: {
        if (vv.phase !== "over") return ""
        const why = vv.why || "", they = theirName
        let s = why.indexOf("the ") === 0 ? why.charAt(0).toUpperCase() + why.slice(1) + "."
            : (vv.result === "win" ? "You " : they + " ") + why + "."
        s += " Points: you " + (vv.points || 0) + ", " + theirIn + " " + (vv.theirPoints || 0) + "."
        const sc = vv.score || [0, 0]
        s += " Game points: you " + sc[0] + ", " + theirIn + " " + sc[1] + "."
        if (vv.matchOver) s += sc[0] > sc[1] ? " You win the match. Again starts a new one." : " " + they + " wins the match. Again starts a new one."
        else s += " First to " + (vv.goal || 7) + " wins the match."
        return s
    }

    onHandTapped: (i, face) => {
        if (!canAct) return
        if ((vv.playable || []).indexOf(i) < 0) {
            app.notice("That card may not be played: follow suit and beat the card if you can, else play a trump.")
            return
        }
        closing = false
        if ((vv.marry || []).indexOf(i) >= 0) { marry = face; return }
        app.act({ play: face })
    }

    actions: [
        Btn { u: t.u; text: "Take trump card"; visible: !!t.vv.canExchange && !t.asking; enabled: t.canAct; onClicked: t.app.act({ exchange: true }) },
        Btn { u: t.u; text: "Close"; visible: !!t.vv.canClose && !t.asking; enabled: t.canAct; onClicked: t.closing = true }
    ]

    Item {
        id: table
        anchors.fill: parent
        readonly property bool over: t.vv.phase === "over"
        readonly property int cw: Math.round(Math.min(width * (t.land ? 0.13 : 0.17), (height - 300 * t.u) / 1.42, 220 * t.u))
        readonly property int ch: Math.round(cw * 1.42)
        readonly property int small: Math.round(Theme.small * t.u)
        readonly property int body: Math.round(Theme.body * t.u)
        function tricks(n) { return n + (n === 1 ? " trick" : " tricks") }

        Column {
            visible: !t.asking
            anchors.horizontalCenter: parent.horizontalCenter
            anchors.top: parent.top
            spacing: Math.round(24 * t.u)

            Row {
                visible: !table.over
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: Math.round(36 * t.u)
                // The stock: a back with the count.
                Column {
                    spacing: Math.round(8 * t.u)
                    Card { u: t.u; width: table.cw; height: table.ch; face: ""; visible: (t.vv.stockCount || 0) > 0 }
                    Rectangle {
                        visible: (t.vv.stockCount || 0) === 0
                        width: table.cw; height: table.ch; radius: Math.round(table.cw * 0.09); antialiasing: true
                        color: "transparent"; border.width: Theme.line; border.color: Theme.grey2
                        Label { anchors.centerIn: parent; text: "empty"; color: Theme.grey2; font.pixelSize: table.small }
                    }
                    Label {
                        anchors.horizontalCenter: parent.horizontalCenter; font.pixelSize: table.small
                        text: t.vv.closed ? "Closed" + (t.vv.closedByMe ? " by you" : "") : "Stock " + (t.vv.stockCount || 0)
                    }
                }
                // The trump card face up, or the trump suit once it is closed or drawn.
                Column {
                    spacing: Math.round(8 * t.u)
                    Card { u: t.u; width: table.cw; height: table.ch; face: (t.vv.trumpCard || [""])[0] || ""; visible: (t.vv.trumpCard || []).length === 1 }
                    Rectangle {
                        visible: (t.vv.trumpCard || []).length === 0
                        width: table.cw; height: table.ch; radius: Math.round(table.cw * 0.09); antialiasing: true
                        color: Theme.paper; border.width: Theme.outline * 2; border.color: Theme.ink
                        Suit { anchors.centerIn: parent; width: Math.round(table.cw * 0.55); height: width; s: t.vv.trump || 0 }
                    }
                    Label { anchors.horizontalCenter: parent.horizontalCenter; font.pixelSize: table.small; font.bold: true; text: "Trumps: " + t.suitWords[t.vv.trump || 0] }
                }
                // The open trick: the led card.
                Column {
                    spacing: Math.round(8 * t.u)
                    Card {
                        u: t.u; width: table.cw; height: table.ch; visible: (t.vv.table || []).length === 1
                        face: (t.vv.table || [""])[0] || ""; last: !!t.vv.myTurn
                    }
                    Rectangle {
                        visible: (t.vv.table || []).length === 0
                        width: table.cw; height: table.ch; radius: Math.round(table.cw * 0.09); antialiasing: true
                        color: "transparent"; border.width: Theme.line; border.color: Theme.grey2
                        Label { anchors.centerIn: parent; width: parent.width - 8; horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; text: "lead here"; color: Theme.grey3; font.pixelSize: table.small }
                    }
                    Label { anchors.horizontalCenter: parent.horizontalCenter; font.pixelSize: table.small; text: t.vv.strict ? "Follow and beat" : "Any card" }
                }
            }

            // The last trick, smaller, with who took it.
            Row {
                visible: (t.vv.lastTrick || []).length === 2
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: Math.round(14 * t.u)
                Label { anchors.verticalCenter: parent.verticalCenter; font.pixelSize: table.small; text: "Last trick, " + (t.vv.lastMine ? "yours:" : (t.theirName === "The tablet" ? "the tablet's:" : t.named ? t.theirName + "'s:" : "theirs:")) }
                Repeater {
                    id: rep1; readonly property var items: t.vv.lastTrick || []
                    model: items.length
                    Card { readonly property var modelData: rep1.items[index]; u: t.u; width: Math.round(table.cw * 0.6); height: Math.round(table.ch * 0.6); face: modelData }
                }
            }

            // The points: open to both, as every played card lay face up.
            Rectangle {
                anchors.horizontalCenter: parent.horizontalCenter
                width: Math.min(table.width, Math.round(900 * t.u)); height: pts.height + Math.round(24 * t.u)
                radius: Math.round(14 * t.u); antialiasing: true
                color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
                Column {
                    id: pts
                    anchors.centerIn: parent
                    width: parent.width - Math.round(32 * t.u)
                    spacing: Math.round(6 * t.u)
                    Label {
                        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.body; font.bold: true
                        text: "You: " + (t.vv.points || 0) + " points, " + table.tricks(t.vv.tricks || 0)
                            + ((t.vv.waiting || 0) > 0 ? ", " + t.vv.waiting + " waiting for a trick" : "")
                    }
                    Label {
                        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.body
                        text: t.theirName + ": " + (t.vv.theirPoints || 0) + " points, " + table.tricks(t.vv.theirTricks || 0)
                            + ((t.vv.theirWaiting || 0) > 0 ? ", " + t.vv.theirWaiting + " waiting for a trick" : "")
                    }
                    Label {
                        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.small
                        text: "Game points: you " + ((t.vv.score || [0])[0] || 0) + ", " + t.theirIn + " "
                            + ((t.vv.score || [0, 0])[1] || 0) + ". First to " + (t.vv.goal || 7) + "."
                    }
                }
            }

            Label {
                visible: !!t.vv.mine && !table.over
                width: table.width; horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap
                font.pixelSize: table.small
                text: "You " + (t.vv.mine || "") + "."
            }

            // The end: the other hand, face up, under the points.
            Label {
                visible: table.over
                font.bold: true; font.pixelSize: table.body
                text: (t.vv.shown || []).length === 0 ? t.theirName + ": no cards left" : t.theirName + " held:"
            }
            Hand {
                visible: table.over && (t.vv.shown || []).length > 0
                width: table.width; height: Math.round(table.ch * 1.1)
                u: t.u; maxCard: 170 * t.u
                cards: t.vv.shown || []
                active: false
            }
        }

        // A king or queen with its partner: show the marriage, or play the card alone.
        Column {
            visible: !table.over && t.marry !== ""
            anchors.centerIn: parent
            spacing: Math.round(24 * t.u)
            readonly property int suit: "SHDC".indexOf(t.marry.charAt(1))
            readonly property int worth: suit === (t.vv.trump || 0) ? 40 : 20
            Label { anchors.horizontalCenter: parent.horizontalCenter; font.bold: true; font.pixelSize: Math.round(Theme.big * t.u); text: "A marriage in " + t.suitWords[Math.max(0, parent.suit)] }
            Label {
                anchors.horizontalCenter: parent.horizontalCenter; width: table.width; horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap
                font.pixelSize: table.body
                text: "You hold the king and queen. Showing them counts " + parent.worth + (t.vv.tricks > 0 ? " now." : " once you take a trick.")
            }
            Btn { anchors.horizontalCenter: parent.horizontalCenter; u: t.u; strong: true; text: "Show the marriage (" + parent.worth + ")"; onClicked: t.app.act({ play: t.marry, marry: true }) }
            Btn { anchors.horizontalCenter: parent.horizontalCenter; u: t.u; text: "Play it without"; onClicked: t.app.act({ play: t.marry }) }
            Btn { anchors.horizontalCenter: parent.horizontalCenter; u: t.u; quiet: true; text: "Keep the card"; onClicked: t.marry = "" }
        }

        // Close the stock: asked once more, as it can not be undone.
        Column {
            visible: !table.over && t.closing
            anchors.centerIn: parent
            spacing: Math.round(24 * t.u)
            Label { anchors.horizontalCenter: parent.horizontalCenter; font.bold: true; font.pixelSize: Math.round(Theme.big * t.u); text: "Close the stock?" }
            Label {
                anchors.horizontalCenter: parent.horizontalCenter; width: table.width; horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap
                font.pixelSize: table.body
                text: "No one draws any more, and the strict rules hold. Reach 66, or " + t.theirIn + " gets 2 game points or more."
            }
            Btn { anchors.horizontalCenter: parent.horizontalCenter; u: t.u; strong: true; text: "Close the stock"; onClicked: t.app.act({ close: true }) }
            Btn { anchors.horizontalCenter: parent.horizontalCenter; u: t.u; quiet: true; text: "Keep it open"; onClicked: t.closing = false }
        }
    }
}
