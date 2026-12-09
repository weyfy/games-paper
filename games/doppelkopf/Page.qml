import QtQuick
import "../../shell"
import "../../shell/cards"

// Doppelkopf: four places. The three others have their boxes along the top (left, across, right), mine sits at the
// foot on the left and the game in short at the foot on the right. The open trick lies in the middle as a cross,
// each card on the side of the one who played it; while no card of a new trick is down, the last trick stays in
// sight. Before the play the middle holds the step's panel: healthy or a reservation, the game to name, the
// poverty's three cards. After a game the middle holds the count, one line per game point; the list of the
// evening opens over the middle, one page at a time.
// A party shows in a box only when the view sends it (the table knows it, or it is my own). Each box carries the
// player's sign (Theme.seatSigns) besides its fill, so Colour: off tells the places apart. Every repeater has a
// fixed count, so a new view redraws only the texts and cards that changed.
CardTable {
    id: t
    gameId: "doppelkopf"
    title: "Doppelkopf"
    levelNote: "Gentle plays simply and never announces. Fair plays each card out on a dozen guessed deals. Strong guesses ten times as many, and announces more."
    showThem: false
    handMax: 260 * u
    handShare: land ? 0.3 : 0.22
    showHand: step !== "count" || handCards.length > 0 // the count fills the empty hand band
    options: function () {
        return ({ deals: dealsC.value, duty: dealsC.value === 24 && homeDuty.picked, noNines: homeNines.picked, poverty: homePoor.picked, second: homeSecond.picked })
    }
    readonly property var vv: v || ({})
    readonly property string step: vv.step || ""
    readonly property bool over: vv.phase === "over"
    readonly property var players: vv.players || []
    readonly property var set: vv.set || ({})
    readonly property bool giving: step === "poor" || step === "back"
    property var sel: []         // hand indexes picked to lay down or give back (two copies are two indexes)
    property string selStep: ""
    property bool listOn: false  // the list of the evening over the middle
    property int listPage: -1    // -1: the last page

    onVChanged: {
        const vw = v || ({}), h = vw.hand || []
        if (vw.step !== selStep || !vw.give) { sel = []; selStep = vw.step || "" }
        else sel = sel.filter(i => i < h.length)
        if (!(vw.list || []).length) listOn = false
    }
    picked: sel
    dims: {
        if (step !== "play" || !canAct) return []
        const p = vv.playable || [], d = []
        for (let i = 0; i < handCards.length; i++) if (p.indexOf(i) < 0) d.push(i)
        return d
    }
    myText: giving && vv.give ? (step === "poor" ? "To lay down: " : "To give back: ") + sel.length + " of 3"
        : step === "count" ? "The count of game " + (vv.deal || 0) + " of " + (vv.deals || 0)
        : "Game " + (vv.deal || 0) + " of " + (vv.deals || 0) + " · your hand: " + handCards.length

    // name: the place from me (0 me, 1 left, 2 across, 3 right) in a box, the count and the list.
    function name(r) {
        const p = players[r] || ({})
        if (r === 0) return "You"
        if (!p.tablet) return theirName
        return ["", "Tablet left", "Tablet across", "Tablet right"][r]
    }
    function shortName(r) { return r === 0 ? "You" : (players[r] || ({})).tablet ? ["", "Left", "Across", "Right"][r] : theirName }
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
    function signed(n) { return n > 0 ? "+" + n : "" + n }
    function suitWord(f) { return ({ S: "spades", H: "hearts", D: "diamonds", C: "clubs" })[f.charAt(1)] || "" }
    // trump: whether a card is a trump in the game's trump row (the helper holds the rule; this is for the words).
    function trump(f) {
        const k = vv.kind || "normal", r = f.charAt(0), s = f.charAt(1)
        if (k === "fleshless") return false
        if (k === "queens") return r === "Q"
        if (k === "jacks") return r === "J"
        if (r === "Q" || r === "J" || r === "T" && s === "H") return true
        return s === ({ normal: "D", diamonds: "D", hearts: "H", spades: "S", clubs: "C" })[k]
    }
    function why(face) {
        const tr = vv.trick || [], lead = tr[vv.lead !== undefined ? vv.lead : -1] || ""
        if (lead === "") return "Wait for your turn."
        return trump(lead) ? "Follow with a trump." : "Follow suit: play " + suitWord(lead) + ", not a trump."
    }
    function role(p) {
        return ({ soloist: "Solo", wedding: "Wedding", poverty: "Poverty", taker: "Takes the poverty" })[p.role || ""] || ""
    }
    function giveNow() {
        if (sel.length !== 3) { app.notice("Pick three cards."); return }
        app.act({ give: sel.map(i => handCards[i]) })
    }
    // with: the names of one party at the count, "You and Tablet across".
    function party(re) {
        const c = (vv.count || ({})).re || [], out = []
        for (let r = 0; r < 4; r++) if (!!c[r] === re) out.push(r === 0 ? "you" : nameIn(r))
        const s = out.length > 1 ? out.slice(0, -1).join(", ") + " and " + out[out.length - 1] : out.join("")
        return s.charAt(0).toUpperCase() + s.slice(1)
    }

    onHandTapped: (i, face) => {
        if (over) return
        if (giving) {
            if (!vv.give) { app.notice("Wait: " + nameIn(players.findIndex(p => p.turn)) + " decides."); return }
            const k = sel.indexOf(i)
            if (k >= 0) sel = sel.filter(x => x !== i)
            else if (sel.length >= 3) app.notice("Three cards go. Tap one to take it back.")
            else sel = sel.concat([i])
            return
        }
        if (step !== "play") return
        if (!canAct) { app.notice("Wait: " + nameIn(players.findIndex(p => p.turn)) + " plays."); return }
        if ((vv.playable || []).indexOf(i) < 0) { app.notice(why(face)); return }
        app.act({ play: face })
    }

    endText: {
        if (!over) return ""
        let s = "Your total: " + ((players[0] || ({})).total || 0) + "."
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
            u: t.u; text: "Say " + (t.vv.sayName || "")
            visible: t.step === "play" && (t.vv.sayLevel || 0) > 0 && !t.listOn
            onClicked: t.app.act({ say: t.vv.sayLevel })
        },
        Btn {
            u: t.u; text: t.step === "poor" ? "Lay down" : "Give back"; strong: t.sel.length === 3
            visible: t.giving && !!t.vv.give && !t.listOn
            onClicked: t.giveNow()
        },
        Btn {
            u: t.u; text: "Next game"; strong: true
            visible: t.step === "count" && !t.vv.ready && !t.over
            onClicked: t.app.act({ next: true })
        }
    ]

    sheetExtra: [
        Choice {
            id: dealsC; width: parent ? parent.width : 0; u: t.u; title: "Games in the evening"
            value: 8
            options: [[8, "8"], [16, "16"], [24, "24"]]
        },
        Column {
            width: parent ? parent.width : 0
            spacing: Math.round(14 * t.u)
            Label { text: "With 24 games"; font.pixelSize: Math.round(Theme.body * t.u); font.bold: true }
            Btn {
                id: homeDuty; u: t.u; quiet: true; text: "Compulsory solos"; property bool picked: false
                enabled: dealsC.value === 24; on: picked && enabled; onClicked: picked = !picked
            }
        },
        Column {
            width: parent ? parent.width : 0
            spacing: Math.round(14 * t.u)
            Label { text: "Home rules (off by default; see the rules)"; font.pixelSize: Math.round(Theme.body * t.u); font.bold: true }
            Flow {
                width: parent.width; spacing: Math.round(14 * t.u)
                Btn { id: homeNines; u: t.u; quiet: true; text: "Without nines"; property bool picked: false; on: picked; onClicked: picked = !picked }
                Btn { id: homePoor; u: t.u; quiet: true; text: "Poverty"; property bool picked: false; on: picked; onClicked: picked = !picked }
                Btn { id: homeSecond; u: t.u; quiet: true; text: "Second ten of hearts"; property bool picked: false; on: picked; onClicked: picked = !picked }
            }
        }
    ]

    // One place: the sign and the name; the party, the announcement and the role (or healthy and reservation);
    // the list total and the cards left.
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
                font.bold: !!box.p.party
                text: {
                    const parts = []
                    if (t.step === "health") parts.push(box.p.said === "healthy" ? "Healthy" : box.p.said === "reservation" ? "Reservation" : "…")
                    if (box.p.says) parts.push((box.p.says === box.p.party || box.p.says === "Re" || box.p.says === "Kontra") ? box.p.says + " said" : (box.p.party ? box.p.party + " · " : "") + "said " + box.p.says)
                    else if (box.p.party) parts.push(box.p.party)
                    const ro = t.role(box.p)
                    if (ro) parts.push(ro)
                    if (box.p.dealer && parts.length === 0) parts.push("Dealer")
                    return parts.join(" · ")
                }
            }
            Label {
                width: parent.width; elide: Text.ElideRight; font.pixelSize: Math.round(Theme.small * t.u)
                text: "List " + (box.p.total || 0) + (t.step === "play" ? " · " + (box.p.cards || 0) + " cards" : "")
                    + (t.set.duty ? (box.p.solo ? " · solo done" : " · solo to come") : "")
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
            : Math.floor((width - 2 * pad) / 3)
        // The middle: under the top row; upright between the two rows, on its side between my box and the game.
        readonly property int midX: t.land ? boxW + pad : 0
        readonly property int midY: boxH + pad
        readonly property int midW: width - 2 * midX
        readonly property int midH: t.land ? height - midY : height - 2 * boxH - 2 * pad
        // The cross of the trick: across and me 0.55 card heights off the middle, left and right 1.15 card widths.
        readonly property int cw: Math.floor(Math.min(midW / 3.5, midH / (2.15 * 1.42), 300 * t.u))
        readonly property int ch: Math.round(cw * 1.42)
        readonly property int cx: midX + Math.round(midW / 2)
        readonly property int cy: midY + Math.round(midH / 2)
        readonly property bool openTrick: (t.vv.trick || []).some(f => f !== "")
        readonly property var shown: openTrick ? t.vv.trick : t.vv.last || ["", "", "", ""]
        readonly property int took: openTrick ? -1 : (t.vv.lastWin !== undefined ? t.vv.lastWin : -1)
        readonly property bool trickOn: !t.listOn && t.step === "play"
        readonly property bool panelOn: !t.listOn && !t.over && ["health", "name", "poor", "offer", "back"].indexOf(t.step) >= 0
        readonly property bool countOn: !t.listOn && t.step === "count" && !!t.vv.count

        Box { r: 1; x: 0; y: 0; width: table.boxW; height: table.boxH }
        Box { r: 2; x: Math.round((table.width - width) / 2); y: 0; width: table.boxW; height: table.boxH }
        Box { r: 3; x: table.width - width; y: 0; width: table.boxW; height: table.boxH }
        Box { r: 0; x: 0; y: table.height - height; width: table.boxW; height: table.boxH }

        // The game in short, at the foot on the right: the game, the announcements, the trick; for the poor player
        // and the taker the three cards given back, until the first trick is done. Over it the options picked for
        // the evening, while each says healthy or reservation and while a game is named: at every deal both seats
        // read them, also in a deal that forces a compulsory solo, which starts at the naming (vv.rules, "" none).
        Column {
            id: corner
            readonly property bool rulesOn: (t.step === "health" || t.step === "name") && !!t.vv.rules
            visible: !t.listOn && (t.step !== "health" || rulesOn)
            x: table.width - width; y: table.height - height; width: table.boxW
            spacing: Math.round(6 * t.u)
            Label {
                visible: corner.rulesOn
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignRight
                font.pixelSize: Math.round(Theme.small * t.u)
                text: t.vv.rules || ""
            }
            Row {
                visible: (t.vv.back || []).length > 0 && t.step === "play" && (t.vv.trickNo || 0) === 0
                anchors.right: parent.right; spacing: Math.round(8 * t.u)
                Label { anchors.verticalCenter: parent.verticalCenter; font.pixelSize: Math.round(Theme.small * t.u); text: "Given back" }
                Repeater {
                    model: 3
                    Card { u: t.u; width: Math.round(64 * t.u); height: Math.round(width * 1.42); face: (t.vv.back || [])[index] || "" }
                }
            }
            Label {
                visible: t.step !== "health"
                width: parent.width; horizontalAlignment: Text.AlignRight; elide: Text.ElideRight
                font.bold: true; font.pixelSize: Math.round(Theme.body * t.u)
                text: t.step === "count" ? "Count" : t.vv.gameName || (t.vv.forced ? "Compulsory solo" : "Reservations")
            }
            Label {
                visible: t.step !== "health"
                width: parent.width; horizontalAlignment: Text.AlignRight; elide: Text.ElideRight
                font.pixelSize: Math.round(Theme.small * t.u)
                text: {
                    const a = t.vv.ann || [0, 0], w = ["", "", "no 90", "no 60", "no 30", "black"], said = [], parts = []
                    if (a[0] > 0) said.push("Re" + (a[0] > 1 ? ", " + w[a[0]] : ""))
                    if (a[1] > 0) said.push("Kontra" + (a[1] > 1 ? ", " + w[a[1]] : ""))
                    if (said.length) parts.push("Said: " + said.join(" and "))
                    if (t.step === "play") parts.push("Trick " + Math.min(t.vv.tricks || 12, (t.vv.trickNo || 0) + 1) + " of " + (t.vv.tricks || 12))
                    return parts.join(" · ")
                }
            }
        }

        // The trick: card r lies on the side of place r.
        Repeater {
            model: 4
            Slot {
                visible: table.trickOn
                face: table.shown[index] || ""
                sign: index
                mark: table.took === index
                width: table.cw; height: table.ch
                x: table.cx - width / 2 + [0, -1.15, 0, 1.15][index] * table.cw
                y: table.cy - height / 2 + [0.55, 0, -0.55, 0][index] * table.ch
                z: [3, 1, 0, 2][index]
            }
        }
        Label { // who took the trick shown: right of my card
            visible: table.trickOn && table.took >= 0
            x: table.cx + Math.round(table.cw / 2) + table.pad; width: table.midX + table.midW - x
            y: table.cy + Math.round(0.6 * table.ch)
            wrapMode: Text.WordWrap; font.pixelSize: Math.round(Theme.small * t.u)
            text: table.took >= 0 ? (table.took === 0 ? "You took" : t.name(table.took) + " took") + " the last trick." : ""
        }

        // The step's panel: what to do now, the buttons, a word on each choice.
        Column {
            id: panel
            visible: table.panelOn
            x: table.midX + table.pad; width: table.midW - 2 * table.pad
            y: table.midY + Math.max(0, Math.round((table.midH - height) / 2))
            spacing: Math.round(18 * t.u)
            readonly property bool mine: t.canAct
            readonly property string ask: t.vv.ask || ""
            readonly property bool naming: t.step === "name" && mine

            Label {
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.bold: true; font.pixelSize: Math.round(Theme.big * t.u)
                text: {
                    switch (t.step) {
                    case "health": return panel.mine ? "Healthy, or a reservation?" : "Healthy or a reservation: each in turn"
                    case "name":
                        if (!panel.mine) return t.vv.forced ? "The list ends: " + t.nameIn(t.players.findIndex(p => p.turn)) + " must name a compulsory solo"
                            : "A reservation: " + t.nameIn(t.players.findIndex(p => p.turn)) + " names it"
                        return ({ name: "Name your reservation", forced: "The list ends: your compulsory solo",
                                  duty: "Several reservations: your compulsory solo?", solo: "Several reservations: a solo?",
                                  poverty: "Several reservations: poverty?" })[panel.ask] || "Name your game"
                    case "poor": return t.vv.give ? "Poverty: lay down three cards with all your trumps" : "Poverty: " + t.nameIn(t.players.findIndex(p => p.role === "poverty")) + " lays down three cards"
                    case "offer": return t.vv.offer ? "Poverty: take the three cards?" : "Poverty: the three cards go round"
                    case "back": return t.vv.give ? "Give three cards back" : "The taker gives three cards back"
                    }
                    return ""
                }
            }

            // Healthy or a reservation.
            Row {
                visible: t.step === "health" && panel.mine
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: Math.round(20 * t.u)
                Btn { u: t.u; strong: true; text: "Healthy"; onClicked: t.app.act({ healthy: true }) }
                Btn { u: t.u; text: "Reservation"; onClicked: t.app.act({ reserve: true }) }
            }
            Label {
                visible: t.step === "health" && panel.mine
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.pixelSize: Math.round(Theme.small * t.u)
                text: "A reservation names a solo" + (t.vv.canWed ? ", a wedding (you hold both queens of clubs)" : "")
                    + (t.vv.canPoor ? ", or poverty (three trumps or fewer)" : "") + ". Healthy plays the normal game"
                    + (t.vv.canWed ? "; with both queens of clubs that is a silent wedding" : "") + "."
                    + (t.vv.duty ? " Your compulsory solo is still to come." : "")
            }
            // The normal game's trumps from high, as a help while each says healthy or reservation, or names a game.
            Label {
                visible: trumpRow.visible
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.bold: true; font.pixelSize: Math.round(Theme.small * t.u)
                text: t.step === "name" ? "Trumps of the normal game and a diamonds solo, from high" : "Trumps of the normal game, from high"
            }
            Row {
                id: trumpRow
                visible: t.step === "health" || t.step === "name"
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: Math.round(6 * t.u)
                readonly property var faces: ["TH", "QC", "QS", "QH", "QD", "JC", "JS", "JH", "JD", "AD", "TD", "KD", "9D"]
                readonly property int n: t.vv.set && t.vv.set.noNines ? 12 : 13
                readonly property int cw: Math.floor(Math.min(110 * t.u, (panel.width - 12 * spacing) / 13))
                Repeater {
                    model: 13
                    Card { visible: index < trumpRow.n; u: t.u; width: trumpRow.cw; height: Math.round(width * 1.42); face: trumpRow.faces[index] }
                }
            }

            // The game to name: the solos, the wedding, poverty, pass.
            Flow {
                id: soloRow
                visible: panel.naming && panel.ask !== "poverty"
                anchors.horizontalCenter: parent.horizontalCenter
                width: Math.min(parent.width, t.rowWidth(soloRow)); spacing: Math.round(14 * t.u)
                Repeater {
                    model: [["diamonds", "Diamonds"], ["hearts", "Hearts"], ["spades", "Spades"], ["clubs", "Clubs"], ["queens", "Queens"], ["jacks", "Jacks"], ["fleshless", "Fleshless"]]
                    Btn { u: t.u; text: modelData[1]; onClicked: t.app.act({ solo: modelData[0] }) }
                }
            }
            Flow {
                id: otherRow
                visible: panel.naming
                anchors.horizontalCenter: parent.horizontalCenter
                width: Math.min(parent.width, t.rowWidth(otherRow)); spacing: Math.round(14 * t.u)
                Btn { visible: panel.ask === "name" && !!t.vv.canWed; u: t.u; text: "Wedding"; onClicked: t.app.act({ wedding: true }) }
                Btn { visible: (panel.ask === "name" || panel.ask === "poverty") && !!t.vv.canPoor; u: t.u; text: "Poverty"; onClicked: t.app.act({ poverty: true }) }
                Btn { visible: !!t.vv.canPass; u: t.u; strong: true; text: "Pass"; onClicked: t.app.act({ pass: true }) }
            }
            Label {
                visible: panel.naming && panel.ask !== "poverty"
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.pixelSize: Math.round(Theme.small * t.u)
                text: "A solo: you alone against three, scored three times. A suit solo has that suit as trumps in place of diamonds. Queens or jacks: only those are trumps. Fleshless: no trumps at all."
            }

            // Poverty: the three cards picked, the offer's answer.
            Row {
                visible: t.giving && !!t.vv.give
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: table.pad
                Repeater {
                    model: 3
                    Slot {
                        width: Math.round(Math.min(150 * t.u, table.cw)); height: Math.round(width * 1.42)
                        face: t.handCards[t.sel[index]] || ""
                    }
                }
            }
            Row {
                visible: t.step === "offer" && !!t.vv.offer
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: Math.round(20 * t.u)
                Btn { u: t.u; strong: true; text: "Take"; onClicked: t.app.act({ take: true }) }
                Btn { u: t.u; text: "Pass"; onClicked: t.app.act({ pass: true }) }
            }
            Label {
                visible: t.step === "offer" || t.giving
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.pixelSize: Math.round(Theme.small * t.u)
                text: t.step === "offer" && t.vv.offer ? "Who takes the three cards plays Re with the poor player and gives three cards back. If no one takes them, the cards are dealt again."
                    : t.step === "offer" && (t.vv.gave || 0) >= 0 && (t.players[0] || ({})).role === "poverty" ? "You laid down " + (t.vv.gave || 0) + (t.vv.gave === 1 ? " trump." : " trumps.")
                    : t.step === "back" && t.vv.give ? "You took the poor player's cards. Give any three back; they may hold trumps."
                    : t.step === "poor" && t.vv.give ? "All your trumps go, and side cards to make three." : ""
            }
        }

        // The count of the game just ended: the winner, who was with whom, the card points, the game points line by
        // line, the sum, and each place's change on the list.
        Column {
            id: count
            visible: table.countOn
            readonly property var c: t.vv.count || ({})
            readonly property var lines: c.lines || []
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
            spacing: Math.max(Math.round(12 * t.u), Math.min(Math.round(120 * t.u), gaps))
            y: table.midY + Math.max(0, Math.round((table.midH - height) / 2))
            Label {
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.bold: true; font.pixelSize: Math.round(Theme.big * t.u)
                text: (count.c.name || "") + ": " + (count.c.winner === "neither party" ? "neither party won" : (count.c.winner || "") + " won")
            }
            Label {
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.pixelSize: Math.round(Theme.body * t.u)
                text: "Re: " + t.party(true) + ". Kontra: " + t.party(false) + "."
            }
            Label {
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.pixelSize: Math.round(Theme.body * t.u)
                text: "Card points: Re " + ((count.c.pts || [0, 0])[0]) + " in " + ((count.c.tricks || [0, 0])[0]) + " tricks, Kontra "
                    + ((count.c.pts || [0, 0])[1]) + " in " + ((count.c.tricks || [0, 0])[1]) + " tricks."
            }
            // The game points, one line each, in one or two columns, the block centred.
            Grid {
                id: lineGrid
                anchors.horizontalCenter: parent.horizontalCenter
                columns: count.lines.length > 5 ? 2 : 1
                columnSpacing: Math.round(40 * t.u); rowSpacing: Math.round(4 * t.u)
                Repeater {
                    model: 16
                    Label {
                        visible: index < count.lines.length
                        width: Math.min(implicitWidth, Math.floor((count.width - (lineGrid.columns - 1) * lineGrid.columnSpacing) / lineGrid.columns))
                        elide: Text.ElideRight; font.pixelSize: Math.round(Theme.small * t.u); text: count.lines[index] || ""
                    }
                }
            }
            Label {
                width: parent.width; wrapMode: Text.WordWrap; horizontalAlignment: Text.AlignHCenter
                font.bold: true; font.pixelSize: Math.round(Theme.body * t.u)
                text: count.c.line || ""
            }
            Row {
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: table.pad
                Repeater {
                    model: 4
                    Rectangle {
                        width: Math.floor(Math.min(360 * t.u, (count.width - 3 * table.pad) / 4)); height: Math.round(Theme.title * 1.4 * t.u + Theme.small * 2.6 * t.u)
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
                            elide: Text.ElideRight; font.pixelSize: Math.round(Theme.small * t.u)
                            text: t.shortName(index)
                        }
                        // The party on its own line beside the score, so a narrow box cuts nothing.
                        Label {
                            anchors.left: parent.left; anchors.leftMargin: table.pad; anchors.baseline: score.baseline
                            font.pixelSize: Math.round(Theme.small * t.u); text: ((count.c.re || [])[index]) ? "Re" : "Kontra"
                        }
                        Label {
                            id: score
                            anchors.right: parent.right; anchors.rightMargin: table.pad; anchors.bottom: parent.bottom; anchors.bottomMargin: table.pad
                            font.bold: true; font.pixelSize: Math.round(Theme.title * t.u); text: t.signed((count.c.score || [])[index] || 0)
                        }
                    }
                }
            }
        }

        // The list of the evening, one page at a time: the game, each place's score and running total.
        Item {
            id: listBox
            visible: t.listOn
            // On its side the list also takes the right column: the corner beside it hides while the list is open.
            x: table.midX; y: table.midY; width: t.land ? table.width - table.midX : table.midW; height: table.midH
            readonly property var rows: t.vv.list || []
            readonly property int rowH: Math.round(Theme.body * t.u * 1.7)
            readonly property int footH: Math.round(Theme.touch * t.u)
            readonly property int per: Math.max(1, Math.floor((height - (t.vv.rules ? 3 : 2) * rowH - footH - 3 * table.pad) / rowH))
            readonly property int pages: Math.max(1, Math.ceil(rows.length / per))
            readonly property int page: t.listPage < 0 || t.listPage >= pages ? pages - 1 : t.listPage
            readonly property int noW: Math.round(70 * t.u)
            readonly property int colW: Math.floor((width - noW - 2 * table.pad) / 6)
            readonly property int gameW: width - noW - 2 * table.pad - 4 * colW
            Rectangle { anchors.fill: parent; color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink; radius: Math.round(14 * t.u) }
            Row {
                x: table.pad; y: table.pad; height: listBox.rowH
                Label { width: listBox.noW; font.bold: true; font.pixelSize: Math.round(Theme.small * t.u); text: "No." }
                Label { width: listBox.gameW; font.bold: true; font.pixelSize: Math.round(Theme.small * t.u); text: "Game" }
                Repeater {
                    model: 4
                    Row {
                        width: listBox.colW; spacing: Math.round(8 * t.u)
                        Sign { width: Math.round(Theme.small * t.u); height: width; kind: Theme.seatSigns[index]; colour: Theme.ink }
                        Label { width: listBox.colW - Math.round((Theme.small + 8) * t.u); elide: Text.ElideRight; font.bold: true; font.pixelSize: Math.round(Theme.small * t.u); text: t.shortName(index) }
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
                    Label { width: listBox.noW; font.pixelSize: Math.round(Theme.small * t.u); text: listRow.row ? listRow.row.no : "" }
                    Label {
                        width: listBox.gameW - table.pad; elide: Text.ElideRight; font.pixelSize: Math.round(Theme.small * t.u)
                        text: listRow.row ? listRow.row.name : ""
                    }
                    Item { width: table.pad; height: 1 }
                    Repeater {
                        model: 4
                        Label {
                            readonly property var row: listRow.row
                            width: listBox.colW; elide: Text.ElideRight; font.pixelSize: Math.round(Theme.small * t.u)
                            font.bold: !!row && row.score[index] > 0
                            text: !row ? "" : t.signed(row.score[index]) + " → " + row.totals[index]
                        }
                    }
                }
            }
            Label { // the options picked for the evening, above the totals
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
                text: "Totals: " + [0, 1, 2, 3].map(r => t.shortName(r) + " " + ((t.players[r] || ({})).total || 0)).join(" · ") + " · always zero together"
            }
            Row {
                x: table.pad; y: parent.height - listBox.footH - table.pad
                spacing: Math.round(16 * t.u)
                Btn { u: t.u; quiet: true; text: "Earlier"; enabled: listBox.page > 0; onClicked: t.listPage = listBox.page - 1 }
                Btn { u: t.u; quiet: true; text: "Later"; enabled: listBox.page < listBox.pages - 1; onClicked: t.listPage = listBox.page + 1 }
                Label {
                    anchors.verticalCenter: parent.verticalCenter; font.pixelSize: Math.round(Theme.small * t.u)
                    text: "Page " + (listBox.page + 1) + " of " + listBox.pages
                }
            }
        }
    }
}
