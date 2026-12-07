import QtQuick
import ".."

// The board of Pig and Hundred (games/dicecore/hold.go): the turn's points in a big box with the turn's throws as
// small dice (the tension of push-your-luck is in that row), and a lane per player from 0 to the goal. A lane
// fills in the seat's colour up to the score; the points of the turn so far follow as a framed light part, so a
// player sees what holding would give. Each lane ends in the seat's piece and its number, so it reads in grey too.
// The lanes take the free height. A line says what a 1 does.
// The view holds only the last throw, so the screen keeps the turn's throws as the views come: a throw it did not
// see (the page opened in the middle of a turn) shows as an empty die. Undo takes throws back. Until the next
// turn's first throw the row shows the turn before, with the throw that lost it.
Item {
    id: rt
    property var frame                // the page's DiceFrame
    property string rule: ""          // what a 1 does
    readonly property real u: frame.u
    readonly property var v: frame.v
    readonly property int n: Math.max(1, frame.players.length)
    readonly property int per: v && v.perThrow ? v.perThrow : 1
    width: frame.boardW; height: frame.boardH

    // The throws of the turn as seen here: [[4], [6, 3], ...]; null: a throw not seen.
    property var turnThrows: []
    property var before: []           // the turn before, shown until this turn's first throw
    property int beforeSeat: -1
    property bool beforeLost: false
    property int seenTurn: -1
    property int seenRolls: 0
    onVChanged: follow()
    Component.onCompleted: follow()
    function follow() {
        if (!v) { turnThrows = []; before = []; seenTurn = -1; seenRolls = 0; return }
        const thr = v.throw && v.throw.length ? v.throw.slice() : null
        if (v.turn !== seenTurn) {
            // Undo back into the turn before: its throws come back.
            const back = v.turn === beforeSeat && v.rolls > 0 && before.length >= v.rolls
            const old = before
            if (back) { before = []; beforeSeat = -1 }
            else if (seenTurn >= 0) {
                // The turn ended: by a 1 (the throw that lost it stays in view) or by holding.
                const lost = !!thr && thr.indexOf(1) >= 0
                before = lost ? turnThrows.concat([thr]) : turnThrows
                beforeSeat = seenTurn; beforeLost = lost
            }
            turnThrows = back ? old.slice(0, v.rolls) : []
            seenRolls = back ? v.rolls : 0; seenTurn = v.turn
        }
        if (v.rolls < seenRolls) turnThrows = turnThrows.slice(0, v.rolls)
        else if (v.rolls > seenRolls) {
            const t = turnThrows.slice()
            while (t.length < v.rolls - 1) t.push(null)
            t.push(thr)
            turnThrows = t
        }
        seenRolls = v.rolls
    }
    readonly property bool showBefore: turnThrows.length === 0 && before.length > 0 && !!v && !v.over
    readonly property var row: showBefore ? before : turnThrows
    onRowChanged: strip.place()

    Rectangle {
        id: turnBox
        readonly property int pad: Math.round(20 * rt.u)
        readonly property int leftW: Math.round(290 * rt.u)
        width: parent.width; height: Math.round(Math.min(400 * rt.u, rt.height * 0.34))
        radius: Math.round(18 * rt.u); antialiasing: true
        color: Theme.paper; border.width: Theme.line * 2; border.color: Theme.ink
        Column {
            x: turnBox.pad; y: turnBox.pad
            Label { font.pixelSize: Math.round(Theme.small * rt.u); text: "This turn" }
            Label { font.bold: true; font.pixelSize: Math.round(Theme.title * 2 * rt.u); text: rt.v ? String(rt.v.total) : "" }
        }
        Label {
            id: ruleLine
            x: turnBox.leftW; y: turnBox.pad
            width: turnBox.width - x - turnBox.pad; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
            font.pixelSize: Math.round(Theme.body * rt.u)
            text: rt.v ? "First to " + rt.v.goal + " wins. " + rt.rule : ""
        }
        Label {
            id: rowWord
            x: turnBox.leftW; y: ruleLine.y + ruleLine.height + Math.round(12 * rt.u)
            width: ruleLine.width; elide: Text.ElideRight
            font.pixelSize: Math.round(Theme.small * rt.u); font.bold: rt.showBefore
            text: !rt.v ? "" : rt.showBefore ? rt.frame.name(rt.beforeSeat) + "'s turn before: " + (rt.beforeLost ? "lost" : "held")
                : rt.turnThrows.length === 0 ? "No throw yet." : rt.turnThrows.length === 1 ? "1 throw" : rt.turnThrows.length + " throws"
        }
        // The throws: small dice in rows, a throw of two dice as a close pair. More than fit: the last ones.
        Item {
            id: strip
            x: turnBox.leftW; y: rowWord.y + rowWord.height + Math.round(10 * rt.u)
            width: ruleLine.width; height: turnBox.height - y - turnBox.pad
            readonly property int sp: Math.round(8 * rt.u)     // within a throw
            readonly property int gap: Math.round(22 * rt.u)   // between throws
            readonly property int die: Math.max(1, Math.round(Math.min(84 * rt.u, (height - gap) / 2)))
            readonly property int rows: Math.max(1, Math.floor((height + gap) / (die + gap)))
            readonly property int throwW: rt.per * die + (rt.per - 1) * sp
            readonly property int perRow: Math.max(1, Math.floor((width + gap) / (throwW + gap)))
            readonly property int fits: rows * perRow
            // Set, not bound: a binding on rt.row and fits read rt.v inside itself, and a new view then set the
            // throws again while the binding ran (a binding loop on shown).
            property var shown: []
            function place() { const r = rt.row; shown = r.length > fits ? r.slice(r.length - fits) : r }
            onFitsChanged: place()
            Component.onCompleted: place()
            // Kept rows (docs/refresh.md, rule 1): a throw adds one row at the end, so the throws before it keep
            // their dice and do not draw again; a count model would make the whole strip new at every throw.
            Repeater {
                id: throwRep; readonly property var items: strip.shown
                readonly property int n: items.length
                onNChanged: fit()
                Component.onCompleted: fit()
                function fit() {
                    while (throwRows.count > n) throwRows.remove(throwRows.count - 1)
                    while (throwRows.count < n) throwRows.append({ row: throwRows.count })
                }
                model: ListModel { id: throwRows }
                Row {
                    readonly property var dice: throwRep.items[index] || null
                    x: (index % strip.perRow) * (strip.throwW + strip.gap)
                    y: Math.floor(index / strip.perRow) * (strip.die + strip.gap)
                    spacing: strip.sp
                    opacity: rt.showBefore ? 0.55 : 1
                    Repeater {
                        model: rt.per
                        DieFace { size: strip.die; value: parent.dice ? parent.dice[index] || 0 : 0 }
                    }
                }
            }
        }
    }

    Item {
        id: lanes
        y: turnBox.height + Math.round(24 * rt.u)
        width: parent.width; height: parent.height - y
        readonly property int laneH: Math.floor(Math.min(400 * rt.u, (height - (rt.n - 1) * gap) / rt.n))
        readonly property int gap: Math.round(18 * rt.u)
        readonly property int endW: Math.round(200 * rt.u)
        readonly property int trackW: width - endW - Math.round(20 * rt.u)
        Repeater {
            id: laneRep
            readonly property var items: rt.frame.players
            model: items.length
            Item {
                id: lane
                readonly property var modelData: laneRep.items[index] || ({ score: 0, colour: 0 })
                readonly property bool on: !!rt.v && !rt.v.over && rt.v.turn === index
                readonly property real goal: rt.v ? Math.max(1, rt.v.goal) : 100
                readonly property int fillW: Math.round(lanes.trackW * Math.min(1, modelData.score / goal))
                readonly property int turnW: on ? Math.round(lanes.trackW * Math.min(1, (modelData.score + rt.v.total) / goal)) - fillW : 0
                y: index * (lanes.laneH + lanes.gap)
                width: lanes.width; height: lanes.laneH
                Rectangle {
                    width: lanes.trackW; height: parent.height
                    radius: Math.round(16 * rt.u); antialiasing: true
                    color: Theme.paper; border.width: lane.on ? Math.round(8 * rt.u) : Theme.line * 2; border.color: Theme.ink
                    clip: true
                    Rectangle {
                        width: lane.fillW; height: parent.height
                        color: Theme.on ? Theme.seatColour(modelData.colour) : Theme.grey2
                    }
                    Rectangle {
                        x: lane.fillW; width: lane.turnW; height: parent.height
                        visible: lane.turnW > 0
                        color: Theme.selectFill; border.width: Theme.outline; border.color: Theme.select
                    }
                    // Marks at every quarter of the goal.
                    Repeater {
                        model: 3
                        Rectangle { x: Math.round(lanes.trackW * (index + 1) / 4); width: Theme.line; height: parent.height; color: Theme.ink; opacity: 0.4 }
                    }
                }
                Row {
                    x: lanes.trackW + Math.round(20 * rt.u); anchors.verticalCenter: parent.verticalCenter
                    spacing: Math.round(10 * rt.u)
                    Piece { size: Math.round(Math.min(90, lanes.laneH / rt.u - 10) * rt.u); seat: modelData.colour; anchors.verticalCenter: parent.verticalCenter }
                    Label {
                        anchors.verticalCenter: parent.verticalCenter
                        font.bold: true; font.pixelSize: Math.round(Theme.big * rt.u)
                        text: String(modelData.score)
                    }
                }
            }
        }
    }
}
