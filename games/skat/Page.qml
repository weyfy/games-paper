import QtQuick
import "../../shell"
import "../../shell/cards"

// Skat: three places. The places left and right have their boxes at the top corners, mine sits at the foot on the
// left; the open trick lies in the middle, each card on the side of the one who played it. Before the play the
// middle holds the step's panel: the bidding with the next values and each kind's top value, the Skat, the put,
// the game to name, Kontra, or Ramsch's Skat. After a deal the middle holds the count with its line in words
// ("with 2, game 3, hand 4, times clubs 12 = 48"); the list of the evening opens over the middle, one page at a time.
// Each box carries the player's sign (Theme.seatSigns) besides its fill, so Colour: off tells the places apart.
CardTable {
    id: t
    gameId: "skat"
    title: "Skat"
    levelNote: "Gentle bids only safe hands and plays simply. Fair counts the cards. Strong plays each card out many times in its head and shows no hints."
    showThem: false
    handMax: 260 * u
    handShare: land ? 0.3 : 0.22
    showHand: step !== "count" || handCards.length > 0 // the count fills the empty hand band
    options: function () {
        return ({ deals: dealsC.value, tour: tourC.value, kontra: homeKontra.on, ramsch: homeRamsch.on, bock: homeBock.on })
    }
    readonly property var vv: v || ({})
    readonly property string step: vv.step || ""
    readonly property bool over: vv.phase === "over"
    readonly property var players: vv.players || []
    readonly property var set: vv.set || ({})
    readonly property bool declarerMe: vv.declarer === 0
    readonly property bool holding: step === "push" && !!vv.holding
    readonly property bool putting: step === "put" && declarerMe && canAct || holding
    property var sel: []        // faces picked to put away or lay back
    property bool listOn: false // the list of the evening over the middle
    property int listPage: -1   // -1: the last page
    // The game to name: the kind and the announcements, chosen on the screen and sent with Declare.
    property string kind: ""
    property bool schneider: false
    property bool schwarz: false
    property bool ouvert: false

    onVChanged: {
        const vw = v || ({}), h = vw.hand || []
        const keep = vw.step === "put" || (vw.step === "push" && vw.holding)
        sel = keep ? sel.filter(f => h.indexOf(f) >= 0) : []
        if (vw.step !== "declare") { kind = ""; schneider = false; schwarz = false; ouvert = false }
        if (!(vw.list || []).length) listOn = false
    }
    picked: sel.map(f => handCards.indexOf(f)).filter(i => i >= 0)
    dims: {
        if (step !== "play" || !canAct) return []
        const p = vv.playable || [], d = []
        for (let i = 0; i < handCards.length; i++) if (p.indexOf(i) < 0) d.push(i)
        return d
    }
    myText: putting ? (holding ? "To lay back: " : "To put away: ") + sel.length + " of 2"
        : step === "count" ? "The count of deal " + (vv.deal || 0) + " of " + (vv.deals || 0)
        : "Deal " + (vv.deal || 0) + " of " + (vv.deals || 0) + " · your hand: " + handCards.length

    // name: the place from me (0 me, 1 left, 2 right) in a box, the count and the list.
    function name(r) {
        const p = players[r] || ({})
        if (r === 0) return "You"
        if (!p.tablet) return theirName
        return tabletMode ? ["", "Tablet left", "Tablet right"][r] : "The tablet"
    }
    function shortName(r) { return r === 0 ? "You" : (players[r] || ({})).tablet ? (tabletMode ? ["", "Left", "Right"][r] : "Tablet") : theirName }
    function nameIn(r) { const n = name(r); return r === 0 ? "you" : n === theirName ? theirIn : n.charAt(0).toLowerCase() + n.slice(1) }
    function fill(r) {
        const p = players[r] || ({})
        return r === 0 ? Theme.player1Fill : !p.tablet ? Theme.player2Fill : Theme.paper
    }
    // rowWidth: the width of a Flow's shown buttons side by side, so that a row that fits can stand in the middle.
    function rowWidth(flow) {
        let w = 0, n = 0
        for (let i = 0; i < flow.children.length; i++) {
            const c = flow.children[i]
            if (c.visible && c.width > 0) { w += c.width; n++ }
        }
        return Math.max(1, w + Math.max(0, n - 1) * flow.spacing)
    }
    function cap(s) { return s ? s.charAt(0).toUpperCase() + s.slice(1) : "" }
    function signed(n) { return n > 0 ? "+" + n : "" + n }
    function suitWord(f) { return ({ S: "spades", H: "hearts", D: "diamonds", C: "clubs" })[f.charAt(1)] || "" }
    function why(face) {
        const tr = vv.trick || [], lead = tr[vv.lead !== undefined ? vv.lead : -1] || ""
        if (lead === "") return "Wait for your turn."
        const g = (vv.game || ({})).kind || "", trumpLead = lead.charAt(0) === "J" && g !== "null" || ({ clubs: "C", spades: "S", hearts: "H", diamonds: "D" })[g] === lead.charAt(1) && g !== "null"
        return trumpLead ? "Follow with a trump: a jack or a card of the trump suit." : "Follow suit: play " + suitWord(lead) + (g !== "null" && g !== "" ? ", not a jack." : ".")
    }
    function declareNow() {
        if (kind === "") { app.notice("Pick a game first."); return }
        const hand = !vv.picked
        app.act({ declare: { kind: kind, hand: hand, schneider: schneider, schwarz: schwarz, ouvert: ouvert } })
    }

    onHandTapped: (i, face) => {
        if (over) return
        if (putting) {
            const k = sel.indexOf(face)
            if (k >= 0) sel = sel.filter(f => f !== face)
            else if (sel.length >= 2) app.notice("Two cards go. Tap one to take it back.")
            else sel = sel.concat([face])
            return
        }
        if (step !== "play") return
        if (!canAct) { app.notice("Wait: " + nameIn(players.findIndex(p => p.turn)) + " plays."); return }
        if ((vv.playable || []).indexOf(i) < 0) { app.notice(why(face)); return }
        app.act({ play: face })
    }

    endText: {
        if (!over) return ""
        const me = (players[0] || ({})).total || 0
        const tour = !!set.tour
        let s = "Your total: " + me + (tour ? " (" + ((players[0] || ({})).tour || 0) + " with the tournament points)" : "") + "."
        for (let r = 1; r < players.length; r++) s += " " + name(r) + ": " + (players[r].total || 0) + "."
        return s
    }

    actions: [
        Btn {
            u: t.u; text: t.listOn ? "Back" : "List"; quiet: !t.listOn
            visible: (t.vv.list || []).length > 0
            onClicked: { t.listOn = !t.listOn; t.listPage = -1 }
        },
        Btn {
            u: t.u; text: t.holding ? "Lay back" : "Put away"; strong: t.sel.length === 2
            visible: t.putting && !t.listOn
            onClicked: t.sel.length !== 2 ? t.app.notice("Pick two cards.") : t.app.act({ put: t.sel })
        },
        Btn {
            u: t.u; text: "Next deal"; strong: true
            visible: t.step === "count" && !t.vv.ready && !t.over
            onClicked: t.app.act({ next: true })
        }
    ]

    sheetExtra: [
        Choice {
            id: dealsC; width: parent ? parent.width : 0; u: t.u; title: "Deals in the evening"
            value: 12
            options: [[12, "12"], [24, "24"], [36, "36"]]
        },
        Choice {
            id: tourC; width: parent ? parent.width : 0; u: t.u; title: "Count"
            value: false
            options: [[false, "The list"], [true, "With tournament points"]]
        },
        Column {
            width: parent ? parent.width : 0
            spacing: Math.round(14 * t.u)
            Label { text: "Home rules (off by default; see the rules)"; font.pixelSize: Math.round(Theme.body * t.u); font.bold: true }
            Flow {
                width: parent.width; spacing: Math.round(14 * t.u)
                Btn { id: homeKontra; u: t.u; quiet: true; text: "Kontra and Re"; property bool picked: false; on: picked; onClicked: picked = !picked }
                Btn { id: homeRamsch; u: t.u; quiet: true; text: "Ramsch"; property bool picked: false; on: picked; onClicked: picked = !picked }
                Btn { id: homeBock; u: t.u; quiet: true; text: "Bock"; property bool picked: false; on: picked; onClicked: picked = !picked }
            }
        }
    ]

    // One place: the sign and the name, the role and the bid or the part, the list total.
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
        Column {
            x: box.pad + Math.round(4 * t.u); width: parent.width - 2 * x
            anchors.bottom: parent.bottom; anchors.bottomMargin: box.pad
            Label {
                width: parent.width; elide: Text.ElideRight; font.pixelSize: Math.round(Theme.small * t.u)
                text: {
                    const role = t.cap(box.p.role || "")
                    if (t.step === "bid") return role + (box.p.passed ? " · passed" : box.p.said > 0 ? " · said " + box.p.said : "")
                    if (t.vv.ramsch) return role + " · Ramsch"
                    if (box.p.declarer) return "Declarer" + (t.vv.gameName ? " · " + t.vv.gameName : "")
                    return role + (t.vv.declarer >= 0 ? " · defender" : "")
                }
            }
            Label {
                width: parent.width; elide: Text.ElideRight; font.pixelSize: Math.round(Theme.small * t.u)
                text: "List " + (box.p.total || 0) + (t.set.tour ? " · tour " + (box.p.tour || 0) : "")
                    + " · games " + (box.p.won || 0) + "–" + (box.p.lost || 0)
            }
        }
    }

    // A slot for one card: a card, or an empty frame with the place's sign.
    component Slot: Item {
        id: slot
        property string face: ""
        property int sign: -1
        property bool mark: false
        Rectangle {
            visible: slot.face === ""
            anchors.fill: parent; radius: Math.round(slot.width * 0.09); antialiasing: true
            color: Theme.paper; border.width: Theme.line; border.color: Theme.grey2
            Sign { visible: slot.sign >= 0; anchors.centerIn: parent; width: Math.round(slot.width * 0.22); height: width; kind: Theme.seatSigns[Math.max(0, slot.sign)]; colour: Theme.grey2 }
        }
        Card { visible: slot.face !== ""; anchors.fill: parent; u: t.u; face: slot.face; last: slot.mark }
    }

    Item {
        id: table
        anchors.fill: parent
        readonly property int pad: Math.round(16 * t.u)
        readonly property int boxH: Math.round(Theme.body * t.u * 1.6 + Theme.small * t.u * 2.8 + 3 * pad)
        readonly property int boxW: t.land ? Math.min(Math.round(560 * t.u), Math.floor((width - 2 * pad) / 3.4))
            : Math.min(Math.round(600 * t.u), Math.floor((width - pad) / 2.6))
        // An ouvert hand lies open in a strip over the table, for the defenders.
        readonly property var open: t.vv.open || []
        readonly property int openH: open.length > 0 && (t.step === "play" || t.step === "kontra") ? Math.round(Math.min(width / 10.6, 170 * t.u) * 1.42) + Math.round(Theme.small * t.u * 1.5) + pad : 0
        readonly property int topY: openH
        // The middle between the boxes: the trick, a step's panel or the count.
        readonly property int midX: t.land ? boxW + pad : 0
        readonly property int midY: t.land ? topY : topY + boxH + pad
        readonly property int midW: width - 2 * midX
        readonly property int midH: t.land ? height - topY : height - topY - 2 * boxH - 2 * pad
        // The trick: my card under the middle, left and right cards higher at the sides.
        readonly property int cw: Math.floor(Math.min(midW / 3.4, midH / (1.7 * 1.42), 300 * t.u))
        readonly property int ch: Math.round(cw * 1.42)
        readonly property int cx: midX + Math.round(midW / 2)
        readonly property int cy: midY + Math.round(midH / 2)
        readonly property bool openTrick: (t.vv.trick || []).some(f => f !== "")
        readonly property var shown: openTrick ? t.vv.trick : t.vv.last || ["", "", ""]
        readonly property int took: openTrick ? -1 : (t.vv.lastWin !== undefined ? t.vv.lastWin : -1)
        readonly property bool trickOn: !t.listOn && t.step === "play"
        readonly property bool panelOn: !t.listOn && !t.over && ["bid", "skat", "put", "declare", "kontra", "push"].indexOf(t.step) >= 0
        readonly property bool countOn: !t.listOn && t.step === "count" && !!t.vv.count

        Box { r: 1; x: 0; y: table.topY; width: table.boxW; height: table.boxH }
        Box { r: 2; x: table.width - width; y: table.topY; width: table.boxW; height: table.boxH }
        Box { r: 0; x: 0; y: table.height - height; width: table.boxW; height: table.boxH }

        // The game in short, at the foot on the right: the game, the bid, Kontra, Bock, the trick, and the two
        // cards the declarer put away (only the declarer sees them).
        Column {
            visible: !t.listOn && t.step !== "bid"
            x: table.width - width; y: table.height - height; width: table.boxW
            spacing: Math.round(6 * t.u)
            Row {
                visible: (t.vv.skat || []).length > 0 && t.step !== "count"
                anchors.right: parent.right; spacing: Math.round(8 * t.u)
                Label { anchors.verticalCenter: parent.verticalCenter; font.pixelSize: Math.round(Theme.small * t.u); text: "Put away" }
                Repeater {
                    model: 2
                    Card { u: t.u; width: Math.round(70 * t.u); height: Math.round(width * 1.42); face: (t.vv.skat || [])[index] || "" }
                }
            }
            Label {
                width: parent.width; horizontalAlignment: Text.AlignRight; elide: Text.ElideRight
                font.bold: true; font.pixelSize: Math.round(Theme.body * t.u)
                text: t.vv.gameName ? t.vv.gameName + (t.vv.ramsch ? "" : " · bid " + (t.vv.bid || 0)) : "Bid " + (t.vv.bid || 0)
            }
            Label {
                width: parent.width; horizontalAlignment: Text.AlignRight; elide: Text.ElideRight
                font.pixelSize: Math.round(Theme.small * t.u)
                text: {
                    const parts = []
                    if (t.vv.kontra === 1) parts.push("Kontra")
                    if (t.vv.kontra === 2) parts.push("Kontra and Re")
                    if (t.vv.bock) parts.push("Bock: counts twice")
                    if (t.step === "play") parts.push("Trick " + Math.min(10, (t.vv.trickNo || 0) + 1) + " of 10")
                    return parts.join(" · ")
                }
            }
        }

        // The open hand of an ouvert game, over the table.
        Item {
            id: openStrip
            visible: table.openH > 0
            width: table.width; height: table.openH
            readonly property int ow: Math.round(Math.min(table.width / 10.6, 170 * t.u))
            Label {
                width: parent.width; font.bold: true; font.pixelSize: Math.round(Theme.small * t.u)
                text: "Open hand of " + t.nameIn(t.vv.declarer || 0) + ": " + table.open.length + (table.open.length === 1 ? " card" : " cards")
            }
            Repeater {
                model: 10
                Card {
                    visible: index < table.open.length
                    u: t.u; x: index * Math.round(openStrip.ow * 1.06); y: Math.round(Theme.small * t.u * 1.5)
                    width: openStrip.ow; height: Math.round(openStrip.ow * 1.42); face: table.open[index] || ""
                }
            }
        }

        // The home rules picked for the evening, in that corner while the bidding runs: at every deal both seats
        // read them (vv.rules, "" none).
        Label {
            visible: !t.listOn && t.step === "bid" && !!t.vv.rules
            x: table.width - width; y: table.height - height; width: table.boxW
            wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignRight
            font.pixelSize: Math.round(Theme.small * t.u)
            text: t.vv.rules || ""
        }

        // The trick: card r lies on the side of place r.
        Repeater {
            model: 3
            Slot {
                visible: table.trickOn
                face: table.shown[index] || ""
                sign: index
                mark: table.took === index
                width: table.cw; height: table.ch
                x: table.cx - width / 2 + [0, -1.12, 1.12][index] * table.cw
                y: table.cy - height / 2 + [0.35, -0.35, -0.35][index] * table.ch
                z: [2, 0, 1][index]
            }
        }
        Label { // who took the trick shown: right of my card
            visible: table.trickOn && table.took >= 0
            x: table.cx + Math.round(table.cw / 2) + table.pad; width: table.midX + table.midW - x
            y: table.cy + Math.round(0.35 * table.ch)
            wrapMode: Text.WordWrap; font.pixelSize: Math.round(Theme.small * t.u)
            text: table.took >= 0 ? (table.took === 0 ? "You took" : t.name(table.took) + " took") + " the last trick." : ""
        }

        // The step's panel: what to do now, the buttons, the hints.
        Column {
            id: panel
            visible: table.panelOn
            x: table.midX + table.pad; width: table.midW - 2 * table.pad
            y: table.midY + Math.max(0, Math.round((table.midH - height) / 2))
            spacing: Math.round(18 * t.u)
            readonly property bool mine: t.canAct
            readonly property int bw: Math.round(Theme.touch * 1.9 * t.u)

            Label {
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.bold: true; font.pixelSize: Math.round(Theme.big * t.u)
                text: {
                    const b = t.vv.bid || 0
                    switch (t.step) {
                    case "bid": return b > 0 ? "The bid is " + b : "No bid yet"
                    case "skat": return (t.declarerMe ? "You" : t.name(t.vv.declarer)) + " won the bidding at " + b
                    case "put": return t.declarerMe ? "Put two cards away" : t.name(t.vv.declarer) + " took the Skat up"
                    case "declare": return t.declarerMe ? "Name your game: the bid is " + b : t.name(t.vv.declarer) + " names the game"
                    case "kontra": return t.name(t.vv.declarer) + " plays " + t.vv.gameName
                    case "push": return "Ramsch: the Skat goes round"
                    }
                    return ""
                }
            }

            // The Skat: two backs (it lies face down while the bidding runs), or the two cards picked to put away.
            Row {
                visible: t.step === "bid" || t.step === "skat" || t.step === "push" || t.putting
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: table.pad
                Repeater {
                    model: 2
                    Slot {
                        width: Math.round(Math.min(150 * t.u, table.cw)); height: Math.round(width * 1.42)
                        face: t.putting ? (t.sel[index] || "") : ""
                        Card { visible: !t.putting && !t.holding; anchors.fill: parent; u: t.u; face: "" }
                    }
                }
            }

            // Bidding: the next values, hold, pass.
            Flow {
                id: bidRow
                visible: t.step === "bid" && panel.mine
                anchors.horizontalCenter: parent.horizontalCenter
                width: Math.min(parent.width, t.rowWidth(bidRow)); spacing: Math.round(14 * t.u)
                Repeater {
                    model: 6
                    Btn {
                        readonly property int b: (t.vv.bids || [])[index] || 0
                        visible: !!t.vv.ask && b > 0
                        u: t.u; width: panel.bw; strong: index === 0
                        text: t.vv.lastWord ? "Play at " + b : "" + b
                        onClicked: t.app.act({ bid: b })
                    }
                }
                Btn { visible: !!t.vv.answer; u: t.u; strong: true; text: "Hold " + (t.vv.bid || 0); onClicked: t.app.act({ hold: true }) }
                Btn { u: t.u; text: "Pass"; onClicked: t.app.act({ pass: true }) }
            }

            // The Skat: take it, or play hand. Ramsch: take it, or pass it on unseen.
            Row {
                visible: (t.step === "skat" || t.step === "push" && !t.holding) && panel.mine
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: Math.round(20 * t.u)
                Btn { u: t.u; strong: true; text: "Take the Skat"; onClicked: t.app.act({ take: true }) }
                Btn { u: t.u; text: t.step === "push" ? "Pass it on" : "Play hand"; onClicked: t.app.act(t.step === "push" ? { push: true } : { hand: true }) }
            }

            // The game to name: the kind, then the announcements (hand only; ouvert for null also after the Skat).
            Flow {
                id: kindRow
                visible: t.step === "declare" && panel.mine
                anchors.horizontalCenter: parent.horizontalCenter
                width: Math.min(parent.width, t.rowWidth(kindRow)); spacing: Math.round(14 * t.u)
                Repeater {
                    model: [["clubs", "Clubs"], ["spades", "Spades"], ["hearts", "Hearts"], ["diamonds", "Diamonds"], ["grand", "Grand"], ["null", "Null"]]
                    Btn {
                        u: t.u; quiet: true; text: modelData[1]; on: t.kind === modelData[0]
                        onClicked: { t.kind = modelData[0]; if (t.kind === "null") { t.schneider = false; t.schwarz = false } }
                    }
                }
            }
            Flow {
                id: sayRow
                visible: t.step === "declare" && panel.mine
                anchors.horizontalCenter: parent.horizontalCenter
                width: Math.min(parent.width, t.rowWidth(sayRow)); spacing: Math.round(14 * t.u)
                Btn {
                    visible: !t.vv.picked && t.kind !== "null"; u: t.u; quiet: true; text: "Schneider"; on: t.schneider || t.schwarz
                    onClicked: { t.schneider = !t.schneider; if (!t.schneider) { t.schwarz = false; t.ouvert = false } }
                }
                Btn {
                    visible: !t.vv.picked && t.kind !== "null"; u: t.u; quiet: true; text: "Schwarz"; on: t.schwarz || t.ouvert
                    onClicked: { t.schwarz = !t.schwarz; if (t.schwarz) t.schneider = true; else t.ouvert = false }
                }
                Btn {
                    visible: !t.vv.picked || t.kind === "null"; u: t.u; quiet: true; text: "Ouvert"; on: t.ouvert
                    onClicked: { t.ouvert = !t.ouvert; if (t.ouvert && t.kind !== "null") { t.schneider = true; t.schwarz = true } }
                }
                Btn { u: t.u; strong: t.kind !== ""; text: "Declare"; onClicked: t.declareNow() }
            }

            // Kontra and Re (home rule).
            Row {
                visible: t.step === "kontra" && panel.mine
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: Math.round(20 * t.u)
                Btn { visible: t.vv.kontra === 0; u: t.u; text: "Kontra"; onClicked: t.app.act({ say: "kontra" }) }
                Btn { visible: t.vv.kontra === 1; u: t.u; text: "Re"; onClicked: t.app.act({ say: "re" }) }
                Btn { u: t.u; strong: true; text: "No"; onClicked: t.app.act({ say: "no" }) }
            }
            Label {
                visible: t.step === "kontra"
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.pixelSize: Math.round(Theme.small * t.u)
                text: "Home rule: Kontra doubles the game's value; Re doubles it again."
            }

            // The hints: in the bidding each kind's top value, before naming the game each kind's value now.
            Grid {
                id: hintGrid
                readonly property var lines: t.step === "bid" ? (t.vv.maxes || []) : t.declarerMe ? (t.vv.worth || []) : []
                visible: lines.length > 0
                anchors.horizontalCenter: parent.horizontalCenter
                columns: 2
                columnSpacing: Math.round(40 * t.u); rowSpacing: Math.round(6 * t.u)
                Repeater {
                    model: 6
                    Label {
                        width: Math.min(Math.round(700 * t.u), Math.floor((panel.width - (hintGrid.columns - 1) * hintGrid.columnSpacing) / hintGrid.columns))
                        wrapMode: Text.WordWrap; font.pixelSize: Math.round(Theme.small * t.u); text: hintGrid.lines[index] || ""
                    }
                }
            }
            Label {
                visible: t.step === "bid" && (t.vv.maxes || []).length > 0
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.pixelSize: Math.round(Theme.small * t.u)
                text: "Top values: (matadors + 1) × the base. Bids: 18, 20, 22, 23, 24, 27, 30, 33, 35, 36, 40 …"
            }
            Label {
                visible: hintGrid.visible && t.step !== "bid"
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.pixelSize: Math.round(Theme.small * t.u)
                text: "Each game's value now, before schneider or schwarz. Name one worth at least your bid of " + (t.vv.bid || 0) + "."
            }
            Label {
                visible: t.step === "skat" && panel.mine
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.pixelSize: Math.round(Theme.small * t.u)
                text: "Take the Skat: two more cards, then put two away. Play hand: one more level in the count, and you may announce schneider, schwarz or ouvert."
            }
        }

        // The count of the deal just ended.
        Column {
            id: count
            visible: table.countOn
            readonly property var c: t.vv.count || ({})
            x: table.midX + table.pad; width: table.midW - 2 * table.pad
            // The parts spread evenly over the middle, so no wide paper-only band stays above, between or below.
            readonly property int inner: {
                let h = 0, n = 0
                for (let i = 0; i < children.length; i++) {
                    if (children[i].visible && children[i].height > 0) { h += children[i].height; n++ }
                }
                return h * 1000 + n
            }
            readonly property int gaps: Math.floor((table.midH - Math.floor(inner / 1000)) / (inner % 1000 + 1))
            spacing: Math.max(Math.round(16 * t.u), Math.min(Math.round(160 * t.u), gaps))
            y: table.midY + Math.max(0, Math.round((table.midH - height) / 2))
            Label {
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.bold: true; font.pixelSize: Math.round(Theme.big * t.u)
                text: count.c.decl >= 0 ? (count.c.decl === 0 ? "You" : t.name(count.c.decl)) + (count.c.won ? " won " : " lost ") + count.c.name : count.c.name || ""
            }
            Label {
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.pixelSize: Math.round(Theme.body * t.u)
                text: count.c.line || ""
            }
            Label {
                visible: count.c.decl >= 0
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.pixelSize: Math.round(Theme.body * t.u)
                text: "Card points: declarer " + (count.c.declPts || 0) + ", defenders " + (count.c.defPts || 0) + "."
            }
            // The Skat turned up: the cards the declarer put away, or the two that lay unseen all deal.
            Row {
                visible: (count.c.skat || []).length > 0
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: table.pad
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    font.pixelSize: Math.round(Theme.body * t.u); text: (count.c.skatName || "The Skat") + ":"
                }
                Repeater {
                    model: 2
                    Card {
                        u: t.u; face: (count.c.skat || [])[index] || ""
                        width: Math.round(Math.min(220 * t.u, table.cw)); height: Math.round(width * 1.42)
                    }
                }
            }
            Row {
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: table.pad
                Repeater {
                    model: 3
                    Rectangle {
                        width: Math.floor(Math.min(420 * t.u, (count.width - 2 * table.pad) / 3)); height: Math.round(Theme.title * 1.4 * t.u + Theme.small * 2.6 * t.u)
                        radius: Math.round(14 * t.u); antialiasing: true
                        color: t.fill(index); border.width: Theme.outline; border.color: Theme.ink
                        Sign {
                            id: cs
                            x: table.pad; y: table.pad; width: Math.round(Theme.small * t.u); height: width
                            kind: Theme.seatSigns[index]; colour: Theme.ink
                        }
                        Label {
                            anchors.left: cs.right; anchors.leftMargin: Math.round(10 * t.u); anchors.right: parent.right
                            anchors.rightMargin: table.pad; anchors.verticalCenter: cs.verticalCenter
                            elide: Text.ElideRight; font.pixelSize: Math.round(Theme.small * t.u); text: t.shortName(index)
                                + (t.vv.ramsch ? " · " + ((count.c.pts || [])[index] || 0) + " points" : "")
                        }
                        Label {
                            anchors.horizontalCenter: parent.horizontalCenter; anchors.bottom: parent.bottom; anchors.bottomMargin: table.pad
                            font.bold: true; font.pixelSize: Math.round(Theme.title * t.u); text: t.signed((count.c.score || [])[index] || 0)
                        }
                    }
                }
            }
        }

        // The list of the evening, one page at a time: the deal, the game, each place's score and running total.
        Item {
            id: listBox
            visible: t.listOn
            x: table.midX; y: table.midY; width: table.midW; height: table.midH
            readonly property var rows: t.vv.list || []
            readonly property int rowH: Math.round(Theme.body * t.u * 1.7)
            readonly property int footH: Math.round(Theme.touch * t.u)
            readonly property int per: Math.max(1, Math.floor((height - (t.vv.rules ? 3 : 2) * rowH - footH - 3 * table.pad) / rowH))
            readonly property int pages: Math.max(1, Math.ceil(rows.length / per))
            readonly property int page: t.listPage < 0 || t.listPage >= pages ? pages - 1 : t.listPage
            readonly property int noW: Math.round(90 * t.u)
            readonly property int colW: Math.floor((width - noW) / 4.6)
            readonly property int gameW: width - noW - 3 * colW
            Rectangle { anchors.fill: parent; color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink; radius: Math.round(14 * t.u) }
            Row {
                x: table.pad; y: table.pad; height: listBox.rowH
                Label { width: listBox.noW; font.bold: true; font.pixelSize: Math.round(Theme.small * t.u); text: "No." }
                Label { width: listBox.gameW - table.pad; font.bold: true; font.pixelSize: Math.round(Theme.small * t.u); text: "Game" }
                Repeater {
                    model: 3
                    Row {
                        width: listBox.colW; spacing: Math.round(8 * t.u)
                        Sign { width: Math.round(Theme.small * t.u); height: width; kind: Theme.seatSigns[index]; colour: Theme.ink }
                        Label { font.bold: true; font.pixelSize: Math.round(Theme.small * t.u); text: t.shortName(index) }
                    }
                }
            }
            Repeater {
                model: listBox.per
                Row {
                    id: listRow
                    readonly property var row: listBox.rows[listBox.page * listBox.per + index]
                    visible: !!row
                    x: table.pad; y: table.pad + (index + 1) * listBox.rowH; height: listBox.rowH
                    Label {
                        width: listBox.noW; font.pixelSize: Math.round(Theme.small * t.u)
                        text: listRow.row ? listRow.row.no + (listRow.row.bock ? " B" : "") : ""
                    }
                    Label {
                        width: listBox.gameW - table.pad; elide: Text.ElideRight; font.pixelSize: Math.round(Theme.small * t.u)
                        text: !listRow.row ? "" : (listRow.row.decl >= 0 ? t.shortName(listRow.row.decl) + ": " : "") + listRow.row.name
                    }
                    Repeater {
                        model: 3
                        Label {
                            readonly property var row: listRow.row
                            width: listBox.colW; font.pixelSize: Math.round(Theme.small * t.u)
                            font.bold: !!row && row.score[index] !== 0
                            text: !row ? "" : row.score[index] !== 0 ? t.signed(row.score[index]) + " → " + row.totals[index] : "· " + row.totals[index]
                        }
                    }
                }
            }
            Label { // the home rules picked for the evening, above the totals
                visible: !!t.vv.rules
                x: table.pad; width: parent.width - 2 * table.pad
                y: parent.height - listBox.footH - 2 * listBox.rowH - 2 * table.pad; height: listBox.rowH
                verticalAlignment: Text.AlignVCenter; elide: Text.ElideRight
                font.pixelSize: Math.round(Theme.small * t.u)
                text: t.vv.rules || ""
            }
            Label {
                x: table.pad; width: parent.width - 2 * table.pad
                y: parent.height - listBox.footH - listBox.rowH - 2 * table.pad; height: listBox.rowH
                verticalAlignment: Text.AlignVCenter; elide: Text.ElideRight
                font.bold: true; font.pixelSize: Math.round(Theme.small * t.u)
                text: "Totals: " + [0, 1, 2].map(r => t.shortName(r) + " " + ((t.players[r] || ({})).total || 0)
                    + (t.set.tour ? " (" + ((t.players[r] || ({})).tour || 0) + ")" : "")).join(" · ")
                    + (t.set.tour ? " · in brackets with the tournament points" : "") + (t.vv.bockLeft > 0 ? " · Bock deals to come: " + t.vv.bockLeft : "")
            }
            Row {
                x: table.pad; y: parent.height - listBox.footH - table.pad
                spacing: Math.round(16 * t.u)
                Btn { u: t.u; quiet: true; text: "Earlier"; enabled: listBox.page > 0; onClicked: t.listPage = listBox.page - 1 }
                Btn { u: t.u; quiet: true; text: "Later"; enabled: listBox.page < listBox.pages - 1; onClicked: t.listPage = listBox.page + 1 }
                Label {
                    anchors.verticalCenter: parent.verticalCenter; font.pixelSize: Math.round(Theme.small * t.u)
                    text: "Page " + (listBox.page + 1) + " of " + listBox.pages + " · B: a Bock deal"
                }
            }
        }
    }
}
