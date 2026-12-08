import QtQuick
import "../../shell"

// Isles: an own conquest game on an invented map of 34 regions on seven isles. The helper holds every rule
// (conquest.go); the page draws the view and sends the taps. The map is a grid of hexagons with pointy tops,
// every odd row half a hexagon to the right; dashed lines over the sea are the lanes. Upright, the map fills the
// top, the seats, the choices, the battle and the log stand below it. On its side, the map stands left with the
// battle and the log under it; the seats and the choices stand in a column on the right. Each region is its own
// drawing: only a region whose owner, armies or mark change draws again. Colour off: the owner by the piece's
// sign, the armies by a number. Nothing moves by itself: no animation and no timer.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property var lk: v && v.link ? v.link : null
    readonly property bool ready: !!v && !!v.players && v.players.length >= 2 && !!v.regions && v.regions.length >= 28
    readonly property var seats: ready ? v.players : []
    readonly property var regions: ready ? v.regions : []
    readonly property var can: ready ? v.can : null
    readonly property int me: can ? can.seat : -1
    readonly property bool linkedUp: !lk || lk.state === "play" || lk.state === "away"
    // The page may send a choice now.
    readonly property bool free: ready && !v.over && linkedUp && !(lk && lk.pending) && !app.busy && !(app.thinking && !lk)
    readonly property int gap: Math.round(20 * u)

    // Three levels: the end card offers the next one (shell/Levels.qml).
    Component.onCompleted: Levels.top = Math.max(Levels.top, 3)
    PointHandler { onActiveChanged: if (active) linkCard.wake() }

    function seatName(i) { return seats[i] ? Theme.seatName(seats[i].colour) : "?" }
    // The helper writes {0}, {1} … for the seats; the screen puts in the colour (with colour off the sign).
    function say(t) { return String(t || "").replace(/\{(\d)\}/g, (m, i) => seatName(+i)) }
    function rname(i) { return regions[i] ? regions[i].name : "" }
    function plural(n, one, many) { return n + " " + (n === 1 ? one : many) }

    // ---- The taps: the page's own choice before a step is sent. Each is checked against the view, so a step of
    // the other side or of the tablet clears what no longer fits. ----
    property int pick: -1          // attack: the region the battle starts from; move: the region the armies leave
    property int aim: -1           // attack: the region under attack; move: where the armies go
    property bool moving: false    // the move instead of battles
    property int moveN: 1
    property int lastPlace: -1     // the region of the last placing tap
    readonly property bool myTurn: free && !!can && can.seat >= 0
    readonly property int from: myTurn && can.attack && pick >= 0 && regions[pick].owner === me && regions[pick].armies >= 2 ? pick : -1
    readonly property int target: from < 0 ? -1 : !moving ? (aim >= 0 && regions[aim].owner !== me && isNb(from, aim) ? aim : -1)
                                                          : (aim >= 0 && aim !== from && regions[aim].owner === me && joined(from, aim) ? aim : -1)
    readonly property int most: from >= 0 ? Math.min(3, regions[from].armies - 1) : 0
    readonly property int placeAt: myTurn && can.place && lastPlace >= 0 && regions[lastPlace].owner === me ? lastPlace : -1

    function isNb(a, b) { return !!regions[a] && regions[a].nb.indexOf(b) >= 0 }
    // joined: a chain of own regions from a to b.
    function joined(a, b) {
        const s = regions[a] ? regions[a].owner : -1
        if (s < 0 || !regions[b] || regions[b].owner !== s) return false
        const seen = {}, todo = [a]
        seen[a] = true
        while (todo.length) {
            const r = todo.pop()
            if (r === b) return true
            for (const x of regions[r].nb) if (!seen[x] && regions[x].owner === s) { seen[x] = true; todo.push(x) }
        }
        return false
    }
    // A tap on region i.
    function tap(i) {
        if (!myTurn) return
        const r = regions[i]
        if (can.place) {
            if (r.owner !== me) { app.notice("Place armies on your own regions."); return }
            lastPlace = i
            app.act({ place: { at: i, n: 1 } })
            return
        }
        if (!can.attack) return
        if (r.owner === me && (from < 0 || (moving ? !joined(from, i) || i === from : true))) {
            if (i === from) { pick = -1; aim = -1; return }
            if (r.armies < 2) { app.notice(moving ? "Move from a region with 2 armies or more." : "Attack from a region with 2 armies or more."); return }
            pick = i; aim = -1; moveN = r.armies - 1
            return
        }
        if (from < 0) { app.notice(moving ? "First tap the region the armies leave." : "First tap your region to attack from."); return }
        if (moving) { aim = i; return }
        if (!isNb(from, i)) { app.notice(rname(i) + " is no neighbour of " + rname(from) + "."); return }
        aim = i
    }
    // The chance that one throw of n dice takes a region of d armies (each die hits on 4, 5 or 6).
    function fallChance(n, d) {
        if (d > n) return 0
        let p = 0, c = 1
        for (let k = 0; k <= n; k++) {
            if (k > 0) c = c * (n - k + 1) / k
            if (k >= d) p += c
        }
        return p / Math.pow(2, n)
    }
    function percent(x) { return Math.round(100 * x) + " %" }

    function prompt() {
        if (!ready || v.over) return ""
        const due = v.due
        if (app.thinking && seats[due] && seats[due].tablet) return seatName(due) + " (tablet, " + Levels.seat(seats[due].level, 3) + ") plays …"
        if (!can || can.seat < 0) return lk ? seatName(due) + " plays on the other tablet." : seatName(due) + " plays."
        const s = seatName(can.seat)
        if (can.throw > 0) {
            const f = v.fight
            return can.side === "attack" ? s + ": throw " + plural(can.throw, "die", "dice") + " at " + rname(f.to) + ", type them."
                                         : s + ": throw " + plural(can.throw, "die", "dice") + " for " + rname(f.to) + ", type them."
        }
        if (can.place) return s + ": tap your regions to place " + plural(v.left, "army", "armies") + ", one a tap."
        if (moving) {
            if (from < 0) return s + ": tap the region the armies leave."
            if (target < 0) return s + ": tap where they go, along your own regions."
            return s + ": move from " + rname(from) + " to " + rname(target) + ". The move ends the turn."
        }
        if (from < 0) return s + ": tap your region to attack from, or end the turn."
        if (target < 0) return s + ": " + rname(from) + " attacks. Tap a neighbour of another seat."
        return s + ": " + rname(from) + " (" + regions[from].armies + ") against " + rname(target) + " (" + regions[target].armies + "). How many dice?"
    }
    function gainText() {
        if (!ready || !v.gain) return ""
        const g = v.gain, parts = [g[0] + " for regions"]
        if (g[1] > 0) parts.push(g[1] + " for whole isles")
        if (g[2] > 0) parts.push(g[2] + " behind the leader")
        if (g[3] > 0) parts.push(g[3] + " for the first round")
        return "New armies: " + parts.join(", ") + "."
    }
    function roundText() {
        if (!ready) return ""
        if (v.over) return "The game is over."
        return "Round " + v.round + " of " + v.rounds + ". " + plural(v.goal, "whole isle", "whole isles") + " win at the start of a turn."
    }
    function linkText() {
        if (!lk) return ""
        if (lk.state === "away") return lk.together ? lk.text : "The other player is gone for now."
        if (lk.note !== "") return lk.note
        if (lk.pending) return "Sending …"
        if (lk.trying) return "The room does not answer. Trying again."
        return ""
    }

    Bar {
        id: bar
        app: page.app; title: "Isles"; width: parent.width
        status: page.linkText() !== "" ? page.linkText() : page.ready && page.v.log.length ? page.say(page.v.log[page.v.log.length - 1]) : ""
        Btn { u: page.u; quiet: true; text: "Code"; visible: !!page.lk && linkCard.hidden && page.lk.state === "waiting"; onClicked: linkCard.hidden = false }
        Btn { u: page.u; quiet: true; text: "Signs"; onClicked: signs.open() }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: setup.openNew() }
    }

    // ---- Geometry ----
    readonly property real sq3: Math.sqrt(3)
    readonly property int cols: 10
    readonly property int rows: 8
    readonly property int bandH: Math.round(118 * u)
    readonly property int bandRows: Math.ceil(Math.max(2, seats.length) / 2)
    readonly property int sideW: Math.round(720 * u)
    readonly property int top0: bar.height + Math.round(gap / 2)
    // The map's box, and rad: the hexagon's radius (centre to corner).
    readonly property var mapBox: land ? { x: gap, y: top0, w: width - sideW - 3 * gap, h: height - top0 - Math.round(440 * u) - 2 * gap }
                                       : { x: gap, y: top0, w: width - 2 * gap, h: Math.round(height * 0.52) }
    readonly property real rad: Math.max(10, Math.min(mapBox.w / ((cols + 0.5) * sq3), mapBox.h / (1.5 * (rows - 1) + 2)))
    readonly property real hw: sq3 * rad
    readonly property real ox: mapBox.x + (mapBox.w - (cols + 0.5) * hw) / 2
    readonly property real mapBottom: mapBox.y + (1.5 * (rows - 1) + 2) * rad
    function cx(c, r) { return ox + (c + 0.5 + (r % 2) * 0.5) * hw }
    function cy(r) { return mapBox.y + rad + r * 1.5 * rad }
    // Upright: bands, then the choices and the battle side by side, then the log. On its side: the log under the
    // map; the bands, the choices and the battle in the right column.
    readonly property var side: ({ x: width - sideW - gap, y: top0, w: sideW, h: height - top0 - gap })
    readonly property int bandsY: land ? side.y : Math.round(mapBottom + gap)
    readonly property var ctlBox: land ? { x: side.x, y: side.y + seats.length * (bandH + gap), w: side.w, h: Math.round(470 * u) }
                                       : { x: gap, y: bandsY + bandRows * (bandH + gap), w: Math.round((width - 3 * gap) * 0.56), h: Math.round(470 * u) }
    readonly property var fightBox: land ? { x: side.x, y: ctlBox.y + ctlBox.h + gap, w: side.w, h: height - (ctlBox.y + ctlBox.h + gap) - gap }
                                         : { x: ctlBox.x + ctlBox.w + gap, y: ctlBox.y, w: width - ctlBox.x - ctlBox.w - 2 * gap, h: ctlBox.h }
    readonly property var logBox: land ? { x: gap, y: Math.round(mapBottom + gap), w: side.x - 2 * gap, h: height - Math.round(mapBottom + gap) - gap }
                                       : { x: gap, y: ctlBox.y + ctlBox.h + gap, w: width - 2 * gap, h: height - (ctlBox.y + ctlBox.h + gap) - gap }
    readonly property bool padOn: myTurn && can.throw > 0

    // ---- The map ----
    Item {
        id: map
        anchors.fill: parent
        visible: page.ready

        // The lanes: dashes from centre to centre, under the regions, so only the sea part shows.
        Canvas {
            id: lanes
            anchors.fill: parent
            readonly property var pts: page.ready ? page.v.lanes.map(l => [page.regions[l[0]], page.regions[l[1]]])
                .map(p => [page.cx(p[0].col, p[0].row), page.cy(p[0].row), page.cx(p[1].col, p[1].row), page.cy(p[1].row)]) : []
            readonly property string look: JSON.stringify(pts.map(p => p.map(Math.round))) + " " + width + "x" + height
            onLookChanged: requestPaint()
            onPaint: {
                const c = getContext("2d")
                c.reset()
                c.strokeStyle = Theme.ink; c.lineCap = "round"
                c.lineWidth = Math.max(3, Math.round(6 * page.u))
                const dash = 26 * page.u, gapL = 18 * page.u
                for (const p of pts) {
                    const len = Math.hypot(p[2] - p[0], p[3] - p[1]), dx = (p[2] - p[0]) / len, dy = (p[3] - p[1]) / len
                    c.beginPath()
                    for (let t = 0; t < len; t += dash + gapL) {
                        const e = Math.min(len, t + dash)
                        c.moveTo(p[0] + dx * t, p[1] + dy * t); c.lineTo(p[0] + dx * e, p[1] + dy * e)
                    }
                    c.stroke()
                }
            }
        }

        // The isles' names in the sea, with what a whole isle brings, and its owner's piece.
        Repeater {
            id: repIsle; readonly property var items: page.ready ? page.v.isles : []
            model: items.length
            Column {
                readonly property var modelData: repIsle.items[index]
                x: Math.round(page.cx(modelData.col, modelData.row) - width / 2)
                y: Math.round(page.cy(modelData.row) - height / 2)
                spacing: Math.round(2 * page.u)
                Label {
                    anchors.horizontalCenter: parent.horizontalCenter
                    font.bold: true; font.pixelSize: Math.round(Math.min(Theme.body * page.u, page.rad * 0.42)); text: modelData.name
                }
                Row {
                    anchors.horizontalCenter: parent.horizontalCenter
                    spacing: Math.round(6 * page.u)
                    Piece {
                        visible: modelData.owner >= 0
                        anchors.verticalCenter: parent.verticalCenter
                        size: Math.round(page.rad * 0.42); seat: modelData.owner >= 0 ? page.seats[modelData.owner].colour : 0
                    }
                    Label { font.pixelSize: Math.round(Math.min(Theme.small * page.u, page.rad * 0.34)); text: "+" + modelData.harbours }
                }
            }
        }

        Repeater {
            model: page.ready ? page.regions.length : 0
            Item {
                id: cell
                readonly property var rg: page.regions[index]
                readonly property real mx: page.cx(rg.col, rg.row)
                readonly property real my: page.cy(rg.row)
                readonly property int owner: rg.owner
                readonly property int colour: page.seats[owner] ? page.seats[owner].colour : 0
                readonly property bool chosen: page.from === index
                readonly property bool aimed: page.target === index
                // A region the finger may tap now: a neighbour to attack, a region to move to.
                readonly property bool open: page.from >= 0 && page.target < 0 && index !== page.from
                    && (page.moving ? owner === page.me && page.joined(page.from, index) : owner !== page.me && page.isNb(page.from, index))
                readonly property bool last: !!page.v.last && (page.v.last.from === index || page.v.last.to === index)
                    || page.v.moved.length === 3 && (page.v.moved[0] === index || page.v.moved[1] === index)
                x: Math.round(mx - page.hw / 2); y: Math.round(my - page.rad)
                width: Math.round(page.hw); height: Math.round(2 * page.rad)

                Canvas {
                    anchors.fill: parent
                    readonly property color fill: tapArea.pressed ? Theme.pressed : Theme.on ? Theme.seatFill(cell.colour) : Theme.paper
                    readonly property string look: fill + " " + cell.chosen + cell.aimed + cell.open + cell.last + " " + Theme.select + " " + width + "x" + height
                    onLookChanged: requestPaint()
                    onPaint: {
                        const c = getContext("2d"), w = width, h = height, R = h / 2
                        c.reset()
                        const hex = (k) => {
                            c.beginPath()
                            for (let i = 0; i < 6; i++) {
                                const a = Math.PI / 6 + i * Math.PI / 3
                                const x = w / 2 + k * R * Math.cos(a), y = h / 2 + k * R * Math.sin(a)
                                if (i === 0) c.moveTo(x, y); else c.lineTo(x, y)
                            }
                            c.closePath()
                        }
                        c.lineJoin = "round"
                        hex(0.95); c.fillStyle = fill; c.fill()
                        c.strokeStyle = Theme.ink; c.lineWidth = Math.max(2, R * 0.04); c.stroke()
                        if (cell.chosen || cell.aimed) {
                            hex(0.86); c.strokeStyle = Theme.select; c.lineWidth = R * (cell.chosen ? 0.16 : 0.11); c.stroke()
                        } else if (cell.open) {
                            hex(0.82); c.strokeStyle = Theme.target; c.lineWidth = R * 0.05; c.stroke()
                        }
                        if (cell.last) { // a small flag at the top corner: the last battle or move
                            c.beginPath(); c.moveTo(w / 2, h / 2 - 0.92 * R); c.lineTo(w / 2 + 0.2 * R, h / 2 - 0.62 * R)
                            c.lineTo(w / 2 - 0.2 * R, h / 2 - 0.62 * R); c.closePath()
                            c.fillStyle = Theme.lastMark; c.fill()
                        }
                    }
                }
                Label {
                    anchors.horizontalCenter: parent.horizontalCenter
                    y: Math.round(parent.height * 0.21)
                    font.pixelSize: Math.round(Math.min(Theme.small * page.u, page.rad * 0.3))
                    color: tapArea.pressed ? Theme.paper : Theme.ink
                    text: cell.rg.name
                }
                Row {
                    anchors.horizontalCenter: parent.horizontalCenter
                    y: Math.round(parent.height * 0.5 - height / 2 + page.rad * 0.08)
                    spacing: Math.round(page.rad * 0.06)
                    Piece { anchors.verticalCenter: parent.verticalCenter; size: Math.round(page.rad * 0.52); seat: cell.colour; pressed: tapArea.pressed }
                    Label {
                        anchors.verticalCenter: parent.verticalCenter
                        font.bold: true; font.pixelSize: Math.round(page.rad * 0.6)
                        color: tapArea.pressed ? Theme.paper : Theme.ink
                        text: cell.rg.armies
                    }
                }
                Label {
                    visible: cell.rg.placed > 0
                    anchors.horizontalCenter: parent.horizontalCenter
                    y: Math.round(parent.height * 0.71)
                    font.bold: true; font.pixelSize: Math.round(Math.min(Theme.small * page.u, page.rad * 0.3))
                    color: tapArea.pressed ? Theme.paper : Theme.ink
                    text: "+" + cell.rg.placed
                }
                MouseArea {
                    id: tapArea
                    anchors.centerIn: parent; width: parent.width; height: Math.round(page.rad * 1.5)
                    onClicked: page.tap(index)
                }
            }
        }
    }

    // ---- The choices of the seat the game waits for ----
    Column {
        id: controls
        visible: page.ready && !page.v.over && !page.padOn
        x: page.ctlBox.x; y: page.ctlBox.y; width: page.ctlBox.w
        spacing: Math.round(14 * page.u)
        Label {
            width: parent.width; font.bold: true; font.pixelSize: Math.round(Theme.small * page.u)
            wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
            text: page.roundText()
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 3; elide: Text.ElideRight
            font.pixelSize: Math.round(Theme.body * page.u); text: page.prompt()
        }
        Label {
            visible: page.myTurn && page.can.place
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.small * page.u)
            text: page.gainText()
        }
        Label {
            visible: page.target >= 0 && !page.moving
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.small * page.u)
            text: page.target < 0 || page.moving ? "" : "The region falls in one throw: " + [1, 2, 3].filter(n => n <= page.most)
                .map(n => page.plural(n, "die", "dice") + " " + page.percent(page.fallChance(n, page.regions[page.target].armies))).join(", ") + "."
        }
        Flow {
            width: parent.width; spacing: Math.round(14 * page.u)
            readonly property bool on: page.myTurn
            Btn {
                u: page.u; strong: true; visible: parent.on && page.can.place && page.placeAt >= 0 && page.v.left > 1
                text: "All " + (page.ready ? page.v.left : 0) + " on " + page.rname(page.placeAt)
                onClicked: page.app.act({ place: { at: page.placeAt, n: page.v.left } })
            }
            Repeater {
                id: repDice; readonly property var items: page.myTurn && !page.moving && page.target >= 0 ? [3, 2, 1].filter(n => n <= page.most) : []
                model: items.length
                Btn {
                    readonly property var modelData: repDice.items[index]
                    u: page.u; strong: index === 0; text: page.plural(modelData, "die", "dice")
                    onClicked: page.app.act({ attack: { from: page.from, to: page.target, dice: modelData } })
                }
            }
            Btn { u: page.u; text: "−"; visible: parent.on && page.moving && page.target >= 0; onClicked: page.moveN = Math.max(1, page.moveN - 1) }
            Btn {
                u: page.u; strong: true; visible: parent.on && page.moving && page.target >= 0
                text: "Move " + Math.min(page.moveN, page.from >= 0 ? page.regions[page.from].armies - 1 : 1)
                onClicked: page.app.act({ move: { from: page.from, to: page.target, n: Math.min(page.moveN, page.regions[page.from].armies - 1) } })
            }
            Btn { u: page.u; text: "+"; visible: parent.on && page.moving && page.target >= 0; onClicked: page.moveN = Math.min(page.regions[page.from].armies - 1, page.moveN + 1) }
            Btn {
                u: page.u; visible: parent.on && page.can.attack
                text: page.moving ? "Battles" : "Move …"
                onClicked: { page.moving = !page.moving; page.pick = -1; page.aim = -1 }
            }
            Btn { u: page.u; strong: page.from < 0; visible: parent.on && page.can.attack; text: "End turn"; onClicked: { page.pick = -1; page.aim = -1; page.moving = false; page.app.act({ end: true }) } }
        }
    }
    // Real dice: the seat that throws types its own dice.
    DicePad {
        app: page.app
        visible: page.padOn && !page.app.busy
        place: ({ x: page.ctlBox.x, y: page.ctlBox.y + Math.round(10 * page.u), w: page.ctlBox.w, h: Math.round(Math.min(page.ctlBox.h, 420 * page.u)), r: 0 })
        title: page.padOn ? page.prompt() : ""
        count: page.padOn ? page.can.throw : 1
        onEntered: (d) => page.app.act({ throw: d })
    }

    // ---- The battle: the one in play, else the last one, with its dice. A hit is a black die with white pips. ----
    Rectangle {
        id: battle
        visible: page.ready
        x: page.fightBox.x; y: page.fightBox.y; width: page.fightBox.w; height: page.fightBox.h
        radius: Math.round(14 * page.u); antialiasing: true
        color: Theme.paper; border.width: Theme.line * 2; border.color: Theme.ink
        readonly property var f: page.ready ? page.v.fight : null
        readonly property var l: page.ready ? page.v.last : null
        readonly property var b: f || l
        readonly property int by: f ? (page.regions[f.from] ? page.regions[f.from].owner : -1) : l ? l.by : -1
        readonly property int against: f ? (page.regions[f.to] ? page.regions[f.to].owner : -1) : l ? l.against : -1
        readonly property int face: Math.round(Math.min(110 * page.u, (width - 2 * Math.round(24 * page.u)) / 4.4))
        Column {
            x: Math.round(24 * page.u); y: x; width: parent.width - 2 * x
            spacing: Math.round(12 * page.u)
            Label {
                width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                font.bold: true; font.pixelSize: Math.round(Theme.body * page.u)
                text: !battle.b ? "No battle yet." : (battle.f ? "Battle: " : "Last battle: ") + page.rname(battle.b.from) + " against " + page.rname(battle.b.to)
            }
            Repeater {
                id: repSide; readonly property var items: battle.b ? [0, 1] : []
                model: items.length
                Row {
                    readonly property var modelData: repSide.items[index]
                    readonly property var dice: !battle.b ? [] : index === 0 ? battle.b.att : battle.b.def
                    readonly property int n: !battle.b ? 0 : battle.f ? (index === 0 ? battle.f.a : battle.f.d) : dice.length
                    spacing: Math.round(10 * page.u)
                    Piece {
                        anchors.verticalCenter: parent.verticalCenter; size: Math.round(battle.face * 0.7)
                        seat: page.seats[index === 0 ? battle.by : battle.against] ? page.seats[index === 0 ? battle.by : battle.against].colour : 0
                    }
                    Repeater {
                        model: parent.n
                        DieFace { size: battle.face; value: parent.dice[index] || 0; pressed: (parent.dice[index] || 0) >= 4 } // black: no seat has it
                    }
                }
            }
            Label {
                visible: !!battle.l && !battle.f
                width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 3; elide: Text.ElideRight
                font.pixelSize: Math.round(Theme.small * page.u)
                text: !battle.l ? "" : page.seatName(battle.l.by) + " lost " + battle.l.attLoss + ", " + page.seatName(battle.l.against) + " lost "
                    + battle.l.defLoss + "." + (battle.l.taken ? " " + page.rname(battle.l.to) + " fell." : "")
            }
        }
    }

    // The last lines of play.
    Column {
        visible: page.ready
        x: page.logBox.x; y: page.logBox.y; width: page.logBox.w; height: page.logBox.h
        clip: true
        spacing: Math.round(4 * page.u)
        readonly property int lines: Math.max(1, Math.floor(page.logBox.h / (Theme.small * 1.45 * page.u)))
        Repeater {
            id: repLog; readonly property var items: page.ready ? page.v.log.slice(-parent.lines) : []
            model: items.length
            Label {
                readonly property var modelData: repLog.items[index]
                width: parent.width; elide: Text.ElideRight
                font.pixelSize: Math.round(Theme.small * page.u)
                font.bold: index === repLog.items.length - 1
                text: page.say(modelData)
            }
        }
    }

    // ---- The seats ----
    Repeater {
        id: repSeat; readonly property var items: page.seats
        model: items.length
        SeatBand {
            readonly property var modelData: repSeat.items[index]
            app: page.app
            readonly property int col: index % 2
            readonly property int row: Math.floor(index / 2)
            readonly property int bw: Math.floor((page.width - 3 * page.gap) / 2)
            place: page.land ? { x: page.side.x, y: page.side.y + index * (page.bandH + page.gap), w: page.side.w, h: page.bandH, r: 0 }
                             : { x: page.gap + col * (bw + page.gap), y: page.bandsY + row * (page.bandH + page.gap), w: bw, h: page.bandH, r: 0 }
            seat: modelData.colour
            name: Theme.seatName(modelData.colour) + (modelData.tablet ? " · tablet, " + Levels.seat(modelData.level, 3) : "")
                + (page.v.you === index ? " · you" : "") + (modelData.out ? " · out" : "")
            score: String(modelData.regions)
            current: !page.v.over && page.v.due === index
            line: modelData.out ? "Out of the game" : page.plural(modelData.regions, "region", "regions") + ", " + page.plural(modelData.armies, "army", "armies")
                + ", " + page.plural(modelData.isles, "whole isle", "whole isles")
        }
    }

    // ---- Waiting for the first view ----
    Label {
        visible: !page.ready && !page.lk
        x: page.gap * 2; y: bar.height + page.gap * 2; width: page.width - 4 * page.gap
        wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.big * page.u)
        text: "Tap New to set up a game: two to four seats, people or the tablet, at one tablet or on two."
    }

    EndCard {
        app: page.app
        together: !!page.lk && !!page.lk.together
        readonly property bool on: page.ready && page.v.over && !(page.lk && page.lk.state === "ended")
        // One person against the tablet: a win or a loss of that person; else a seat wins.
        readonly property var people: page.seats.map((s, i) => i).filter(i => !page.seats[i].tablet)
        readonly property bool alone: !page.lk && people.length === 1
        result: !on ? "" : page.v.tie ? "draw" : page.lk ? (page.v.won === page.v.you ? "win" : "loss") : alone ? (page.v.won === people[0] ? "win" : "loss") : "win"
        winWord: on && !page.lk && !alone ? page.seatName(page.v.won) + " wins" : "You win"
        lossWord: on ? page.seatName(page.v.won) + " wins" : "You lose"
        drawWord: "Equal at the tide"
        text: !on ? "" : ({ last: "The last seat left on the map.", isles: page.plural(page.v.goal, "whole isle", "whole isles") + " at the start of a turn.",
            tide: "The last tide: the most regions." }[page.v.why] || "") + "\n" + page.v.rank.map((s, i) => (i + 1) + ". " + page.seatName(s) + ": "
            + page.plural(page.seats[s].regions, "region", "regions") + ", " + page.plural(page.seats[s].armies, "army", "armies")
            + (page.seats[s].out ? " (out)" : "")).join("\n")
        onAgain: {
            if (page.lk) setup.openNew()
            else page.app.newGame({ mode: "here", players: page.seats.map(s => ({ colour: s.colour, tablet: s.tablet, level: s.level })),
                dice: page.v.dice, length: page.v.length })
        }
    }

    LinkCard { id: linkCard; app: page.app; game: "Isles"; waitButton: "Wait here"; onNewGame: setup.openNew() }

    // ---- The signs: what each drawing means ----
    Panel {
        id: signs
        pg: page; title: "Signs"
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "Each hexagon is a region: its name, the owner's piece and the armies in it. \"+2\" under the number: armies placed in this turn. "
                + "Dashed lines over the sea are lanes: their two ends are neighbours. An isle's name says what the whole isle adds each turn; "
                + "a piece by the name is the seat holding all of it."
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "A thick frame: your region the battle starts from, or the region under attack. A thin inner frame: a region you may tap now. "
                + "A small flag at the top: the last battle or move. In the battle box a black die is a hit (4, 5 or 6)."
        }
        Row {
            spacing: Math.round(18 * page.u)
            Repeater {
                model: page.seats.length
                Row {
                    spacing: Math.round(8 * page.u)
                    Piece { anchors.verticalCenter: parent.verticalCenter; size: Math.round(64 * page.u); seat: page.seats[index].colour }
                    Label { anchors.verticalCenter: parent.verticalCenter; font.pixelSize: Math.round(Theme.small * page.u); text: page.seatName(index) }
                }
            }
        }
    }

    // ---- New game: the seats say who plays (shell/WhoSheet.qml with cards off), then the length and the dice. ----
    // A seat is "A person" at this tablet, "The tablet, Fair", or for the second seat "The other tablet": then
    // the game goes to the other tablet through the lobby (or with a code), the first seat is "This tablet",
    // and seats three and four can only be the tablet.
    WhoSheet {
        id: setup
        app: page.app; game: "conquest"; lk: page.lk
        cards: false
        seatWay: seatList.length > 1 && seatList[1].remote ? "tablets" : "two"
        linkOpts: ({ mode: "linked", players: setup.linkedSeats(), length: length.value, dice: dice.value })
        onStart: (way) => page.app.newGame({ mode: "here", players: seatList.map(p => ({ colour: p.colour, tablet: p.tablet, level: p.level })),
            dice: dice.value, length: length.value })
        property var seatList: []
        readonly property bool linked: seatWay === "tablets"
        // fill sets the seats from the game on screen; remote: the second seat is the other tablet.
        function fill(remote) {
            const cur = page.ready ? page.seats.map(s => ({ colour: s.colour, tablet: s.tablet, level: s.level })) : []
            const ps = cur.length >= 2 ? cur : [{ colour: 0, tablet: false, level: 0 }, { colour: 1, tablet: true, level: 2 }]
            ps.forEach((p, i) => {
                p.remote = remote && i === 1
                if (remote && i < 2) { p.tablet = false; p.level = 0 }
                else if (remote && !p.tablet) { p.tablet = true; p.level = 1 }
            })
            seatList = ps
            if (page.ready) { length.value = page.v.length; dice.value = page.v.dice }
        }
        property bool filled: false
        function openNew() { fill(!!page.lk); filled = true; open() }
        // A tap on the list chose two tablets (app.startWay): the second seat is the other tablet.
        onOpening: (w) => { if (!filled) fill(w === "tablets"); filled = false }
        // Linked, the first two seats are the two tablets; seats three and four can only be the tablet.
        function linkedSeats() {
            return seatList.map((p, i) => i < 2 ? { colour: p.colour, tablet: false, level: 0 } : { colour: p.colour, tablet: true, level: Math.max(1, p.level) })
        }
        function setCount(n) {
            const ps = seatList.slice(0, n)
            while (ps.length < n) ps.push({ colour: freeColour(ps, -1, 5), tablet: true, level: 2 })
            seatList = ps
        }
        function freeColour(list, skip, from) {
            for (let k = 1; k <= 6; k++) {
                const c = (from + k) % 6
                if (!list.some((p, i) => i !== skip && p.colour === c)) return c
            }
            return from
        }
        // A tap on a seat's who: A person, the tablet at levels 1 to 3, the other tablet (second seat only), again.
        function change(i, what) {
            const ps = seatList.map(p => Object.assign({}, p)), p = ps[i]
            if (what === "colour") p.colour = freeColour(ps, i, p.colour)
            else if (p.remote) { p.remote = false; p.tablet = false; p.level = 0 }
            else if (!p.tablet) { p.tablet = true; p.level = 1 }
            else if (p.level < 3) p.level++
            else if (i === 1) { p.remote = true; p.tablet = false; p.level = 0 }
            else if (linked && i >= 2) p.level = 1
            else { p.tablet = false; p.level = 0 }
            if (i === 1 && p.remote) for (let k = 0; k < ps.length; k++) {
                if (k === 0) { ps[k].tablet = false; ps[k].level = 0 }
                else if (k >= 2 && !ps[k].tablet) { ps[k].tablet = true; ps[k].level = 1 }
            }
            seatList = ps
        }
        // The shared seat words (shell/TableSetup.qml): A person, The tablet, Fair (shell/Levels.qml), The other tablet, This tablet.
        function whoText(i, p) {
            if (linked && i === 0) return "This tablet"
            if (p.remote) return "The other tablet"
            return p.tablet ? "The tablet, " + Levels.seat(Math.max(1, p.level), 3) : "A person"
        }
        Choice {
            width: parent.width; u: page.u; title: "Seats"
            value: setup.seatList.length
            options: [[2, "2"], [3, "3"], [4, "4"]]
            onValueChanged: if (value !== setup.seatList.length) setup.setCount(value)
        }
        Column {
            width: parent.width; spacing: Math.round(14 * page.u)
            Repeater {
                id: repWho; readonly property var items: setup.seatList
                model: items.length
                Row {
                    readonly property var modelData: repWho.items[index]
                    spacing: Math.round(14 * page.u)
                    Rectangle {
                        width: Math.round(400 * page.u); height: Math.round(Theme.touch * page.u)
                        radius: Math.round(10 * page.u); antialiasing: true
                        border.width: Theme.line * 2 - 1; border.color: Theme.ink
                        color: colTap.pressed ? Theme.pressed : Theme.paper
                        Piece {
                            x: Math.round(10 * page.u); anchors.verticalCenter: parent.verticalCenter
                            size: Math.round(80 * page.u); seat: modelData.colour; pressed: colTap.pressed
                        }
                        Label {
                            x: Math.round(104 * page.u); anchors.verticalCenter: parent.verticalCenter
                            width: parent.width - x - Math.round(10 * page.u); elide: Text.ElideRight
                            font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
                            color: colTap.pressed ? Theme.paper : Theme.ink
                            text: Theme.seatColourNames[modelData.colour] + " " + Theme.seatSignNames[modelData.colour].toLowerCase()
                        }
                        MouseArea { id: colTap; anchors.fill: parent; onClicked: setup.change(index, "colour") }
                    }
                    Btn {
                        u: page.u; quiet: true; width: Math.round(520 * page.u)
                        enabled: !(setup.linked && index === 0)
                        text: setup.whoText(index, modelData); onClicked: setup.change(index, "who")
                    }
                }
            }
        }
        Choice {
            id: length
            width: parent.width; u: page.u; title: "Length"; value: "normal"
            options: [["short", "Short, 4 rounds (about 20 min)"], ["normal", "Normal, up to 14 rounds (about an hour)"]]
        }
        Choice {
            id: dice
            width: parent.width; u: page.u; title: "Dice"; value: "real"
            options: [["real", "Real dice: each player types the own throw"], ["tablet", "The tablet throws"]]
        }
    }

    // ---- Parts ----

    // A panel over the page with one Close button.
    component Panel: Item {
        id: pn
        property var pg
        property string title: ""
        default property alias body: pcol.data
        visible: false
        anchors.fill: parent
        z: 40
        function open() { visible = true }
        function close() { visible = false }
        MouseArea { anchors.fill: parent; onClicked: pn.visible = false }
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
                Btn { anchors.right: parent.right; u: pn.pg.u; text: "Close"; strong: true; onClicked: pn.visible = false }
            }
        }
    }
}
