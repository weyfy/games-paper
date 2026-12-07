import QtQuick
import "../../shell"
import "../../shell/cards"

// Poker: up to six seats at the top (name, chips, bet, state, the cards a showdown turned), the board and the
// pots in the middle, the own two cards large at the bottom left, and only the legal moves as buttons beside
// them. Linked, the table first is a lobby: the code, who sits, and for the opener the seats the tablet plays and
// Deal. The helper (or the game room) holds every rule; this page draws the view and sends taps.
// Each part binds to plain values of the view (a name, a number, one card's face), so a new view redraws
// only what changed.
CardTable {
    id: t
    gameId: "poker"
    title: "Poker"
    crowd: true
    showThem: false
    showHand: false
    levelNote: "Level 1 plays loose. Level 2 weighs the pot odds. Level 3 counts outs and bluffs a little."
    // The tablet's own name (Together, Settings) names its seat for browsers and other tablets; else "Player N".
    readonly property string myName: app.hall && app.hall.name ? app.hall.name : ""
    options: function () { return ({ bots: botsChoice.value, rise: riseChoice.value, name: myName }) }
    joinHint: "On another tablet: Poker, New, With a code, Type a code. On a phone or laptop: the room's page, Poker."
    readonly property var vv: v || ({})
    readonly property string phase: vv.phase || ""
    readonly property int me: vv.seat || 0
    readonly property var mySeat: (vv.seats || [])[me] || ({})
    readonly property bool linked: vv.mode === "linked"
    readonly property bool opener: linked && me === 0
    // Taps outside the own turn (Deal, Next hand, Take a seat): the same guards as canAct, without the turn.
    readonly property bool free: !!v && linkedUp && !(lk && lk.pending) && !(app.thinking && !lk)

    myText: ""
    endText: {
        if (phase !== "over") return ""
        const r = vv.ranking || [], s = vv.seats || []
        const out = []
        for (let i = 0; i < r.length; i++) {
            const p = s[r[i]] || {}
            out.push((i + 1) + ". " + (r[i] === me ? "You" : p.name) + ", " + p.chips + " chips")
        }
        return (vv.ended ? "The opener ended the game. " : "") + out.join("; ") + "."
    }
    lossWord: {
        const r = vv.ranking || [], s = vv.seats || []
        return r.length > 0 && s[r[0]] ? s[r[0]].name + " wins" : "You lose"
    }

    actions: [
        Btn { u: t.u; text: "Next hand"; strong: true; visible: t.phase === "show" && t.mySeat.kind === "person" && !t.mySeat.ready; enabled: t.free; onClicked: t.app.act({ next: true }) },
        Btn { u: t.u; quiet: true; text: "End game"; visible: t.opener && (t.phase === "play" || t.phase === "show"); enabled: t.free; onClicked: t.app.act({ end: true }) },
        Btn { u: t.u; quiet: true; text: "Leave"; visible: t.linked && t.me !== 0 && t.phase !== "over"; onClicked: t.app.act({ link: "end" }) }
    ]

    sheetExtra: [
        Choice {
            id: botsChoice; width: parent ? parent.width : 0; u: t.u; title: "Seats the tablet plays"
            value: 3
            options: [[1, "1"], [2, "2"], [3, "3"], [4, "4"], [5, "5"]]
        },
        Choice {
            id: riseChoice; width: parent ? parent.width : 0; u: t.u; title: "Blinds"
            value: false
            options: [[false, "Stay at 10 and 20"], [true, "Double every 10 hands"]]
        }
    ]

    function seatWord(s) {
        switch (s.state) {
        case "folded": return "Folded"
        case "allin": return "All in"
        case "out": return "Out of chips"
        case "left": return "Left the table"
        case "waiting": return "Sits out this hand"
        }
        return s.last ? s.last.charAt(0).toUpperCase() + s.last.slice(1) : ""
    }
    // The pots of past rounds, then the bets of this round; after a hand, what each pot held.
    function potText() {
        const ps = vv.pots || [], out = []
        let bets = 0
        for (const s of (vv.seats || [])) bets += s.bet || 0
        for (let i = 0; i < ps.length; i++) out.push((i === 0 ? "Pot " : "Side pot ") + ps[i].amount)
        if (out.length === 0) return "Pot " + bets
        return out.join("   ") + (bets > 0 ? "   bets " + bets : "")
    }
    function raiseText(r) {
        switch (r.kind) {
        case "min": return (vv.betWord || "Raise") + " " + r.to
        case "half": return "Half pot " + r.to
        case "pot": return "Pot " + r.to
        }
        return "All in " + r.to
    }

    Item {
        id: table
        anchors.fill: parent
        readonly property int sp: Math.round(24 * t.u)
        readonly property int cols: t.land ? 6 : 3
        readonly property int boxW: Math.floor((width - (cols - 1) * sp) / cols)
        readonly property int boxH: Math.round(300 * t.u)
        readonly property int small: Math.round(Theme.small * t.u)
        readonly property int body: Math.round(Theme.body * t.u)
        readonly property int big: Math.round(Theme.big * t.u)
        readonly property int seatCard: Math.round(Math.min(84 * t.u, boxW * 0.2))
        readonly property int boardCard: Math.round(Math.min(170 * t.u, (width - 4 * sp - 80 * t.u) / 5 * 0.62))
        readonly property int ownCard: Math.round(Math.min(250 * t.u, width * 0.17))

        // The seats, in table order; empty places stay blank.
        Grid {
            id: seats
            width: parent.width
            columns: table.cols
            spacing: table.sp
            Repeater {
                model: 6
                Rectangle {
                    id: box
                    readonly property var s: (t.vv.seats || [])[index] || ({})
                    readonly property bool used: !!s.kind
                    readonly property bool turn: t.vv.turn === index && t.phase === "play"
                    readonly property bool gone: s.state === "folded" || s.state === "out" || s.state === "left" || s.state === "waiting"
                    readonly property bool won: (s.won || 0) > 0 && (t.phase === "show" || t.phase === "over")
                    readonly property string c0: (s.cards || [])[0] || ""
                    readonly property string c1: (s.cards || [])[1] || ""
                    readonly property int backs: s.hidden || 0
                    width: table.boxW; height: table.boxH
                    radius: Math.round(16 * t.u); antialiasing: true
                    opacity: used ? 1 : 0
                    color: won ? Theme.goodFill : index === t.me && used ? Theme.selectFill : Theme.paper
                    border.width: turn ? Theme.outline * 3 : index === t.me ? Theme.outline : Theme.line * 2
                    border.color: turn ? Theme.target : gone ? Theme.grey2 : Theme.ink
                    Column {
                        x: Math.round(16 * t.u); y: Math.round(12 * t.u)
                        width: parent.width - 2 * x
                        spacing: Math.round(4 * t.u)
                        Row {
                            width: parent.width
                            spacing: Math.round(10 * t.u)
                            // The button: a ring with D.
                            Rectangle {
                                visible: !!box.s.button
                                width: Math.round(48 * t.u); height: width; radius: width / 2; antialiasing: true
                                color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
                                Label { anchors.centerIn: parent; text: "D"; font.bold: true; font.pixelSize: table.small }
                            }
                            Label {
                                width: parent.width - (box.s.button ? Math.round(58 * t.u) : 0); elide: Text.ElideRight
                                font.bold: true; font.pixelSize: table.body
                                color: box.gone ? Theme.grey3 : Theme.ink
                                text: (box.turn ? "▶ " : "") + (index === t.me ? "You" : box.s.name || "")
                            }
                        }
                        Label {
                            width: parent.width; elide: Text.ElideRight; font.pixelSize: table.small
                            text: t.phase === "lobby" ? "Waits for the deal" // the chips come with the first deal
                                : (box.s.chips || 0) + " chips" + ((box.s.bet || 0) > 0 ? "   bet " + box.s.bet : "")
                        }
                        Label {
                            // Two lines where no small cards follow (the own seat, a folded seat), one line above them.
                            width: parent.width; elide: Text.ElideRight; font.pixelSize: table.small
                            wrapMode: Text.Wrap; maximumLineCount: (index !== t.me || t.phase === "over") && (box.c0 !== "" || box.backs > 0) ? 1 : 2
                            font.bold: box.won
                            color: box.gone ? Theme.grey3 : Theme.ink
                            text: box.won ? "✓ Wins " + box.s.won : t.seatWord(box.s)
                        }
                        Row {
                            spacing: Math.round(8 * t.u)
                            height: Math.round(table.seatCard * 1.42)
                            visible: index !== t.me || t.phase === "over"
                            Card { twoTone: true; u: t.u; width: table.seatCard; height: Math.round(width * 1.42); face: box.c0; visible: box.c0 !== "" || box.backs > 0 }
                            Card { twoTone: true; u: t.u; width: table.seatCard; height: Math.round(width * 1.42); face: box.c1; visible: box.c1 !== "" || box.backs > 1 }
                            Label {
                                anchors.verticalCenter: parent.verticalCenter
                                width: box.width - 2 * table.seatCard - Math.round(60 * t.u); wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                                font.pixelSize: table.small; font.bold: true
                                text: index !== t.me ? box.s.hand || "" : ""
                            }
                        }
                    }
                }
            }
        }

        // The board and the pots: the table's middle.
        Rectangle {
            id: felt
            visible: t.phase !== "lobby"
            anchors.top: seats.bottom; anchors.topMargin: table.sp
            width: parent.width; height: Math.round(table.boardCard * 1.42 + 130 * t.u)
            radius: Math.round(18 * t.u); antialiasing: true
            color: Theme.tableBoard; border.width: Theme.outline; border.color: Theme.ink
            Row {
                id: board
                x: Math.round(40 * t.u); y: Math.round(24 * t.u)
                spacing: table.sp
                Repeater {
                    model: 5
                    Item {
                        width: table.boardCard; height: Math.round(table.boardCard * 1.42)
                        readonly property string f: (t.vv.board || [])[index] || ""
                        Rectangle {
                            visible: parent.f === ""
                            anchors.fill: parent; radius: Math.round(width * 0.09); antialiasing: true
                            color: "transparent"; border.width: Theme.line; border.color: Theme.grey3
                        }
                        Card { twoTone: true; visible: parent.f !== ""; u: t.u; anchors.fill: parent; face: parent.f }
                    }
                }
            }
            Label {
                x: board.x; anchors.top: board.bottom; anchors.topMargin: Math.round(14 * t.u)
                width: parent.width - 2 * x; elide: Text.ElideRight
                font.bold: true; font.pixelSize: table.big
                text: t.potText()
            }
            Column {
                anchors.left: board.right; anchors.leftMargin: Math.round(40 * t.u)
                anchors.right: parent.right; anchors.rightMargin: Math.round(30 * t.u)
                y: board.y
                spacing: Math.round(8 * t.u)
                Label {
                    width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.small
                    text: "Hand " + (t.vv.hand || 0) + ". Blinds " + (t.vv.blinds || [10, 20])[0] + " and " + (t.vv.blinds || [10, 20])[1] + "."
                }
                Label {
                    visible: (t.vv.nextRise || 0) > 0
                    width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.small
                    text: "They double in " + t.vv.nextRise + (t.vv.nextRise === 1 ? " hand." : " hands.")
                }
            }
        }

        // The lobby of a linked game: the code, then Deal for the opener.
        Rectangle {
            id: lobby
            visible: t.phase === "lobby"
            anchors.top: seats.bottom; anchors.topMargin: table.sp
            width: parent.width; height: lobbyCol.implicitHeight + Math.round(60 * t.u)
            radius: Math.round(18 * t.u); antialiasing: true
            color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
            readonly property int people: {
                let n = 0
                for (const s of (t.vv.seats || [])) if (s.kind === "person") n++
                return n
            }
            Column {
                id: lobbyCol
                x: Math.round(30 * t.u); y: Math.round(30 * t.u)
                width: parent.width - 2 * x
                spacing: Math.round(24 * t.u)
                Row {
                    visible: !!t.lk && t.lk.code !== ""
                    spacing: Math.round(30 * t.u)
                    Label { anchors.verticalCenter: parent.verticalCenter; font.pixelSize: table.big; text: "Code" }
                    Label { font.bold: true; font.pixelSize: Math.round(120 * t.u); font.letterSpacing: Math.round(14 * t.u); text: t.lk ? t.lk.code : "" }
                }
                Label {
                    width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.body
                    visible: t.opener
                    text: t.joinHint + " The room address: " + (t.lk ? t.lk.address : "")
                }
                Btn { u: t.u; strong: true; text: "Take a seat"; visible: !t.mySeat.kind; enabled: t.free; onClicked: t.app.act({ sit: t.myName }) }
                Label {
                    visible: !t.opener && !!t.mySeat.kind
                    width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.body
                    text: "You sit at the table. The opener gives the tablet seats and deals."
                }
                Choice {
                    id: fill; visible: t.opener; width: parent.width; u: t.u
                    title: "Seats the tablet plays"
                    value: 0
                    options: {
                        const free = 6 - lobby.people, out = []
                        for (let k = lobby.people > 1 ? 0 : 1; k <= free; k++) out.push([k, "" + k])
                        return out
                    }
                }
                Choice {
                    id: lobbyLevel; visible: t.opener && fill.value > 0; width: parent.width; u: t.u; title: "Level"
                    value: 2
                    options: [[1, "1"], [2, "2"], [3, "3"]]
                }
                Choice {
                    id: lobbyRise; visible: t.opener; width: parent.width; u: t.u; title: "Blinds"
                    value: false
                    options: [[false, "Stay at 10 and 20"], [true, "Double every 10 hands"]]
                }
                Btn {
                    u: t.u; strong: true; text: "Deal"; visible: t.opener
                    enabled: t.free && lobby.people + fill.value >= 2 && lobby.people + fill.value <= 6
                    onClicked: t.app.act({ deal: { bots: fill.value, level: lobbyLevel.value, rise: lobbyRise.value } })
                }
            }
        }

        // The last lines of the hand: who did what.
        Column {
            id: log
            visible: t.phase !== "lobby"
            anchors.top: felt.bottom; anchors.topMargin: table.sp
            width: parent.width
            anchors.bottom: ownRow.top; anchors.bottomMargin: table.sp
            clip: true
            spacing: Math.round(4 * t.u)
            Repeater {
                model: 4
                Label {
                    readonly property var lines: t.vv.log || []
                    width: log.width; elide: Text.ElideRight
                    font.pixelSize: table.small; color: index === 3 ? Theme.ink : Theme.grey3
                    text: lines.length >= 4 - index ? lines[lines.length - 4 + index] : ""
                }
            }
        }

        // The own two cards, large, with the name of the best hand; the moves beside them.
        Item {
            id: ownRow
            visible: t.phase !== "lobby"
            anchors.bottom: parent.bottom
            width: parent.width; height: Math.round(table.ownCard * 1.42 + 60 * t.u)
            Row {
                id: own
                spacing: Math.round(16 * t.u)
                Card { twoTone: true; u: t.u; width: table.ownCard; height: Math.round(width * 1.42); face: (t.mySeat.cards || [])[0] || ""; visible: (t.mySeat.cards || []).length === 2 }
                Card { twoTone: true; u: t.u; width: table.ownCard; height: Math.round(width * 1.42); face: (t.mySeat.cards || [])[1] || ""; visible: (t.mySeat.cards || []).length === 2 }
            }
            Label {
                anchors.top: own.bottom; anchors.topMargin: Math.round(10 * t.u)
                width: Math.round(parent.width * 0.7); elide: Text.ElideRight // the Next hand button sits at the right
                font.bold: true; font.pixelSize: table.body
                text: (t.mySeat.cards || []).length === 2 ? (t.vv.myHand || "") : t.mySeat.kind ? "No cards this hand." : "You watch."
            }
            Flow {
                anchors.left: own.right; anchors.leftMargin: Math.round(40 * t.u)
                anchors.right: parent.right
                anchors.verticalCenter: own.verticalCenter
                spacing: Math.round(16 * t.u)
                Btn { u: t.u; text: "Fold"; visible: t.canAct && !!t.vv.canFold; onClicked: t.app.act({ fold: true }) }
                Btn { u: t.u; text: "Check"; strong: true; visible: t.canAct && !!t.vv.canCheck; onClicked: t.app.act({ check: true }) }
                Btn { u: t.u; text: "Call " + (t.vv.toCall || 0); strong: true; visible: t.canAct && !!t.vv.canCall; onClicked: t.app.act({ call: true }) }
                Repeater {
                    model: t.canAct ? (t.vv.raises || []).length : 0
                    Btn {
                        readonly property var r: (t.vv.raises || [])[index] || ({ kind: "", to: 0 })
                        u: t.u; text: t.raiseText(r)
                        onClicked: t.app.act({ raise: r.kind })
                    }
                }
                Label {
                    visible: !t.canAct && t.phase === "play"
                    width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.body
                    text: t.vv.status || ""
                }
            }
        }
    }
}
