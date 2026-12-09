import QtQuick
import "../../shell"
import "../../shell/cards"

// Canasta for two. The hand is one place per kind with its count, so it never needs a scroll however large it
// grows: the naturals four to ace, then apart the black threes and the wild cards (twos, jokers). A tap on a
// place picks one more card of it and wraps to none; a wild card joins the rank picked last (or the own meld
// tapped last). Above the hand: the stock and the pile (top, size, frozen or not and why), the score and the
// first-meld minimum, then both sides' melds with their natural and wild cards and a sign for a canasta.
// After a hand the count takes the hand's place: one line per item for both sides. Where it does not fit there (on
// its side) the stock, the pile and the score give way and the count lies under the melds, never over them.
// The helper holds every rule; this page draws the view, adds up a pick for a hint, and sends taps.
CardTable {
    id: t
    gameId: "canasta"
    title: "Canasta"
    levelNote: "Gentle draws more than it takes and forgets the pile. Fair takes a rich pile. Strong remembers the pile, keeps it from you and freezes it."
    showHand: false
    readonly property var vv: v || ({})
    readonly property string step: vv.step || ""
    readonly property bool over: vv.phase === "over"
    readonly property bool drew: step === "meld"
    readonly property bool counting: step === "count"
    readonly property var mine: (vv.melds || [[], []])[0] || []
    readonly property var theirs: (vv.melds || [[], []])[1] || []
    readonly property bool down: !!(vv.down || [false])[0]
    readonly property int need: (vv.need || [50])[0] || 0
    readonly property string topFace: (vv.top || [""])[0] || ""

    // The places of the hand: kinds as the helper names them. 4..T J Q K A, then the black threes and the wilds.
    readonly property var kinds: ["4", "5", "6", "7", "8", "9", "T", "J", "Q", "K", "A", "3", "2", "X"]
    readonly property int apart: 11 // the first place of the threes and wild cards
    function kindOf(f) { return f === "JK" ? "X" : f.charAt(0) }
    function value(k) { return k === "X" ? 50 : k === "A" || k === "2" ? 20 : "89TJQK".indexOf(k) >= 0 ? 10 : 5 }
    function wild(k) { return k === "2" || k === "X" }
    function kindName(k, n) {
        const one = { "2": "two", "3": "black three", "4": "four", "5": "five", "6": "six", "7": "seven", "8": "eight", "9": "nine",
            "T": "ten", "J": "jack", "Q": "queen", "K": "king", "A": "ace", "X": "joker" }[k] || k
        return n === 1 ? one : one === "six" ? "sixes" : one + "s"
    }
    function label(k) { return k === "X" ? "Joker" : k === "T" ? "10" : k }

    // The hand by kind: the count and a face to draw.
    readonly property var held: {
        const n = {}
        for (const f of handCards) n[kindOf(f)] = (n[kindOf(f)] || 0) + 1
        return n
    }
    readonly property var faceOf: {
        const m = {}
        for (const f of handCards) if (!m[kindOf(f)]) m[kindOf(f)] = f
        return m
    }

    // The pick: per rank the naturals and the wild cards that join it; "" holds wild cards with no rank yet.
    property var pick: ({})
    property string lastK: ""
    function count(p, k) { return p[k] ? p[k].n + p[k].two + p[k].joker : 0 }
    function wildsUsed(p, w) { let s = 0; for (const k in p) s += w === "2" ? p[k].two : p[k].joker; return s }
    function pickedOf(k) { return wild(k) ? wildsUsed(pick, k) : pick[k] ? pick[k].n : 0 }
    readonly property int pickCards: { let s = 0; for (const k in pick) s += count(pick, k); return s }
    readonly property int pickPoints: {
        let s = 0
        for (const k in pick) s += pick[k].n * value(k) + pick[k].two * 20 + pick[k].joker * 50
        return s
    }
    function clear() { pick = ({}); lastK = "" }
    onVChanged: {
        // A new view: keep only what the hand still holds.
        const h = {}
        for (const f of (v && v.hand) || []) h[kindOf(f)] = (h[kindOf(f)] || 0) + 1
        if (!v || !v.myTurn || v.step !== "meld" && v.step !== "draw") { clear(); return }
        const p = {}
        let two = h["2"] || 0, jk = h["X"] || 0
        for (const k in pick) {
            const n = Math.min(pick[k].n, h[k] || 0), a = Math.min(pick[k].two, two), b = Math.min(pick[k].joker, jk)
            two -= a; jk -= b
            if (n + a + b > 0) p[k] = { n: n, two: a, joker: b }
        }
        pick = p
    }

    function tapKind(k) {
        if (!canAct || counting) return
        const has = held[k] || 0
        if (has === 0) return
        const p = JSON.parse(JSON.stringify(pick))
        if (!wild(k)) {
            const e = p[k] || { n: 0, two: 0, joker: 0 }
            e.n = e.n >= has ? 0 : e.n + 1
            p[k] = e
            lastK = e.n > 0 ? k : lastK === k ? "" : lastK
        } else {
            const to = lastK, e = p[to] || { n: 0, two: 0, joker: 0 }, f = k === "2" ? "two" : "joker"
            if (wildsUsed(p, k) < has) e[f]++
            else if (e[f] > 0) e[f] = 0
            else { app.notice("All your " + kindName(k, 2) + " are picked. Clear starts again."); return }
            p[to] = e
        }
        for (const x in p) if (count(p, x) === 0) delete p[x]
        pick = p
    }
    function tapMeld(k) {
        if (!canAct || counting) return
        lastK = k
        app.notice("Wild cards you pick now go to your " + kindName(k, 2) + ".")
    }
    function groups() {
        const gs = []
        for (const k of kinds) { // in the order of the hand
            if (!pick[k]) continue
            const e = pick[k], g = { k: k }
            if (e.n) g.n = e.n
            if (e.two) g.two = e.two
            if (e.joker) g.joker = e.joker
            gs.push(g)
        }
        return gs
    }
    function hasMeld(k) { return mine.some(m => m.k === k) }
    // A hint only, for the strong button: each picked rank joins one of my melds or holds two naturals and
    // three cards. The engine decides.
    readonly property bool meldLooks: {
        if (pickCards === 0 || pick[""]) return false
        for (const g of groups()) {
            const n = g.n || 0, w = (g.two || 0) + (g.joker || 0)
            if (!hasMeld(g.k) && (n < 2 || n + w < 3)) return false
        }
        return true
    }

    function meldNow() {
        if (!drew) { app.notice("Draw first: tap the stock, or take the pile."); return }
        if (pick[""]) { app.notice("Wild cards need a rank: tap a rank first, or one of your melds, then the wild card."); return }
        if (pickCards === 0) { app.notice("Tap the ranks in your hand to pick cards."); return }
        app.act({ meld: groups() })
    }
    function discardNow() {
        if (!drew) { app.notice("Draw first: tap the stock, or take the pile."); return }
        if (pickCards !== 1) { app.notice("Pick one card to discard."); return }
        for (const k in pick) {
            const e = pick[k]
            app.act({ discard: e.n ? k : e.two ? "2" : "X" })
        }
    }
    function takeNow() {
        if (drew) { discardNow(); return }
        if (topFace === "") { app.notice("The pile is empty."); return }
        if (pick[""]) { app.notice("Wild cards need a rank: tap a rank first, then the wild card."); return }
        const k = kindOf(topFace), gs = groups()
        if (!gs.some(g => g.k === k) && !hasMeld(k) && !wild(k) && k !== "3") {
            // Nothing picked for the top card: the two naturals, or one and a wild card, as the hand allows.
            const n = held[k] || 0, two = (held["2"] || 0) - wildsUsed(pick, "2"), jk = (held["X"] || 0) - wildsUsed(pick, "X")
            if (n >= 2) gs.push({ k: k, n: 2 })
            else if (n === 1 && two > 0) gs.push({ k: k, n: 1, two: 1 })
            else if (n === 1 && jk > 0) gs.push({ k: k, n: 1, joker: 1 })
        }
        app.act({ take: gs })
    }

    readonly property string pickLine: {
        if (pickCards === 0) return ""
        let s = "Picked " + pickCards + (pickCards === 1 ? " card, " : " cards, ") + pickPoints + " points"
        if (!down && !counting) {
            const top = !drew && topFace !== "" ? value(kindOf(topFace)) : 0
            const sum = pickPoints + top
            s += top ? " (" + sum + " with the top card)" : ""
            s += sum >= need ? ": the first meld is met." : ": the first meld needs " + need + "."
        } else s += "."
        if (lastK !== "" && pickCards > 0) s += " Wild cards go to the " + kindName(lastK, 2) + "."
        return s
    }

    myText: counting ? "" : "Hand: " + handCards.length + (handCards.length === 1 ? " card" : " cards")
    theirText: vv.theirs ? "Last turn: " + vv.theirs : ""
    endText: {
        if (!over) return ""
        const p = vv.points || [0, 0], c = vv.count
        const a = c ? c.after : p
        return "Final score: you " + a[0] + ", " + theirIn + " " + a[1] + ". The game went to " + (vv.goal || 5000) + "."
    }

    actions: [
        Btn { u: t.u; text: "Draw"; strong: true; visible: t.canAct && t.step === "draw" && !t.vv.mustTake; onClicked: t.app.act({ draw: true }) },
        Btn { u: t.u; text: "Take pile"; strong: !!t.vv.mustTake; visible: t.canAct && t.step === "draw" && t.topFace !== ""; onClicked: t.takeNow() },
        Btn { u: t.u; text: "Meld"; strong: t.meldLooks && (t.down || t.pickPoints >= t.need); visible: t.canAct && t.drew && t.pickCards > 0; onClicked: t.meldNow() },
        Btn { u: t.u; text: "Discard"; strong: t.pickCards === 1 && !t.meldLooks; visible: t.canAct && t.drew && t.pickCards === 1; onClicked: t.discardNow() },
        Btn { u: t.u; quiet: true; text: "Clear"; visible: t.canAct && t.pickCards > 0; onClicked: t.clear() },
        Btn { u: t.u; text: "Next hand"; strong: true; visible: t.counting && !t.over && !t.vv.ready; onClicked: t.app.act({ next: true }) }
    ]

    sheetExtra: [
        Choice {
            id: goalC; width: parent ? parent.width : 0; u: t.u; title: "Play to"
            value: 5000
            options: [[5000, "5000"], [3000, "3000, shorter"], [1500, "1500, shorter"]]
        }
    ]
    options: function () { return ({ goal: goalC.value }) }

    Item {
        id: table
        anchors.fill: parent
        readonly property int gap: Math.round(20 * t.u)
        readonly property int small: Math.round(Theme.small * t.u)
        readonly property int body: Math.round(Theme.body * t.u)
        // The top row: the stock and the pile as cards, the score box beside them. On a short page (on its side, and
        // more so on two tablets, where the seat band takes a row) the two cards give way, so the hand keeps its size.
        readonly property int cw: Math.round(Math.min(width * (t.land ? 0.075 : 0.1), 160 * t.u, height * 0.12))
        readonly property int ch: Math.round(cw * 1.42)
        readonly property int topH: ch + Math.round(48 * t.u)
        // A meld: a box with a small card and its natural count, the wild cards and the canasta sign under it. A row
        // holds twelve on its side and eight upright; upright a side with more than eight melds takes two rows.
        readonly property int perRow: t.land ? 12 : 8
        readonly property int mgap: Math.round(10 * t.u)
        readonly property int mw: Math.round(Math.min(170 * t.u, (width - (perRow - 1) * mgap) / perRow))
        readonly property int mh0: Math.round(Math.min(mw * 1.18, 200 * t.u))
        function meldRows(n) { return n > perRow ? 2 : 1 }
        function sideH0(n) { const r = meldRows(n); return body + mgap + r * mh0 + (r - 1) * mgap }
        // The count: a row for the title with the two columns, then one per line; nine lines, eight at the end
        // of the game (no next first meld). Where it does not fit in the hand's place (countLow) the top row gives
        // way, the melds move up, and they shrink as far as the count needs (two tablets on its side). The score box
        // goes with the top row, so there the count takes one line more: the score before this hand. Its rows are a
        // little lower (1.3 times the text), so the melds give up only a few pixels for it (lowNeed).
        readonly property int countRows: t.over ? 9 : 10
        readonly property int countNeed: countRows * Math.round(body * 1.4) + Math.round(32 * t.u)
        readonly property bool countLow: t.counting && height - (topH + sideH0(t.theirs.length) + sideH0(t.mine.length) + 3 * gap) < countNeed
        readonly property int lowNeed: Math.max(countNeed, (countRows + 1) * Math.ceil(body * 1.3) + Math.round(32 * t.u))
        readonly property int topY: countLow ? 0 : topH + gap
        readonly property int meldBoxes: meldRows(t.theirs.length) + meldRows(t.mine.length)
        readonly property int mh: !countLow ? mh0 : Math.max(0, Math.min(mh0, Math.floor((height - lowNeed - 2 * gap
            - 2 * (body + mgap) - (meldBoxes - 2) * mgap) / meldBoxes)))
        function sideH(n) { const r = meldRows(n); return body + mgap + r * mh + (r - 1) * mgap }
        readonly property int theirH: sideH(t.theirs.length)
        readonly property int myH: sideH(t.mine.length)
        // The hand: 14 places, two rows of 7 upright, one row on its side.
        readonly property int cols: t.land ? 14 : 7
        readonly property int rows: t.land ? 1 : 2
        readonly property int hgap: Math.round(14 * t.u)
        readonly property int sep: Math.round(36 * t.u)
        readonly property int handTop: topH + theirH + myH + 3 * gap
        readonly property int handH: height - handTop
        readonly property int tileW: Math.floor((width - (cols - 1) * hgap - sep) / cols)
        readonly property int lineH: Math.round(Theme.body * 1.3 * t.u)
        // The words under the hand (the pick, the first meld) keep their own lines, two upright and one on its side
        // (a wide line); the cards share the rest. On two tablets the seat band takes a row off the page, so there
        // the height, not the width, sets the card.
        readonly property int noteH: (t.land ? 1 : 2) * lineH
        readonly property int cardW: Math.floor(Math.max(0, Math.min(tileW, ((handH - noteH) / rows - lineH - hgap) / 1.42)))
        readonly property int cardH: Math.round(cardW * 1.42)
        readonly property int tileH: cardH + lineH

        // The stock: a back with its size. A tap draws.
        Column {
            id: stockCol
            visible: !table.countLow
            spacing: Math.round(6 * t.u)
            Card {
                u: t.u; width: table.cw; height: table.ch; face: ""; visible: (t.vv.stockCount || 0) > 0
                pressed: stockTap.pressed
                MouseArea {
                    id: stockTap; anchors.fill: parent; anchors.margins: -Math.round(8 * t.u); enabled: t.canAct
                    onClicked: t.drew ? t.app.notice("You drew already: meld, or discard one card.") : t.app.act({ draw: true })
                }
            }
            Rectangle {
                visible: (t.vv.stockCount || 0) === 0
                width: table.cw; height: table.ch; radius: Math.round(table.cw * 0.09); antialiasing: true
                color: "transparent"; border.width: Theme.line; border.color: Theme.grey2
                Label { anchors.centerIn: parent; text: "empty"; color: Theme.grey3; font.pixelSize: table.small }
                MouseArea { anchors.fill: parent; enabled: t.canAct && !t.drew; onClicked: t.app.act({ draw: true }) }
            }
            Label { anchors.horizontalCenter: parent.horizontalCenter; font.pixelSize: table.small; text: "Stock " + (t.vv.stockCount || 0) }
        }
        // The pile: its top card, its size, and a frozen tag. A tap takes it, or discards the one picked card.
        Column {
            id: pileCol
            visible: !table.countLow
            x: table.cw + Math.round(28 * t.u)
            spacing: Math.round(6 * t.u)
            Item {
                width: table.cw; height: table.ch
                Card {
                    anchors.fill: parent; u: t.u; visible: t.topFace !== ""; face: t.topFace
                    pressed: pileTap.pressed
                }
                Rectangle {
                    visible: t.topFace === ""
                    anchors.fill: parent; radius: Math.round(table.cw * 0.09); antialiasing: true
                    color: "transparent"; border.width: Theme.line; border.color: Theme.grey2
                    Label { anchors.centerIn: parent; text: "empty"; color: Theme.grey3; font.pixelSize: table.small }
                }
                // Frozen: a band across the card with the word. Frozen by a wild card or a red three: white on the
                // colour for "no"; frozen only until my first meld: ink on paper. The line beside it says why.
                Rectangle {
                    visible: t.topFace !== "" && (!!t.vv.frozen || !t.down) && !t.counting
                    anchors.left: parent.left; anchors.right: parent.right; anchors.bottom: parent.bottom
                    anchors.margins: -Math.round(4 * t.u)
                    height: Math.round(table.small * 1.5)
                    color: t.vv.frozen ? Theme.bad : Theme.paper; border.width: Theme.outline; border.color: Theme.ink
                    Label {
                        anchors.centerIn: parent; font.bold: true; font.pixelSize: table.small
                        color: t.vv.frozen && Theme.on ? Theme.paper : Theme.ink
                        text: "FROZEN"
                    }
                }
                MouseArea {
                    id: pileTap; anchors.fill: parent; anchors.margins: -Math.round(8 * t.u); enabled: t.canAct && !t.counting
                    onClicked: t.takeNow()
                }
            }
            Label { anchors.horizontalCenter: parent.horizontalCenter; font.pixelSize: table.small; text: "Pile " + (t.vv.pileCount || 0) }
        }
        // The score, the first-meld minimum until it is met, and why the pile may or may not be taken.
        Rectangle {
            visible: !table.countLow
            x: pileCol.x + table.cw + Math.round(28 * t.u)
            width: table.width - x; height: table.topH
            radius: Math.round(14 * t.u); antialiasing: true
            color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
            Column {
                anchors.verticalCenter: parent.verticalCenter
                x: Math.round(18 * t.u); width: parent.width - 2 * x
                spacing: Math.round(6 * t.u)
                Label {
                    width: parent.width; elide: Text.ElideRight; font.pixelSize: table.body; font.bold: true
                    text: (t.counting ? "Before this hand: you " : "Score: you ") + ((t.vv.points || [0])[0] || 0) + ", " + t.theirIn + " " + ((t.vv.points || [0, 0])[1] || 0)
                        + ". Goal " + (t.vv.goal || 5000) + "."
                }
                Label {
                    width: parent.width; wrapMode: Text.Wrap; maximumLineCount: t.land ? 1 : 2; elide: Text.ElideRight; font.pixelSize: table.body
                    visible: !t.down && !t.counting && !t.over
                    text: "First meld: " + t.need + " points or more."
                }
                Label {
                    width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 3; elide: Text.ElideRight; font.pixelSize: table.small
                    visible: text !== "" && !t.counting
                    text: t.vv.pileLine || ""
                }
            }
        }

        // Both sides' melds: theirs above, mine below. A canasta has a heavy frame and a sign: a filled disc for a
        // natural canasta, a ring for a mixed one, each with its word.
        Repeater {
            model: 2
            Item {
                id: side
                readonly property bool me: index === 1
                readonly property var ms: me ? t.mine : t.theirs
                readonly property int who: me ? 0 : 1
                y: table.topY + index * (table.theirH + table.gap)
                width: table.width; height: me ? table.myH : table.theirH
                Label {
                    width: parent.width; elide: Text.ElideRight; font.pixelSize: table.body; font.bold: side.me
                    readonly property int red: (t.vv.red || [0, 0])[side.who] || 0
                    readonly property int cn: (t.vv.canastas || [0, 0])[side.who] || 0
                    text: (side.me ? "Your melds" : t.named ? t.theirName + "'s melds" : t.theirName === "The tablet" ? "The tablet's melds" : "Their melds")
                        + (side.ms.length === 0 ? ": none yet" : ": " + side.ms.length + ", canastas " + cn)
                        + (red > 0 ? ". Red threes " + red : "")
                        + (!side.me && !((t.vv.down || [false, false])[1]) && !t.counting ? ". Their first meld: " + ((t.vv.need || [0, 50])[1]) : "")
                }
                // An empty row keeps its place: a light frame where the first meld goes.
                Rectangle {
                    visible: side.ms.length === 0
                    y: table.body + table.mgap
                    width: Math.min(parent.width, 4 * table.mw + 3 * table.mgap); height: table.mh
                    radius: Math.round(10 * t.u); antialiasing: true
                    color: "transparent"; border.width: Theme.line; border.color: Theme.grey2
                    Label {
                        anchors.centerIn: parent; width: parent.width - 2 * Math.round(16 * t.u)
                        horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                        color: Theme.grey3; font.pixelSize: table.small
                        text: side.me ? "Your first meld goes here." : "Their first meld goes here."
                    }
                }
                Repeater {
                    id: mrep; readonly property var items: side.ms
                    model: items.length
                    Rectangle {
                        readonly property var modelData: mrep.items[index]
                        id: mb
                        readonly property var m: modelData
                        readonly property bool can: m.kind === "natural" || m.kind === "mixed"
                        readonly property bool aim: side.me && t.lastK === m.k && t.pickCards > 0
                        x: (index % table.perRow) * (table.mw + table.mgap)
                        y: table.body + table.mgap + Math.floor(index / table.perRow) * (table.mh + table.mgap)
                        width: table.mw; height: table.mh
                        radius: Math.round(10 * t.u); antialiasing: true
                        color: meldTap.pressed ? Theme.grey1 : m.kind === "natural" ? Theme.goodFill : side.me ? Theme.player1Fill : Theme.player2Fill
                        border.width: mb.can || mb.aim || meldTap.pressed ? Theme.outline * 3 : Theme.line
                        border.color: mb.aim ? Theme.target : Theme.ink
                        readonly property int pad: Theme.outline * 3 + Math.round(6 * t.u) // clear of the heavy frame
                        readonly property int lh: Math.round(table.small * 1.25)
                        readonly property int fw: Math.round(Math.min(width * 0.4, (height - 2 * pad - 2 * lh) / 1.42))
                        Card { x: mb.pad; y: mb.pad; u: t.u; width: mb.fw; height: Math.round(mb.fw * 1.42); face: mb.m.face || "" }
                        // The natural cards beside the small card, big.
                        Label {
                            x: mb.pad * 2 + mb.fw; y: mb.pad; width: mb.width - x - mb.pad; elide: Text.ElideRight
                            font.pixelSize: Math.round(Theme.big * t.u); font.bold: true; text: "" + mb.m.nat
                        }
                        // The wild cards, then the canasta sign or how many cards are still missing.
                        Label {
                            x: mb.pad; y: mb.height - mb.pad - 2 * mb.lh; width: mb.width - 2 * mb.pad; height: mb.lh
                            verticalAlignment: Text.AlignVCenter; elide: Text.ElideRight
                            font.pixelSize: table.small; text: mb.m.wild === 0 ? "no wild" : "+" + mb.m.wild + " wild"
                        }
                        Row {
                            x: mb.pad; y: mb.height - mb.pad - mb.lh; height: mb.lh
                            spacing: Math.round(6 * t.u)
                            Rectangle {
                                visible: mb.can; anchors.verticalCenter: parent.verticalCenter
                                width: Math.round(table.small * 0.7); height: width; radius: width / 2; antialiasing: true
                                color: mb.m.kind === "natural" ? Theme.ink : Theme.paper
                                border.width: Math.max(2, Math.round(4 * t.u)); border.color: Theme.ink
                            }
                            Label {
                                anchors.verticalCenter: parent.verticalCenter
                                font.pixelSize: table.small; font.bold: mb.can
                                text: mb.m.kind === "natural" ? "natural" : mb.m.kind === "mixed" ? "mixed" : (7 - mb.m.nat - mb.m.wild) + " to go"
                            }
                        }
                        MouseArea { id: meldTap; anchors.fill: parent; enabled: side.me && t.canAct && t.drew; onClicked: t.tapMeld(mb.m.k) }
                    }
                }
            }
        }

        // My hand: one place per kind. The count under each card; picked cards in the select colour with a tick.
        Item {
            id: hand
            visible: !t.counting
            y: table.handTop; width: table.width; height: table.handH
            Repeater {
                model: 14
                Item {
                    id: place
                    readonly property string k: t.kinds[index]
                    readonly property int n: t.held[k] || 0
                    readonly property int p: t.pickedOf(k)
                    readonly property int col: index % table.cols
                    readonly property int row: Math.floor(index / table.cols)
                    x: col * (table.tileW + table.hgap) + (index >= t.apart ? table.sep : 0)
                    y: row * (table.tileH + table.hgap)
                    width: table.tileW; height: table.tileH
                    Card {
                        visible: place.n > 0
                        anchors.horizontalCenter: parent.horizontalCenter
                        u: t.u; width: table.cardW; height: table.cardH
                        face: t.faceOf[place.k] || ""
                        selected: place.p > 0
                        pressed: tap.pressed
                    }
                    Rectangle {
                        visible: place.n === 0
                        anchors.horizontalCenter: parent.horizontalCenter
                        width: table.cardW; height: table.cardH; radius: Math.round(table.cardW * 0.09); antialiasing: true
                        color: "transparent"; border.width: Theme.line; border.color: Theme.grey2
                        Label { anchors.centerIn: parent; text: t.label(place.k); color: Theme.grey2; font.pixelSize: table.body }
                    }
                    Label {
                        anchors.horizontalCenter: parent.horizontalCenter
                        y: table.cardH + Math.round(4 * t.u)
                        width: parent.width; horizontalAlignment: Text.AlignHCenter; elide: Text.ElideRight
                        font.pixelSize: table.body; font.bold: place.p > 0
                        color: place.n === 0 ? Theme.grey2 : place.p > 0 ? Theme.select : Theme.ink
                        text: place.n === 0 ? "0" : place.p > 0 ? "✓" + place.p + " of " + place.n : "×" + place.n
                    }
                    MouseArea { id: tap; anchors.fill: parent; enabled: t.canAct && place.n > 0; onClicked: t.tapKind(place.k) }
                }
            }
            // The words between the hand and the buttons: the pick and the first meld.
            Label {
                anchors.bottom: parent.bottom
                width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                font.pixelSize: table.body
                visible: text !== ""
                text: t.pickLine !== "" ? t.pickLine
                    : t.canAct && t.drew ? (t.down ? "Tap ranks to meld; pick one card to discard." : "First meld: " + t.need + " points. Tap ranks to pick cards.")
                    : ""
            }
        }

        // The count of the hand: one line per item, both sides, then the game score and, while the game goes on,
        // the next minimum. It takes the place of the hand, or lies under the melds (table.countLow); there the score
        // box is gone, so a line with the score before this hand comes first in the sum: before + this hand = game.
        Rectangle {
            visible: t.counting && !!t.vv.count
            y: table.countLow ? table.topY + table.theirH + table.gap + table.myH + table.gap : table.handTop
            width: table.width; height: table.height - y
            radius: Math.round(14 * t.u); antialiasing: true
            color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
            readonly property var c: t.vv.count || ({ t: [{}, {}], after: [0, 0], need: [50, 50], out: -1, end: "" })
            readonly property var a: c.t[0] || ({})
            readonly property var b: c.t[1] || ({})
            readonly property string title: (c.end === "stock" ? "The stock ran out." : c.out === 0 ? (c.end === "concealed" ? "You went out concealed." : "You went out.")
                : c.out === 1 ? t.theirName + (c.end === "concealed" ? " went out concealed." : " went out.") : "The hand is over.")
                + (table.countLow ? " Goal " + (t.vv.goal || 5000) + "." : "")
            readonly property var lines: [
                ["Going out: 100, concealed 200", a.out || 0, b.out || 0],
                ["Natural canastas, 500 each", 500 * (a.natural || 0), 500 * (b.natural || 0)],
                ["Mixed canastas, 300 each", 300 * (a.mixed || 0), 300 * (b.mixed || 0)],
                ["Red threes: 100 each, 800 for four; minus with no meld", a.redPts || 0, b.redPts || 0],
                ["Melded cards, their values", a.melded || 0, b.melded || 0],
                ["Cards left in hand, taken off", -(a.left || 0), -(b.left || 0)]
            ].concat(table.countLow ? [["Before this hand", (c.after || [0, 0])[0] - (a.total || 0), (c.after || [0, 0])[1] - (b.total || 0)]] : [], [
                ["This hand", a.total || 0, b.total || 0],
                ["Game score", (c.after || [0, 0])[0], (c.after || [0, 0])[1]]
            ].concat(t.over ? [] : [["Next first meld", (c.need || [50, 50])[0], (c.need || [50, 50])[1]]]))
            id: tally
            // The row (the title is row 0) of the sum's first line, "Before this hand" or "This hand": a rule above it,
            // it and the rows under it bold.
            readonly property int sumAt: lines.length - (t.over ? 2 : 3) + 1 - (table.countLow ? 1 : 0)
            readonly property int rowH: Math.floor((height - Math.round(32 * t.u)) / (lines.length + 1))
            readonly property int numW: Math.round(Math.min(220 * t.u, width * 0.18))
            Repeater {
                model: tally.lines.length + 1
                Item {
                    // Row 0: how the hand ended (with the goal when the score box gave way), and the two columns.
                    readonly property var r: index === 0 ? [tally.title, "You", t.named ? t.theirName : t.theirName === "The tablet" ? "Tablet" : "They"] : tally.lines[index - 1]
                    readonly property bool strongRow: index === 0 || index >= tally.sumAt
                    x: Math.round(20 * t.u); y: Math.round(12 * t.u) + index * tally.rowH
                    width: tally.width - 2 * x; height: tally.rowH
                    Rectangle {
                        visible: index === tally.sumAt; width: parent.width; height: Theme.outline; color: Theme.ink
                    }
                    Label {
                        width: parent.width - 2 * tally.numW; height: parent.height; verticalAlignment: Text.AlignVCenter
                        elide: Text.ElideRight; font.pixelSize: table.body; font.bold: parent.strongRow
                        text: "" + parent.r[0]
                    }
                    Label {
                        x: parent.width - 2 * tally.numW; width: tally.numW; height: parent.height
                        verticalAlignment: Text.AlignVCenter; horizontalAlignment: Text.AlignRight; elide: Text.ElideRight
                        font.pixelSize: table.body; font.bold: parent.strongRow
                        text: "" + parent.r[1]
                    }
                    Label {
                        x: parent.width - tally.numW; width: tally.numW; height: parent.height
                        verticalAlignment: Text.AlignVCenter; horizontalAlignment: Text.AlignRight; elide: Text.ElideRight
                        font.pixelSize: table.body; font.bold: parent.strongRow
                        text: "" + parent.r[2]
                    }
                }
            }
        }
    }
}
