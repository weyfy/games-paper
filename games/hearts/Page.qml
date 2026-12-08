import QtQuick
import "../../shell"
import "../../shell/cards"

// Hearts: four places round the trick. At the top the player across, at the sides the players left and right,
// at the foot my own box; the open trick lies in the middle, each card on the side of the one who played it.
// While no card of a new trick is down, the last trick stays in sight with the word of who took it. After a
// deal the middle holds the count: the deal's points and the game's points of the four.
// Each place draws its own box and its own trick card: a played card draws one card and one box, no other.
// A box carries the player's sign (Theme.seatSigns) besides its fill, so Colour: off tells the places apart.
CardTable {
    id: t
    gameId: "hearts"
    title: "Hearts"
    levelNote: "Gentle plays its lowest card. Fair ducks and hunts the queen of spades. Strong plays each card out many times in its head."
    showThem: false
    keptHand: true
    handMax: 300 * u
    handShare: land ? 0.29 : 0.22
    readonly property var vv: v || ({})
    readonly property string step: vv.step || ""
    readonly property bool over: vv.phase === "over"
    readonly property bool score: step === "score"
    readonly property var players: vv.players || []
    property var sel: [] // faces picked for the pass

    onVChanged: {
        const h = (v || ({})).hand || []
        sel = (v || ({})).step === "pass" ? sel.filter(f => h.indexOf(f) >= 0) : []
    }
    picked: sel.map(f => handCards.indexOf(f)).filter(i => i >= 0)
    dims: {
        if (step !== "play" || !canAct) return []
        const p = vv.playable || [], d = []
        for (let i = 0; i < handCards.length; i++) if (p.indexOf(i) < 0) d.push(i)
        return d
    }
    handLasts: step === "play" && (vv.trickNo || 0) === 0 ? (vv.got || []).map(f => handCards.indexOf(f)).filter(i => i >= 0) : []
    myText: score ? (over ? "The count of the last deal" : "The count of the deal") : step === "pass" && canAct ? "To pass: " + sel.length + " of 3"
        : step === "play" && (vv.trickNo || 0) === 0 && (vv.got || []).length > 0 ? "Marked: the cards you got" : ""

    // name: the place from me (0 me, 1 left, 2 across, 3 right) in a box and in the count.
    function name(r) {
        const p = players[r] || ({})
        if (r === 0) return "You"
        if (!p.tablet) return theirName
        return ["", "Tablet left", "Tablet across", "Tablet right"][r]
    }
    function nameIn(r) { const n = name(r); return r === 0 ? "you" : n === theirName ? theirIn : n.charAt(0).toLowerCase() + n.slice(1) }
    function fill(r) {
        const p = players[r] || ({})
        return r === 0 ? Theme.player1Fill : !p.tablet ? Theme.player2Fill : Theme.paper
    }
    function points(n) { return n === 1 ? "1 point" : n + " points" }
    function suitWord(f) { return ({ S: "spades", H: "hearts", D: "diamonds", C: "clubs" })[f.charAt(1)] || "" }
    function why(face) {
        const tr = vv.trick || [], lead = tr[vv.lead || 0] || ""
        if ((vv.trickNo || 0) === 0 && lead === "") return "The two of clubs leads the first trick."
        if (lead !== "" && face.charAt(1) !== lead.charAt(1)) return "Follow suit: play " + suitWord(lead) + "."
        if ((vv.trickNo || 0) === 0) return "No points on the first trick."
        return "Hearts are not broken yet: lead another suit."
    }

    onHandTapped: (i, face) => {
        if (over) return
        if (step === "pass") {
            if (!canAct) { app.notice("Your three cards are laid aside. Wait for the others."); return }
            const k = sel.indexOf(face)
            if (k >= 0) sel = sel.filter(f => f !== face)
            else if (sel.length >= 3) app.notice("Three cards go. Tap one to take it back.")
            else sel = sel.concat([face])
            return
        }
        if (step !== "play") return
        if (!canAct) { app.notice("Wait: " + (players.length ? nameIn(players.findIndex(p => p.turn)) : "") + " plays."); return }
        if ((vv.playable || []).indexOf(i) < 0) { app.notice(why(face)); return }
        app.act({ play: face })
    }

    endText: {
        if (!over) return ""
        const me = (players[0] || ({})).points || 0
        let low = me, who = 0
        for (let r = 1; r < players.length; r++) if (players[r].points < low) { low = players[r].points; who = r }
        if (vv.result === "win") return "You end with " + me + " points, the fewest at the table."
        if (vv.result === "draw") return "You share the fewest points: " + me + "."
        return name(who) + " ends with " + low + " points. You have " + me + (me - low <= 10 ? ": very close!" : ". Each deal is a new chance.")
    }

    actions: [
        Btn {
            u: t.u; text: "Pass"; strong: t.sel.length === 3
            visible: t.step === "pass" && t.canAct
            onClicked: t.sel.length !== 3 ? t.app.notice("Pick three cards to pass.") : t.app.act({ pass: t.sel })
        },
        Btn {
            u: t.u; text: "Next deal"; strong: true
            visible: t.score && !t.vv.ready && !t.over
            onClicked: t.app.act({ next: true })
        }
    ]

    // One place: the sign and the name, the points, and the turn.
    component Box: Rectangle {
        id: box
        property int r: 0
        readonly property var p: t.players[r] || ({})
        readonly property bool turn: !!p.turn
        readonly property int pad: Math.round(12 * t.u)
        radius: Math.round(14 * t.u); antialiasing: true
        color: t.fill(r)
        border.width: turn ? Math.round(8 * t.u) : Theme.outline
        border.color: turn ? Theme.target : Theme.ink
        Sign {
            id: sign
            x: box.pad + Math.round(4 * t.u); y: box.pad + Math.round(4 * t.u)
            width: Math.round(Theme.body * t.u); height: width
            kind: Theme.seatSigns[box.r]; colour: Theme.ink
        }
        Label {
            anchors.left: sign.right; anchors.leftMargin: box.pad; anchors.right: parent.right; anchors.rightMargin: box.pad
            anchors.verticalCenter: sign.verticalCenter
            elide: Text.ElideRight; font.bold: true; font.pixelSize: Math.round(Theme.body * t.u)
            text: t.name(box.r) + (box.turn ? "  ◀" : "")
        }
        Label {
            x: box.pad + Math.round(4 * t.u); width: parent.width - 2 * x
            anchors.bottom: parent.bottom; anchors.bottomMargin: box.pad
            elide: Text.ElideRight; font.pixelSize: Math.round(Theme.small * t.u)
            text: t.step === "pass" ? (box.p.passed ? "Passed · " : "Picks · ") + t.points(box.p.points || 0)
                : t.points(box.p.points || 0) + ((box.p.deal || 0) > 0 ? " · now +" + box.p.deal : "")
        }
    }

    Item {
        id: table
        anchors.fill: parent
        readonly property int pad: Math.round(16 * t.u)
        readonly property int boxH: Math.round(Theme.body * t.u * 1.6 + Theme.small * t.u * 1.4 + 3 * pad)
        // The cross of the trick: north and south 0.72 card heights off the middle, west and east 1.15 card
        // widths. Upright the across box sits over it and my box under it; on its side both sit at its left.
        readonly property int crossH: t.land ? height : height - 2 * boxH - 2 * pad
        readonly property int cw: Math.floor(Math.min(crossH / 3.47, (width - 2 * Math.round(400 * t.u) - 4 * pad) / 3.3))
        readonly property int ch: Math.round(cw * 1.42)
        readonly property int boxW: Math.min(Math.round(520 * t.u), Math.floor((width - 3.3 * cw - 4 * pad) / 2))
        readonly property int cx: Math.round(width / 2)
        readonly property int cy: Math.round(height / 2)
        // The trick shown: the open one, or the last one until a card of the next trick is down.
        readonly property bool openTrick: (t.vv.trick || []).some(f => f !== "")
        readonly property var shown: openTrick ? t.vv.trick : t.vv.last || ["", "", "", ""]
        readonly property int took: openTrick ? -1 : (t.vv.lastWin !== undefined ? t.vv.lastWin : -1)
        readonly property int sideX: cx - Math.round(cw / 2) - 2 * pad - boxW // on its side: across and me

        Box { r: 2; x: t.land ? table.sideX : table.cx - width / 2; y: 0; width: table.boxW; height: table.boxH }
        Box { r: 1; x: 0; y: table.cy - height / 2; width: table.boxW; height: table.boxH }
        Box { r: 3; x: table.width - width; y: table.cy - height / 2; width: table.boxW; height: table.boxH }
        Box { r: 0; x: t.land ? table.sideX : table.cx - width / 2; y: table.height - height; width: table.boxW; height: table.boxH }

        // The trick: card r lies on the side of place r, each on its own frame.
        Repeater {
            model: 4
            Item {
                id: slot
                visible: t.step !== "pass"
                readonly property string face: table.shown[index] || ""
                width: table.cw; height: table.ch
                x: table.cx - width / 2 + [0, -1.15, 0, 1.15][index] * table.cw
                y: table.cy - height / 2 + [0.72, 0, -0.72, 0][index] * table.ch
                z: [3, 1, 0, 2][index]
                Rectangle {
                    visible: slot.face === ""
                    anchors.fill: parent; radius: Math.round(table.cw * 0.09); antialiasing: true
                    color: Theme.paper; border.width: Theme.line; border.color: Theme.grey2
                    Sign { anchors.centerIn: parent; width: Math.round(table.cw * 0.22); height: width; kind: Theme.seatSigns[index]; colour: Theme.grey2 }
                }
                Card {
                    visible: slot.face !== ""
                    anchors.fill: parent; u: t.u; face: slot.face
                    last: table.took === index
                }
            }
        }
        Label { // who took the trick shown: under the right card, right of my card
            visible: t.step === "play" && table.took >= 0
            x: table.cx + Math.round(table.cw / 2) + table.pad; width: table.width - x - table.pad
            y: table.cy + Math.round(table.ch / 2) + table.pad
            wrapMode: Text.WordWrap; font.pixelSize: Math.round(Theme.small * t.u)
            text: table.took >= 0 ? (table.took === 0 ? "You took" : t.name(table.took) + " took") + " the last trick." : ""
        }

        // The pass: three places, with the cards I pick, then the cards I laid aside.
        Item {
            visible: t.step === "pass"
            readonly property int pw: Math.min(table.cw, Math.floor((table.width - 2 * table.boxW - 6 * table.pad) / 3.2))
            readonly property int labH: Math.round(Theme.body * t.u * 1.6)
            readonly property var cards: (t.vv.myPass || []).length > 0 ? t.vv.myPass : t.sel
            width: 3 * pw + 2 * table.pad; height: Math.round(pw * 1.42) + table.pad + labH
            x: table.cx - width / 2; y: table.cy - height / 2
            Repeater {
                model: 3
                Item {
                    x: index * (parent.pw + table.pad); width: parent.pw; height: Math.round(parent.pw * 1.42)
                    Rectangle {
                        visible: !parent.parent.cards[index]
                        anchors.fill: parent; radius: Math.round(parent.width * 0.09); antialiasing: true
                        color: Theme.paper; border.width: Theme.line; border.color: Theme.grey2
                    }
                    Card { visible: !!parent.parent.cards[index]; anchors.fill: parent; u: t.u; face: parent.parent.cards[index] || "" }
                }
            }
            Label {
                y: parent.height - parent.labH; width: parent.width; height: parent.labH
                horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                font.pixelSize: Math.round(Theme.body * t.u); font.bold: true
                text: ((t.vv.myPass || []).length > 0 ? "These go " : "Three cards go ")
                    + ({ left: "to the left", right: "to the right", across: "across" })[t.vv.passDir || "left"] + "."
            }
        }

        // The count after a deal, in the place of the empty hand: one cell for each player, in the order of the
        // boxes (me, left, across, right), the game's points large and the deal's points under them.
        Item {
            id: count
            visible: t.score
            readonly property int lineH: Math.round(Theme.body * t.u * 1.5)
            readonly property bool moonOn: (t.vv.moon !== undefined ? t.vv.moon : -1) >= 0
            y: table.height + 2 * t.gap + t.actH; width: table.width; height: t.handH
            Row {
                spacing: table.pad
                Repeater {
                    model: 4
                    Rectangle {
                        readonly property var p: t.players[index] || ({})
                        width: Math.floor((count.width - 3 * table.pad) / 4)
                        height: count.height - (count.moonOn ? count.lineH + table.pad : 0)
                        radius: Math.round(14 * t.u); antialiasing: true
                        color: t.fill(index); border.width: Theme.outline; border.color: Theme.ink
                        Sign {
                            id: cs
                            x: table.pad; y: table.pad; width: Math.round(Theme.body * t.u); height: width
                            kind: Theme.seatSigns[index]; colour: Theme.ink
                        }
                        Label {
                            anchors.left: cs.right; anchors.leftMargin: Math.round(10 * t.u); anchors.right: parent.right
                            anchors.rightMargin: table.pad; anchors.verticalCenter: cs.verticalCenter
                            elide: Text.ElideRight; font.bold: true; font.pixelSize: Math.round(Theme.body * t.u); text: t.name(index)
                        }
                        Label {
                            anchors.centerIn: parent
                            font.bold: true; font.pixelSize: Math.round(Theme.title * 1.6 * t.u); text: p.points || 0
                        }
                        Label {
                            anchors.bottom: parent.bottom; anchors.bottomMargin: table.pad; width: parent.width
                            horizontalAlignment: Text.AlignHCenter; font.pixelSize: Math.round(Theme.body * t.u)
                            text: "+" + (p.deal || 0) + " this deal"
                        }
                    }
                }
            }
            Label {
                visible: count.moonOn
                y: count.height - height; width: count.width; height: count.lineH
                verticalAlignment: Text.AlignVCenter; font.pixelSize: Math.round(Theme.body * t.u); font.bold: true
                text: count.moonOn ? (t.vv.moon === 0 ? "You" : t.name(t.vv.moon)) + " took all 26 points: the others get 26 each." : ""
            }
        }
    }
}
