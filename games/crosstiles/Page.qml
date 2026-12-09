import QtQuick
import "../../shell"

// Crossword tiles. A 13 by 13 board, a rack of eight tiles, and a Check line. No dragging: tap a rack tile, then
// a free square; tap a tile put this turn to take it back. A blank asks for its letter. The Check line shows the
// words and points of the tiles put, or why they do not count; Lay makes the move count.
// Bonus squares carry a sign (L2, W2, P5) on a light fill; with colour off the sign alone tells them apart.
// Two people on one tablet: between turns a cover page hides the rack ("Hand the tablet to Ben"); a tap shows it.
// Two tablets: each tablet's view holds its own rack only (games/crosstiles/view.go).
// Upright the board fills the width; on its side it fills the height and the rack stands right of it.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property var lk: v && v.link ? v.link : null
    readonly property bool ready: !!v && !!v.board && v.board.length === 169 && !!v.squares && !!v.letters
    readonly property bool named: !!lk && !!lk.together
    readonly property bool same: ready && v.mode === "same"
    readonly property bool covered: ready && v.cover
    // The page may send a step now.
    readonly property bool free: ready && !v.over && card.free && !app.busy && !(app.thinking && !lk)
    readonly property bool myTurn: free && v.myTurn && !covered
    readonly property var pend: ready ? v.pend : []
    readonly property var rack: ready ? v.rack : []
    property int sel: -1          // the rack place chosen, -1: none
    property bool swapping: false // choosing tiles to swap
    property var marked: []       // the rack places chosen to swap
    property int blankSq: -1      // the square a blank waits for its letter on
    // A Lay the game refused: the helper's notice says why (only to the tablet that tried; the game keeps nothing
    // of it). The page shows it on the Check line until the next tap on a tile or a square.
    property string refusal: ""
    property bool layAsked: false // a Lay went out and no view came back yet: a notice now is its refusal

    onVChanged: {
        layAsked = false
        if (sel >= rack.length || pendOfTile(sel) >= 0) sel = -1
        if (!myTurn) { swapping = false; marked = []; refusal = "" }
    }
    Connections {
        target: page.app
        function onNoticeTextChanged() {
            if (!page.layAsked || page.app.noticeText === "") return
            page.layAsked = false
            page.refusal = page.app.noticeText
            page.app.noticeText = "" // shown on the Check line, not twice
        }
    }
    function lay() { sel = -1; refusal = ""; layAsked = true; app.act({ lay: true }) }

    // ---- Words ----
    function pairName(s) {
        const p = app.records && app.records.pair ? app.records.pair : null
        return p && p[s] ? p[s] : "Player " + (s + 1)
    }
    // inName: a name inside a sentence ("you", "the tablet"; a person's name stays as it is).
    function inName(s) {
        const n = nameOf(s)
        return n === "You" || n.startsWith("The ") ? n.charAt(0).toLowerCase() + n.slice(1) : n
    }
    function nameOf(s) {
        if (!ready) return ""
        if (same) return pairName(s)
        if (s === v.you) return "You"
        if (v.mode === "tablet") return "The tablet"
        return named ? lk.with : "The other player"
    }
    function letterOf(x) { return x > 0 ? v.letters[x - 1] : x < 0 ? v.letters[-x - 1] : "" }
    function pendAt(sq) { for (let i = 0; i < pend.length; i++) if (pend[i].sq === sq) return i; return -1 }
    function pendOfTile(t) { for (let i = 0; i < pend.length; i++) if (pend[i].tile === t) return i; return -1 }
    function wordsText(ws, ps) { return ws.map((w, i) => w.toUpperCase() + " " + ps[i]).join(", ") }
    function extras(many, cross) {
        let s = ""
        if (many > 0) s += ", " + "many tiles +" + many
        if (cross > 0) s += ", " + "more words +" + cross
        return s
    }
    function lineText(l) {
        if (!l) return ""
        const who = nameOf(l.seat)
        if (l.kind === "pass") return who + " passed."
        if (l.kind === "swap") return who + " swapped " + l.tiles + (l.tiles === 1 ? " tile." : " tiles.")
        return who + ": " + wordsText(l.words, l.points) + extras(l.many, l.cross) + " = " + l.total + "."
    }
    readonly property var lastLine: ready && v.lines.length > 0 ? v.lines[v.lines.length - 1] : null
    readonly property var lastSqs: lastLine && lastLine.sqs ? lastLine.sqs : []
    readonly property string checkText: {
        if (!ready) return ""
        if (swapping) return marked.length === 0 ? "Tap the tiles to swap, then Swap. Or Pass." : "Swap " + marked.length + (marked.length === 1 ? " tile" : " tiles") + "?"
        if (refusal !== "") return refusal
        if (v.check && v.check.why !== "") return v.check.why
        if (v.check) return "Check: " + wordsText(v.check.words, v.check.points) + extras(v.check.many, v.check.cross) + " = " + v.check.total + "."
        if (v.over) return ""
        if (covered) return ""
        if (v.myTurn) return blankSq >= 0 ? "Choose the blank's letter." : sel >= 0 ? "Now tap a free square." : v.board.every(x => x === 0) ? "Tap a tile, then a square. The first word covers the middle." : "Tap a tile, then a square."
        return ""
    }
    readonly property bool checkBad: ready && (refusal !== "" || !!v.check && v.check.why !== "")
    readonly property string statusText: {
        if (!ready || v.over) return ""
        if (covered) return "Hand the tablet to " + nameOf(v.turn) + "."
        if (v.myTurn) return same ? nameOf(v.turn) + ": your turn." : "Your turn."
        if (v.mode === "tablet") return "The tablet thinks."
        return Theme.namedLine("Their turn.", named ? lk.with : "")
    }
    readonly property string bagText: !ready ? "" : v.bag > 0 ? "Bag " + v.bag
        : v.final > 0 ? "Bag empty: " + v.final + (v.final === 1 ? " turn left" : " turns left") : "Bag empty"

    // ---- Steps ----
    function tapTile(i) {
        if (!ready) return
        refusal = ""
        if (covered) return
        if (swapping) {
            const m = marked.slice(), k = m.indexOf(i)
            if (k >= 0) m.splice(k, 1); else m.push(i)
            marked = m
            return
        }
        if (!myTurn) { if (!v.over) app.notice(statusText, false); return }
        const p = pendOfTile(i)
        if (p >= 0) { app.act({ back: pend[p].sq }); return }
        sel = sel === i ? -1 : i
    }
    function tapSquare(sq) {
        if (!ready || covered) return
        refusal = ""
        const p = pendAt(sq)
        if (p >= 0) { if (myTurn) { sel = -1; app.act({ back: sq }) }; return }
        if (v.board[sq] !== 0) return
        if (!myTurn) { if (!v.over) app.notice(statusText, false); return }
        if (sel < 0) { app.notice("Tap a tile of your rack first.", false); return }
        if (rack[sel] === -1) { blankSq = sq; blankPick.open(); return }
        const t = sel
        sel = -1
        app.act({ put: { tile: t, sq: sq } })
    }
    function putBlank(letter) {
        const t = sel, sq = blankSq
        sel = -1; blankSq = -1
        blankPick.close()
        if (t >= 0 && sq >= 0) app.act({ put: { tile: t, sq: sq, letter: letter } })
    }
    function startSwap() {
        if (!myTurn) return
        if (pend.length > 0) app.act({ clear: true })
        sel = -1; marked = []; swapping = true
    }
    function doSwap() { const m = marked.slice(); swapping = false; marked = []; app.act({ swap: m }) }
    function doPass() { swapping = false; marked = []; app.act({ pass: true }) }

    // ---- Sizes ----
    readonly property int m: Math.round(30 * u)
    readonly property int g: Math.max(2, Math.round(2 * u))
    readonly property int topY: bar.height + Math.round(12 * u)
    readonly property int infoH: Math.round(2 * Theme.body * 1.35 * u)
    readonly property int rowH: Math.round(Theme.touch * u)
    readonly property int rackT: land ? Math.round(124 * u) : Math.round(112 * u)
    // The cell: upright the width decides, on its side the height.
    readonly property int cell: land
        ? Math.floor((height - topY - m - 12 * g) / 13)
        : Math.floor(Math.min((width - 2 * m - 12 * g) / 13, (height - topY - infoH - rowH - rackT - Math.round(70 * u)) / 13))
    readonly property int boardW: 13 * cell + 12 * g
    readonly property int bx: land ? m : Math.round((width - boardW) / 2)
    readonly property int by: land ? topY : topY + infoH + Math.round(8 * u)
    // On its side the panel right of the board holds the rest.
    readonly property int px: land ? bx + boardW + Math.round(40 * u) : m
    readonly property int pw: land ? width - px - m : width - 2 * m

    Bar {
        id: bar
        app: page.app; title: "Crossword tiles"; width: parent.width
        status: card.note !== "" ? card.note : page.statusText
        Btn { u: page.u; quiet: true; text: "Code"; visible: card.hidden && card.st === "waiting"; onClicked: card.show() }
        Btn { u: page.u; quiet: true; text: "Signs"; onClicked: signs.open() }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: setup.open() }
    }

    // ---- Score, bag and the last move ----
    Column {
        id: info
        x: page.px; y: page.topY
        width: page.pw
        spacing: Math.round(4 * page.u)
        Flow {
            // On its side the panel is narrow: the bag goes to the next line instead of past the edge.
            width: parent.width
            spacing: Math.round(24 * page.u)
            Repeater {
                model: page.ready ? 2 : 0
                Rectangle {
                    readonly property int s: index === 0 ? (page.same ? 0 : page.v.you) : (page.same ? 1 : 1 - page.v.you)
                    readonly property bool onTurn: !page.v.over && page.v.turn === s
                    width: Math.round(sl.implicitWidth + 40 * page.u); height: Math.round(Theme.body * 1.5 * page.u)
                    radius: height / 2; antialiasing: true
                    color: onTurn ? Theme.selectFill : Theme.paper
                    border.width: onTurn ? Theme.outline : Theme.line; border.color: Theme.ink
                    Label { id: sl; anchors.centerIn: parent; font.pixelSize: Math.round(Theme.body * page.u); font.bold: parent.onTurn; text: page.nameOf(parent.s) + " " + page.v.scores[parent.s] }
                }
            }
            Label { height: Math.round(Theme.body * 1.5 * page.u); verticalAlignment: Text.AlignVCenter; font.pixelSize: Math.round(Theme.body * page.u); text: page.bagText }
            Label {
                visible: !page.land
                height: Math.round(Theme.body * 1.5 * page.u); verticalAlignment: Text.AlignVCenter; font.pixelSize: Math.round(Theme.small * page.u); color: Theme.grey3
                text: page.ready ? (page.v.lang === "de" ? "German" : "English") + (page.v.short ? ", short" : "") : ""
            }
        }
        Label {
            width: parent.width; elide: Text.ElideRight; maximumLineCount: page.land ? 3 : 1; wrapMode: page.land ? Text.Wrap : Text.NoWrap
            font.pixelSize: Math.round(Theme.small * page.u)
            text: page.lastLine ? "Last: " + page.lineText(page.lastLine) : page.ready ? (page.v.lang === "de" ? "German" : "English") + (page.v.short ? ", short game." : ", whole game.") + " " + page.nameOf(page.v.first) + (page.nameOf(page.v.first) === "You" ? " begin." : " begins.") : ""
        }
    }

    // ---- The board ----
    Rectangle {
        id: boardBox
        x: page.bx - page.g; y: page.by - page.g
        width: page.boardW + 2 * page.g; height: width
        color: Theme.ink
        Grid {
            x: page.g; y: page.g
            columns: 13; spacing: page.g
            Repeater {
                model: page.ready ? 169 : 0
                Rectangle {
                    id: sqr
                    readonly property int x0: page.v.board[index]
                    readonly property int pi: page.pendAt(index)
                    readonly property bool mine: pi >= 0
                    readonly property bool filled: x0 !== 0 || mine
                    readonly property int kind: page.v.squares[index]
                    readonly property bool last: page.lastSqs.indexOf(index) >= 0
                    readonly property bool blank: x0 < 0 || mine && page.rack[page.pend[pi].tile] === -1
                    readonly property string letter: mine ? page.v.letters[page.pend[pi].l] : page.letterOf(x0)
                    width: page.cell; height: page.cell
                    // Squares: W2 lilac, P5 mint, L2 paper with a grey hatch (with colour); a tile is paper.
                    color: area.pressed && page.myTurn ? Theme.pressed
                        : mine ? Theme.selectFill : last ? Theme.lastFill : filled ? Theme.paper
                        : !Theme.on ? Theme.paper : kind === 2 ? Theme.lilac : kind === 3 ? Theme.mint : Theme.paper
                    Item {
                        visible: !sqr.filled && sqr.kind === 1 && Theme.on
                        anchors.fill: parent; clip: true
                        Repeater {
                            model: 7
                            Rectangle {
                                x: (index - 2) * page.cell / 4; y: -page.cell * 0.25
                                width: Math.max(2, Math.round(page.cell * 0.025)); height: page.cell * 1.5
                                rotation: 45; antialiasing: true; color: Theme.grey2
                            }
                        }
                    }
                    // A tile: a heavy ink frame inside the square; the select colour for a tile put this turn.
                    Rectangle {
                        visible: sqr.filled
                        anchors.fill: parent; anchors.margins: Math.round(3 * page.u)
                        color: "transparent"; radius: Math.round(6 * page.u); antialiasing: true
                        border.width: sqr.mine ? Theme.outline * 2 : Theme.outline; border.color: sqr.mine ? Theme.select : Theme.ink
                    }
                    Label {
                        visible: sqr.filled
                        anchors.centerIn: parent
                        anchors.horizontalCenterOffset: Math.round(page.cell * 0.07); anchors.verticalCenterOffset: Math.round(page.cell * 0.06)
                        font.pixelSize: Math.round(page.cell * 0.5); font.bold: !sqr.blank; font.italic: sqr.blank
                        color: area.pressed && page.myTurn ? Theme.paper : Theme.ink
                        text: sqr.letter
                    }
                    // The points: paper digits in an ink tab in the upper left; a blank has none.
                    ValueTab {
                        visible: sqr.filled && !sqr.blank
                        size: page.cell; inverse: area.pressed && page.myTurn
                        text: sqr.mine ? page.v.values[page.pend[sqr.pi].l] : sqr.x0 > 0 ? page.v.values[sqr.x0 - 1] : ""
                    }
                    // The last move's tiles: a dot in the lower right besides the fill, for colour off.
                    Rectangle {
                        visible: sqr.last && !sqr.mine
                        width: Math.round(page.cell * 0.16); height: width; radius: width / 2
                        x: parent.width - width - Math.round(page.cell * 0.1); y: parent.height - height - Math.round(page.cell * 0.1)
                        color: Theme.lastMark
                    }
                    // The sign of a bonus square, and the middle's diamond.
                    Label {
                        visible: !sqr.filled && sqr.kind > 0
                        anchors.centerIn: parent
                        font.pixelSize: Math.round(page.cell * 0.32); font.bold: true
                        color: area.pressed && page.myTurn ? Theme.paper : Theme.ink
                        text: ["", "L2", "W2", "P5"][sqr.kind] || ""
                    }
                    Rectangle {
                        visible: !sqr.filled && index === 84
                        anchors.centerIn: parent; width: Math.round(page.cell * 0.34); height: width; rotation: 45
                        color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink; antialiasing: true
                    }
                    MouseArea { id: area; anchors.fill: parent; onClicked: page.tapSquare(index) }
                }
            }
        }
    }

    // ---- The Check line with Clear and Lay; in a swap: Swap, Pass, Cancel ----
    Item {
        id: checkRow
        x: page.px
        y: page.land ? info.y + info.height + Math.round(30 * page.u) : boardBox.y + boardBox.height + Math.round(14 * page.u)
        width: page.pw
        height: page.land ? checkLabel.height + Math.round(24 * page.u) + btns.height : page.rowH
        visible: page.ready && !page.v.over && !page.covered
        Label {
            id: checkLabel
            width: page.land ? parent.width : parent.width - btns.width - Math.round(20 * page.u)
            // y, not an anchor: an anchor set to undefined on turning would leave the old offset.
            y: page.land ? 0 : Math.round((parent.height - height) / 2)
            wrapMode: Text.Wrap; maximumLineCount: page.land ? 5 : 2; elide: Text.ElideRight
            font.pixelSize: Math.round(Theme.body * page.u); font.bold: !!page.v && !!page.v.check && page.v.check.why === ""
            color: page.checkBad ? Theme.bad : Theme.ink
            text: page.checkText
        }
        Row {
            id: btns
            // On its side the buttons stand under the line with a margin; upright they stand beside it.
            anchors.right: parent.right
            y: page.land ? checkLabel.height + Math.round(24 * page.u) : parent.height - height
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; text: "Clear"; visible: !page.swapping && page.pend.length > 0; enabled: page.myTurn; onClicked: { page.sel = -1; page.app.act({ clear: true }) } }
            Btn { u: page.u; text: "Lay"; strong: true; visible: !page.swapping; enabled: page.myTurn && page.pend.length > 0 && !!page.v.check && page.v.check.why === ""; onClicked: page.lay() }
            Btn { u: page.u; text: "Swap"; strong: true; visible: page.swapping; enabled: page.myTurn && page.marked.length > 0; onClicked: page.doSwap() }
            Btn { u: page.u; text: "Pass"; visible: page.swapping; enabled: page.myTurn; onClicked: page.doPass() }
            Btn { u: page.u; text: "Cancel"; visible: page.swapping; onClicked: { page.swapping = false; page.marked = [] } }
        }
    }

    // ---- The rack, Shuffle, and Swap or pass ----
    Item {
        id: rackRow
        x: page.px
        y: page.land ? checkRow.y + checkRow.height + Math.round(40 * page.u) : checkRow.y + checkRow.height + Math.round(14 * page.u)
        width: page.pw
        height: page.land ? 2 * page.rackT + Math.round(16 * page.u) + Math.round(30 * page.u) + page.rowH : page.rackT
        visible: page.ready && !page.covered
        Grid {
            id: rackGrid
            columns: page.land ? 4 : 8
            spacing: Math.round(14 * page.u)
            Repeater {
                model: page.rack.length
                Rectangle {
                    id: tl
                    readonly property int t: page.rack[index]
                    readonly property bool put: page.pendOfTile(index) >= 0
                    readonly property bool chosen: page.swapping ? page.marked.indexOf(index) >= 0 : page.sel === index
                    width: page.rackT; height: page.rackT; radius: Math.round(10 * page.u); antialiasing: true
                    color: ta.pressed ? Theme.pressed : chosen ? Theme.selectFill : Theme.paper
                    border.width: chosen ? Theme.outline * 2 : put ? Theme.line : Theme.outline
                    border.color: chosen ? Theme.select : put ? Theme.grey2 : Theme.ink
                    Label {
                        visible: !tl.put
                        anchors.centerIn: parent
                        anchors.horizontalCenterOffset: Math.round(page.rackT * 0.07); anchors.verticalCenterOffset: Math.round(page.rackT * 0.06)
                        font.pixelSize: Math.round(page.rackT * 0.5); font.bold: tl.t >= 0
                        color: ta.pressed ? Theme.paper : Theme.ink
                        text: tl.t >= 0 ? page.v.letters[tl.t] : ""
                    }
                    ValueTab {
                        visible: !tl.put && tl.t >= 0
                        size: page.rackT; inverse: ta.pressed
                        text: tl.t >= 0 ? page.v.values[tl.t] : ""
                    }
                    // A swap mark: a cross in the lower right, besides the frame.
                    Label {
                        visible: page.swapping && tl.chosen
                        anchors.right: parent.right; anchors.bottom: parent.bottom; anchors.rightMargin: Math.round(10 * page.u)
                        font.pixelSize: Math.round(page.rackT * 0.26); font.bold: true; text: "×"
                    }
                    MouseArea { id: ta; anchors.fill: parent; onClicked: page.tapTile(index) }
                }
            }
        }
        Row {
            anchors.right: parent.right
            anchors.bottom: parent.bottom
            anchors.bottomMargin: page.land ? 0 : Math.round((page.rackT - page.rowH) / 2)
            spacing: Math.round(16 * page.u)
            visible: !page.v || !page.v.over
            Btn { u: page.u; text: "Shuffle"; enabled: page.free && !page.covered; onClicked: { page.sel = -1; page.app.act({ shuffle: true }) } }
            Btn {
                u: page.u; text: "Swap or pass"; visible: !page.swapping; enabled: page.myTurn
                onClicked: page.startSwap()
            }
        }
    }

    // ---- One tablet for two: the cover page between turns ----
    Rectangle {
        id: cover
        visible: page.covered
        x: 0; y: bar.height; width: page.width; height: page.height - bar.height
        z: 20
        color: Theme.paper
        MouseArea { anchors.fill: parent; onClicked: if (page.free) page.app.act({ show: true }) }
        Column {
            anchors.centerIn: parent
            width: Math.round(Math.min(parent.width - 120 * page.u, 1200 * page.u))
            spacing: Math.round(40 * page.u)
            Label {
                width: parent.width; horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.title * page.u); font.bold: true
                text: page.ready ? "Hand the tablet to " + page.nameOf(page.v.turn) + "." : ""
            }
            Label {
                width: parent.width; horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * page.u)
                text: page.ready ? page.nameOf(0) + " " + page.v.scores[0] + ", " + page.nameOf(1) + " " + page.v.scores[1] + ". " + page.bagText + "."
                    + (page.lastLine ? " Last: " + page.lineText(page.lastLine) : "") : ""
            }
            Btn {
                anchors.horizontalCenter: parent.horizontalCenter
                u: page.u; strong: true; enabled: page.free
                text: page.ready ? "Show " + page.nameOf(page.v.turn) + "'s tiles" : ""
                onClicked: page.app.act({ show: true })
            }
        }
    }

    // ---- The blank's letter ----
    Panel {
        id: blankPick
        pg: page; title: "The blank stands for"
        onClosed: page.blankSq = -1
        Grid {
            columns: page.land ? 10 : 8
            spacing: Math.round(14 * page.u)
            Repeater {
                model: page.ready ? page.v.letters.length : 0
                Btn { u: page.u; text: page.v.letters[index]; onClicked: page.putBlank(page.v.letters[index].toLowerCase()) }
            }
        }
    }

    // ---- The signs ----
    Panel {
        id: signs
        pg: page; title: "Signs"
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "L2" + (Theme.on ? ", grey stripes" : "") + ": the letter laid on it counts twice. W2" + (Theme.on ? ", lilac" : "")
                + ": each word through a tile laid on it counts twice. P5" + (Theme.on ? ", green" : "")
                + ": each word through a tile laid on it gets 5 points more, before a W2 doubles it. The diamond is the middle: the first word covers it."
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "A tile is white with a heavy black frame; its points stand in the black tab at the upper left. "
                + "A blank shows a slanted letter and no points: it counts nothing. "
                + (Theme.on ? "A blue frame: a tile you put this turn. Yellow with a dot in the corner: the last move."
                            : "A heavier frame: a tile you put this turn. Grey with a dot in the corner: the last move.")
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: page.ready ? "Five tiles in one move give " + page.v.rules.many[5] + " more, six " + page.v.rules.many[6] + ", seven " + page.v.rules.many[7]
                + ", all eight " + page.v.rules.many[8] + ". Each word beyond the first gives " + page.v.rules.cross + " more. "
                + "The word list decides, and it has gaps." : ""
        }
    }

    // ---- The end ----
    EndCard {
        app: page.app
        together: page.named
        otherName: page.named ? page.lk.with : ""
        result: !page.ready || !page.v.over || (page.lk && page.lk.state === "ended") ? "" : page.v.result
        winWord: page.same && page.v.won >= 0 ? page.nameOf(page.v.won) + " wins" : "You win"
        lossWord: page.ready && page.v.mode === "tablet" ? "The tablet wins" : page.named ? page.lk.with + " wins" : "The other player wins"
        drawWord: "A draw"
        againWaits: !page.named && page.ready && page.v.mode === "linked" && !!page.v.again && !page.v.theyAgain
        text: {
            if (!page.ready || !page.v.over) return ""
            const a = page.same ? 0 : page.v.you, b = 1 - a
            let s = page.v.ended === "out" ? "The bag and a rack are empty. "
                  : page.v.ended === "idle" ? page.v.rules.passes + " turns in a row went by without a tile. "
                  : page.v.ended === "last" ? "The last turns are played. " : ""
            s += page.nameOf(a) + " " + page.v.scores[a] + ", " + page.inName(b) + " " + page.v.scores[b] + "."
            if (page.v.left[a] + page.v.left[b] > 0)
                s += " Tiles left cost " + page.inName(a) + " " + page.v.left[a] + ", " + page.inName(b) + " " + page.v.left[b] + "."
            if (page.v.mode === "linked" && !page.named)
                s += page.v.theyAgain && !page.v.again ? " The other player wants another game." : page.v.again && !page.v.theyAgain ? " Waiting for the other player." : ""
            return s
        }
        onAgain: {
            if (page.lk) page.app.act({ again: true })
            else page.app.newGame({ mode: page.v.mode, level: page.v.level, lang: page.v.lang, short: page.v.short, first: 1 - page.v.first })
        }
    }

    LinkCard {
        id: card
        app: page.app; lk: page.lk; game: "Crossword tiles"; waitButton: "Wait"
        roomLine: page.ready ? "The room holds the bag; each tablet sees only its own rack. " + (page.v.lang === "de" ? "German" : "English")
            + (page.v.short ? ", short game." : ", whole game.") + " The room closes after 20 minutes without players."
            : "The room holds the bag; each tablet sees only its own rack. The room closes after 20 minutes without players."
        onNewGame: setup.open()
    }

    // ---- New game: who plays, the level, the language and the length ----
    WhoSheet {
        id: setup
        app: page.app; game: "crosstiles"; lk: page.lk
        current: !page.ready ? "" : page.v.mode === "same" ? "two" : page.v.mode === "tablet" ? "tablet" : ""
        linkOpts: ({ mode: "linked", level: 1, lang: lang.value, short: len.value === "short" })
        onStart: (way) => page.app.newGame(way === "two" ? { mode: "same", level: 1, lang: lang.value, short: len.value === "short" }
            : { mode: "tablet", level: lv.value, lang: lang.value, short: len.value === "short" })
        Choice {
            id: lv; visible: setup.way === "tablet"; width: parent.width; u: page.u; title: "Level"
            value: page.ready && page.v.mode === "tablet" ? page.v.level : 2
            options: [[1, "1"], [2, "2"], [3, "3"]]
        }
        Label {
            visible: setup.way === "tablet"
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "Level 1 knows everyday words only and seldom plays its best. Level 2 knows everyday words and their forms and picks among its best moves. Level 3 knows every word of the list, looks at nearly every move and weighs the tiles it keeps."
        }
        Choice { id: lang; width: parent.width; u: page.u; title: "Language"; value: page.ready ? page.v.lang : "de"; options: [["de", "German"], ["en", "English"]] }
        Choice {
            id: len; width: parent.width; u: page.u; title: "Length"
            value: page.ready && page.v.short ? "short" : "long"
            options: [["long", "Whole game"], ["short", "Short game"]]
        }
    }

    // A panel over the page with one Close button; it holds the keys while open.
    // The points of a tile: paper digits in a small ink tab in the upper left (pressed: the other way round).
    component ValueTab: Rectangle {
        property int size
        property bool inverse: false
        property alias text: vl.text
        objectName: "value"
        x: Math.round(size * 0.08); y: x
        width: Math.max(Math.round(size * 0.3), vl.implicitWidth + Math.round(size * 0.08)); height: Math.round(size * 0.27)
        radius: Math.round(size * 0.04); color: inverse ? Theme.paper : Theme.ink
        Label {
            id: vl
            anchors.centerIn: parent
            font.pixelSize: Math.round(parent.size * 0.2); font.bold: true
            color: parent.inverse ? Theme.ink : Theme.paper
        }
    }

    component Panel: Item {
        id: pn
        property var pg
        property string title: ""
        default property alias body: pcol.data
        signal closed
        visible: false
        anchors.fill: parent
        z: 40
        function open() { visible = true }
        function close() { visible = false; closed() }
        KeyHold { holder: pn; on: pn.visible }
        MouseArea { anchors.fill: parent; onClicked: pn.close() }
        Rectangle {
            anchors.centerIn: parent
            width: Math.round(Math.min(parent.width - 80 * pn.pg.u, 1300 * pn.pg.u))
            height: Math.round(pc.implicitHeight + 100 * pn.pg.u)
            color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
            radius: Math.round(16 * pn.pg.u); antialiasing: true
            MouseArea { anchors.fill: parent }
            Column {
                id: pc
                x: Math.round(50 * pn.pg.u); y: Math.round(50 * pn.pg.u)
                width: parent.width - 2 * x
                spacing: Math.round(30 * pn.pg.u)
                Label { visible: pn.title !== ""; text: pn.title; font.bold: true; font.pixelSize: Math.round(Theme.title * pn.pg.u) }
                Column { id: pcol; width: parent.width; spacing: Math.round(24 * pn.pg.u) }
                Btn { anchors.right: parent.right; u: pn.pg.u; text: "Close"; strong: true; onClicked: pn.close() }
            }
        }
    }
}
