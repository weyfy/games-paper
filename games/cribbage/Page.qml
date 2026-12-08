import QtQuick
import "../../shell"
import "../../shell/cards"

// Cribbage: a peg board of two tracks at the top of the middle, under it the starter, the crib and the cards
// of the count, or at the show the three counts in words ("fifteen 4, pair 2"). Taps on the hand pick two cards
// for the crib, then play one card at a time. The helper holds every rule; this page draws the view and sends taps.
// The board draws once; a score moves one peg: the hole it leaves and the hole it lands in draw again, no other.
CardTable {
    id: t
    gameId: "cribbage"
    title: "Cribbage"
    levelNote: "Gentle keeps cards at random and plays the first card that fits. Strong weighs every starter for the crib and thinks about the answer to each card."
    keptHand: true
    handMax: 330 * u
    readonly property var vv: v || ({})
    readonly property string step: vv.step || ""
    readonly property bool over: vv.phase === "over"
    readonly property bool show: step === "show"
    // The pegs, as plain numbers: a hole reads only these, so a view that moves no peg draws no hole.
    readonly property int f0: vv.points ? vv.points[0] : 0
    readonly property int b0: vv.back ? vv.back[0] : 0
    readonly property int f1: vv.points ? vv.points[1] : 0
    readonly property int b1: vv.back ? vv.back[1] : 0
    property var sel: []          // faces picked for the crib

    onVChanged: {
        const h = (v || ({})).hand || []
        sel = (v || ({})).step === "crib" ? sel.filter(f => h.indexOf(f) >= 0) : []
    }
    showHand: !show || handCards.length > 0
    picked: sel.map(f => handCards.indexOf(f)).filter(i => i >= 0)
    dims: {
        if (step !== "play" || !canAct) return []
        const p = vv.playable || [], d = []
        for (let i = 0; i < handCards.length; i++) if (p.indexOf(i) < 0) d.push(i)
        return d
    }
    myText: step === "crib" && !vv.iGave ? "For the crib: " + sel.length + " of 2" : ""
    theirText: step === "crib" ? (vv.theyGave ? "Gave two cards to the crib." : "Picks two cards for the crib.")
        : step === "play" ? "Played " + (vv.theirPlayed || []).length + " of 4"
        : show && !over ? (vv.theyReady ? "Ready for the next deal." : "Looks at the show.") : ""
    endText: {
        if (!over) return ""
        const p = vv.points || [0, 0]
        if (vv.result === "win") return "You reach 121 first, " + p[0] + " to " + p[1] + "."
        const near = p[1] - p[0] <= 15 ? ": a close race. Well played!" : ". Every deal brings new chances."
        return theirName + " reached 121 first. You had " + p[0] + " points" + near
    }

    onHandTapped: (i, face) => {
        if (over) return
        if (step === "crib") {
            if (vv.iGave) { app.notice("Your two cards are in the crib. Wait for " + theirIn + "."); return }
            const k = sel.indexOf(face)
            if (k >= 0) sel = sel.filter(f => f !== face)
            else if (sel.length >= 2) app.notice("Two cards go to the crib. Tap one to take it back.")
            else sel = sel.concat([face])
            return
        }
        if (step !== "play") return
        if (!canAct) { app.notice("Wait: " + theirIn + " plays."); return }
        if ((vv.playable || []).indexOf(i) < 0) { app.notice("That card takes the count over 31."); return }
        app.act({ play: face })
    }

    actions: [
        Btn {
            u: t.u; text: "Give to the crib"; strong: t.sel.length === 2
            visible: t.step === "crib" && !t.vv.iGave && !t.over
            onClicked: t.sel.length !== 2 ? t.app.notice("Pick two cards for the crib.") : t.app.act({ crib: t.sel })
        },
        Btn {
            u: t.u; text: "Next deal"; strong: true
            visible: t.show && !t.vv.iReady && !t.over
            onClicked: t.app.act({ next: true })
        }
    ]

    // A peg or the sign of a seat: mine round in the first colour, theirs square in the second.
    component Peg: Rectangle {
        property bool mine: true
        radius: mine ? width / 2 : 0
        antialiasing: true
        color: mine ? Theme.player1 : Theme.player2
        border.width: Theme.line; border.color: Theme.ink
    }

    Item {
        id: table
        anchors.fill: parent
        readonly property int pad: Math.round(20 * t.u)

        // The board: rows of 30 holes (60 on its side) in groups of five, two lanes a row; a start hole before
        // the first row and the hole of 121 after the last.
        Rectangle {
            id: board
            width: parent.width
            readonly property int per: t.land ? 60 : 30
            readonly property int rows: 120 / per
            readonly property real s: Math.floor((width - 2 * table.pad) / (3.2 + per + (per / 5 - 1) * 0.6))
            readonly property int head: Math.round(Theme.big * t.u * 1.4)
            readonly property int x0: table.pad + Math.round(1.6 * s)
            function rowY(r) { return head + table.pad + Math.round(r * 2.8 * s) }
            function holeX(k) {
                if (k === 0) return table.pad + Math.round(0.3 * s)
                if (k === 121) return x0 + Math.round(per * s + (per / 5 - 1) * 0.6 * s + 0.6 * s)
                const c = (k - 1) % per
                return x0 + Math.round(c * s + Math.floor(c / 5) * 0.6 * s)
            }
            function holeRow(k) { return k === 0 ? 0 : k === 121 ? rows - 1 : Math.floor((k - 1) / per) }
            height: rowY(rows - 1) + Math.round(2 * s) + table.pad
            radius: Math.round(16 * t.u); antialiasing: true
            color: Theme.board
            border.width: Theme.line; border.color: Theme.grey3

            Row {
                x: table.pad; height: board.head
                spacing: Math.round(14 * t.u)
                Peg { mine: true; width: Math.round(Theme.body * t.u * 0.8); height: width; anchors.verticalCenter: parent.verticalCenter }
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    font.bold: true; font.pixelSize: Math.round(Theme.big * t.u)
                    text: "You " + t.f0
                }
            }
            Row {
                anchors.right: parent.right; anchors.rightMargin: table.pad; height: board.head
                spacing: Math.round(14 * t.u)
                Peg { mine: false; width: Math.round(Theme.body * t.u * 0.8); height: width; anchors.verticalCenter: parent.verticalCenter }
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    font.bold: true; font.pixelSize: Math.round(Theme.big * t.u)
                    text: t.theirName + " " + t.f1
                }
            }
            Label {
                anchors.horizontalCenter: parent.horizontalCenter; height: board.head
                verticalAlignment: Text.AlignVCenter
                font.pixelSize: Math.round(Theme.body * t.u); color: Theme.grey3
                text: "to 121"
            }

            // The lanes: mine above, theirs below, in each row; the first number of a row at its left.
            Repeater {
                model: board.rows
                Item {
                    y: board.rowY(index)
                    width: board.width; height: Math.round(2 * board.s)
                    Rectangle {
                        x: table.pad; width: parent.width - 2 * table.pad; height: Math.round(board.s)
                        radius: height / 2; color: Theme.player1Fill
                    }
                    Rectangle {
                        x: table.pad; y: Math.round(board.s); width: parent.width - 2 * table.pad; height: Math.round(board.s)
                        radius: height / 2; color: Theme.player2Fill
                    }
                    Label {
                        visible: index > 0
                        x: table.pad; width: Math.round(1.5 * board.s); height: parent.height
                        horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                        font.pixelSize: Math.round(Math.min(Theme.small * t.u, 0.75 * board.s))
                        text: index * board.per + 1
                    }
                }
            }
            // The hole of 121: a ring round both lanes.
            Rectangle {
                x: board.holeX(121) - Math.round(0.15 * board.s); y: board.rowY(board.rows - 1) - Math.round(0.15 * board.s)
                width: Math.round(1.3 * board.s); height: Math.round(2.3 * board.s)
                radius: width / 2; color: "transparent"
                border.width: Theme.outline; border.color: Theme.ink
            }

            Repeater {
                model: 122
                Item {
                    readonly property bool on: index === t.f0 || index === t.b0
                    x: board.holeX(index); y: board.rowY(board.holeRow(index))
                    width: Math.round(board.s); height: width
                    Rectangle {
                        visible: !parent.on; anchors.centerIn: parent
                        width: Math.max(4, Math.round(0.22 * board.s)); height: width; radius: width / 2
                        color: Theme.grey3
                    }
                    Peg {
                        visible: parent.on; anchors.centerIn: parent; mine: true
                        width: Math.round(0.78 * board.s); height: width
                    }
                }
            }
            Repeater {
                model: 122
                Item {
                    readonly property bool on: index === t.f1 || index === t.b1
                    x: board.holeX(index); y: board.rowY(board.holeRow(index)) + Math.round(board.s)
                    width: Math.round(board.s); height: width
                    Rectangle {
                        visible: !parent.on; anchors.centerIn: parent
                        width: Math.max(4, Math.round(0.22 * board.s)); height: width; radius: width / 2
                        color: Theme.grey3
                    }
                    Peg {
                        visible: parent.on; anchors.centerIn: parent; mine: false
                        width: Math.round(0.72 * board.s); height: width
                    }
                }
            }
        }

        // Under the board: the starter, the crib, and the count or the show.
        Item {
            id: low
            y: board.height + table.pad
            width: parent.width; height: parent.height - y
            readonly property int labH: Math.round(Theme.body * t.u * 1.5)
            readonly property int cw: Math.round(Math.min((height - labH) / 1.42, width * 0.13, 230 * t.u))
            readonly property int colW: cw + table.pad

            Column {
                id: starterCol
                width: low.cw; spacing: 0
                Label {
                    width: parent.width; height: low.labH; elide: Text.ElideRight
                    font.bold: true; font.pixelSize: Math.round(Theme.body * t.u)
                    text: t.vv.starter ? "Starter" : "Pack"
                }
                Card { u: t.u; width: low.cw; height: Math.round(low.cw * 1.42); face: t.vv.starter || "" }
            }
            Column {
                id: cribCol
                x: low.colW; width: low.cw
                Row {
                    height: low.labH; spacing: Math.round(10 * t.u)
                    Peg { mine: !!t.vv.iDeal; width: Math.round(Theme.body * t.u * 0.7); height: width; anchors.verticalCenter: parent.verticalCenter }
                    Label {
                        anchors.verticalCenter: parent.verticalCenter
                        font.bold: true; font.pixelSize: Math.round(Theme.body * t.u)
                        text: "Crib " + (t.vv.cribCount || 0)
                    }
                }
                Rectangle {
                    width: low.cw; height: Math.round(low.cw * 1.42)
                    radius: Math.round(12 * t.u); antialiasing: true
                    color: t.vv.iDeal ? Theme.player1Fill : Theme.player2Fill
                    border.width: Theme.line; border.color: Theme.grey3
                    Card {
                        visible: (t.vv.cribCount || 0) > 0
                        anchors.centerIn: parent; u: t.u
                        width: Math.round(low.cw * 0.8); height: Math.round(width * 1.42); face: ""
                    }
                }
            }

            // The count: the cards since the last 31, each with the sign of who played it, and the last points.
            Item {
                id: countArea
                visible: !t.show
                x: 2 * low.colW + table.pad; width: low.width - x; height: low.height
                Label {
                    id: countLab
                    width: parent.width; height: low.labH; elide: Text.ElideRight
                    font.bold: true; font.pixelSize: Math.round(Theme.big * t.u)
                    text: t.step === "crib" ? "The count starts after the crib" : "Count " + (t.vv.count || 0)
                }
                Item {
                    id: pileBox
                    y: low.labH
                    width: Math.round(parent.width * 0.58); height: Math.round(low.cw * 1.42) + sign
                    readonly property int sign: Math.round(Theme.body * t.u)
                    readonly property int step: Math.min(low.cw + Math.round(10 * t.u), Math.floor((width - low.cw) / 7))
                    Repeater {
                        id: pileRep
                        readonly property var items: t.vv.pile || []
                        readonly property var mine: t.vv.pileMine || []
                        readonly property int n: items.length
                        onNChanged: fit()
                        Component.onCompleted: fit()
                        function fit() {
                            while (pileRows.count > n) pileRows.remove(pileRows.count - 1)
                            while (pileRows.count < n) pileRows.append({ row: pileRows.count })
                        }
                        model: ListModel { id: pileRows }
                        Item {
                            x: index * pileBox.step
                            z: index
                            width: low.cw; height: pileBox.height
                            Card {
                                u: t.u; width: low.cw; height: Math.round(low.cw * 1.42)
                                face: pileRep.items[index] || ""
                                last: index === pileRep.n - 1
                            }
                            Peg {
                                mine: !!pileRep.mine[index]
                                x: Math.round(8 * t.u); y: Math.round(low.cw * 1.42) + Math.round(6 * t.u)
                                width: pileBox.sign - Math.round(10 * t.u); height: width
                            }
                        }
                    }
                }
                Label {
                    x: pileBox.width + table.pad; y: low.labH
                    width: parent.width - x; height: pileBox.height
                    wrapMode: Text.Wrap; elide: Text.ElideRight
                    font.bold: true; font.pixelSize: Math.round(Theme.big * t.u)
                    text: {
                        const w = t.vv
                        if (!w.saidWho || !w.said) return ""
                        const who = w.saidWho === 1 ? "You" : t.theirName
                        const go = w.goBy === 1 ? "You can not play: go. " : w.goBy === 2 ? t.theirName + " can not play: go. " : ""
                        return go + who + ": " + w.said
                    }
                }
            }

            // The show: the hand of the one who does not deal, the dealer's hand, the crib; each with its count.
            Column {
                visible: t.show
                x: 2 * low.colW + table.pad; width: low.width - x
                spacing: table.pad
                readonly property int rowH: Math.floor((low.height - 2 * spacing) / 3)
                Repeater {
                    id: showRep
                    readonly property var items: t.vv.shows || []
                    model: 3
                    Rectangle {
                        id: sh
                        readonly property var d: showRep.items[index] || ({})
                        readonly property int scw: Math.round(Math.min((height - 2 * table.pad) / 1.42, width * 0.16))
                        visible: index < showRep.items.length
                        width: parent.width; height: parent.rowH
                        radius: Math.round(16 * t.u); antialiasing: true
                        color: sh.d.mine ? Theme.player1Fill : Theme.player2Fill
                        border.width: Theme.line; border.color: Theme.grey3
                        Row {
                            id: shCards
                            x: table.pad; anchors.verticalCenter: parent.verticalCenter
                            spacing: -Math.round(sh.scw * 0.45)
                            Repeater {
                                model: 4
                                Card { u: t.u; width: sh.scw; height: Math.round(sh.scw * 1.42); face: (sh.d.cards || [])[index] || "" }
                            }
                        }
                        Column {
                            anchors.left: shCards.right; anchors.leftMargin: table.pad * 2
                            anchors.right: parent.right; anchors.rightMargin: table.pad
                            anchors.verticalCenter: parent.verticalCenter
                            spacing: Math.round(6 * t.u)
                            Row {
                                spacing: Math.round(12 * t.u)
                                Peg { mine: !!sh.d.mine; width: Math.round(Theme.body * t.u * 0.8); height: width; anchors.verticalCenter: parent.verticalCenter }
                                Label {
                                    font.bold: true; font.pixelSize: Math.round(Theme.big * t.u)
                                    text: (sh.d.mine ? (sh.d.crib ? "Your crib" : "Your hand") : (sh.d.crib ? "Crib of " + t.theirIn : t.theirName))
                                        + ": " + (sh.d.total || 0)
                                }
                            }
                            Label {
                                width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 3; elide: Text.ElideRight
                                font.pixelSize: Math.round(Theme.body * t.u)
                                text: sh.d.text ? sh.d.text : "nothing"
                            }
                            Label {
                                visible: sh.d.scored === false
                                width: parent.width; wrapMode: Text.Wrap
                                font.pixelSize: Math.round(Theme.body * t.u); font.italic: true
                                text: "Not counted: the game was over."
                            }
                        }
                    }
                }
            }
        }
    }
}
