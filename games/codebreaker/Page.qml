import QtQuick
import "../../shell"

// Code breaker. One player hides four pegs out of six kinds, the other finds them; each try gets two counts.
// A peg is a Piece: with colour it has a colour of its own, and always a sign of its own (dot, square,
// diamond, plus, ring, cross), so the pegs read with colour off. In the views a peg is a letter "A" to "F".
// Linked (v.link), each tablet shows only its own view: the breaker's view holds no code before the end.
// Counts: "In place" is drawn filled (green with colour, black without), "Elsewhere" as a framed box.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property var lk: v && v.link ? v.link : null
    readonly property string phase: v && v.phase ? v.phase : ""
    readonly property bool entering: phase === "make" || phase === "break"
    // At a table of two tablets the other person has a name (lk.with); else "They", or the tablet.
    readonly property bool together: !!lk && !!lk.together
    readonly property string they: v && v.mode === "tablet" ? "The tablet" : together ? lk.with : "They"
    readonly property string theyIn: they === "They" ? "they" : they === "The tablet" ? "the tablet" : they
    readonly property string otherOne: together ? lk.with : "The other player"
    readonly property string looks: they === "They" ? " look" : " looks"
    property var picks: [-1, -1, -1, -1] // the pegs being chosen: they stay on this tablet until Try or Done
    onPhaseChanged: picks = [-1, -1, -1, -1]
    onVChanged: if (v && v.rows && v.rows.length !== shownRows) { shownRows = v.rows.length; picks = [-1, -1, -1, -1] }
    property int shownRows: 0

    readonly property bool full: picks.indexOf(-1) < 0
    function pegsOf(s) { const out = []; for (let i = 0; i < s.length; i++) out.push(s.charCodeAt(i) - 65); return out }
    function codeOf(p) { return p.map(function (x) { return String.fromCharCode(65 + x) }).join("") }
    function busyNote() {
        if (!v || app.busy) return true
        if (!card.free) { app.notice("Wait: the game room is busy.", false); return true }
        return false
    }
    function pick(c) {
        if (busyNote()) return
        if (!entering) {
            app.notice(phase === "wait" ? page.otherOne + " hides a code." : phase === "watch" ? page.they + page.looks + " for your code now." : "The round has ended.", false)
            return
        }
        const i = picks.indexOf(-1)
        if (i < 0) { app.notice("Four pegs are set. Tap one to take it back.", false); return }
        const p = picks.slice(); p[i] = c; picks = p
    }
    function unpick(i) {
        if (!entering || picks[i] < 0) return
        const p = picks.slice(); p[i] = -1; picks = p
    }
    function send() {
        if (busyNote()) return
        if (!full) { app.notice("Set all four pegs first.", false); return }
        app.act(phase === "make" ? { set: codeOf(picks) } : { try: codeOf(picks) })
    }

    // The rows of tries use the page's height: upright between the code and the peg chooser at the bottom, on its
    // side the whole height beside the chooser, which then stands at the right.
    readonly property bool land: app.landscape
    readonly property int tries: v && v.tries ? v.tries : 10
    readonly property int gap: Math.round(16 * u)
    readonly property int numW: Math.round(80 * u)
    readonly property int areaW: land ? width - entry.width - Math.round(60 * u) : width
    readonly property int rowsTop: area.y + (matchRow.visible ? matchRow.height + area.spacing : 0) + codeRow.height + area.spacing
        + heads.height + rowsCol.spacing
    readonly property int rowsBottom: land ? height - Math.round(30 * u) : entry.y - Math.round(40 * u)
    readonly property int rowSp: Math.round(8 * u)
    readonly property int rowH: Math.max(Math.round(70 * u), Math.floor(Math.min(180 * u,
        (rowsBottom - rowsTop - (tries - 1) * rowSp) / tries,
        (areaW - numW - 6 * gap - Math.round(40 * u)) / (4 * 0.84 + 2 * 1.6))))
    readonly property int peg: Math.round(rowH * 0.84)
    readonly property int countW: Math.round(rowH * 1.6)

    Bar {
        id: bar
        app: page.app; title: "Code breaker"; width: parent.width
        status: card.note !== "" ? card.note : page.v ? Theme.namedLine(page.v.status, page.together ? page.lk.with : "") : ""
        Btn { u: page.u; quiet: true; text: "Code"; visible: card.hidden && card.st === "waiting"; onClicked: card.show() }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    Column {
        id: area
        width: page.areaW
        spacing: Math.round(26 * page.u)
        y: bar.height + Math.round(26 * page.u)

        // The match on two tablets: round and points. My points have a green frame with colour.
        Row {
            id: matchRow
            visible: !!page.v && page.v.mode === "linked"
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: Math.round(30 * page.u)
            Label {
                anchors.verticalCenter: parent.verticalCenter
                font.pixelSize: Math.round(Theme.big * page.u)
                text: page.v ? "Round " + page.v.round + " of " + page.v.rounds : ""
            }
            Repeater {
                id: rep1; readonly property var items: page.v ? [["You", page.v.me, Theme.good], [page.they, page.v.they, Theme.player2]] : []
                model: items.length
                Rectangle {
                    readonly property var modelData: rep1.items[index]
                    width: Math.round(score.implicitWidth + 50 * page.u); height: Math.round(84 * page.u)
                    radius: height / 2; antialiasing: true
                    color: Theme.paper; border.width: Theme.outline; border.color: Theme.on ? modelData[2] : Theme.ink
                    Label { id: score; anchors.centerIn: parent; font.pixelSize: Math.round(Theme.body * page.u); font.bold: true; text: modelData[0] + " " + modelData[1] }
                }
            }
        }

        // The code: pegs for its maker and for both once the round ended; covered places for the breaker.
        Row {
            id: codeRow
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: page.gap
            Label {
                width: Math.round(260 * page.u); anchors.verticalCenter: parent.verticalCenter
                font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
                text: page.phase === "make" ? "Your code" : page.v && page.v.myCode ? "Your code" : "The code"
            }
            Repeater {
                model: 4
                Item {
                    width: Math.round(108 * page.u); height: width
                    readonly property string c: page.phase === "make" ? "" : page.v && page.v.code ? page.v.code[index] : ""
                    Piece { visible: parent.c !== ""; anchors.centerIn: parent; size: parent.width; seat: parent.c !== "" ? parent.c.charCodeAt(0) - 65 : 0 }
                    Rectangle {
                        visible: parent.c === ""
                        anchors.fill: parent; radius: Math.round(10 * page.u); antialiasing: true
                        color: Theme.on ? Theme.grey1 : Theme.paper; border.width: Theme.outline; border.color: Theme.ink
                        Label { anchors.centerIn: parent; font.pixelSize: Math.round(Theme.big * page.u); font.bold: true; text: page.phase === "make" ? "" : "?" }
                    }
                }
            }
        }

        // The tries: one row each, with the two counts. Rows not used yet are faint.
        Column {
            id: rowsCol
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: page.rowSp
            // The column heads.
            Row {
                id: heads
                spacing: page.gap
                Item { width: page.numW + 4 * page.peg + 4 * page.gap; height: 1 }
                Repeater {
                    model: ["In place", "Elsewhere"]
                    Label {
                        width: page.countW; horizontalAlignment: Text.AlignHCenter
                        font.pixelSize: Math.round(Theme.small * page.u); font.bold: true; text: modelData
                    }
                }
            }
            Repeater {
                model: page.v ? page.v.tries : 10
                Row {
                    readonly property var t: page.v && index < page.v.rows.length ? page.v.rows[index] : null
                    spacing: page.gap
                    height: page.rowH
                    Label {
                        width: page.numW; anchors.verticalCenter: parent.verticalCenter; horizontalAlignment: Text.AlignRight
                        font.pixelSize: Math.round(Math.max(Theme.body * page.u, page.rowH * 0.36)); color: parent.t ? Theme.ink : Theme.grey2
                        text: index + 1
                    }
                    Repeater {
                        model: 4
                        Item {
                            width: page.peg; height: page.rowH
                            readonly property var t: parent.t
                            Piece { visible: !!parent.t; anchors.centerIn: parent; size: page.peg; seat: parent.t ? parent.t.guess.charCodeAt(index) - 65 : 0 }
                            Rectangle {
                                visible: !parent.t
                                anchors.centerIn: parent; width: Math.round(page.peg * 0.46); height: width; radius: width / 2; antialiasing: true
                                color: Theme.on ? Theme.grey1 : Theme.paper; border.width: Theme.line; border.color: Theme.grey2
                            }
                        }
                    }
                    Repeater {
                        model: 2
                        Rectangle {
                            readonly property int n: !parent.t ? 0 : index === 0 ? parent.t.exact : parent.t.near
                            readonly property bool used: !!parent.t
                            anchors.verticalCenter: parent.verticalCenter
                            width: page.countW; height: Math.round(page.rowH * 0.8); radius: Math.round(10 * page.u); antialiasing: true
                            color: index === 0 && n > 0 ? (Theme.on ? Theme.goodFill : Theme.ink) : Theme.paper
                            border.width: n > 0 ? Theme.outline : Theme.line
                            border.color: !used ? Theme.grey1 : index === 0 && Theme.on && n > 0 ? Theme.good : Theme.ink
                            Label {
                                anchors.centerIn: parent; font.pixelSize: Math.round(Math.max(Theme.big * page.u, page.rowH * 0.5)); font.bold: parent.n > 0
                                color: index === 0 && parent.n > 0 && !Theme.on ? Theme.paper : parent.n > 0 ? Theme.ink : Theme.grey2
                                text: parent.used ? parent.n : ""
                            }
                        }
                    }
                }
            }
        }

    }

    // A round ended: the next one starts on a tap of either player. It stands where the peg chooser stands.
    Btn {
        visible: page.phase === "shown"
        x: Math.round(entry.x + (entry.width - width) / 2); y: Math.round(entry.y + (entry.height - height) / 2)
        u: page.u; strong: true; text: "Next round"
        onClicked: if (card.free) page.app.act({ next: true })
    }

    // Choosing pegs: four places, the six pegs, and Try or Done.
    Column {
        id: entry
        visible: page.entering
        spacing: Math.round(28 * page.u)
        x: page.land ? page.width - width - Math.round(40 * page.u) : Math.round((page.width - width) / 2)
        y: page.land ? Math.round(bar.height + (page.height - bar.height - height) / 2) : page.height - height - Math.round(50 * page.u)
        Row {
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: Math.round(22 * page.u)
            Repeater {
                model: 4
                Rectangle {
                    readonly property int p: page.picks[index]
                    width: Math.round(124 * page.u); height: width; radius: Math.round(12 * page.u); antialiasing: true
                    color: slotTouch.pressed && p >= 0 ? Theme.pressed : Theme.paper
                    border.width: p < 0 && index === page.picks.indexOf(-1) ? Theme.outline * 2 : Theme.outline
                    border.color: Theme.ink
                    Piece { visible: parent.p >= 0; anchors.centerIn: parent; size: Math.round(parent.width * 0.86); seat: Math.max(0, parent.p); pressed: slotTouch.pressed }
                    MouseArea { id: slotTouch; anchors.fill: parent; onClicked: page.unpick(index) }
                }
            }
            Btn {
                anchors.verticalCenter: parent.verticalCenter
                u: page.u; strong: true; enabled: page.full
                text: page.phase === "make" ? "Done" : "Try"
                onClicked: page.send()
            }
        }
        // The six pegs: one row upright, two rows of three on its side.
        Grid {
            anchors.horizontalCenter: parent.horizontalCenter
            columns: page.land ? 3 : 6
            spacing: Math.round(24 * page.u)
            Repeater {
                model: 6
                Column {
                    spacing: Math.round(6 * page.u)
                    Piece {
                        id: pal
                        size: Math.round(150 * page.u); seat: index; pressed: palTouch.pressed
                        MouseArea { id: palTouch; anchors.fill: parent; anchors.margins: -Math.round(10 * page.u); onClicked: page.pick(index) }
                    }
                    Label {
                        anchors.horizontalCenter: parent.horizontalCenter
                        font.pixelSize: Math.round(Theme.small * page.u); text: Theme.seatName(index)
                    }
                }
            }
        }
    }

    EndCard {
        app: page.app
        result: !page.v || page.phase !== "over" || (page.lk && page.lk.state === "ended") ? "" : page.v.result
        together: page.together
        winWord: "You win"; lossWord: page.v && page.v.mode === "tablet" ? "The tablet wins" : page.together ? page.they + " wins" : "They win"
        againWaits: !page.together && !!page.v && !!page.v.again && !page.v.theyAgain
        text: !page.v ? "" : (page.v.mode === "linked" ? "Points: you " + page.v.me + ", " + page.theyIn + " " + page.v.they + ". " : page.v.status + " ")
            + (page.together ? "" : page.v.theyAgain && !page.v.again ? "The other player wants another match."
                : page.v.again && !page.v.theyAgain ? "Waiting for the other player." : "")
        onAgain: {
            // "Try level N?" (shell/EndCard.qml): a new match at that level; app.newGame puts the level in.
            // A list tap that chose a way (newSheet.afterEnd): the New match sheet opens on it now.
            if (page.app.nextLevel > 0) page.app.newGame({ mode: "tablet", role: page.v.role })
            else if (newSheet.afterEnd !== "") newSheet.openAfterEnd()
            else page.app.act({ again: true })
        }
    }

    LinkCard { id: card; app: page.app; lk: page.lk; game: "Code breaker"; readyText: "Look at the board"; onNewGame: newSheet.afterEnd !== "" ? newSheet.openAfterEnd() : newSheet.open() }


    // New: "Who plays?" and the game's own rows (shell/WhoSheet.qml); two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "codebreaker"; lk: page.lk; title: "New match"
        endFirst: true; over: page.phase === "over" // a finished match shows its end card before this sheet
        current: page.v && page.v.mode === "tablet" ? "tablet" : ""
        linkOpts: ({ mode: "linked", rounds: rounds.value })
        onStart: (way) => page.app.newGame({ mode: "tablet", role: role.value, level: lv.value })
        Choice { id: role; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Who hides the code"; value: page.v && page.v.mode === "tablet" ? page.v.role : "break"; options: [["break", "The tablet hides, I break"], ["make", "I hide, the tablet breaks"]] }
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level"; value: page.v && page.v.mode === "tablet" ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"]] }
        Choice { id: rounds; visible: newSheet.way === "tablets"; width: parent.width; u: page.u; title: "Rounds"; value: page.v && page.v.mode === "linked" ? page.v.rounds : 4; options: [[2, "2"], [4, "4"], [6, "6"]] }
    }
}
