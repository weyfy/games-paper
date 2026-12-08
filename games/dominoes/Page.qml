import QtQuick
import "../../shell"

// Dominoes, the draw game for two: against the tablet, or linked through the game room with a second tablet
// (v.link, link/remote.go). The helper holds every rule and each tablet gets only its own hand; this page draws.
// The line grows from the opening tile both ways and bends at the board's edge: right of the opening tile it
// runs on and turns down, left of it on and turns up. A laid tile never moves sideways; the rows shift only
// when a new row starts. Tiles that fit have a heavy frame (blue with colour); the newest tile of the line a
// heavy frame and a yellow fill with colour. A tile that fits both ends asks for the end: tap a free end of
// the line, or one of the end buttons.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property var lk: v && v.link ? v.link : null
    readonly property string phase: v && v.phase ? v.phase : ""
    readonly property bool linkedUp: !lk || lk.state === "play" || lk.state === "away"
    // A linked game always holds one request open, so the helper's "thinking" counts only against the tablet.
    readonly property bool canAct: phase === "play" && !!v.myTurn && !(app.thinking && !lk) && linkedUp && !(lk && lk.pending)
    readonly property bool named: !!lk && !!lk.together // a table of two tablets: the other person by name
    function say(s) { return Theme.namedLine(s, named ? lk.with : "") }
    readonly property string they: v && v.mode === "tablet" ? "The tablet" : named ? lk.with : "They"
    readonly property string them: named ? they : they.toLowerCase() // inside a line
    readonly property int gap: Math.round(30 * u)

    // A tile that fits both ends, waiting for the end.
    property int chosen: -1
    onVChanged: chosen = -1
    readonly property var chosenTile: {
        if (chosen < 0 || !v || !v.hand) return null
        for (const h of v.hand) if (h.id === chosen) return h
        return null
    }

    function tap(h) {
        if (phase !== "play") return
        if (!canAct) { app.notice(v.myTurn ? "One moment." : "Wait for your turn."); return }
        if (v.line.length === 0) {
            if (h.t === v.opener) app.act({ play: { t: h.id, end: 0 } })
            else app.notice("The round opens with " + v.opener + ".")
            return
        }
        if (h.l && h.r && v.left !== v.right) { chosen = chosen === h.id ? -1 : h.id; return }
        if (h.r) app.act({ play: { t: h.id, end: 1 } })
        else if (h.l) app.act({ play: { t: h.id, end: 0 } })
        else app.notice("That tile does not fit. A number must match an open end: " + v.left + " or " + v.right + ".")
    }
    function layAt(end) {
        if (!chosenTile || !canAct) return
        const id = chosenTile.id
        chosen = -1
        app.act({ play: { t: id, end: end } })
    }

    Bar {
        id: bar
        app: page.app; title: "Dominoes"; width: parent.width
        status: roomCard.busyText !== "" ? roomCard.busyText
            : page.chosenTile ? "Tap the end where " + page.chosenTile.t + " goes."
            : page.v && page.v.status ? page.say(page.v.status) : ""
        Btn { u: page.u; quiet: true; text: "Code"; visible: !!page.lk && roomCard.hidden && page.lk.state === "waiting"; onClicked: roomCard.show() }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    // The counts and the score.
    Label {
        id: info
        visible: page.phase !== ""
        x: page.gap; y: bar.height + Math.round(page.gap / 2)
        width: page.width - 2 * page.gap; wrapMode: Text.Wrap
        font.pixelSize: Math.round(Theme.body * page.u)
        text: !page.v || !page.v.phase ? "" : (page.v.mode === "tablet" ? "Tablet's" : "Their") + " tiles: " + page.v.theirTiles
            + "    Pile: " + page.v.pile + "    Score: you " + page.v.myScore + ", " + page.them + " " + page.v.theirScore
            + " (to " + page.v.target + ")"
    }

    // One tile. Horizontal: a left and a right number; upright: a top and a bottom number.
    component Bone: Rectangle {
        id: bone
        property int a: 0
        property int b: 0
        property int s: 60
        property bool upright: false
        property bool heavy: false
        property color frame: Theme.ink
        property color fill: Theme.paper
        property bool faint: false // a place, not a tile: grey pips
        width: upright ? s : 2 * s
        height: upright ? 2 * s : s
        radius: Math.round(s * 0.16); antialiasing: true
        color: fill
        border.width: heavy ? Math.max(5, Math.round(s * 0.09)) : Theme.outline
        border.color: frame
        Rectangle {
            readonly property int m: Math.round(bone.s * 0.16)
            readonly property int t: Math.max(Theme.line, Math.round(bone.s * 0.025))
            x: bone.upright ? m : bone.s - Math.floor(t / 2)
            y: bone.upright ? bone.s - Math.floor(t / 2) : m
            width: bone.upright ? bone.s - 2 * m : t
            height: bone.upright ? t : bone.s - 2 * m
            color: bone.faint ? Theme.grey2 : Theme.ink
        }
        Pips { n: bone.a; s: bone.s; tone: bone.faint ? Theme.grey2 : Theme.ink }
        Pips { n: bone.b; s: bone.s; tone: bone.faint ? Theme.grey2 : Theme.ink; x: bone.upright ? 0 : bone.s; y: bone.upright ? bone.s : 0 }
    }
    // The pips of one half, on a three by three grid.
    component Pips: Item {
        id: pp
        property int n: 0
        property int s: 60
        property color tone: Theme.ink
        width: s; height: s
        readonly property var spots: [[], [4], [0, 8], [0, 4, 8], [0, 2, 6, 8], [0, 2, 4, 6, 8], [0, 2, 3, 5, 6, 8]][n] || []
        Repeater {
            model: pp.spots
            Rectangle {
                width: Math.max(6, Math.round(pp.s * 0.17)); height: width; radius: width / 2; antialiasing: true
                color: pp.tone
                x: Math.round(pp.s * (0.26 + 0.24 * (modelData % 3)) - width / 2)
                y: Math.round(pp.s * (0.26 + 0.24 * Math.floor(modelData / 3)) - width / 2)
            }
        }
    }

    // ---- The line ----
    readonly property var line: v && v.line ? v.line : []
    readonly property int anchor: v && v.anchor !== undefined ? v.anchor : -1
    readonly property bool ghosts: phase === "play" && line.length > 0 && !!v.myTurn
    // The room each side of the opening tile needs: its tiles and the free end. It counts the end on both turns,
    // so the layout does not change between my turn and theirs.
    readonly property int leftN: anchor < 0 ? 0 : anchor + 1
    readonly property int rightN: anchor < 0 ? 0 : line.length - anchor
    // The columns: the count that gives the largest tiles for this line on this board. A short line has few,
    // large tiles; a long one more columns and smaller tiles, so the whole line always fits without a scroll.
    function fitFor(c) {
        const a = Math.floor((c - 1) / 2), b = c - 1 - a
        const u1 = leftN > a ? 1 + Math.floor((leftN - a - 1) / c) : 0
        const d1 = rightN > b ? 1 + Math.floor((rightN - b - 1) / c) : 0
        const r = u1 + 1 + d1
        const s = Math.floor(Math.min(board.maxS, board.width / (2 * c + 0.22 * (c - 1)), board.height / (r + 0.34 * (r - 1))))
        return { c: c, s: s, up: u1, down: d1, rows: r }
    }
    readonly property var fit: {
        let best = null
        for (let c = 3; c <= (land ? 12 : 10); c++) {
            const f = fitFor(c)
            if (!best || f.s > best.s) best = f
        }
        return best
    }
    readonly property int cols: fit.c
    readonly property int c0: Math.floor((cols - 1) / 2)
    readonly property int cap0: cols - 1 - c0
    readonly property int up: fit.up
    readonly property int down: fit.down
    readonly property int rows: fit.rows

    // The place of chain tile j (j >= 1) on side +1 (right of the opening tile) or -1 (left of it); j = 0 is the
    // opening tile. flow is the screen direction of the line's order in that row: +1 drawn a|b, -1 drawn b|a.
    function slotOf(side, j) {
        let row = 0, col = c0
        if (side > 0 && j > 0) {
            if (j <= cap0) col = c0 + j
            else { const q = j - cap0 - 1, pos = q % cols; row = 1 + Math.floor(q / cols); col = row % 2 === 1 ? cols - 1 - pos : pos }
        } else if (side < 0 && j > 0) {
            if (j <= c0) col = c0 - j
            else { const q = j - c0 - 1, pos = q % cols, m = 1 + Math.floor(q / cols); row = -m; col = m % 2 === 1 ? pos : cols - 1 - pos }
        }
        return { row: row, col: col, flow: Math.abs(row) % 2 === 0 ? 1 : -1 }
    }
    // Every place to draw: the line's tiles, then the free ends as ghosts. prev is the place of the tile it joins.
    readonly property var places: {
        const out = []
        if (anchor < 0) return out
        const side = (i) => i > anchor ? [1, i - anchor] : i < anchor ? [-1, anchor - i] : [0, 0]
        for (let i = 0; i < line.length; i++) {
            const sj = side(i), p = slotOf(sj[0], sj[1])
            const n = line[i].split("|")
            p.a = Number(n[0]); p.b = Number(n[1]); p.i = i; p.ghost = 0
            p.prev = sj[1] > 0 ? slotOf(sj[0], sj[1] - 1) : null
            out.push(p)
        }
        if (ghosts) {
            const gl = slotOf(-1, anchor + 1), gr = slotOf(1, line.length - anchor)
            gl.a = 0; gl.b = 0; gr.a = 0; gr.b = 0
            gl.i = -1; gl.ghost = -1; gl.num = v.left; gl.prev = slotOf(-1, anchor)
            gr.i = -1; gr.ghost = 1; gr.num = v.right; gr.prev = slotOf(1, line.length - 1 - anchor)
            out.push(gl); out.push(gr)
        }
        return out
    }

    Item {
        id: board
        visible: page.phase !== ""
        x: page.gap; y: info.y + info.height + page.gap
        width: page.width - 2 * page.gap
        height: Math.max(0, lower.y - y - page.gap)
        readonly property int maxS: Math.round(250 * page.u)
        readonly property int hgap: Math.max(6, Math.round(s * 0.22))
        readonly property int vgap: Math.max(10, Math.round(s * 0.34))
        // The half size of one tile (page.fit): the line fits the board in both directions.
        readonly property int s: Math.max(20, page.fit.s)
        readonly property int ox: Math.round((width - (page.cols * 2 * s + (page.cols - 1) * hgap)) / 2)
        readonly property int oy: Math.round((height - (page.rows * s + (page.rows - 1) * vgap)) / 2)
        function px(col) { return ox + col * (2 * s + hgap) }
        function py(row) { return oy + (row + page.up) * (s + vgap) }

        // An empty line: the words, and the opening tile drawn faint where the line starts (or an empty place when the
        // other side opens).
        Column {
            visible: page.line.length === 0 && page.phase === "play"
            anchors.centerIn: parent
            width: parent.width
            spacing: Math.round(40 * page.u)
            Label {
                width: parent.width; wrapMode: Text.Wrap; horizontalAlignment: Text.AlignHCenter
                font.pixelSize: Math.round(Theme.big * page.u)
                text: !page.v ? "" : page.v.opener !== "" ? "The line is empty. You open with " + page.v.opener + ": tap it below."
                    : "The line is empty. " + page.they + " open" + (page.v.mode === "tablet" || page.named ? "s" : "") + " the round."
            }
            Bone {
                readonly property string t: page.v && page.v.opener ? page.v.opener : ""
                visible: t !== ""
                anchors.horizontalCenter: parent.horizontalCenter
                s: board.s
                a: t !== "" ? Number(t.charAt(0)) : 0; b: t !== "" ? Number(t.charAt(2)) : 0
                frame: Theme.grey2; faint: true
            }
            // The other side opens: an empty place, drawn like the line's open ends, where its tile will lie.
            Rectangle {
                visible: !!page.v && page.v.opener === ""
                anchors.horizontalCenter: parent.horizontalCenter
                width: 2 * board.s; height: board.s
                radius: Math.round(board.s * 0.16); antialiasing: true
                color: Theme.paper; border.width: Theme.line; border.color: Theme.grey2
                Label {
                    anchors.centerIn: parent
                    font.pixelSize: Math.round(Math.min(Theme.body * page.u, board.s * 0.42))
                    color: Theme.grey3
                    text: "first tile"
                }
            }
        }

        // Where the line turns to the next row: a bar between the two touching halves.
        Repeater {
            id: rep1; readonly property var items: page.places
            model: items.length
            Rectangle {
                readonly property var modelData: rep1.items[index]
                readonly property var p: modelData
                visible: !!p.prev && p.prev.row !== p.row
                readonly property int upper: Math.min(p.row, p.prev ? p.prev.row : p.row)
                width: Math.max(4, Math.round(board.s * 0.12))
                x: board.px(p.col) + (p.col === page.cols - 1 ? board.s + Math.round(board.s / 2) : Math.round(board.s / 2)) - Math.round(width / 2)
                y: board.py(upper) + board.s
                height: board.vgap
                color: p.ghost !== 0 ? Theme.grey2 : Theme.ink
            }
        }
        // The tiles of the line.
        Repeater {
            id: rep2; readonly property var items: page.places
            model: items.length
            Bone {
                readonly property var modelData: rep2.items[index]
                readonly property var p: modelData
                readonly property bool newest: !!page.v && p.i === page.v.last
                visible: p.ghost === 0
                s: board.s
                x: board.px(p.col); y: board.py(p.row)
                a: p.flow > 0 ? p.a : p.b
                b: p.flow > 0 ? p.b : p.a
                heavy: newest
                fill: newest && page.app.calm ? Theme.lastFill : newest ? Theme.grey1 : Theme.paper
            }
        }
        // The free ends while it is my turn: the number to match; a chosen tile that fits both makes them targets.
        Repeater {
            id: rep3; readonly property var items: page.places
            model: items.length
            Rectangle {
                readonly property var modelData: rep3.items[index]
                readonly property var p: modelData
                readonly property bool target: !!page.chosenTile && ((p.ghost < 0 && page.chosenTile.l) || (p.ghost > 0 && page.chosenTile.r))
                visible: p.ghost !== 0
                x: board.px(p.col); y: board.py(p.row)
                width: 2 * board.s; height: board.s
                radius: Math.round(board.s * 0.16); antialiasing: true
                color: endArea.pressed ? Theme.grey1 : target && page.app.calm ? Theme.selectFill : Theme.paper
                border.width: target || endArea.pressed ? Math.max(5, Math.round(board.s * 0.09)) : Theme.line
                border.color: endArea.pressed ? Theme.pressed : target ? (page.app.calm ? Theme.select : Theme.ink) : Theme.grey2
                Label {
                    anchors.centerIn: parent
                    font.pixelSize: Math.round(Math.min(Theme.body * page.u, board.s * 0.42))
                    color: parent.target ? Theme.ink : Theme.grey3
                    text: "end " + parent.p.num
                }
                MouseArea {
                    id: endArea
                    anchors.fill: parent
                    onClicked: {
                        if (page.chosenTile) page.layAt(parent.p.ghost < 0 ? 0 : 1)
                        else page.app.notice("Tap a tile of yours first.")
                    }
                }
            }
        }
    }

    // ---- The bottom: the turn's buttons or the end of the round, then my hand ----
    readonly property var hand: v && v.hand ? v.hand : []
    readonly property int handSp: Math.round(18 * u)
    // The hand: upright tiles in one or two rows, as large as the width and a share of the height allow.
    readonly property int handH: Math.round((land ? 0.34 : 0.3) * (height - bar.height))
    function handFit(r) {
        const per = Math.max(1, Math.ceil(hand.length / r))
        return Math.floor(Math.min(240 * u, (width - 2 * gap + handSp) / per - handSp, (handH - (r - 1) * handSp) / (2 * r)))
    }
    readonly property int hs: Math.max(Math.round(50 * u), Math.max(handFit(1), handFit(2)))

    Column {
        id: lower
        visible: page.phase !== ""
        x: page.gap; width: page.width - 2 * page.gap
        y: page.height - height - page.gap
        spacing: Math.round(22 * page.u)

        // The end of a round: their hand, the pips, Next round.
        Column {
            visible: page.phase === "round" || page.phase === "over"
            width: parent.width
            spacing: Math.round(16 * page.u)
            Label {
                width: parent.width; wrapMode: Text.Wrap; font.bold: true
                font.pixelSize: Math.round(Theme.big * page.u)
                text: page.v && page.v.status ? page.say(page.v.status) : ""
            }
            Flow {
                width: parent.width
                spacing: Math.round(12 * page.u)
                Label {
                    height: Math.round(56 * page.u); verticalAlignment: Text.AlignVCenter
                    font.pixelSize: Math.round(Theme.body * page.u)
                    text: (page.v && page.v.mode === "tablet" ? "Tablet's" : "Their") + " tiles:" + (page.v && page.v.theirHand && page.v.theirHand.length === 0 ? " none" : "")
                }
                Repeater {
                    id: rep4; readonly property var items: page.v && page.v.theirHand ? page.v.theirHand : []
                    model: items.length
                    Bone { readonly property var modelData: rep4.items[index]; s: Math.round(56 * page.u); a: Number(modelData.charAt(0)); b: Number(modelData.charAt(2)) }
                }
            }
            Label {
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * page.u)
                text: page.v ? "Pips left: you " + page.v.myPips + ", " + page.them + " " + page.v.theirPips + "." : ""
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
                    text: "Waiting for " + (page.named ? page.they : "the other player") + "."
                }
            }
        }

        // My turn: Draw, Pass, or the two ends for a tile that fits both.
        Flow {
            visible: page.phase === "play"
            width: parent.width
            spacing: Math.round(20 * page.u)
            Label {
                height: Math.round(Theme.touch * page.u); verticalAlignment: Text.AlignVCenter
                font.pixelSize: Math.round(Theme.body * page.u)
                text: "Your tiles"
            }
            Btn { u: page.u; text: "Draw"; strong: true; visible: !!page.v && page.v.canDraw; enabled: page.canAct; onClicked: page.app.act({ draw: true }) }
            Btn { u: page.u; text: "Pass"; strong: true; visible: !!page.v && page.v.canPass; enabled: page.canAct; onClicked: page.app.act({ pass: true }) }
            Btn { u: page.u; text: "At the end " + (page.v ? page.v.left : ""); visible: !!page.chosenTile; onClicked: page.layAt(0) }
            Btn { u: page.u; text: "At the end " + (page.v ? page.v.right : ""); visible: !!page.chosenTile; onClicked: page.layAt(1) }
            Btn { u: page.u; quiet: true; text: "Cancel"; visible: !!page.chosenTile; onClicked: page.chosen = -1 }
        }

        // My hand, upright tiles; those that fit have a heavy frame.
        Flow {
            width: parent.width
            spacing: page.handSp
            Repeater {
                id: rep5; readonly property var items: page.hand
                model: items.length
                Bone {
                    readonly property var modelData: rep5.items[index]
                    readonly property bool fits: page.phase === "play" && !!page.v.myTurn
                        && (page.v.line.length === 0 ? modelData.t === page.v.opener : (modelData.l || modelData.r))
                    readonly property bool isChosen: page.chosen === modelData.id
                    upright: true
                    s: page.hs
                    a: Number(modelData.t.charAt(0)); b: Number(modelData.t.charAt(2))
                    heavy: fits || isChosen || handArea.pressed
                    frame: handArea.pressed ? Theme.pressed : fits && page.app.calm ? Theme.select : Theme.ink
                    fill: handArea.pressed ? Theme.grey1 : isChosen && page.app.calm ? Theme.selectFill : isChosen ? Theme.grey1 : Theme.paper
                    MouseArea {
                        id: handArea
                        anchors.fill: parent
                        anchors.margins: -Math.round(8 * page.u)
                        onClicked: page.tap(modelData)
                    }
                }
            }
        }
    }

    EndCard {
        app: page.app
        together: !!page.lk && !!page.lk.together
        result: !page.v || page.phase !== "over" || (page.lk && page.lk.state === "ended") ? "" : page.v.match
        winWord: "You win the match"
        lossWord: page.v && page.v.mode === "tablet" ? "The tablet wins" : page.lk && page.lk.together ? page.they + " wins the match" : "They win the match"
        text: page.v ? "Score: you " + page.v.myScore + ", " + page.them + " " + page.v.theirScore + "." : ""
        onAgain: {
            // "Try level N?" (shell/EndCard.qml): a new match at that level; app.newGame puts the level in.
            if (page.app.nextLevel > 0) page.app.newGame({ mode: "tablet", target: page.v.target })
            else page.app.act({ next: true })
        }
    }

    // New: "Who plays?" and the game's own rows (shell/WhoSheet.qml); two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "dominoes"; lk: page.lk
        current: page.v && page.v.mode === "tablet" ? "tablet" : ""
        linkOpts: ({ mode: "linked", target: goal.value })
        onStart: (way) => page.app.newGame({ mode: way, level: lv.value, target: goal.value })
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level"; value: page.v && page.v.level ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"]] }
        Choice {
            id: goal; width: parent.width; u: page.u; title: "Points for the match"
            value: page.v && page.v.target ? page.v.target : 100
            options: [[50, "50"], [100, "100"]]
        }
    }

    LinkCard {
        id: roomCard
        app: page.app; lk: page.lk; game: "Dominoes"; readyText: "Look at my tiles"
        onNewGame: newSheet.open()
    }
}
