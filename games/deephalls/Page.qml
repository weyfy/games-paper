import QtQuick
import "../../shell"

// Deep halls: one level of the dungeon fills the screen, 18 by 20 tiles. Upright, the map sits under the top
// bar with the hero's line and the buttons below it; on its side the map is on the left and the hero's line,
// the foes in sight and the log are on the right. Tap a tile next to the hero to step or strike; tap a far
// tile to walk there. A long press, or Look and a tap, names a tile. Each tile repaints only when its code
// changes. Nothing runs between taps: no timer, no animation.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int cols: v ? v.w : 18
    readonly property int rows: v ? v.h : 20
    readonly property int m: Math.round(24 * u)

    // The tile size: whole pixels, as large as the screen allows.
    readonly property int panelMin: Math.round(250 * u)
    readonly property int t: land ? Math.min(Math.floor((height - bar.height - 2 * m) / rows), Math.floor(width * 0.62 / cols))
        : Math.min(Math.floor(width / cols), Math.floor((height - bar.height - panelMin) / rows))
    readonly property int mapX: land ? m : Math.floor((width - cols * t) / 2)
    readonly property int mapY: land ? bar.height + m : bar.height
    readonly property int sideX: land ? mapX + cols * t + 2 * m : m
    readonly property int sideW: land ? width - sideX - m : width - 2 * m

    property bool looking: false  // Look pressed: the next tap names a tile
    property int lookAt: -1       // the named tile
    property int down: -1         // the pressed tile
    onVChanged: { lookAt = -1; down = -1 }

    readonly property var thingNames: ({ "!": "A healing draught. Walk onto it to pick it up.",
        "?": "A spark scroll. Read it to strike the nearest foe in sight for 6.",
        "=": "A light scroll. Read it to see the whole level and its traps.",
        "/": "A blade. Walk onto it: your blow takes one more.",
        "]": "A shield. Walk onto it: you are harder to hit.",
        "$": "Gold. Walk onto it to take it.",
        "*": "The heart stone. Walk onto it to win." })
    readonly property var groundNames: ({ "#": "A wall.", ".": "Floor.", "+": "A closed door. Walk into it to open it.",
        "'": "An open door. Step through it straight, not on a slant.",
        ">": "Stairs down. Stand on them and tap yourself, or press Go down.",
        "~": "Deep water. You can not swim; walk round it.", "^": "A spike trap you found. Walking on it hurts." })

    function describe(i) {
        if (!v || i < 0) return ""
        const c = v.cells[i]
        if (c.charAt(0) === " ") return "You have not seen this place yet."
        const x = i % cols, y = Math.floor(i / cols)
        let s = ""
        const th = c.charAt(2)
        if (th === "@") {
            s = "You, the " + v.heroName.toLowerCase() + ". Health " + v.hp + " of " + v.maxHp + ", blow " + v.harm + "."
        } else if (th !== " ") {
            for (const f of v.foes) {
                if (f.x === x && f.y === y)
                    s = ("aeiou".indexOf(f.name.charAt(0)) >= 0 ? "An " : "A ") + f.name + ", " + (f.awake ? "awake" : "asleep") + ". Health " + f.hp + " of " + f.max + ". Its blow takes " + f.harm + "."
            }
            if (s === "") s = thingNames[th] || ""
        }
        if (s === "" || th === "@") s += (s === "" ? "" : " ") + (groundNames[c.charAt(0)] || "")
        if (c.charAt(3) === "x") s += " A foe stood here before your last move."
        if (c.charAt(1) === "r") s += " You remember this; you do not see it now."
        return s
    }

    function tap(i) {
        if (!v || v.over !== "") return
        if (looking) { looking = false; lookAt = i; return }
        app.act({ go: [i % cols, Math.floor(i / cols)] })
    }

    Bar {
        id: bar
        app: page.app; title: "Deep halls"; width: parent.width
        status: page.lookAt >= 0 ? page.describe(page.lookAt) : page.looking ? "Tap a tile to name it." : page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "Hall"; onClicked: hall.open() }
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.start() }
    }

    // The map: one tile drawing per place. A tile repaints only when its code changes.
    Item {
        id: map
        x: page.mapX; y: page.mapY
        width: page.cols * page.t; height: page.rows * page.t
        Repeater {
            model: page.cols * page.rows
            Tile {
                x: (index % page.cols) * page.t; y: Math.floor(index / page.cols) * page.t
                width: page.t; height: page.t
                code: page.v ? page.v.cells[index] : "    "
                hero: page.v ? page.v.hero : "soldier"
            }
        }
        // The pressed tile and the named tile: a frame on whole pixels.
        Rectangle {
            visible: page.down >= 0 || page.lookAt >= 0
            readonly property int at: page.down >= 0 ? page.down : page.lookAt
            x: (at % page.cols) * page.t; y: Math.floor(at / page.cols) * page.t
            width: page.t; height: page.t
            radius: Math.round(page.t * 0.12); antialiasing: true
            color: "transparent"; border.width: Theme.outline + 2
            border.color: page.down >= 0 ? Theme.pressed : Theme.select
        }
        Rectangle { anchors.fill: parent; color: "transparent"; border.width: Theme.line; border.color: Theme.ink }
        // A tap lands on the tile under the finger; the tiles are smaller than a finger, so the nearest one wins.
        MouseArea {
            anchors.fill: parent
            enabled: !!page.v && page.v.over === ""
            pressAndHoldInterval: 600
            function cell(mx, my) {
                const cx = Math.max(0, Math.min(page.cols - 1, Math.floor(mx / page.t)))
                const cy = Math.max(0, Math.min(page.rows - 1, Math.floor(my / page.t)))
                return cy * page.cols + cx
            }
            property bool held: false
            onPressed: (e) => { held = false; page.down = cell(e.x, e.y) }
            onCanceled: page.down = -1
            onPressAndHold: (e) => { held = true; page.down = -1; page.looking = false; page.lookAt = cell(e.x, e.y) }
            onReleased: page.down = -1
            onClicked: (e) => { if (!held) page.tap(cell(e.x, e.y)) }
        }
    }

    // The hero's line: health (red), depth, gold, blow and guard; then the buttons.
    Column {
        id: side
        x: page.sideX
        y: page.land ? page.mapY : page.mapY + map.height + Math.round(16 * page.u)
        width: page.sideW
        spacing: Math.round((page.land ? 28 : 14) * page.u)
        readonly property int icon: Math.round(56 * page.u)
        Flow {
            width: parent.width
            spacing: Math.round(28 * page.u)
            Row {
                spacing: Math.round(10 * page.u)
                Tile { width: side.icon; height: side.icon; code: "  & " }
                Rectangle { // the health bar: red with colour, dark grey without; the numbers beside it
                    anchors.verticalCenter: parent.verticalCenter
                    width: Math.round(220 * page.u); height: Math.round(30 * page.u)
                    radius: Math.round(8 * page.u); antialiasing: true
                    color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
                    Rectangle {
                        x: Theme.line; y: Theme.line; height: parent.height - 2 * Theme.line
                        width: page.v ? Math.round((parent.width - 2 * Theme.line) * page.v.hp / page.v.maxHp) : 0
                        radius: Math.round(6 * page.u); antialiasing: true
                        color: Theme.on ? Theme.red : Theme.grey3
                    }
                }
                Label { anchors.verticalCenter: parent.verticalCenter; font.pixelSize: Math.round(Theme.body * page.u); font.bold: true; text: page.v ? page.v.hp + " of " + page.v.maxHp : "" }
            }
            Row {
                spacing: Math.round(10 * page.u)
                Tile { width: side.icon; height: side.icon; code: ">v  " }
                Label { anchors.verticalCenter: parent.verticalCenter; font.pixelSize: Math.round(Theme.body * page.u); text: page.v ? "Depth " + page.v.depth + " of " + page.v.depths : "" }
            }
            Row {
                spacing: Math.round(10 * page.u)
                Tile { width: side.icon; height: side.icon; code: " v$ " }
                Label { anchors.verticalCenter: parent.verticalCenter; font.pixelSize: Math.round(Theme.body * page.u); text: page.v ? String(page.v.gold) : "" }
            }
            Label {
                visible: page.land
                height: side.icon; verticalAlignment: Text.AlignVCenter
                font.pixelSize: Math.round(Theme.body * page.u)
                text: page.v ? "Blow " + page.v.harm + ", might " + page.v.might + ", guard " + page.v.guard : ""
            }
        }
        Flow {
            width: parent.width
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; text: "Go down"; strong: true; visible: !!page.v && page.v.onStairs && page.v.over === ""; onClicked: page.app.act({ down: true }) }
            Btn { u: page.u; quiet: true; text: "Look"; on: page.looking; onClicked: { page.lookAt = -1; page.looking = !page.looking } }
            Btn { u: page.u; quiet: true; text: "Pack " + (page.v ? page.v.packN : 0); onClicked: pack.open() }
            Btn { u: page.u; quiet: true; text: "Rest"; enabled: !!page.v && page.v.canRest; onClicked: page.app.act({ rest: true }) }
            Btn { u: page.u; quiet: true; text: "Wait"; enabled: !!page.v && page.v.over === ""; onClicked: page.app.act({ go: [page.v.x, page.v.y] }) }
            Btn { u: page.u; quiet: true; text: "Signs"; onClicked: signs.open() }
        }
        // On its side: the foes in sight and the log.
        Label { visible: page.land; font.pixelSize: Math.round(Theme.body * page.u); font.bold: true; text: page.v && page.v.foes.length > 0 ? "In sight" : "No foe in sight" }
        Repeater {
            id: rep1; readonly property var items: page.land && page.v ? page.v.foes : []
            model: items.length
            Row {
                readonly property var modelData: rep1.items[index]
                spacing: Math.round(14 * page.u)
                Tile { width: side.icon; height: side.icon; code: " v" + String.fromCharCode((modelData.awake ? 65 : 97) + ["mite", "moth", "lump", "hound", "beetle", "eel", "owl", "keeper"].indexOf(modelData.kind)) + " " }
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    font.pixelSize: Math.round(Theme.small * page.u)
                    text: modelData.name + (modelData.awake ? "" : ", asleep") + ": health " + modelData.hp + " of " + modelData.max + ", blow " + modelData.harm
                }
            }
        }
        Rectangle { visible: page.land; width: parent.width; height: Theme.line; color: Theme.grey2 }
        Repeater {
            id: rep2; readonly property var items: page.land && page.v ? page.v.log.slice().reverse() : []
            model: items.length
            Label {
                readonly property var modelData: rep2.items[index]
                width: side.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.small * page.u); font.bold: index === 0
                text: modelData
            }
        }
    }

    EndCard {
        app: page.app
        result: !page.v ? "" : page.v.over === "win" ? "win" : page.v.over === "loss" ? "loss" : ""
        winWord: "The heart stone is yours"
        lossWord: "Your run is over"
        text: page.v ? page.v.story : ""
        onAgain: page.app.act({ again: { hero: page.v.hero, diff: page.v.diff } })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New dungeon"
        okText: pad.value !== "" ? "Dungeon " + pad.value : "A new dungeon"
        function start() {
            pad.value = ""
            heroChoice.value = page.v ? page.v.hero : "soldier"
            diffChoice.value = page.v ? page.v.diff : 0
            open()
        }
        onOk: {
            const o = { hero: heroChoice.value, diff: diffChoice.value }
            if (pad.value !== "") o.seed = Number(pad.value)
            page.app.act({ again: o })
        }
        Choice {
            id: heroChoice
            u: page.u; width: parent.width; title: "Hero"
            options: page.v ? page.v.heroes.map(h => [h.id, h.name]) : []
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.small * page.u)
            text: { if (!page.v) return ""; for (const h of page.v.heroes) if (h.id === heroChoice.value) return h.about; return "" }
        }
        Choice {
            id: diffChoice
            u: page.u; width: parent.width; title: "Danger"
            options: [[0, "Easy: for a first run"], [1, "Normal"], [2, "Hard"]]
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.small * page.u)
            text: "This is dungeon " + (page.v ? page.v.seed : "") + ". Type its number to walk the same halls again, or a friend's number. Leave it empty for a new one."
        }
        Btn { u: page.u; text: "Same dungeon again"; onClicked: pad.value = page.v ? String(page.v.seed) : "" }
        NumberPad { id: pad; u: page.u; width: parent.width; title: "Dungeon number" }
    }

    Sheet {
        id: pack
        app: page.app; title: "Your pack"; okText: "Close"
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: page.v ? "You carry " + page.v.packN + " of 8 things." + (page.v.packN === 0 ? " Walk onto a draught or a scroll to pick it up." : "") : ""
        }
        Repeater {
            id: rep3; readonly property var items: page.v ? page.v.pack : []
            model: items.length
            Row {
                readonly property var modelData: rep3.items[index]
                spacing: Math.round(20 * page.u)
                Tile { width: Math.round(96 * page.u); height: width; code: " v" + ({ potion: "!", spark: "?", light: "=" })[modelData.kind] + " " }
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    width: Math.round(560 * page.u); wrapMode: Text.Wrap
                    font.pixelSize: Math.round(Theme.body * page.u)
                    text: modelData.n + " × " + modelData.name
                }
                Btn {
                    anchors.verticalCenter: parent.verticalCenter
                    u: page.u; text: modelData.kind === "potion" ? "Drink" : "Read"
                    enabled: !!page.v && page.v.over === "" && (modelData.kind !== "potion" || page.v.hp < page.v.maxHp)
                        && (modelData.kind !== "spark" || page.v.foes.length > 0)
                    onClicked: { pack.visible = false; page.app.act({ use: modelData.kind }) }
                }
            }
        }
    }

    // Every sign of the map with its drawing and its name.
    Sheet {
        id: signs
        app: page.app; title: "Signs"; okText: "Close"
        Grid {
            columns: 2
            columnSpacing: Math.round(30 * page.u); rowSpacing: Math.round(10 * page.u)
            Repeater {
                model: [["  @ ", "You"], ["#v  ", "Wall"], ["+v  ", "Closed door"], ["'v  ", "Open door"],
                    [">v  ", "Stairs down"], ["~v  ", "Deep water"], ["^v  ", "Spike trap"], [".r  ", "Remembered floor"],
                    [".v x", "A foe stood here"], [" va ", "Cellar mite, asleep"], [" vB ", "Ash moth"], [" vC ", "Mud lump"],
                    [" vD ", "Rib hound"], [" vE ", "Slate beetle"], [" vF ", "Pit eel"], [" vG ", "Gloom owl"],
                    [" vH ", "Deep keeper"], [" v! ", "Healing draught"], [" v? ", "Spark scroll"], [" v= ", "Light scroll"],
                    [" v/ ", "Blade"], [" v] ", "Shield"], [" v$ ", "Gold"], [" v* ", "Heart stone"]]
                Row {
                    spacing: Math.round(14 * page.u)
                    Rectangle {
                        width: Math.round(76 * page.u); height: width; color: "transparent"
                        border.width: Theme.line; border.color: Theme.grey2
                        Tile { anchors.fill: parent; anchors.margins: Theme.line; code: modelData[0]; hero: page.v ? page.v.hero : "soldier" }
                    }
                    Label { anchors.verticalCenter: parent.verticalCenter; width: Math.round(430 * page.u); font.pixelSize: Math.round(Theme.small * page.u); text: modelData[1] }
                }
            }
        }
    }

    Sheet {
        id: hall
        app: page.app; title: "Hall of the last runs"; okText: "Close"
        Label {
            visible: !page.v || page.v.hall.length === 0
            font.pixelSize: Math.round(Theme.body * page.u); text: "No run has ended yet."
        }
        Repeater {
            id: rep4; readonly property var items: page.v ? page.v.hall : []
            model: items.length
            Row {
                readonly property var modelData: rep4.items[index]
                spacing: Math.round(20 * page.u)
                Rectangle {
                    width: Math.round(56 * page.u); height: width; radius: width / 2; antialiasing: true
                    color: modelData.won ? Theme.goodFill : Theme.badFill; border.width: Theme.outline; border.color: Theme.ink
                    Label { anchors.centerIn: parent; font.bold: true; font.pixelSize: Math.round(Theme.body * page.u); text: modelData.won ? "✓" : "✗" }
                }
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    width: parent.parent.width - Math.round(80 * page.u); wrapMode: Text.Wrap
                    font.pixelSize: Math.round(Theme.body * page.u)
                    text: "Dungeon " + modelData.seed + ", " + modelData.hero + ", " + ["easy", "normal", "hard"][modelData.diff] + ": "
                        + (modelData.won ? "won" : "fell on depth " + modelData.depth + " to " + modelData.cause) + ", " + modelData.turns + " turns"
                }
            }
        }
    }
}
