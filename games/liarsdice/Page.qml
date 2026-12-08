import QtQuick
import "../../shell"

// Liar's dice for two: against the tablet, or linked through the game room with a second tablet (v.link,
// link/remote.go). The helper holds every rule and each tablet gets only its own dice; this page draws.
// From the top: the other cup (closed dice until a call), the bid on the table and the bids before it, then
// at the bottom the bid maker (a number of dice, a face, Bid or Call a lie) and my own dice. Dice that show
// the face of the bid on the table have a heavy frame (blue with colour).
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property var lk: v && v.link ? v.link : null
    readonly property string phase: v && v.phase ? v.phase : ""
    readonly property bool linkedUp: !lk || lk.state === "play" || lk.state === "away"
    // A linked game always holds one request open, so the helper's "thinking" counts only against the tablet.
    readonly property bool canAct: phase === "play" && !!v.myTurn && !(app.thinking && !lk) && linkedUp && !(lk && lk.pending)
    readonly property bool tablet: !!v && v.mode === "tablet"
    readonly property bool named: !!lk && !!lk.together // a table of two tablets: the other person by name
    function say(s) { return Theme.namedLine(s, named ? lk.with : "") }
    // Matches won: at a table of two tablets the evening's count from the lobby (each Again is a new table), as
    // in the band; else the game's own.
    readonly property var won: named && lk.wins ? [lk.wins[lk.seat] || 0, lk.wins[1 - lk.seat] || 0] : v ? [v.myWins, v.theirWins] : [0, 0]
    readonly property string they: tablet ? "The tablet" : lk && lk.together ? lk.with : "They"
    readonly property string other: tablet ? "the tablet" : lk && lk.together ? lk.with : "the other player" // in counts: "you 5, the other player 4"
    readonly property int gap: Math.round(30 * u)
    readonly property bool land: app.landscape
    // Upright the page is one column: the other cup and the bids at the top, the bid maker and my dice at the
    // bottom. On its side the bid maker and my dice take the right column, so both have room to grow.
    readonly property int leftW: land ? Math.round((width - 3 * gap) * 0.44) : width - 2 * gap
    readonly property int rightX: land ? 2 * gap + leftW : gap
    readonly property int rightW: land ? width - rightX - gap : width - 2 * gap
    readonly property int cupDie: Math.round((land ? 150 : 140) * u)
    readonly property int faceSp: Math.round(28 * u)
    readonly property int faceDie: Math.floor(Math.min(170 * u, (rightW - 5 * faceSp) / 6))
    readonly property int mySp: Math.round(32 * u)
    // My dice are the game: as large as the column allows.
    readonly property int myDie: Math.floor(Math.min(300 * u, (rightW - 4 * mySp) / 5))
    readonly property var bids: v && v.bids ? v.bids : []
    readonly property var topBid: bids.length > 0 ? bids[bids.length - 1] : null
    readonly property int face: topBid ? topBid.f : 0
    function sayBid(q, f) { return q === 1 ? "1 die shows " + f : q + " dice show " + f }

    // The bid being made: a number of dice and a face. A new view sets it to a fair first choice:
    // the face I hold most, at the smallest number that face allows.
    property int selQ: 0
    property int selF: 0
    function minFor(f) { return v && v.minQ && f >= 1 && f <= 6 ? v.minQ[f - 1] : 0 }
    function preset() {
        selQ = 0; selF = 0
        if (!v || !v.myTurn || phase !== "play") return
        const held = [0, 0, 0, 0, 0, 0, 0]
        for (const d of v.myDice) held[d]++
        let best = 0
        for (let f = 1; f <= 6; f++) if (minFor(f) > 0 && (best === 0 || held[f] >= held[best])) best = f
        if (best === 0) return
        selF = best; selQ = minFor(best)
    }
    onVChanged: preset()
    readonly property bool legal: selF > 0 && minFor(selF) > 0 && selQ >= minFor(selF) && selQ <= (v ? v.total : 0)

    function pickFace(f) {
        if (!canAct) { app.notice(v && v.myTurn ? "One moment." : "Wait for your turn."); return }
        if (minFor(f) === 0) { app.notice("No higher bid with face " + f + " is left. Pick a higher face, or call a lie."); return }
        selF = f
        if (selQ < minFor(f)) selQ = minFor(f)
    }
    function pickQ(q) {
        if (!canAct) { app.notice(v && v.myTurn ? "One moment." : "Wait for your turn."); return }
        if (selF > 0 && q < minFor(selF)) {
            app.notice("Too low for face " + selF + ": bid at least " + minFor(selF) + " dice, or pick a higher face.")
            return
        }
        selQ = q
    }
    function sendBid() {
        if (!canAct) { app.notice(v && v.myTurn ? "One moment." : "Wait for your turn."); return }
        if (!legal) { app.notice("Pick a number of dice and a face first."); return }
        app.act({ bid: { q: selQ, f: selF } })
    }

    Bar {
        id: bar
        app: page.app; title: "Liar's dice"; width: parent.width
        status: roomCard.busyText !== "" ? roomCard.busyText : page.v && page.v.status ? page.say(page.v.status) : ""
        Btn { u: page.u; quiet: true; text: "Code"; visible: !!page.lk && roomCard.hidden && page.lk.state === "waiting"; onClicked: roomCard.show() }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    Label {
        id: info
        visible: page.phase !== ""
        x: page.gap; y: bar.height + Math.round(page.gap / 2)
        width: page.width - 2 * page.gap; wrapMode: Text.Wrap
        font.pixelSize: Math.round(Theme.body * page.u)
        text: !page.v || !page.v.phase ? "" : "Dice: you " + page.v.myCount + ", " + page.other + " " + page.v.theirCount
            + ". On the table: " + page.v.total + ".    Matches won: you " + page.won[0] + ", " + page.other + " " + page.won[1] + "."
    }

    // ---- The other cup: closed dice while the round runs, open after a call ----
    Column {
        id: cup
        visible: page.phase !== ""
        x: page.gap; y: info.y + info.height + page.gap
        width: page.leftW
        spacing: Math.round(16 * page.u)
        Label {
            font.bold: true; font.pixelSize: Math.round(Theme.body * page.u)
            text: (page.tablet ? "The tablet's cup" : page.named ? page.lk.with + "'s cup" : "Their cup") + (page.phase === "play" ? ": hidden until a call" : ": lifted")
        }
        Row {
            spacing: Math.round(20 * page.u)
            Repeater {
                model: page.phase === "play" ? (page.v ? page.v.theirCount : 0) : 0
                Rectangle {
                    width: page.cupDie; height: width
                    radius: Math.round(width * 0.16); antialiasing: true
                    color: Theme.grey1; border.width: Theme.outline; border.color: Theme.ink
                    Label { anchors.centerIn: parent; font.bold: true; font.pixelSize: Math.round(Theme.big * page.u); text: "?" }
                }
            }
            Repeater {
                id: rep1; readonly property var items: page.phase !== "play" && page.v ? page.v.theirDice : []
                model: items.length
                DieFace { readonly property var modelData: rep1.items[index]; size: page.cupDie; value: modelData; held: modelData === page.face }
            }
        }
    }

    // ---- The bid on the table, and the bids before it, newest first ----
    Column {
        id: bidArea
        visible: page.phase !== ""
        // In the middle of the paper between the cup and the bottom, so no large white band stays above or below.
        readonly property int fromY: cup.y + cup.height + Math.round(1.5 * page.gap)
        readonly property int toY: page.land ? page.height - page.gap : lower.y - page.gap
        x: page.gap; y: Math.max(fromY, Math.round(fromY + (toY - fromY - height) / 2))
        width: page.leftW
        spacing: Math.round(14 * page.u)
        Rectangle { width: parent.width; height: Theme.line; color: Theme.ink }
        Row {
            spacing: Math.round(24 * page.u)
            height: Math.round(170 * page.u)
            Label {
                anchors.verticalCenter: parent.verticalCenter
                font.bold: true; font.pixelSize: Math.round(Theme.title * page.u)
                text: !page.topBid ? "No bid yet" : (page.topBid.mine ? "You bid " : page.they + " bid" + (page.tablet || page.named ? "s " : " ")) + page.topBid.q + " ×"
            }
            DieFace {
                visible: !!page.topBid
                anchors.verticalCenter: parent.verticalCenter
                size: Math.round(160 * page.u); value: page.face; held: true
            }
        }
        Label {
            visible: page.bids.length > 1
            font.pixelSize: Math.round(Theme.small * page.u); font.italic: true
            text: "Before that:"
        }
        Repeater {
            id: rep2; readonly property var items: page.bids.length > 1 ? page.bids.slice(Math.max(0, page.bids.length - 6), page.bids.length - 1).reverse() : []
            model: items.length
            Row {
                readonly property var modelData: rep2.items[index]
                spacing: Math.round(16 * page.u)
                Label {
                    width: Math.round(220 * page.u); anchors.verticalCenter: parent.verticalCenter
                    font.pixelSize: Math.round(Theme.body * page.u)
                    text: modelData.mine ? "You" : page.tablet ? "Tablet" : page.named ? page.lk.with : "They"
                }
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    font.pixelSize: Math.round(Theme.body * page.u)
                    text: modelData.q + " ×"
                }
                DieFace { size: Math.round(76 * page.u); value: modelData.f }
            }
        }
    }

    // ---- The bottom: the bid maker or the end of the round, then my dice ----
    Column {
        id: lower
        visible: page.phase !== ""
        x: page.rightX; width: page.rightW
        // Upright at the bottom; on its side in the middle of the right column, beside the cup and the bid.
        y: page.land ? Math.max(cup.y, Math.round((cup.y + page.height - page.gap - height) / 2)) : page.height - height - page.gap
        spacing: Math.round((page.land ? 48 : 24) * page.u)

        // The end of a round: what the cups held, who loses a die, Next round.
        Column {
            visible: page.phase === "round" || page.phase === "over"
            width: parent.width
            spacing: Math.round(18 * page.u)
            Label {
                width: parent.width; wrapMode: Text.Wrap; font.bold: true
                font.pixelSize: Math.round(Theme.big * page.u)
                text: page.v && page.v.status ? page.say(page.v.status) : ""
            }
            Row {
                spacing: Math.round(20 * page.u)
                Btn {
                    u: page.u; strong: enabled; enabled: !!page.v && !page.v.next && page.linkedUp
                    text: page.phase === "over" ? "New match" : "Next round"
                    onClicked: page.app.act({ next: true })
                }
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    visible: !!page.v && page.v.next && !page.v.theyNext
                    font.pixelSize: Math.round(Theme.body * page.u)
                    text: "Waiting for " + page.other + "."
                }
            }
        }

        // My turn: the number of dice, the face, then Bid or Call a lie.
        Column {
            visible: page.phase === "play" && !!page.v && page.v.myTurn
            width: parent.width
            spacing: Math.round(18 * page.u)
            Label { font.bold: true; font.pixelSize: Math.round(Theme.body * page.u); text: "Number of dice" }
            Row {
                id: qRow
                spacing: Math.round(12 * page.u)
                readonly property int n: page.v ? page.v.total : 0
                readonly property int w: Math.floor((parent.width - 9 * spacing) / 10)
                Repeater {
                    model: qRow.n
                    Item {
                        readonly property int q: index + 1
                        width: qRow.w; height: Math.round(Theme.touch * page.u)
                        Btn {
                            anchors.fill: parent; u: page.u
                            text: parent.q; on: page.selQ === parent.q
                            enabled: page.selF === 0 || parent.q >= page.minFor(page.selF)
                            onClicked: page.pickQ(parent.q)
                        }
                        // A grey number still answers: it says why.
                        MouseArea { anchors.fill: parent; enabled: page.selF > 0 && parent.q < page.minFor(page.selF); onClicked: page.pickQ(parent.q) }
                    }
                }
            }
            Label { font.bold: true; font.pixelSize: Math.round(Theme.body * page.u); text: "Face" }
            Row {
                spacing: page.faceSp
                Repeater {
                    model: 6
                    Item {
                        readonly property int f: index + 1
                        readonly property bool open: page.minFor(f) > 0
                        width: page.faceDie; height: width
                        DieFace {
                            anchors.fill: parent; size: parent.width; value: parent.f
                            chosen: page.selF === parent.f; pressed: faceArea.pressed
                            opacity: parent.open ? 1 : 0.35
                        }
                        MouseArea { id: faceArea; anchors.fill: parent; anchors.margins: -Math.round(10 * page.u); onClicked: page.pickFace(parent.f) }
                    }
                }
            }
            Row {
                spacing: Math.round(24 * page.u)
                Btn {
                    u: page.u; strong: page.legal; enabled: page.canAct
                    text: page.legal ? "Bid: " + page.sayBid(page.selQ, page.selF) : "Bid"
                    onClicked: page.sendBid()
                }
                Btn {
                    u: page.u; text: "Call a lie"; visible: !!page.v && page.v.canCall; enabled: page.canAct
                    onClicked: page.app.act({ call: true })
                }
            }
        }

        // My dice.
        Label {
            font.bold: true; font.pixelSize: Math.round(Theme.body * page.u)
            text: "Your dice" + (page.face > 0 && page.v ? ": " + page.v.myDice.filter(d => d === page.face).length + " show " + page.face : "")
        }
        Row {
            spacing: page.mySp
            Repeater {
                id: rep3; readonly property var items: page.v && page.v.myDice ? page.v.myDice : []
                model: items.length
                DieFace { readonly property var modelData: rep3.items[index]; size: page.myDie; value: modelData; held: page.face > 0 && modelData === page.face }
            }
        }
    }

    EndCard {
        app: page.app
        together: !!page.lk && !!page.lk.together
        result: !page.v || page.phase !== "over" || (page.lk && page.lk.state === "ended") ? "" : page.v.match
        winWord: "You win the match"
        lossWord: page.tablet ? "The tablet wins" : page.lk && page.lk.together ? page.other + " wins the match" : "They win the match"
        text: page.v ? "Matches won: you " + page.won[0] + ", " + page.other + " " + page.won[1] + "." : ""
        onAgain: {
            // "Try level N?" (shell/EndCard.qml): a new match at that level; app.newGame puts the level in.
            if (page.app.nextLevel > 0) page.app.newGame({ mode: "tablet" })
            else page.app.act({ next: true })
        }
    }

    // New: "Who plays?" and the game's own rows (shell/WhoSheet.qml); two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "liarsdice"; lk: page.lk
        current: page.v && page.v.mode === "tablet" ? "tablet" : ""
        linkOpts: ({ mode: "linked" })
        onStart: (way) => page.app.newGame({ mode: way, level: lv.value })
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level"; value: page.v && page.v.level ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"]] }
    }

    LinkCard {
        id: roomCard
        app: page.app; lk: page.lk; game: "Liar's dice"
        onNewGame: newSheet.open()
    }
}
