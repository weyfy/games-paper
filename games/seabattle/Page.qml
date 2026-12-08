import QtQuick
import "../../shell"

// Sea battle: two hidden fleets on 10 x 10 grids. Against the tablet, on two tablets through the lobby
// (docs/play-together.md: WhoPlays, app.play, PairBand, EndCard together), or linked with a code to a second
// tablet or a browser (v.link, see link/remote.go). The helper holds every rule; this page draws.
// Placing: drag a ship from the tray onto the grid, or tap a ship in the tray and then a cell. Tap a placed
// ship to turn it; drag it off the grid to lift it. Shooting: tap a cell of their grid.
// Signs: a dot is a miss, a cross a hit, a heavy frame a sunk ship, grey cells known water. Colour adds red
// to hits and yellow to the last shots; every mark keeps its shape with colour off.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property var lk: v && v.link ? v.link : null
    readonly property string phase: v && v.phase ? v.phase : ""
    readonly property bool placing: phase === "place" || phase === "wait"
    readonly property bool linkedUp: !lk || lk.state === "play" || lk.state === "away"
    // A linked game always holds one request open, so the helper's "thinking" counts only against the tablet.
    readonly property bool canShoot: phase === "play" && !!v.myTurn && !(app.thinking && !lk) && linkedUp && !(lk && lk.pending)
    readonly property bool canPlace: phase === "place" && linkedUp && !(lk && lk.pending)

    // Ship placing: the chosen ship of the tray (tap, then a cell), and a drag in progress.
    property int chosen: -1
    property int dragShip: -1
    property int dragDir: 0
    property int dragGrab: 0 // the cell of the ship the finger holds, from its first cell
    property bool dragFromGrid: false
    property real dragX: 0
    property real dragY: 0
    onPhaseChanged: { chosen = -1; dragShip = -1 }

    // A game on two tablets: names, signs and rounds in the band under the bar.
    readonly property bool together: !!lk && !!lk.together
    readonly property string other: together ? lk.with : ""
    readonly property bool togetherLive: together && lk.state !== "ended" && phase !== "over"
    // A linked game with a code wakes its link itself after the tablet slept; the shell wakes a together game.
    PointHandler { onActiveChanged: if (active) linkCard.wake() }

    readonly property int topY: bar.height
    readonly property int gap: Math.round(40 * u)
    // The big grid: mine while placing, theirs in play. The small grid is mine in play.
    readonly property int bigCell: land
        ? Math.min(Math.round(124 * u), Math.floor((height - topY - 2 * gap) / 10.6))
        : Math.min(Math.round(124 * u), Math.floor((width - 2 * gap) / 10.6), Math.floor((height - topY - Math.round(640 * u)) / 10.6))
    readonly property int smallCell: land
        ? Math.min(Math.round(68 * u), Math.floor((width - big.width - 3 * gap) / 10.6))
        : Math.min(Math.round(56 * u), Math.floor((height - topY - big.height - 3 * gap) / 10.6))
    readonly property int trayCell: Math.round(64 * u)

    function shipCells(s) {
        const out = []
        if (!s || s.at < 0) return out
        // A second guard after the helper's check: at most 5 cells, only inside the grid.
        const len = Math.max(0, Math.min(s.len, 5))
        for (let k = 0; k < len; k++) {
            const c = s.at + (s.dir === 0 ? k : 10 * k)
            if (c >= 0 && c < 100) out.push(c)
        }
        return out
    }
    // The ships to draw: at most 10, whatever the view holds.
    function fleet() { return v && Array.isArray(v.ships) ? v.ships.slice(0, 10) : [] }
    function shipAt(n) {
        const ships = fleet()
        for (let i = 0; i < ships.length; i++) if (shipCells(ships[i]).indexOf(n) >= 0) return i
        return -1
    }
    function list(a) {
        if (!a || a.length === 0) return "none"
        return a.join(" ")
    }
    function linkText() {
        if (!lk) return ""
        if (lk.state === "away") return together ? "" : "The other player is gone for now."
        if (lk.pending) return "Sending your move …"
        if (lk.trying) return "The room does not answer. Trying again."
        return ""
    }
    // The game's own line names nobody ("Their turn."); at a together table it names the other person (no
    // pronouns), and an ended table leaves the line to the end card.
    function gameText() {
        const s = v && v.status ? v.status : ""
        if (!together) return s
        if (lk.state === "ended") return ""
        if (s === "Their turn.") return other + "'s turn."
        return s.replace(/[Tt]he other player/g, other).replace("their grid", other + "'s grid")
            .replace("their whole fleet", other + "'s whole fleet").replace(/^They /, other + " ")
    }

    Bar {
        id: bar
        app: page.app; title: "Sea battle"; width: parent.width
        status: page.linkText() !== "" ? page.linkText() : page.gameText()
        Btn { u: page.u; quiet: true; text: "Code"; visible: !!page.lk && linkCard.hidden && page.lk.state === "waiting"; onClicked: linkCard.hidden = false }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.togetherLive; onClicked: newSheet.open() }
        // The name band (in the bar at a table of two tablets): the turn while shooting, the fleets while placing.
        turn: page.phase === "play" && page.v && page.lk ? (page.v.myTurn ? page.lk.seat : 1 - page.lk.seat) : -1
        bandText: page.phase === "place" || page.phase === "wait"
            ? (page.v && page.v.theyReady ? page.other + " is ready" : page.other + " places a fleet") : ""
    }

    // One grid with its letters and numbers. `mine` draws my ships and their shots; else my shots at them.
    component Sea: Item {
        id: sea
        property var pg
        property bool mine: false
        property int cell: 60
        property var cells: []
        property var marks: []    // the last shots, drawn on yellow with a frame
        readonly property int edge: Math.round(cell * 0.6)
        readonly property int side: 10 * cell
        width: edge + side + Theme.outline; height: edge + side + Theme.outline
        // Columns A to J, rows 1 to 10.
        Repeater {
            model: 10
            Label {
                x: sea.edge + index * sea.cell; width: sea.cell; height: sea.edge
                horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                font.pixelSize: Math.round(Math.min(Theme.body * sea.pg.u, sea.cell * 0.5))
                text: "ABCDEFGHIJ".charAt(index)
            }
        }
        Repeater {
            model: 10
            Label {
                y: sea.edge + index * sea.cell; height: sea.cell; width: sea.edge - Math.round(6 * sea.pg.u)
                horizontalAlignment: Text.AlignRight; verticalAlignment: Text.AlignVCenter
                font.pixelSize: Math.round(Math.min(Theme.body * sea.pg.u, sea.cell * 0.5))
                text: String(index + 1)
            }
        }
        Rectangle {
            id: water
            x: sea.edge; y: sea.edge
            width: sea.side + Theme.outline; height: width
            color: Theme.paper
            radius: Math.round(12 * sea.pg.u); antialiasing: true
            clip: false
            // Cell fills: hits, known water, ships not found, the last shots.
            Repeater {
                model: 100
                Item {
                    readonly property int c: sea.cells && sea.cells.length === 100 ? sea.cells[index] : 0
                    readonly property bool hit: sea.mine ? c === 3 || c === 4 : c === 2 || c === 3
                    readonly property bool sunk: sea.mine ? c === 4 : c === 3
                    readonly property bool miss: sea.mine ? c === 2 : c === 1
                    x: Theme.outline / 2 + (index % 10) * sea.cell; y: Theme.outline / 2 + Math.floor(index / 10) * sea.cell
                    width: sea.cell; height: sea.cell
                    // Fill: known water light grey, a ship never found mid grey with a frame, a hit light red.
                    Rectangle {
                        anchors.fill: parent; anchors.margins: Math.max(2, Math.round(sea.cell * 0.04))
                        radius: Math.round(sea.cell * 0.12); antialiasing: true
                        visible: color !== Theme.paper
                        color: !sea.mine && parent.c === 4 ? Theme.grey1
                            : !sea.mine && parent.c === 5 ? Theme.grey2
                            : parent.hit && !parent.sunk && !sea.mine ? Theme.badFill : Theme.paper
                        border.width: !sea.mine && parent.c === 5 ? Theme.line : 0
                        border.color: Theme.ink
                    }
                }
            }
            // Grid lines on whole pixels.
            Repeater {
                model: 9
                Rectangle { x: Theme.outline / 2 + (index + 1) * sea.cell - Math.floor(Theme.line / 2); y: 0; width: Theme.line; height: water.height; color: Theme.grey2 }
            }
            Repeater {
                model: 9
                Rectangle { y: Theme.outline / 2 + (index + 1) * sea.cell - Math.floor(Theme.line / 2); x: 0; height: Theme.line; width: water.width; color: Theme.grey2 }
            }
            // My ships: a rounded bar each; a sunk one has a heavy red frame.
            Repeater {
                id: rep1; readonly property var items: sea.mine ? sea.pg.fleet() : []
                model: items.length
                Rectangle {
                    readonly property var modelData: rep1.items[index]
                    readonly property int len: Math.max(1, Math.min(modelData.len, 5))
                    visible: modelData.at >= 0 && modelData.at < 100 && !(sea.pg.dragShip === index && sea.pg.dragFromGrid)
                    readonly property int inset: Math.max(4, Math.round(sea.cell * 0.1))
                    x: Theme.outline / 2 + (modelData.at % 10) * sea.cell + inset
                    y: Theme.outline / 2 + Math.floor(modelData.at / 10) * sea.cell + inset
                    width: (modelData.dir === 0 ? len : 1) * sea.cell - 2 * inset
                    height: (modelData.dir === 1 ? len : 1) * sea.cell - 2 * inset
                    radius: Math.round(sea.cell * 0.3); antialiasing: true
                    color: modelData.sunk ? Theme.badFill : Theme.player2Fill
                    border.width: modelData.sunk ? Math.max(6, Math.round(10 * sea.pg.u)) : Theme.outline
                    border.color: modelData.sunk ? Theme.bad : sea.pg.chosenOnGrid === index ? (sea.pg.app.calm ? Theme.select : Theme.pressed) : Theme.ink
                }
            }
            // Their sunk ships: a heavy frame round each run of sunk cells.
            Repeater {
                id: rep2; readonly property var items: !sea.mine ? sea.pg.sunkRuns(sea.cells) : []
                model: items.length
                Rectangle {
                    readonly property var modelData: rep2.items[index]
                    readonly property int inset: Math.max(3, Math.round(sea.cell * 0.06))
                    x: Theme.outline / 2 + (modelData.at % 10) * sea.cell + inset
                    y: Theme.outline / 2 + Math.floor(modelData.at / 10) * sea.cell + inset
                    width: (modelData.dir === 0 ? modelData.len : 1) * sea.cell - 2 * inset
                    height: (modelData.dir === 1 ? modelData.len : 1) * sea.cell - 2 * inset
                    radius: Math.round(sea.cell * 0.3); antialiasing: true
                    color: Theme.badFill
                    border.width: Math.max(6, Math.round(10 * sea.pg.u)); border.color: Theme.bad
                }
            }
            // Signs: a dot for a miss, a cross for a hit.
            Repeater {
                model: 100
                Item {
                    readonly property int c: sea.cells && sea.cells.length === 100 ? sea.cells[index] : 0
                    readonly property bool hit: sea.mine ? c === 3 || c === 4 : c === 2 || c === 3
                    readonly property bool miss: sea.mine ? c === 2 : c === 1
                    readonly property bool last: sea.marks && sea.marks.indexOf(index) >= 0
                    x: Theme.outline / 2 + (index % 10) * sea.cell; y: Theme.outline / 2 + Math.floor(index / 10) * sea.cell
                    width: sea.cell; height: sea.cell
                    // The last shots: yellow with a black frame, under the dot or cross.
                    Rectangle {
                        visible: parent.last
                        anchors.fill: parent; anchors.margins: Math.max(3, Math.round(sea.cell * 0.14))
                        radius: Math.round(sea.cell * 0.14); antialiasing: true
                        color: sea.pg.app.calm ? Theme.lastFill : Theme.paper
                        border.width: Math.max(2, Math.round(4 * sea.pg.u)); border.color: Theme.ink
                    }
                    Rectangle {
                        visible: parent.miss
                        width: Math.max(8, Math.round(sea.cell * 0.22)); height: width; radius: width / 2; antialiasing: true
                        x: Math.round((sea.cell - width) / 2); y: x
                        color: Theme.ink
                    }
                    Label {
                        visible: parent.hit
                        anchors.fill: parent
                        horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                        font.bold: true; font.pixelSize: Math.round(sea.cell * 0.8)
                        color: sea.pg.app.calm ? Theme.bad : Theme.pressed
                        text: "×"
                    }
                }
            }
            // The frame of the grid on top, so nothing square pokes into its round corners.
            Rectangle {
                anchors.fill: parent
                color: "transparent"
                radius: water.radius; antialiasing: true
                border.width: Theme.outline; border.color: Theme.ink
            }
        }
    }

    // Runs of sunk cells on their grid, as {at, len, dir}: each sunk ship once.
    function sunkRuns(cells) {
        const out = []
        if (!cells || cells.length !== 100) return out
        const done = {}
        for (let n = 0; n < 100; n++) {
            if (cells[n] !== 3 || done[n]) continue
            let len = 1, dir = 0
            if (n % 10 < 9 && cells[n + 1] === 3) { while (n % 10 + len < 10 && cells[n + len] === 3) len++; dir = 0 }
            else { while (n + 10 * len < 100 && cells[n + 10 * len] === 3) len++; dir = 1 }
            for (let k = 0; k < len; k++) done[n + (dir === 0 ? k : 10 * k)] = true
            out.push({ at: n, len: len, dir: dir })
        }
        return out
    }
    property int chosenOnGrid: -1

    // The big grid.
    Sea {
        id: big
        pg: page
        visible: page.phase !== ""
        mine: page.placing
        cell: page.bigCell
        cells: !page.v ? [] : page.placing ? page.v.mine : page.v.theirs
        marks: !page.v ? [] : page.placing ? [] : page.v.lastOut >= 0 ? [page.v.lastOut] : []
        x: page.land ? page.gap : Math.round((page.width - width) / 2)
        y: page.topY + page.gap
        // The cell under the finger, black at once.
        Rectangle {
            id: aim
            visible: shoot.pressed && shoot.cellNow >= 0
            x: big.edge + Theme.outline / 2 + (shoot.cellNow % 10) * big.cell
            y: big.edge + Theme.outline / 2 + Math.floor(shoot.cellNow / 10) * big.cell
            width: big.cell; height: big.cell
            radius: Math.round(big.cell * 0.12); antialiasing: true
            color: "transparent"; border.width: Math.max(5, Math.round(8 * page.u)); border.color: Theme.pressed
        }
        MouseArea {
            id: shoot
            x: big.edge; y: big.edge; width: big.side; height: big.side
            enabled: page.canShoot || page.canPlace
            readonly property int cellNow: page.cellOf(mouseX, mouseY, big.cell)
            property int pressedShip: -1
            property real downX: 0
            property real downY: 0
            onPressed: (m) => {
                downX = m.x; downY = m.y; pressedShip = -1
                if (!page.canPlace) return
                const n = page.cellOf(m.x, m.y, big.cell)
                pressedShip = page.shipAt(n)
                page.chosenOnGrid = pressedShip
            }
            onPositionChanged: (m) => {
                if (pressedShip < 0 || page.dragShip >= 0) return
                if (Math.abs(m.x - downX) + Math.abs(m.y - downY) < big.cell * 0.4) return
                // Pick the ship up: it follows the finger by its first cell.
                const s = page.v.ships[pressedShip]
                page.dragGrab = page.shipCells(s).indexOf(page.cellOf(downX, downY, big.cell))
                page.dragShip = pressedShip; page.dragDir = s.dir; page.dragFromGrid = true
                page.chosen = -1
            }
            onReleased: (m) => {
                const n = page.cellOf(m.x, m.y, big.cell)
                page.chosenOnGrid = -1
                if (page.dragShip >= 0) { page.drop(mapToItem(page, m.x, m.y)); return }
                if (page.canShoot) {
                    if (n >= 0 && page.v.theirs[n] === 0) page.app.act({ shot: n })
                    else if (n >= 0) page.app.notice(page.v.theirs[n] === 4 ? "That cell is known water: no ship can be there." : "You shot there already.")
                    return
                }
                if (!page.canPlace || n < 0) return
                if (pressedShip >= 0 && page.chosen < 0) { page.app.act({ turn: pressedShip }); return }
                if (page.chosen >= 0) {
                    const s = page.v.ships[page.chosen]
                    page.app.act({ place: { ship: page.chosen, at: n, dir: s.at >= 0 ? s.dir : 0 } })
                    page.chosen = -1
                }
            }
            onCanceled: { page.chosenOnGrid = -1; page.dragShip = -1 }
        }
    }

    function cellOf(x, y, cell) {
        const c = Math.floor((x - Theme.outline / 2) / cell), r = Math.floor((y - Theme.outline / 2) / cell)
        return c >= 0 && c < 10 && r >= 0 && r < 10 ? r * 10 + c : -1
    }
    // A dragged ship lands with the cell the finger holds under the finger; off the grid it goes back to the tray.
    function drop(p) {
        const i = dragShip, fromGrid = dragFromGrid
        dragShip = -1; dragFromGrid = false
        const q = mapToItem(big, p.x, p.y)
        const n = cellOf(q.x - big.edge, q.y - big.edge, big.cell)
        const at = n < 0 ? -1 : dragDir === 0 ? n - dragGrab : n - 10 * dragGrab
        if (n >= 0 && at >= 0 && (dragDir === 1 || Math.floor(at / 10) === Math.floor(n / 10))) {
            app.act({ place: { ship: i, at: at, dir: dragDir } })
        } else if (n >= 0) {
            app.notice("No room there: the ship runs off the grid.")
        } else if (fromGrid) {
            app.act({ lift: i })
        }
    }

    // The tray, the fleets left and the buttons: beside the big grid on its side, under it upright.
    Item {
        id: side
        visible: page.phase !== ""
        x: page.land ? big.x + big.width + page.gap : page.gap
        y: page.land ? page.topY + page.gap : big.y + big.height + page.gap
        width: page.land ? page.width - x - page.gap : page.width - 2 * page.gap
        height: page.height - y - page.gap

        // Placing: the ships not yet on the grid; drag one, or tap it and then a cell.
        Column {
            visible: page.placing
            width: parent.width
            spacing: Math.round(24 * page.u)
            Label {
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * page.u)
                text: page.phase === "wait" ? "Your fleet is ready." : "Your ships. Drag one onto the grid, or tap it and then a cell. Tap a placed ship to turn it."
            }
            Flow {
                id: tray
                width: parent.width
                spacing: Math.round(24 * page.u)
                visible: page.phase === "place"
                Repeater {
                    id: rep3; readonly property var items: page.fleet()
                    model: items.length
                    Rectangle {
                        readonly property var modelData: rep3.items[index]
                        // A ship on its way to the grid stays in the tray, drawn as an outline, so the drag keeps its finger.
                        readonly property bool away: page.dragShip === index
                        visible: modelData.at < 0
                        width: visible ? Math.max(1, Math.min(modelData.len, 5)) * page.trayCell : 0
                        height: visible ? page.trayCell : 0
                        radius: Math.round(page.trayCell * 0.3); antialiasing: true
                        color: away ? Theme.paper : page.chosen === index && page.app.calm ? Theme.selectFill : Theme.player2Fill
                        border.width: page.chosen === index ? Math.max(6, Math.round(10 * page.u)) : Theme.outline
                        border.color: page.chosen === index ? (page.app.calm ? Theme.select : Theme.pressed) : Theme.ink
                        MouseArea {
                            anchors.fill: parent
                            anchors.margins: -Math.round(10 * page.u)
                            enabled: page.canPlace
                            property real downX: 0
                            property real downY: 0
                            onPressed: (m) => { downX = m.x; downY = m.y }
                            onPositionChanged: (m) => {
                                const p = mapToItem(page, m.x, m.y)
                                if (page.dragShip < 0 && Math.abs(m.x - downX) + Math.abs(m.y - downY) > page.trayCell * 0.4) {
                                    page.dragGrab = Math.max(0, Math.min(modelData.len - 1, Math.floor(downX / page.trayCell)))
                                    page.dragShip = index; page.dragDir = 0; page.dragFromGrid = false; page.chosen = -1
                                }
                                if (page.dragShip === index) { page.dragX = p.x; page.dragY = p.y }
                            }
                            onReleased: (m) => {
                                if (page.dragShip === index) { page.drop(mapToItem(page, m.x, m.y)); return }
                                page.chosen = page.chosen === index ? -1 : index
                            }
                            onCanceled: if (page.dragShip === index) page.dragShip = -1
                        }
                    }
                }
            }
            Flow {
                width: parent.width
                spacing: Math.round(16 * page.u)
                Btn { u: page.u; text: "Random fleet"; enabled: page.canPlace; onClicked: { page.chosen = -1; page.app.act({ random: true }) } }
                Btn { u: page.u; quiet: true; text: "Clear"; enabled: page.canPlace; onClicked: { page.chosen = -1; page.app.act({ clear: true }) } }
                Btn {
                    u: page.u; text: "Ready"; strong: enabled
                    enabled: page.canPlace && !!page.v && page.v.ships.every(s => s.at >= 0)
                    onClicked: page.app.act({ ready: true })
                }
            }
            Label {
                width: parent.width; wrapMode: Text.Wrap
                visible: !!page.lk && page.lk.state === "play" && !page.together
                font.pixelSize: Math.round(Theme.body * page.u)
                text: (page.together ? page.other : "The other player") + (page.v && page.v.theyReady ? " is ready." : " places a fleet.")
            }
        }

        // In play: my grid small, the fleets left, and the score.
        Sea {
            id: small
        pg: page
            visible: !page.placing
            mine: true
            cell: page.smallCell
            cells: page.v && page.v.mine ? page.v.mine : []
            marks: page.v && page.v.lastIn ? page.v.lastIn : []
        }
        Column {
            visible: !page.placing
            x: page.land ? 0 : small.width + page.gap
            y: page.land ? small.height + page.gap : 0
            width: page.land ? parent.width : parent.width - x
            spacing: Math.round(18 * page.u)
            Label { width: parent.width; wrapMode: Text.Wrap; font.bold: true; font.pixelSize: Math.round(Theme.body * page.u); text: "Your fleet is on the small grid." }
            Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u); text: (page.together ? page.other + "'s" : "Their") + " ships afloat: " + page.list(page.v ? page.v.left : []) }
            Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u); text: "Your ships afloat: " + page.list(page.v ? page.v.myLeft : []) }
            Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u); text: "Your shots: " + (page.v ? page.v.shots : 0) }
            Label {
                width: parent.width; wrapMode: Text.Wrap
                visible: !!page.v && !!page.v.score && (page.v.score[0] + page.v.score[1]) > 0 && !page.together
                font.pixelSize: Math.round(Theme.body * page.u)
                text: page.v && page.v.score ? "Rounds won: you " + page.v.score[0] + ", " + (page.v.mode === "tablet" ? "the tablet " : "they ") + page.v.score[1] : ""
            }
            Label {
                width: parent.width; wrapMode: Text.Wrap
                visible: !!page.lk && page.lk.note !== ""
                font.pixelSize: Math.round(Theme.body * page.u)
                text: page.lk ? page.lk.note : ""
            }
        }
    }

    // The ship under the finger while it is dragged: black, drawn fast.
    Rectangle {
        visible: page.dragShip >= 0 && page.v && page.v.ships
        readonly property int len: visible && page.dragShip < page.fleet().length ? Math.max(1, Math.min(page.fleet()[page.dragShip].len, 5)) : 1
        x: Math.round(page.dragX - big.cell / 2 - (page.dragDir === 0 ? page.dragGrab * big.cell : 0))
        y: Math.round(page.dragY - big.cell / 2 - (page.dragDir === 1 ? page.dragGrab * big.cell : 0))
        width: (page.dragDir === 0 ? len : 1) * big.cell; height: (page.dragDir === 1 ? len : 1) * big.cell
        radius: Math.round(big.cell * 0.3); antialiasing: true
        color: "transparent"; border.width: Math.max(6, Math.round(10 * page.u)); border.color: Theme.pressed
        z: 20
    }
    // A grid drag moves the ghost too.
    Connections {
        target: shoot
        function onPositionChanged(m) {
            if (page.dragShip >= 0 && page.dragFromGrid) {
                const p = shoot.mapToItem(page, m.x, m.y)
                page.dragX = p.x; page.dragY = p.y
            }
        }
    }

    // A linked game that is not playing yet, or no longer: a card over the board (shell/LinkCard.qml).
    LinkCard {
        id: linkCard
        app: page.app
        game: "Sea battle"
        waitButton: page.lk && page.lk.state === "away" ? "Wait" : "Place my fleet"
        joinHint: "On a second tablet: Sea battle, New, With a code, Type a code. In a browser: open the address, then type the code."
        showAddress: true
        onNewGame: newSheet.open()
    }

    EndCard {
        app: page.app
        result: !page.v || page.phase !== "over" || (page.lk && page.lk.state === "ended") ? "" : page.v.result || ""
        together: page.together
        winWord: "You win"
        lossWord: page.together ? page.other + " wins" : page.v && page.v.mode === "tablet" ? "The tablet wins" : "They win"
        text: !page.v ? "" : page.together ? "Your shots: " + page.v.shots + ". Rounds: " + page.lk.names[page.lk.seat] + " "
              + page.lk.wins[page.lk.seat] + ", " + page.other + " " + page.lk.wins[1 - page.lk.seat] + "."
            : "Your shots: " + page.v.shots + "." + (page.v.theyAgain && !page.v.again ? " The other player wants another round."
                : page.v.again && !page.v.theyAgain ? " Waiting for the other player." : "")
        againWaits: !page.together && !!page.v && !!page.v.again && !page.v.theyAgain
        onAgain: {
            // "Try level N?" (shell/EndCard.qml): a new round at that level; app.newGame puts the level in.
            if (page.app.nextLevel > 0) page.app.newGame({ mode: "tablet" })
            else page.app.act({ again: true })
        }
    }

    // New: "Who plays?" and the level against the tablet (shell/WhoSheet.qml); two tablets through the lobby,
    // or with a code for a browser or a tablet outside the lobby.
    WhoSheet {
        id: newSheet
        app: page.app; game: "seabattle"; lk: page.lk
        current: page.v && page.v.mode === "tablet" ? "tablet" : ""
        onStart: (way) => page.app.play("tablet", { mode: "tablet", level: lv.value })
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level"; value: page.v && page.v.level ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"]] }
    }
}
