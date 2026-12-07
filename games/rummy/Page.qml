import QtQuick
import "../../shell"
import "../../shell/cards"

// Rummy: the stock and the top discard at the top of the middle, with the score; the melds on the table
// below them. A tap on the stock or the discard draws. Taps on hand cards select them; "Lay down", "Add to
// meld" and "Discard" act on the selection. A tap on a meld adds the one selected card to it.
// The helper holds every rule; this page draws the view, checks a selection for a hint, and sends taps.
CardTable {
    id: t
    gameId: "rummy"
    title: "Rummy"
    levelNote: "Level 1 often misses a useful card. Level 3 remembers the discards and holds back cards the other could use."
    readonly property var vv: v || ({})
    readonly property bool drew: !!vv.drew
    readonly property bool over: vv.phase === "over"
    property var sel: []          // faces picked in my hand; faces survive the sorting of a new view
    property var prevHand: []
    property string fresh: ""     // the card just drawn, marked in the hand

    Component.onCompleted: prevHand = handCards.slice()
    // Read the new view itself here: the bindings on it may not have caught up yet.
    onVChanged: {
        const w = v || ({}), h = w.hand || []
        sel = sel.filter(f => h.indexOf(f) >= 0)
        if (w.myTurn && h.length === prevHand.length + 1) {
            const n = h.filter(f => prevHand.indexOf(f) < 0)
            fresh = n.length === 1 ? n[0] : ""
        } else if (!w.myTurn || !w.drew) fresh = ""
        prevHand = h.slice()
    }

    picked: sel.map(f => handCards.indexOf(f)).filter(i => i >= 0)
    handLast: fresh === "" ? -1 : handCards.indexOf(fresh)
    myText: "Hand: " + handCards.length + (handCards.length === 1 ? " card, " : " cards, ") + (vv.deadwood || 0) + " points"
    theirText: vv.theirs ? "Last move: " + vv.theirs : ""
    endText: {
        if (!over) return ""
        const they = theirName, why = vv.why || ""
        let s = why === "went out" ? (vv.result === "win" ? "You went out." : they + " went out.")
            : why === "the deal ran too long" ? "The deal ran too long." : "The stock ran out."
        if (vv.result === "win") s += " You score " + (vv.points || 0) + "."
        else if (vv.result === "loss") s += " " + they + " scores " + (vv.points || 0) + "."
        else s += " No one scores."
        const sc = vv.score || [0, 0]
        s += " Score: you " + sc[0] + ", " + they.toLowerCase() + " " + sc[1] + "."
        if (vv.matchOver) s += sc[0] > sc[1] ? " You win the match. Again starts a new one." : " " + they + " wins the match. Again starts a new one."
        else s += " First to " + (vv.target || 100) + " wins the match."
        return s
    }

    // The rules, in short, for a hint before a move goes out. The helper checks again.
    function rank(f) { return "A23456789TJQK".indexOf(f.charAt(0)) + 1 }
    function isMeld(fs) {
        if (fs.length < 3 || fs.length > 13) return false
        if (fs.length <= 4 && fs.every(f => rank(f) === rank(fs[0]))) return true
        if (!fs.every(f => f.charAt(1) === fs[0].charAt(1))) return false
        const r = fs.map(rank).sort((a, b) => a - b)
        for (let i = 1; i < r.length; i++) if (r[i] !== r[i - 1] + 1) return false
        return true
    }
    function fitsMeld(m, f) { return m.indexOf(f) < 0 && isMeld(m.concat([f])) }
    function mustDraw() { app.notice("Draw first: tap the stock or the top discard."); return false }

    onHandTapped: (i, face) => {
        if (!canAct) return
        const k = sel.indexOf(face)
        sel = k >= 0 ? sel.filter(f => f !== face) : sel.concat([face])
    }

    function layDown() {
        if (!drew) return mustDraw()
        if (!isMeld(sel)) {
            app.notice("No meld: a set is three or four of one rank, a run three or more of one suit in a row.")
            return
        }
        app.act({ meld: sel })
    }
    function addTo(to) {
        if (!drew) return mustDraw()
        if (sel.length !== 1) { app.notice("Select one card to add."); return }
        const m = (vv.melds || [])[to]
        if (!m || !fitsMeld(m, sel[0])) { app.notice("That card does not fit this meld."); return }
        app.act({ lay: sel[0], to: to })
    }
    function discard() {
        if (!drew) return mustDraw()
        if (sel.length !== 1) { app.notice("Select one card to discard."); return }
        if ((vv.took || []).indexOf(sel[0]) >= 0 && handCards.length > 1) {
            app.notice("The card you took from the discards may not go back at once.")
            return
        }
        app.act({ discard: sel[0] })
    }
    readonly property int fitIndex: {
        if (sel.length !== 1) return -1
        const i = handCards.indexOf(sel[0])
        return i >= 0 && vv.fits ? vv.fits[i] : -1
    }

    actions: [
        Btn { u: t.u; text: "Lay down"; visible: t.canAct && t.drew && t.sel.length >= 3; strong: t.isMeld(t.sel); onClicked: t.layDown() },
        Btn { u: t.u; text: "Add to meld"; visible: t.canAct && t.drew && t.fitIndex >= 0; onClicked: t.addTo(t.fitIndex) },
        Btn { u: t.u; text: "Discard"; visible: t.canAct && t.drew && t.sel.length === 1; onClicked: t.discard() },
        Btn { u: t.u; quiet: true; text: "Clear"; visible: t.canAct && t.sel.length > 1; onClicked: t.sel = [] }
    ]

    Item {
        id: table
        anchors.fill: parent
        readonly property int cw: Math.round(Math.min(width * (t.land ? 0.085 : 0.11), height * 0.2, 180 * t.u))
        readonly property int ch: Math.round(cw * 1.42)
        readonly property int mw: Math.round(Math.min(cw * 0.8, 130 * t.u))
        readonly property int mh: Math.round(mw * 1.42)
        readonly property int small: Math.round(Theme.small * t.u)
        readonly property int body: Math.round(Theme.body * t.u)

        Column {
            anchors.fill: parent
            spacing: Math.round(22 * t.u)

            Row {
                spacing: Math.round(32 * t.u)
                // The stock: a back with the count; a tap draws.
                Column {
                    spacing: Math.round(8 * t.u)
                    Card {
                        u: t.u; width: table.cw; height: table.ch; face: ""; visible: (t.vv.stockCount || 0) > 0
                        pressed: stockTap.pressed
                        MouseArea {
                            id: stockTap; anchors.fill: parent; enabled: t.canAct
                            onClicked: t.drew ? t.app.notice("You drew already: lay down cards or discard.") : t.app.act({ draw: true })
                        }
                    }
                    Rectangle {
                        visible: (t.vv.stockCount || 0) === 0
                        width: table.cw; height: table.ch; radius: Math.round(table.cw * 0.09); antialiasing: true
                        color: "transparent"; border.width: Theme.line; border.color: Theme.grey2
                        Label { anchors.centerIn: parent; text: "empty"; color: Theme.grey2; font.pixelSize: table.small }
                    }
                    Label { anchors.horizontalCenter: parent.horizontalCenter; font.pixelSize: table.small; text: "Stock " + (t.vv.stockCount || 0) }
                }
                // The top discard, face up; a tap takes it.
                Column {
                    spacing: Math.round(8 * t.u)
                    Card {
                        u: t.u; width: table.cw; height: table.ch; visible: (t.vv.top || []).length === 1
                        face: (t.vv.top || [""])[0] || ""
                        last: !!t.vv.myTurn && !t.drew && (t.vv.theirs || "").indexOf("discarded") === 0
                        pressed: pileTap.pressed
                        MouseArea {
                            id: pileTap; anchors.fill: parent; enabled: t.canAct
                            onClicked: t.drew ? t.app.notice("You drew already: lay down cards or discard.") : t.app.act({ take: true })
                        }
                    }
                    Rectangle {
                        visible: (t.vv.top || []).length === 0
                        width: table.cw; height: table.ch; radius: Math.round(table.cw * 0.09); antialiasing: true
                        color: "transparent"; border.width: Theme.line; border.color: Theme.grey2
                        Label { anchors.centerIn: parent; text: "none"; color: Theme.grey2; font.pixelSize: table.small }
                    }
                    Label { anchors.horizontalCenter: parent.horizontalCenter; font.pixelSize: table.small; text: "Discards " + (t.vv.pileCount || 0) }
                }
                // The score and the state of the deal: open to both.
                Rectangle {
                    width: Math.max(0, table.width - 2 * table.cw - 2 * Math.round(32 * t.u)); height: table.ch + Math.round(40 * t.u)
                    radius: Math.round(14 * t.u); antialiasing: true
                    color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
                    Column {
                        anchors.verticalCenter: parent.verticalCenter
                        x: Math.round(20 * t.u); width: parent.width - 2 * x
                        spacing: Math.round(6 * t.u)
                        Label {
                            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.body; font.bold: true
                            text: "Score: you " + ((t.vv.score || [0])[0] || 0) + ", " + t.theirIn + " "
                                + ((t.vv.score || [0, 0])[1] || 0) + ". First to " + (t.vv.target || 100) + "."
                        }
                        Label {
                            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.small
                            visible: !t.over
                            text: (t.vv.turnsLeft || 0) > 0 ? "The discards may become the stock " + (t.vv.turnsLeft === 1 ? "once more." : "twice more.")
                                : "When the stock runs out now, the deal ends."
                        }
                        Label {
                            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.small
                            visible: !!t.vv.mine && !t.over
                            text: "You " + (t.vv.mine || "") + "."
                        }
                        Label {
                            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.small
                            visible: t.canAct && t.drew && t.sel.length === 0
                            text: "Tap cards in your hand to select them."
                        }
                    }
                }
            }

            Label {
                visible: (t.vv.melds || []).length === 0 && !t.over
                font.pixelSize: table.small; color: Theme.grey3
                text: "No melds on the table yet."
            }

            // The melds on the table. Mine say "you"; a meld the selected card fits gets a heavy frame.
            Flow {
                width: table.width
                spacing: Math.round(18 * t.u)
                Repeater {
                    id: rep1; readonly property var items: t.vv.melds || []
                    model: items.length
                    Rectangle {
                        readonly property var modelData: rep1.items[index]
                        id: meld
                        readonly property var cs: modelData
                        readonly property bool mine: !!(t.vv.meldMine || [])[index]
                        readonly property bool fit: t.canAct && t.drew && t.sel.length === 1 && t.fitsMeld(cs, t.sel[0])
                        readonly property real step: Math.round(table.mw * 0.42)
                        width: table.mw + step * (cs.length - 1) + Math.round(20 * t.u)
                        height: table.mh + Math.round(62 * t.u)
                        radius: Math.round(12 * t.u); antialiasing: true
                        color: meldTap.pressed ? Theme.grey1 : mine ? Theme.player1Fill : Theme.paper
                        border.width: fit || meldTap.pressed ? Theme.outline * 3 : Theme.line
                        border.color: fit ? Theme.target : Theme.ink
                        Repeater {
                            id: rep2; readonly property var items: meld.cs
                            model: items.length
                            Card { readonly property var modelData: rep2.items[index]; u: t.u; x: Math.round(10 * t.u) + index * meld.step; y: Math.round(10 * t.u); width: table.mw; height: table.mh; face: modelData }
                        }
                        Label {
                            x: Math.round(10 * t.u); y: table.mh + Math.round(14 * t.u)
                            font.pixelSize: table.small; font.bold: meld.fit
                            text: meld.fit ? "tap: add" : meld.mine ? "you" : (t.theirName === "The tablet" ? "tablet" : t.named ? t.theirName : "they")
                        }
                        MouseArea { id: meldTap; anchors.fill: parent; enabled: t.canAct; onClicked: t.addTo(index) }
                    }
                }
            }

            // The end: the other hand, face up.
            Label {
                visible: t.over
                font.bold: true; font.pixelSize: table.body
                text: (t.vv.shown || []).length === 0 ? t.theirName + ": no cards left" : t.theirName + " held, " + t.worth(t.vv.shown) + " points:"
            }
            Hand {
                visible: t.over && (t.vv.shown || []).length > 0
                width: table.width; height: Math.round(table.ch * 1.1)
                u: t.u; maxCard: 150 * t.u
                cards: t.vv.shown || []
                active: false
            }
        }
    }
    function worth(fs) {
        let n = 0
        for (const f of fs) n += Math.min(10, rank(f))
        return n
    }
}
