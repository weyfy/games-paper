import QtQuick
import "../../shell"

// Racetrack: a car on dot paper. Each move its speed changes by at most one dot in each direction, so it can go
// to one of nine dots: the rings. A tap picks the nearest ring. The track is painted once a race (a Canvas); the
// driven lines stay on the paper, a dot and a line a move. Upright the info stands below the paper, on its side
// at the right. The helper and the room hold every rule (racetrack.go); the other car's pick of a move is in no
// view until both picks are in.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property var lk: v && v.link ? v.link : null
    readonly property bool together: !!lk && !!lk.together
    readonly property bool linked: !!v && v.mode === "linked"
    readonly property bool tablet: !!v && v.mode === "tablet"
    readonly property bool two: !!v && v.mode !== ""
    readonly property bool over: !!v && v.over
    readonly property string other: tablet ? "The tablet" : together ? lk.with : "The other player"
    readonly property var rings: v && v.rings ? v.rings : []
    readonly property var names: ["Big bend", "Snake", "Hairpins", "Spiral", "Zigzag", "Steps"]
    property int press: -1      // the ring under the finger
    // On two tablets each car wears its player's own colour and sign, as in the name pills; -1 elsewhere.
    readonly property int mySign: together && lk.signs ? lk.signs[lk.seat] : -1
    readonly property int theirSign: together && lk.signs ? lk.signs[1 - lk.seat] : -1
    function wayColour(sign, mine) {
        return Theme.on && sign >= 0 ? Theme.seatColour(sign) : mine ? Theme.player1 : Theme.on ? Theme.blue : Theme.grey3
    }

    function speedText(dx, dy) {
        if (dx === 0 && dy === 0) return "standing"
        const p = []
        if (dx !== 0) p.push(Math.abs(dx) + (dx > 0 ? " right" : " left"))
        if (dy !== 0) p.push(Math.abs(dy) + (dy > 0 ? " down" : " up"))
        return p.join(", ")
    }
    function nearest(px, py) {
        let best = -1, bd = 1e9
        for (let i = 0; i < rings.length; i++) {
            const dx = board.cx(rings[i].x) - px, dy = board.cy(rings[i].y) - py, d = dx * dx + dy * dy
            if (d < bd) { bd = d; best = i }
        }
        return bd <= Math.pow(board.s * 1.6, 2) ? best : -1
    }
    function take(i) {
        if (i < 0 || i >= rings.length || over) return
        if (linked && !card.free) { app.notice("Wait: the game room is busy.", false); return }
        app.act({ pick: { dx: rings[i].dx, dy: rings[i].dy } })
    }
    function status() {
        if (!v) return ""
        if (over) {
            if (!two) return v.mine.done ? "At the flag in " + v.moves + " moves." : "80 moves: the race is over."
            return v.result === "win" ? "Your car is first at the flag." : v.result === "loss" ? other + " is first at the flag." : "No winner."
        }
        const m = "Move " + (v.moves + 1) + ". "
        if (v.mine.wait > 0) return m + "Your car waits " + v.mine.wait + (v.mine.wait === 1 ? " more move" : " more moves") + " after its crash."
        if (v.in) return m + "You picked. " + other + " still picks."
        return m + "Tap a ring: the dot your car goes to."
    }

    readonly property int margin: Math.round(40 * u)
    readonly property int gap: Math.round(30 * u)

    Bar {
        id: bar
        app: page.app; title: "Racetrack"; width: parent.width
        status: card.note !== "" ? card.note : page.status()
        Btn { u: page.u; quiet: true; text: "Code"; visible: card.hidden && card.st === "waiting"; onClicked: card.show() }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }
    PointHandler { onActiveChanged: if (active) card.wake() }

    // A line from (x1, y1) to (x2, y2).
    component Seg: Rectangle {
        property real x1: 0
        property real y1: 0
        property real x2: 0
        property real y2: 0
        property real w: 4
        x: x1; y: y1 - w / 2
        width: Math.sqrt((x2 - x1) * (x2 - x1) + (y2 - y1) * (y2 - y1)); height: w
        transformOrigin: Item.Left
        rotation: Math.atan2(y2 - y1, x2 - x1) * 180 / Math.PI
        antialiasing: true
    }

    // The driven way of a car: a line and a dot a move, a cross where it crashed.
    component Way: Item {
        id: way
        property var car: null
        property color colour: Theme.ink
        property bool round: true
        readonly property var path: car ? car.path : []
        readonly property real s: board.s
        anchors.fill: parent
        Repeater {
            model: way.path.length
            Item {
                readonly property var a: way.path[index]
                readonly property var b: index > 0 ? way.path[index - 1] : way.path[index]
                Seg {
                    visible: index > 0
                    x1: board.cx(parent.b[0]); y1: board.cy(parent.b[1]); x2: board.cx(parent.a[0]); y2: board.cy(parent.a[1])
                    w: Math.max(3, Math.round(way.s * 0.08)); color: way.colour
                }
                Rectangle {
                    readonly property real d: Math.round(way.s * 0.26)
                    x: board.cx(parent.a[0]) - d / 2; y: board.cy(parent.a[1]) - d / 2; width: d; height: d
                    radius: way.round ? d / 2 : 0; color: way.colour; antialiasing: true
                }
                Item {
                    visible: parent.a[2] === 1
                    x: board.cx(parent.a[0]); y: board.cy(parent.a[1]); rotation: 45
                    Rectangle { x: -way.s * 0.4; y: -height / 2; width: way.s * 0.8; height: Math.max(4, way.s * 0.12); color: Theme.bad }
                    Rectangle { x: -width / 2; y: -way.s * 0.4; width: Math.max(4, way.s * 0.12); height: way.s * 0.8; color: Theme.bad }
                }
            }
        }
    }

    // The mark of a car, with an ink rim: mine a disc, the other's a square. On two tablets both are discs in the
    // player's colour with the player's sign inside, as in the name pills.
    component Disc: Rectangle {
        property bool mine: true
        property int sign: -1
        property real d: 40
        width: d; height: d; radius: mine || sign >= 0 ? d / 2 : Math.round(d * 0.12)
        color: Theme.on && sign >= 0 ? Theme.seatColour(sign) : mine ? Theme.player1 : Theme.player2
        border.width: Math.max(3, Math.round(d * 0.12)); border.color: Theme.ink
        antialiasing: true
        Sign {
            visible: parent.sign >= 0
            anchors.centerIn: parent; width: Math.round(parent.d * 0.5); height: width
            kind: Theme.seatSigns[parent.sign] || "dot"
            colour: Theme.on ? Theme.seatSignInk(parent.sign) : parent.mine ? Theme.paper : Theme.ink
        }
    }
    // A car where it stands.
    component Car: Disc {
        property var car: null
        d: Math.round(board.s * 0.62)
        visible: !!car
        x: car ? board.cx(car.x) - d / 2 : 0; y: car ? board.cy(car.y) - d / 2 : 0
    }

    // The paper: dots, the track, its rim, the start and the flag. Laid out square in its place.
    Item {
        id: board
        readonly property int n: 24
        readonly property real s: width / n
        function cx(i) { return (Math.max(-0.4, Math.min(n - 0.6, i)) + 0.5) * s }
        function cy(i) { return (Math.max(-0.4, Math.min(n - 0.6, i)) + 0.5) * s }
        x: page.land ? page.margin : Math.round((page.width - width) / 2)
        y: bar.height + Math.round(20 * page.u)
        width: page.land ? Math.min(page.height - y - page.margin, page.width * 0.66)
                         : Math.min(page.width - 2 * page.margin, page.height - y - Math.round(520 * page.u))
        height: width

        Canvas {
            id: paper
            anchors.fill: parent
            // What it shows: a new track, a new theme or a new size paints it again; a move does not.
            readonly property string look: (page.v ? page.v.track : "") + (Theme.on ? " c " : " g ") + width
            onLookChanged: requestPaint()
            onPaint: {
                const c = getContext("2d"), s = board.s, n = board.n
                c.reset()
                if (!page.v) return
                const rows = page.v.rows
                const on = (x, y) => x >= 0 && y >= 0 && x < n && y < n && rows[y][x] !== "."
                c.fillStyle = Theme.on ? Theme.mint : Theme.grey1
                c.fillRect(0, 0, width, height)
                for (let y = 0; y < n; y++) for (let x = 0; x < n; x++) {
                    if (!on(x, y)) continue
                    c.fillStyle = Theme.paper
                    c.fillRect(x * s, y * s, s, s)
                    if (rows[y][x] === "F") {
                        // The flag: a checker of four squares.
                        c.fillStyle = Theme.ink
                        c.fillRect(x * s, y * s, s / 2, s / 2)
                        c.fillRect(x * s + s / 2, y * s + s / 2, s / 2, s / 2)
                    }
                }
                // The rim: an ink line where the track meets the grass.
                c.strokeStyle = Theme.ink; c.lineWidth = Math.max(3, Math.round(s * 0.07)); c.lineCap = "square"
                c.beginPath()
                for (let y = 0; y < n; y++) for (let x = 0; x < n; x++) {
                    if (!on(x, y)) continue
                    if (!on(x - 1, y)) { c.moveTo(x * s, y * s); c.lineTo(x * s, y * s + s) }
                    if (!on(x + 1, y)) { c.moveTo(x * s + s, y * s); c.lineTo(x * s + s, y * s + s) }
                    if (!on(x, y - 1)) { c.moveTo(x * s, y * s); c.lineTo(x * s + s, y * s) }
                    if (!on(x, y + 1)) { c.moveTo(x * s, y * s + s); c.lineTo(x * s + s, y * s + s) }
                }
                c.stroke()
                // The dots of the track; the start in a ring.
                for (let y = 0; y < n; y++) for (let x = 0; x < n; x++) {
                    if (!on(x, y) || rows[y][x] === "F") continue
                    c.fillStyle = Theme.grey3
                    c.beginPath(); c.arc((x + 0.5) * s, (y + 0.5) * s, Math.max(2, s * 0.07), 0, 2 * Math.PI); c.fill()
                    if (rows[y][x] === "S") {
                        c.strokeStyle = Theme.ink; c.lineWidth = Math.max(3, s * 0.06)
                        c.beginPath(); c.arc((x + 0.5) * s, (y + 0.5) * s, s * 0.44, 0, 2 * Math.PI); c.stroke()
                    }
                }
            }
        }

        Way { car: page.v ? page.v.theirs : null; colour: page.wayColour(page.theirSign, false); round: false }
        Way { car: page.v ? page.v.mine : null; colour: page.wayColour(page.mySign, true); round: true }

        // The line of the speed: from the car to the dot it reaches without a change.
        Seg {
            visible: page.rings.length === 9
            x1: page.v ? board.cx(page.v.mine.x) : 0; y1: page.v ? board.cy(page.v.mine.y) : 0
            x2: page.rings.length === 9 ? board.cx(page.rings[4].x) : 0; y2: page.rings.length === 9 ? board.cy(page.rings[4].y) : 0
            w: Math.max(2, Math.round(board.s * 0.04)); color: Theme.grey3
        }

        Car { car: page.v ? page.v.theirs : null; mine: false; sign: page.theirSign }
        Car { car: page.v ? page.v.mine : null; mine: true; sign: page.mySign }

        // The nine rings: on the track a ring, a crash a grey ring with a cross, the flag a ring with a check.
        Repeater {
            model: page.rings.length
            Item {
                readonly property var r: page.rings[index]
                readonly property real d: Math.round(board.s * 0.86)
                readonly property bool down: page.press === index
                x: board.cx(r.x) - d / 2; y: board.cy(r.y) - d / 2; width: d; height: d
                Rectangle {
                    anchors.fill: parent; radius: width / 2; antialiasing: true
                    color: parent.down ? Theme.pressed : parent.r.kind === 2 ? Theme.goodFill : "transparent"
                    border.width: Math.max(4, Math.round(parent.d * 0.11))
                    border.color: parent.r.kind === 1 ? Theme.grey2 : parent.r.kind === 2 ? Theme.good : Theme.target
                }
                Item {
                    visible: parent.r.kind === 1
                    anchors.centerIn: parent; rotation: 45
                    Rectangle { x: -width / 2; y: -height / 2; width: board.s * 0.5; height: Math.max(3, board.s * 0.08); color: Theme.grey3 }
                    Rectangle { x: -width / 2; y: -height / 2; width: Math.max(3, board.s * 0.08); height: board.s * 0.5; color: Theme.grey3 }
                }
                Label {
                    visible: parent.r.kind === 2
                    anchors.centerIn: parent; text: "F"; font.bold: true; font.pixelSize: Math.round(board.s * 0.45)
                    color: parent.down ? Theme.paper : Theme.ink
                }
            }
        }
        // My pick while the other car still picks: a filled ring.
        Rectangle {
            readonly property real d: Math.round(board.s * 0.86)
            readonly property int pk: page.v ? page.v.picked : -1
            readonly property int tx: page.v && pk >= 0 ? page.v.mine.x + page.v.mine.dx + Math.floor(pk / 3) - 1 : 0
            readonly property int ty: page.v && pk >= 0 ? page.v.mine.y + page.v.mine.dy + pk % 3 - 1 : 0
            visible: pk >= 0
            x: board.cx(tx) - d / 2; y: board.cy(ty) - d / 2; width: d; height: d; radius: d / 2; antialiasing: true
            color: Theme.selectFill; border.width: Math.max(4, Math.round(d * 0.11)); border.color: Theme.select
        }

        MouseArea {
            anchors.fill: parent
            enabled: page.rings.length === 9 && !page.over
            onPressed: (m) => page.press = page.nearest(m.x, m.y)
            onPositionChanged: (m) => page.press = page.nearest(m.x, m.y)
            onReleased: { const i = page.press; page.press = -1; page.take(i) }
            onCanceled: page.press = -1
        }
    }

    // The info: the track, the cars, the rings' key and the rules. Below the paper upright, at its right on its side.
    Column {
        id: info
        x: page.land ? board.x + board.width + Math.round(50 * page.u) : board.x
        y: page.land ? board.y : board.y + board.height + Math.round(26 * page.u)
        width: page.land ? page.width - x - page.margin : board.width
        spacing: Math.round(14 * page.u)
        readonly property real fs: Math.round(Theme.body * page.u)
        Label {
            width: parent.width; elide: Text.ElideRight; font.bold: true; font.pixelSize: Math.round(Theme.big * page.u)
            text: !page.v ? "" : page.v.name + (page.over ? "" : " · move " + (page.v.moves + 1))
        }
        Row {
            spacing: Math.round(16 * page.u)
            Disc { anchors.verticalCenter: parent.verticalCenter; d: Math.round(40 * page.u); mine: true; sign: page.mySign }
            Label {
                width: info.width - Math.round(56 * page.u); wrapMode: Text.Wrap; font.pixelSize: info.fs
                text: !page.v ? "" : "You: speed " + page.speedText(page.v.mine.dx, page.v.mine.dy)
                    + (page.v.mine.crashes > 0 ? ", " + page.v.mine.crashes + (page.v.mine.crashes === 1 ? " crash" : " crashes") : "")
                    + (page.v.mine.done ? ", at the flag." : ".")
            }
        }
        Row {
            visible: page.two
            spacing: Math.round(16 * page.u)
            Disc { anchors.verticalCenter: parent.verticalCenter; d: Math.round(40 * page.u); mine: false; sign: page.theirSign }
            Label {
                readonly property var c: page.v && page.v.theirs ? page.v.theirs : null
                width: info.width - Math.round(56 * page.u); wrapMode: Text.Wrap; font.pixelSize: info.fs
                text: !c ? "" : page.other + ": speed " + page.speedText(c.dx, c.dy)
                    + (c.crashes > 0 ? ", " + c.crashes + (c.crashes === 1 ? " crash" : " crashes") : "")
                    + (c.done ? ", at the flag." : page.over ? "." : c.wait > 0 ? ", waits after a crash." : page.v.otherIn ? ", picked." : ", picks.")
            }
        }
        // The key of the rings.
        Flow {
            width: parent.width
            spacing: Math.round(30 * page.u)
            Repeater {
                model: 3
                Row {
                    spacing: Math.round(12 * page.u)
                    Rectangle {
                        anchors.verticalCenter: parent.verticalCenter
                        width: Math.round(44 * page.u); height: width; radius: width / 2; antialiasing: true
                        color: index === 2 ? Theme.goodFill : "transparent"
                        border.width: Math.max(4, Math.round(5 * page.u))
                        border.color: [Theme.target, Theme.grey2, Theme.good][index]
                        Item {
                            visible: index === 1
                            anchors.centerIn: parent; rotation: 45
                            Rectangle { x: -width / 2; y: -height / 2; width: Math.round(26 * page.u); height: Math.max(3, Math.round(5 * page.u)); color: Theme.grey3 }
                            Rectangle { x: -width / 2; y: -height / 2; width: Math.max(3, Math.round(5 * page.u)); height: Math.round(26 * page.u); color: Theme.grey3 }
                        }
                        Label { visible: index === 2; anchors.centerIn: parent; text: "F"; font.bold: true; font.pixelSize: Math.round(22 * page.u) }
                    }
                    Label { anchors.verticalCenter: parent.verticalCenter; text: ["on the track", "a crash", "the flag"][index]; font.pixelSize: info.fs }
                }
            }
        }
        // The rules, as many as there is room for.
        Repeater {
            model: page.v ? (page.land ? (page.two ? 6 : 5) : page.two ? 2 : 3) : 0
            Label {
                width: info.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.small * page.u); color: Theme.grey3
                text: page.v.rules[page.land || index < 1 ? index : index + 2]
            }
        }
    }

    EndCard {
        app: page.app
        result: !page.v || !page.over || (page.lk && page.lk.state === "ended") ? ""
            : !page.two ? (page.v.mine.done ? "win" : "loss") : page.v.result
        together: page.together
        winWord: !page.v || !page.two ? "At the flag" : "You win"
        lossWord: !page.v || !page.two ? "Out of moves" : page.tablet ? "The tablet wins" : page.together ? page.other + " wins" : "They win"
        drawWord: "No winner"
        againWaits: !page.together && page.linked && !!page.v.again && !page.v.theyAgain
        text: !page.v ? "" : (page.v.mine.done ? page.v.moves + " moves" : "Not at the flag")
            + (page.v.fewest > 0 ? ". The fewest on this track: " + page.v.fewest + "." : ".")
            + (page.together || !page.linked ? "" : page.v.theyAgain && !page.v.again ? " The other player wants another race."
                : page.v.again && !page.v.theyAgain ? " Waiting for the other player." : "")
        onAgain: page.app.act({ again: true })
    }

    LinkCard { id: card; app: page.app; lk: page.lk; game: "Racetrack"; onNewGame: newSheet.open() }

    // New: "Who plays?" (shell/WhoSheet.qml) and the track. Against the tablet with level "Alone" races for a record.
    WhoSheet {
        id: newSheet
        app: page.app; game: "racetrack"; lk: page.lk
        current: page.v && page.v.mode !== "linked" ? "tablet" : ""
        linkOpts: ({ mode: "linked", track: tr.value })
        onStart: (way) => page.app.newGame({ mode: lv.value === 0 ? "alone" : "tablet", level: lv.value, track: tr.value })
        Choice {
            id: tr; width: parent.width; u: page.u; title: "Track"
            value: page.v && /^t[1-6]$/.test(page.v.track) ? page.v.track : "today"
            options: [["today", "Today's"], ["t1", page.names[0]], ["t2", page.names[1]], ["t3", page.names[2]],
                      ["t4", page.names[3]], ["t5", page.names[4]], ["t6", page.names[5]]]
        }
        Choice {
            id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level"
            value: page.v ? page.v.level : 0
            options: [[0, "Alone"], [1, "1"], [2, "2"], [3, "3"]]
        }
    }
}
