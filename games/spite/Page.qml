import QtQuick
import "../../shell"
import "../../shell/cards"

// Spite and malice: three bands over the hand. At the top the other player's stock (its top open) and four side
// piles; in the middle the draw pile and the four builds, each with the rank it takes next; then my stock and
// my side piles. A tap picks a card (my stock's top, a side pile's top or a hand card); a second tap on a build
// lays it there, a tap on one of my side piles lays a hand card aside and ends the turn. The builds where the
// picked card fits carry a frame and the word "here".
// Each pile is its own item: a move draws the pile it left and the pile it reached, no other.
CardTable {
    id: t
    gameId: "spite"
    title: "Spite and malice"
    levelNote: "Gentle plays what fits. Fair also keeps the builds away from your stock. Strong reads your side piles too."
    showThem: false
    keptHand: true
    handMax: 330 * u
    handShare: land ? 0.27 : 0.36
    handCards: vv.mine || []
    readonly property var vv: v || ({})
    readonly property bool over: vv.phase === "over"
    property var sel: null // {k: "stock"} | {k: "side", i} | {k: "hand", i, face}
    onVChanged: sel = null
    picked: sel && sel.k === "hand" ? [sel.i] : []
    handActive: canAct
    myText: !canAct ? "Your hand" : !sel ? "Tap a card" : sel.k === "hand" ? "To the middle or a side pile" : "Tap a pile in the middle"

    // selFace: the face of the picked card, "" none.
    readonly property string selFace: !sel ? "" : sel.k === "stock" ? (vv.myStock || "")
        : sel.k === "side" ? topOf((vv.mySides || [])[sel.i]) : sel.face
    function topOf(p) { return p && p.length > 0 ? p[p.length - 1] : "" }
    function fits(face, need) { return face !== "" && need <= 12 && ("A23456789TJQ".indexOf(face.charAt(0)) + 1 === need || face.charAt(0) === "K") }
    function pick(s) {
        if (!canAct) { app.notice(over ? "The game is over." : "Wait: " + theirIn + " plays."); return }
        sel = sel && sel.k === s.k && sel.i === s.i ? null : s
    }
    function toBuild(b) {
        if (!canAct) { app.notice(over ? "The game is over." : "Wait: " + theirIn + " plays."); return }
        if (!sel) { app.notice("Tap a card first: your stock, a side pile or a hand card."); return }
        const need = vv.builds[b].need
        if (!fits(selFace, need)) { app.notice("This pile needs " + rankWord(need) + ". A king fits anywhere."); return }
        const a = sel.k === "stock" ? { stock: true } : sel.k === "side" ? { side: sel.i } : { hand: sel.face }
        a.to = b
        app.act(a)
    }
    function toSide(i) {
        if (sel && sel.k === "hand") { app.act({ hand: sel.face, discard: i }); return }
        if (sel && sel.k === "stock") { app.notice("A stock card goes only to the middle."); return }
        if (((vv.mySides || [])[i] || []).length === 0) {
            if (canAct) app.notice("To end your turn, tap a hand card, then a side pile.")
            return
        }
        pick({ k: "side", i: i })
    }
    function rankWord(n) { return ["", "an ace", "a 2", "a 3", "a 4", "a 5", "a 6", "a 7", "a 8", "a 9", "a 10", "a jack", "a queen"][n] || "" }
    function rankShort(n) { return ["", "A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q"][n] || "" }

    onHandTapped: (i, face) => pick({ k: "hand", i: i, face: face })

    endText: {
        if (!over) return ""
        const mine = vv.myStockN || 0, theirs = vv.theirN || 0
        if (vv.result === "win") return vv.ended ? "No card could move. Your stock was smaller: " + mine + " to " + theirs + "."
            : "Your stock is empty. " + theirName + " still had " + theirs + (theirs === 1 ? " card." : " cards.")
        if (vv.result === "draw") return "No card could move. Both stocks held " + mine + "."
        return theirName + " played out the stock first. You had " + mine + (mine === 1 ? " card" : " cards")
            + (mine <= 5 ? " left: so close!" : " left. The next game may go your way.")
    }

    // One side pile, fanned to the right: the top is whole, the cards under it show their left strip. Old cards
    // beyond the room are left out and counted.
    component Fan: Item {
        id: fan
        property var cards: []
        property bool mine: false
        property bool picked: false
        property bool target: false  // a hand card is picked: it may go here
        property int cw: 100
        readonly property int strip: Math.round(cw * 0.34)
        readonly property int room: Math.max(1, 1 + Math.floor((width - cw) / strip))
        readonly property int shown: Math.min(cards.length, room)
        readonly property var tail: cards.slice(cards.length - shown)
        signal tapped()
        Rectangle { // the place of an empty pile, and the frame of a target
            visible: fan.cards.length === 0 || fan.target
            x: fan.cards.length === 0 ? 0 : -Math.round(6 * t.u); y: x
            width: (fan.cards.length === 0 ? fan.cw : fan.cw + (fan.shown - 1) * fan.strip) - 2 * x
            height: Math.round(fan.cw * 1.42) - 2 * x
            radius: Math.round(fan.cw * 0.09); antialiasing: true
            color: "transparent"
            border.width: fan.target ? Math.round(8 * t.u) : Theme.line
            border.color: fan.target ? Theme.target : Theme.grey2
        }
        Repeater {
            model: fan.shown
            Card {
                u: t.u; face: fan.tail[index] || ""; x: index * fan.strip
                width: fan.cw; height: Math.round(fan.cw * 1.42)
                selected: fan.picked && index === fan.shown - 1
            }
        }
        Rectangle { // the count of the old cards left out, on the foot of the lowest card shown
            visible: fan.cards.length > fan.shown
            x: Math.round(4 * t.u); y: Math.round(fan.cw * 1.42) - height - Math.round(4 * t.u)
            width: under.implicitWidth + Math.round(12 * t.u); height: under.implicitHeight + Math.round(4 * t.u)
            radius: Math.round(6 * t.u); color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
            Label {
                id: under; anchors.centerIn: parent
                font.pixelSize: Math.round(Theme.small * t.u); font.bold: true; color: Theme.ink
                text: "+" + (fan.cards.length - fan.shown)
            }
        }
        MouseArea { anchors.fill: parent; enabled: fan.mine; onClicked: fan.tapped() }
    }

    // A band of one player: the name and counts, the stock's top, the four side piles.
    component Band: Rectangle {
        id: band
        property bool mine: false
        property string stock: ""
        property int stockN: 0
        property var sides: [[], [], [], []]
        property string head: ""
        property string note: ""
        readonly property int pad: Math.round(16 * t.u)
        readonly property int headH: Math.round(Theme.body * t.u * 1.5)
        readonly property int cw: Math.floor(Math.min((height - headH - 2 * pad) / 1.42, (width - 6 * pad) / 6.2))
        readonly property int stockW: cw + 2 * pad
        readonly property int fanW: Math.floor((width - stockW - 5 * pad) / 4)
        radius: Math.round(16 * t.u); antialiasing: true
        color: mine ? Theme.player1Fill : Theme.player2Fill
        border.width: Theme.outline; border.color: Theme.ink
        Label {
            id: headLabel
            x: band.pad; y: Math.round(band.pad / 2); height: band.headH; width: Math.min(implicitWidth, band.width * 0.5)
            verticalAlignment: Text.AlignVCenter; elide: Text.ElideRight
            font.bold: true; font.pixelSize: Math.round(Theme.body * t.u); text: band.head
        }
        Label {
            anchors.left: headLabel.right; anchors.leftMargin: band.pad * 2; anchors.right: parent.right; anchors.rightMargin: band.pad
            y: headLabel.y; height: band.headH
            verticalAlignment: Text.AlignVCenter; elide: Text.ElideRight; horizontalAlignment: Text.AlignRight
            font.pixelSize: Math.round(Theme.small * t.u); text: band.note
        }
        Item {
            x: band.pad; y: band.headH + band.pad
            width: band.cw; height: Math.round(band.cw * 1.42)
            Rectangle {
                visible: band.stockN === 0
                anchors.fill: parent; radius: Math.round(band.cw * 0.09); antialiasing: true
                color: "transparent"; border.width: Theme.line; border.color: Theme.grey2
            }
            Card {
                visible: band.stockN > 0
                u: t.u; face: band.stock; width: band.cw; height: Math.round(band.cw * 1.42)
                selected: band.mine && !!t.sel && t.sel.k === "stock"
            }
            MouseArea { anchors.fill: parent; enabled: band.mine && band.stockN > 0; onClicked: t.pick({ k: "stock" }) }
        }
        Repeater {
            model: 4
            Fan {
                x: band.stockW + band.pad * 2 + index * (band.fanW + band.pad); y: band.headH + band.pad
                width: band.fanW; height: band.height - y - band.pad
                cw: band.cw; mine: band.mine; cards: band.sides[index] || []
                picked: band.mine && !!t.sel && t.sel.k === "side" && t.sel.i === index
                target: band.mine && !!t.sel && t.sel.k === "hand"
                onTapped: t.toSide(index)
            }
        }
    }

    Item {
        id: table
        anchors.fill: parent
        readonly property int pad: Math.round(16 * t.u)
        readonly property int theirH: Math.round((height - 2 * pad) * 0.31)
        readonly property int midH: Math.round((height - 2 * pad) * 0.33)
        readonly property int myH: height - theirH - midH - 2 * pad

        Band {
            width: parent.width; height: table.theirH
            mine: false
            head: t.theirName + (t.vv.myTurn === false && !t.over ? "  ◀ to play" : "")
            note: (t.vv.prev && t.vv.prev.who === 2 && t.canAct ? "Laid " + t.vv.prev.builds + " in the middle · " : "")
                + "Stock " + (t.vv.theirN || 0) + " · hand " + (t.vv.theirCount || 0)
            stock: t.vv.theirStock || ""; stockN: t.vv.theirN || 0
            sides: t.vv.theirSides || [[], [], [], []]
        }

        // The middle: the draw pile and the four builds.
        Item {
            id: mid
            y: table.theirH + table.pad; width: parent.width; height: table.midH
            readonly property int labH: Math.round(Theme.body * t.u * 1.4)
            readonly property int cw: Math.floor(Math.min((height - labH - table.pad) / 1.42, (width - 6 * table.pad) / 5.6))
            readonly property int cellW: Math.floor((width - cw - 2 * table.pad) / 4)
            readonly property var last: t.vv.now && t.vv.now.lastTo >= 0 ? t.vv.now : t.vv.prev || ({})
            Item { // the draw pile: a back and its count
                width: mid.cw; height: parent.height
                Card { visible: (t.vv.drawN || 0) > 0; u: t.u; face: ""; width: mid.cw; height: Math.round(mid.cw * 1.42) }
                Label {
                    y: Math.round(mid.cw * 1.42) + Math.round(4 * t.u); width: mid.cw; height: mid.labH
                    horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                    font.pixelSize: Math.round(Theme.small * t.u); text: "Draw " + (t.vv.drawN || 0)
                }
            }
            Repeater {
                model: 4
                Item {
                    id: bld
                    readonly property var b: t.vv.builds ? t.vv.builds[index] : ({ top: "", need: 1, size: 0 })
                    readonly property bool fit: t.canAct && t.fits(t.selFace, b.need)
                    x: mid.cw + 2 * table.pad + index * mid.cellW + Math.round((mid.cellW - mid.cw) / 2)
                    width: mid.cw; height: parent.height
                    Rectangle {
                        x: -Math.round(8 * t.u); y: x; width: mid.cw - 2 * x; height: Math.round(mid.cw * 1.42) - 2 * x
                        radius: Math.round(mid.cw * 0.12); antialiasing: true
                        color: bld.fit ? Theme.selectFill : "transparent"
                        border.width: bld.fit ? Math.round(8 * t.u) : Theme.line
                        border.color: bld.fit ? Theme.target : Theme.grey2
                    }
                    Card {
                        visible: bld.b.size > 0
                        u: t.u; face: bld.b.top; width: mid.cw; height: Math.round(mid.cw * 1.42)
                        last: mid.last.lastTo === index && mid.last.builds > 0
                    }
                    Label {
                        visible: bld.b.size === 0
                        anchors.centerIn: parent; anchors.verticalCenterOffset: -mid.labH / 2
                        font.pixelSize: Math.round(Theme.body * t.u); color: Theme.grey3; text: "Ace"
                    }
                    Label {
                        y: Math.round(mid.cw * 1.42) + Math.round(4 * t.u); width: mid.cw; height: mid.labH
                        horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                        font.bold: bld.fit; font.pixelSize: Math.round(Theme.body * t.u)
                        text: bld.fit ? "▲ here" : "next " + t.rankShort(bld.b.need)
                    }
                    MouseArea { anchors.fill: parent; onClicked: t.toBuild(index) }
                }
            }
        }

        Band {
            y: table.theirH + table.midH + 2 * table.pad
            width: parent.width; height: table.myH
            mine: true
            head: "You"
            note: "Stock " + (t.vv.myStockN || 0)
            stock: t.vv.myStock || ""; stockN: t.vv.myStockN || 0
            sides: t.vv.mySides || [[], [], [], []]
        }
    }
}
