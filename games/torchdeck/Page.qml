import QtQuick
import "../../shell"
import "../patience"

// Torch and deck: a dungeon in one deck of cards. The torch is a row of flames at the top (red with colour);
// below it the blade in hand, the flask and the deck; then the room's three cards, each with the drawing of its
// role. Tap a card: its ways show as buttons with what each costs the torch. Slip past while no card is taken.
// The place of the last card taken is marked (yellow with colour), as a chess board marks the last move.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    property int sel: -1 // the chosen room place
    property int down: -1 // the pressed room place
    onVChanged: { sel = -1; down = -1 }
    readonly property var chosen: v && sel >= 0 && sel < v.room.length && v.room[sel].card >= 0 ? v.room[sel] : null

    readonly property int m: Math.round(40 * u)
    // Upright: the torch, the hand and the room one under the other. On its side: torch and hand on the left.
    readonly property int sideW: land ? Math.round(760 * u) : 0
    readonly property int mainX: land ? sideW : 0
    readonly property int mainW: width - mainX
    readonly property int cw: Math.min(Math.round((land ? 380 : 420) * u), Math.floor((mainW - 4 * m) / 3))
    readonly property int ch: Math.round(cw * 1.4)
    readonly property int badgeH: Math.round(110 * u)
    readonly property int handW: Math.round(200 * u)
    readonly property int handH: Math.round(handW * 1.4)

    function roleName(r) { return ({ monster: "Monster", trap: "Trap", blade: "Blade", oil: "Oil" })[r] || "" }
    function roleFill(r) {
        if (!Theme.on) return Theme.paper
        return ({ monster: Theme.rose, trap: Theme.lilac, blade: Theme.sky, oil: Theme.yellow })[r] || Theme.grey1
    }
    function explain(p) {
        if (!p) return ""
        const k = p.val
        switch (p.role) {
        case "monster": return "A monster of strength " + k + ". A blade with an edge of " + k + " or more kills it unharmed."
        case "trap": return "A trap of " + k + ". Walking in burns a third of it, rounded up. Or break your blade."
        case "blade": return "A blade with an edge of " + k + ". You can hold one blade."
        case "oil": return "Oil of " + k + ". It gives half of that to the torch, rounded up."
        }
        return ""
    }

    Bar {
        id: bar
        app: page.app; title: "Torch and deck"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "Hall"; onClicked: hall.open() }
        Btn { u: page.u; quiet: true; text: "New"; onClicked: { pad.value = ""; newSheet.open() } }
    }

    // The torch: one flame per mark; a burnt mark is a stub.
    Item {
        id: torch
        x: page.m; y: bar.height + page.m
        width: (page.land ? page.sideW : page.width) - 2 * page.m
        readonly property int per: page.land ? 10 : 20
        readonly property int mark: Math.min(Math.round(72 * page.u), Math.floor(width / per))
        height: torchLabel.height + Math.round(10 * page.u) + Math.ceil((page.v ? page.v.max : 20) / per) * mark
        Label {
            id: torchLabel
            font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
            text: page.v ? "Torch: " + page.v.torch + " of " + page.v.max + " marks" : ""
        }
        Repeater {
            model: page.v ? page.v.max : 0
            Role {
                kind: "flame"; lit: index < page.v.torch
                x: (index % torch.per) * torch.mark
                y: torchLabel.height + Math.round(10 * page.u) + Math.floor(index / torch.per) * torch.mark
                width: torch.mark; height: torch.mark
            }
        }
    }

    // The hand: the blade with its edge, the flask, the deck.
    Row {
        id: hand
        x: page.m; y: torch.y + torch.height + page.m
        spacing: Math.round(36 * page.u)
        Column {
            spacing: Math.round(8 * page.u)
            Item {
                width: page.handW; height: page.handH
                Card { visible: !!page.v && page.v.blade >= 0; anchors.fill: parent; u: page.u; c: page.v && page.v.blade >= 0 ? page.v.blade : 0 }
                Rectangle {
                    visible: !page.v || page.v.blade < 0
                    anchors.fill: parent; radius: Math.round(14 * page.u); antialiasing: true
                    color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
                    Role { anchors.centerIn: parent; width: Math.round(parent.width * 0.6); height: width; kind: "blade"; opacity: 0.35 }
                }
            }
            Label { font.pixelSize: Math.round(Theme.small * page.u); font.bold: true; text: page.v && page.v.blade >= 0 ? "Blade, edge " + page.v.edge : "No blade" }
        }
        Column {
            spacing: Math.round(8 * page.u)
            Item {
                width: page.handW; height: page.handH
                Card { visible: !!page.v && page.v.flask >= 0; anchors.fill: parent; u: page.u; c: page.v && page.v.flask >= 0 ? page.v.flask : 0 }
                Rectangle {
                    visible: !page.v || page.v.flask < 0
                    anchors.fill: parent; radius: Math.round(14 * page.u); antialiasing: true
                    color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
                    Role { anchors.centerIn: parent; width: Math.round(parent.width * 0.6); height: width; kind: "oil"; opacity: 0.35 }
                }
            }
            Label { font.pixelSize: Math.round(Theme.small * page.u); font.bold: true; text: page.v && page.v.flask >= 0 ? "Flask: +" + page.v.flaskGain : "Flask empty" }
        }
        Column {
            spacing: Math.round(8 * page.u)
            Item {
                width: page.handW; height: page.handH
                Card { visible: !!page.v && page.v.deck > 0; anchors.fill: parent; u: page.u; up: false }
            }
            Label { font.pixelSize: Math.round(Theme.small * page.u); font.bold: true; text: page.v ? page.v.deck + " cards ahead" : "" }
        }
    }

    // The room: three places. A taken card leaves an empty place; the last one taken is marked.
    Row {
        id: room
        x: page.mainX + Math.round((page.mainW - 3 * page.cw - 2 * spacing) / 2)
        y: page.land ? bar.height + page.m : hand.y + hand.height + Math.round(60 * page.u)
        spacing: page.m
        Repeater {
            id: rep1; readonly property var items: page.v ? page.v.room : []
            model: items.length
            Item {
                readonly property var modelData: rep1.items[index]
                id: placeItem
                readonly property bool here: modelData.card >= 0
                width: page.cw; height: page.ch + page.badgeH + Math.round(14 * page.u)
                Card {
                    visible: placeItem.here
                    width: page.cw; height: page.ch; u: page.u
                    c: placeItem.here ? modelData.card : 0
                    picked: page.down === index || page.sel === index
                    frame: page.down === index || !page.app.calm ? Theme.pressed : Theme.select
                }
                Rectangle {
                    visible: !placeItem.here
                    width: page.cw; height: page.ch
                    radius: Math.round(page.cw * 0.07); antialiasing: true
                    color: page.v.prev === index ? Theme.lastFill : Theme.paper
                    border.width: page.v.prev === index ? Theme.outline : Theme.line; border.color: Theme.ink
                    Label {
                        anchors.centerIn: parent
                        font.pixelSize: Math.round(Theme.body * page.u); font.bold: page.v.prev === index
                        text: page.v.prev === index ? "Last taken" : "Taken"
                    }
                }
                // The role: its drawing, its word and its value, on the role's colour.
                Rectangle {
                    visible: placeItem.here
                    y: page.ch + Math.round(14 * page.u)
                    width: page.cw; height: page.badgeH
                    radius: Math.round(16 * page.u); antialiasing: true
                    color: page.roleFill(modelData.role)
                    border.width: Theme.outline; border.color: Theme.ink
                    Row {
                        anchors.centerIn: parent
                        spacing: Math.round(16 * page.u)
                        Role { width: Math.round(page.badgeH * 0.8); height: width; kind: modelData.role || "monster"; anchors.verticalCenter: parent.verticalCenter }
                        Label {
                            anchors.verticalCenter: parent.verticalCenter
                            font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
                            text: page.roleName(modelData.role) + " " + modelData.val
                        }
                    }
                }
                MouseArea {
                    anchors.fill: parent
                    enabled: placeItem.here && !!page.v && page.v.over === ""
                    onPressed: page.down = index
                    onCanceled: page.down = -1
                    onReleased: page.down = -1
                    onClicked: page.sel = page.sel === index ? -1 : index
                }
            }
        }
    }

    // What the chosen card can do, the slip past and the flask.
    Column {
        id: ways
        x: page.land ? page.mainX + page.m : page.m
        y: room.y + room.height + page.m
        width: (page.land ? page.mainW : page.width) - 2 * page.m
        spacing: Math.round(24 * page.u)
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: !page.v || page.v.over !== "" ? "" : page.chosen ? page.explain(page.chosen)
                : page.v.canSlip ? "Tap a card to see what you can do with it. Or slip past the whole room."
                : "Tap a card to see what you can do with it."
        }
        Flow {
            width: parent.width
            spacing: Math.round(20 * page.u)
            Repeater {
                id: rep2; readonly property var items: page.chosen ? page.chosen.ways : []
                model: items.length
                Btn {
                    readonly property var modelData: rep2.items[index]
                    u: page.u; text: modelData.label; strong: index === 0
                    onClicked: page.app.act({ card: page.sel, way: modelData.way })
                }
            }
        }
        Flow {
            width: parent.width
            spacing: Math.round(20 * page.u)
            Btn {
                u: page.u; visible: !!page.v && page.v.canSlip
                text: "Slip past the room: −" + (page.v ? page.v.slipCost : 0) + " marks"
                onClicked: page.app.act({ slip: true })
            }
            Btn {
                u: page.u; visible: !!page.v && page.v.over === "" && page.v.flask >= 0 && page.v.torch < page.v.max
                text: "Drink the flask: +" + (page.v ? Math.min(page.v.flaskGain, page.v.max - page.v.torch) : 0)
                onClicked: page.app.act({ flask: true })
            }
        }
    }

    EndCard {
        app: page.app
        result: !page.v ? "" : page.v.over === "win" ? "win" : page.v.over === "loss" ? "loss" : ""
        winWord: "You came through"
        lossWord: "The torch went out"
        text: page.v ? page.v.story : ""
        onAgain: page.app.act({ again: {} })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New dungeon"; okText: pad.value !== "" ? "Dungeon " + pad.value : "A new dungeon"
        onOk: page.app.act({ again: pad.value !== "" ? { seed: Number(pad.value) } : {} })
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "This is dungeon " + (page.v ? page.v.seed : "") + ". Type its number to play the same deck again, or another number from a friend. Leave it empty for a new one."
        }
        Btn { u: page.u; text: "Same dungeon again"; onClicked: pad.value = page.v ? String(page.v.seed) : "" }
        NumberPad { id: pad; u: page.u; width: parent.width; title: "Dungeon number" }
    }

    Sheet {
        id: hall
        app: page.app; title: "Hall of the last runs"; okText: "Close"
        Label {
            visible: !page.v || page.v.hall.length === 0
            font.pixelSize: Math.round(Theme.body * page.u); text: "No run has ended yet."
        }
        Repeater {
            id: rep3; readonly property var items: page.v ? page.v.hall : []
            model: items.length
            Row {
                readonly property var modelData: rep3.items[index]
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
                    text: "Dungeon " + modelData.seed + ": " + (modelData.won ? "through with " + modelData.torch + " marks"
                        : "out in room " + (modelData.rooms + 1) + ", " + modelData.cause) + ", " + modelData.turns + " turns"
                }
            }
        }
    }
}
