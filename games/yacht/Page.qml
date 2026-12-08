import QtQuick
import "../../shell"

// Yacht. The tablet lies in the middle of the table; up to six players sit round it, two at a side. Each band
// shows a player's total. The middle square turns to the player who moves: the dice on top, then that player's
// twelve rows, each with the points these dice would give. A tap on a row writes it. "Sheet" shows every
// player's rows; at the end the sheet stays.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property var players: v ? v.players : []
    readonly property var cur: v && players.length > v.turn ? players[v.turn] : null
    property bool showSheet: false
    readonly property bool sheetOn: showSheet || (!!v && v.over)

    function say(t) {
        return String(t || "").replace(/\{(\d)\}/g, (m, i) => players[i] ? Theme.seatName(players[i].colour) : "?")
    }
    // The middle faces the player who moves. On a tablet's turn with real dice, a person rolls for it: the
    // middle faces the last person before it, who passes the dice on.
    readonly property string faceSide: {
        if (!v || !cur) return "near"
        if (v.over) return players[v.rank[0]].side
        if (!cur.tablet) return cur.side
        for (let k = 1; k <= players.length; k++) {
            const p = players[(v.turn - k + players.length) % players.length]
            if (!p.tablet) return p.side
        }
        return cur.side
    }
    // Slot k of n for player i at its side: the players of one side share it in seat order.
    function slotOf(i) {
        const side = players[i].side
        let k = 0, n = 0
        for (let j = 0; j < players.length; j++) if (players[j].side === side) { if (j < i) k++; n++ }
        return area.slot(side, k, n, Math.round(8 * u), Math.round(114 * u))
    }

    Bar {
        id: bar
        app: page.app; title: "Yacht"; width: parent.width
        status: page.v ? page.say(page.v.text) : ""
        Btn {
            u: page.u; quiet: true; text: page.showSheet ? "Dice" : "Sheet"
            visible: !!page.v && !page.v.over
            onClicked: page.showSheet = !page.showSheet
        }
        Btn {
            u: page.u; quiet: true; text: "New"
            onClicked: setup.openWith(page.players, page.v ? page.v.dice : "real")
        }
    }

    TableArea {
        id: area
        u: page.u
        anchors.top: bar.bottom; anchors.left: parent.left; anchors.right: parent.right; anchors.bottom: parent.bottom
        sides: page.players.map(p => p.side)
        strip: Math.round(140 * page.u)

        Repeater {
            id: rep1; readonly property var items: page.players
            model: items.length
            SeatBand {
                readonly property var modelData: rep1.items[index]
                app: page.app
                readonly property bool mine: !!page.v && page.v.turn === index && !page.v.over
                place: page.slotOf(index)
                seat: modelData.colour
                name: Theme.seatName(modelData.colour) + (modelData.tablet ? " · tablet, " + Levels.seat(modelData.level, 3) : "")
                score: String(modelData.total)
                current: mine
                line: page.v && page.v.bonus ? "Upper rows " + modelData.upper + " of 63" : "Upper rows " + modelData.upper
                showUndo: !modelData.tablet || (!!page.v && page.v.dice === "real")
                canUndo: !!page.v && page.v.canUndo && !page.app.busy
                onUndo: page.app.act({ undo: true })
            }
        }

        // The middle square, turned to the player who moves.
        Rectangle {
            id: mid
            x: area.bx; y: area.by
            width: area.boardSize; height: width
            rotation: area.facing(page.faceSide)
            color: Theme.tableBoard
            border.width: Theme.outline; border.color: Theme.ink
            radius: Math.round(16 * page.u); antialiasing: true
            readonly property int m: Math.round(20 * page.u)
            readonly property int sp: Math.round(14 * page.u)
            readonly property int inner: width - 2 * m
            readonly property int diceH: Math.round(width * 0.31)
            readonly property int infoH: Math.round(100 * page.u)

            // The dice: real dice are tapped in; the tablet's dice are rolled with Roll and kept with a tap.
            Item {
                id: diceArea
                visible: !page.sheetOn
                x: mid.m; y: mid.m; width: mid.inner; height: mid.diceH
                DicePad {
                    id: pad
                    app: page.app
                    visible: !!page.v && page.v.enter && !page.app.busy
                    onVisibleChanged: clear()
                    place: ({ x: 0, y: 0, w: diceArea.width, h: diceArea.height, r: 0 })
                    count: 5
                    fixed: page.v && page.v.enter ? page.v.fixed : []
                    onEntered: (d) => page.app.act({ enter: d })
                }
                Column {
                    visible: !pad.visible
                    anchors.centerIn: parent
                    spacing: mid.sp
                    Row {
                        id: diceRow
                        anchors.horizontalCenter: parent.horizontalCenter
                        spacing: Math.round(24 * page.u)
                        readonly property int face: Math.floor(Math.min(180 * page.u, (mid.inner - 4 * spacing) / 5,
                            diceArea.height - mid.sp - Math.round(120 * page.u)))
                        Repeater {
                            model: 5
                            DieFace {
                                size: diceRow.face
                                value: page.v ? page.v.roll[index] : 0
                                held: !!page.v && page.v.held[index] && page.v.rolls > 0
                                pressed: holdTap.pressed
                                MouseArea {
                                    id: holdTap
                                    anchors.fill: parent; anchors.margins: -Math.round(10 * page.u)
                                    enabled: !!page.v && page.v.canHold && !page.app.busy
                                    onClicked: page.app.act({ hold: index })
                                }
                            }
                        }
                    }
                    Row {
                        anchors.horizontalCenter: parent.horizontalCenter
                        spacing: Math.round(24 * page.u)
                        Btn {
                            u: page.u; text: "Roll"; strong: enabled; textSize: Theme.big
                            width: Math.round(360 * page.u); height: Math.round(120 * page.u)
                            visible: !!page.v && page.v.dice === "tablet"
                            enabled: !!page.v && page.v.canRoll && !page.app.busy
                            onClicked: page.app.act({ roll: true })
                        }
                        Label {
                            visible: !!page.v && page.v.dice === "tablet"
                            anchors.verticalCenter: parent.verticalCenter
                            font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
                            text: page.v ? "Rolls left: " + Math.max(0, 3 - page.v.rolls) : ""
                        }
                    }
                }
            }
            // What to do now, turned to the player.
            Label {
                visible: !page.sheetOn
                x: mid.m; y: mid.m + mid.diceH + mid.sp; width: mid.inner; height: mid.infoH
                verticalAlignment: Text.AlignVCenter; horizontalAlignment: Text.AlignHCenter
                wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
                text: page.v ? page.say(page.v.prompt) : ""
            }
            // The rows of the player who moves: the upper rows on the left, the others on the right.
            Item {
                id: rowsArea
                visible: !page.sheetOn
                x: mid.m; y: mid.m + mid.diceH + mid.infoH + 2 * mid.sp
                width: mid.inner; height: mid.height - y - mid.m
                readonly property int gap: Math.round(12 * page.u)
                readonly property int tw: Math.floor((width - gap) / 2)
                readonly property int th: Math.floor((height - 5 * gap) / 6)
                Repeater {
                    model: 12
                    Item {
                        id: tile
                        readonly property int r: index
                        readonly property int written: page.cur ? page.cur.rows[r] : -1
                        readonly property int preview: page.v ? page.v.preview[r] : -1
                        readonly property bool can: !!page.v && page.v.canPick && preview >= 0 && !page.app.busy
                        readonly property bool down: rowTap.pressed && can
                        x: r < 6 ? 0 : rowsArea.tw + rowsArea.gap
                        y: (r % 6) * (rowsArea.th + rowsArea.gap)
                        width: rowsArea.tw; height: rowsArea.th
                        Rectangle {
                            anchors.fill: parent
                            radius: Math.round(14 * page.u); antialiasing: true
                            color: tile.down ? Theme.pressed : tile.written >= 0 ? Theme.grey1 : Theme.paper
                            border.width: tile.can ? Theme.outline : Theme.line * 2; border.color: Theme.ink
                        }
                        Label {
                            anchors.left: parent.left; anchors.leftMargin: Math.round(22 * page.u)
                            anchors.right: num.left; anchors.rightMargin: Math.round(12 * page.u)
                            anchors.verticalCenter: parent.verticalCenter
                            elide: Text.ElideRight
                            font.pixelSize: Math.round(Theme.body * page.u)
                            color: tile.down ? Theme.paper : Theme.ink
                            text: page.v ? page.v.names[tile.r] : ""
                        }
                        Label {
                            id: num
                            anchors.right: parent.right; anchors.rightMargin: Math.round(22 * page.u)
                            anchors.verticalCenter: parent.verticalCenter
                            font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
                            color: tile.down ? Theme.paper : Theme.ink
                            text: tile.written >= 0 ? "✓ " + tile.written : tile.preview >= 0 ? String(tile.preview) : "–"
                        }
                        MouseArea {
                            id: rowTap
                            anchors.fill: parent
                            enabled: tile.can
                            onClicked: page.app.act({ write: tile.r })
                        }
                    }
                }
            }

            // The whole sheet: a row per line, a column per player.
            Item {
                id: sheet
                visible: page.sheetOn
                x: mid.m; y: mid.m; width: mid.inner; height: mid.inner
                readonly property var lines: page.v ? page.v.names.concat(["Upper rows", "Bonus", "Total"]) : []
                readonly property int rh: Math.floor(height / (lines.length + 1))
                readonly property int nameW: Math.round(Math.min(330 * page.u, width * 0.3))
                readonly property int cw: page.players.length ? Math.floor((width - nameW) / page.players.length) : 0
                function cell(p, i) {
                    const pl = page.players[p]
                    if (i < 12) return pl.rows[i] >= 0 ? String(pl.rows[i]) : ""
                    if (i === 12) return String(pl.upper)
                    if (i === 13) return page.v.bonus ? String(pl.bonus) : "–"
                    return String(pl.total)
                }
                // The heads: each player's colour and sign.
                Repeater {
                    id: rep2; readonly property var items: page.players
                    model: items.length
                    Rectangle {
                        readonly property var modelData: rep2.items[index]
                        x: sheet.nameW + index * sheet.cw; y: 0; width: sheet.cw + Theme.line; height: sheet.rh + Theme.line
                        color: Theme.seatFill(modelData.colour)
                        border.width: page.v && page.v.turn === index && !page.v.over ? Theme.outline : Theme.line
                        border.color: Theme.ink
                        Label {
                            anchors.fill: parent; anchors.margins: Math.round(6 * page.u)
                            horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                            elide: Text.ElideRight; font.bold: true
                            font.pixelSize: Math.round((sheet.cw >= 200 * page.u ? Theme.body : Theme.small) * page.u)
                            text: Theme.seatName(modelData.colour)
                        }
                    }
                }
                Repeater {
                    id: rep3; readonly property var items: sheet.lines
                    model: items.length
                    Item {
                        readonly property var modelData: rep3.items[index]
                        readonly property int i: index
                        readonly property bool sum: i >= 12
                        x: 0; y: (i + 1) * sheet.rh
                        width: sheet.width; height: sheet.rh
                        Rectangle {
                            width: sheet.nameW + Theme.line; height: sheet.rh + Theme.line
                            color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
                            Label {
                                anchors.left: parent.left; anchors.leftMargin: Math.round(14 * page.u)
                                anchors.right: parent.right; anchors.rightMargin: Math.round(8 * page.u)
                                anchors.verticalCenter: parent.verticalCenter
                                elide: Text.ElideRight; font.bold: sum
                                font.pixelSize: Math.round(Theme.body * page.u)
                                text: modelData
                            }
                        }
                        Repeater {
                            id: rep4; readonly property var items: page.players
                            model: items.length
                            Rectangle {
                                readonly property var modelData: rep4.items[index]
                                readonly property bool last: !!page.v && page.v.last.length === 2 && page.v.last[0] === index && page.v.last[1] === i
                                x: sheet.nameW + index * sheet.cw
                                width: sheet.cw + Theme.line; height: sheet.rh + Theme.line
                                color: last ? Theme.lastFill : sum ? Theme.grey1 : Theme.paper
                                border.width: Theme.line; border.color: Theme.ink
                                Label {
                                    anchors.centerIn: parent
                                    font.bold: sum || parent.last
                                    font.pixelSize: Math.round(Theme.body * page.u)
                                    text: page.v ? sheet.cell(index, i) : ""
                                }
                            }
                        }
                    }
                }
            }
        }
    }

    EndCard {
        app: page.app
        result: page.v && page.v.over ? "win" : ""
        facing: page.v && page.v.over ? area.facing(page.players[page.v.rank[0]].side) : 0
        winWord: page.v && page.v.over ? page.say("{" + page.v.rank[0] + "}") + " wins" : ""
        text: page.v && page.v.over ? page.v.rank.map(p => page.players[p].place + ". " + Theme.seatName(page.players[p].colour)
            + " " + page.players[p].total).join("\n") : ""
        onAgain: page.app.newGame({ players: page.players.map(p => ({ side: p.side, colour: p.colour, tablet: p.tablet, level: p.level })),
            dice: page.v.dice, bonus: page.v.bonus })
    }

    TableSetup {
        id: setup
        app: page.app
        minPlayers: 1; maxPlayers: 6; perSide: 2
        onOk: page.app.newGame({ players: setup.seats, dice: setup.diceValue, bonus: bonus.value })
        onVisibleChanged: if (visible && page.v) bonus.value = page.v.bonus
        Choice { id: bonus; width: parent.width; u: page.u; title: "35 extra points for 63 in the upper rows"; value: true; options: [[true, "Yes"], [false, "No"]] }
    }
}
