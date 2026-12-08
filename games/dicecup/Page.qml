import QtQuick
import "../../shell"

// Dice cup: one to six large drawn dice for a game on the table. One tap on Throw throws every die that is not
// held; a tap on a die holds it or lets it go. The sum stands under the dice, the last five throws in a list at
// the side, the newest at the top. The helper holds the cup (dicecup.go, table.Roll). There is no end, no score
// and no record; nothing runs and nothing moves while nobody taps.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property bool ready: !!v && !!v.dice && v.dice.length >= 1 && v.dice.length <= 6 && !!v.held && v.held.length === v.dice.length
    readonly property var dice: ready ? v.dice : []
    readonly property bool thrown: ready && v.throws > 0
    readonly property bool free: ready && !app.busy
    readonly property int gap: Math.round(20 * u)

    Bar {
        id: bar
        app: page.app; title: "Dice cup"; width: parent.width
        status: !page.ready ? "" : page.thrown ? "Throw " + page.v.throws + ": sum " + page.v.sum + "." : "Tap Throw to throw the dice."
    }

    // ---- Geometry: the count row on top; the dice, the sum and Throw at the left; the list of throws at the side. ----
    readonly property int rowH: Math.round(Theme.touch * u)
    readonly property int listW: Math.round((land ? 600 : 520) * u)
    readonly property int throwH: Math.round(190 * u)
    readonly property int sumH: Math.round(Theme.title * 1.6 * u)
    readonly property var area: {
        const y = bar.height + 2 * gap + rowH
        return { x: gap, y: y, w: width - listW - 3 * gap, h: height - y - sumH - throwH - 3 * gap }
    }
    // The grid of dice: the columns that give the largest die, then centred in the area.
    readonly property var grid: {
        const n = Math.max(1, dice.length), lab = Math.round(Theme.body * 1.5 * u), sp = Math.round(40 * u)
        let best = { c: 1, s: 0 }
        for (let c = 1; c <= n; c++) {
            const r = Math.ceil(n / c)
            const s = Math.floor(Math.min((area.w - (c - 1) * sp) / c, (area.h - r * lab - (r - 1) * sp) / r, 620 * u))
            if (s > best.s) best = { c: c, s: s }
        }
        const r = Math.ceil(n / best.c)
        const gw = best.c * best.s + (best.c - 1) * sp, gh = r * (best.s + lab) + (r - 1) * sp
        return { c: best.c, s: Math.max(1, best.s), lab: lab, sp: sp, x: Math.round(area.x + (area.w - gw) / 2), y: Math.round(area.y + (area.h - gh) / 2) }
    }

    // How many dice: 1 to 6.
    Row {
        x: page.gap; y: bar.height + page.gap
        spacing: Math.round(14 * page.u)
        Label {
            anchors.verticalCenter: parent.verticalCenter
            font.bold: true; font.pixelSize: Math.round(Theme.body * page.u); text: "Dice"
        }
        Repeater {
            model: 6
            Btn {
                u: page.u; text: String(index + 1); width: Math.round(Theme.touch * 1.25 * page.u)
                on: page.dice.length === index + 1
                onClicked: if (page.free && page.dice.length !== index + 1) page.app.act({ count: index + 1 })
            }
        }
    }

    // The dice. A tap holds a die or lets it go.
    Repeater {
        model: page.ready ? page.dice.length : 0
        Item {
            readonly property int col: index % page.grid.c
            readonly property int row: Math.floor(index / page.grid.c)
            readonly property bool held: page.v.held[index]
            x: page.grid.x + col * (page.grid.s + page.grid.sp)
            y: page.grid.y + row * (page.grid.s + page.grid.lab + page.grid.sp)
            width: page.grid.s; height: page.grid.s + page.grid.lab
            DieFace {
                size: page.grid.s
                value: page.dice[index]
                held: parent.held
                pressed: dieTap.pressed
            }
            Label {
                visible: parent.held
                anchors.horizontalCenter: parent.horizontalCenter
                y: page.grid.s + Math.round(6 * page.u)
                font.bold: true; font.pixelSize: Math.round(Theme.body * page.u); text: "Held"
            }
            MouseArea {
                id: dieTap
                width: page.grid.s; height: page.grid.s
                onClicked: {
                    if (!page.free) return
                    if (!page.thrown) { page.app.notice("Throw first, then hold a die."); return }
                    page.app.act({ hold: index })
                }
            }
        }
    }

    // The sum, then Throw.
    Label {
        visible: page.ready
        x: page.area.x; y: page.area.y + page.area.h + page.gap; width: page.area.w; height: page.sumH
        horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
        font.bold: true; font.pixelSize: Math.round(Theme.title * page.u)
        text: !page.thrown ? "No throw yet" : "Sum " + page.v.sum
    }
    Btn {
        u: page.u; strong: true
        x: page.area.x; y: page.area.y + page.area.h + page.sumH + 2 * page.gap; width: page.area.w; height: page.throwH
        textSize: Theme.title
        enabled: page.free
        text: page.ready && page.v.held.every(h => h) ? "Throw all" : "Throw"
        onClicked: page.app.act({ throw: true })
    }

    // The last five throws, the newest at the top, each row spread over the side's height.
    Rectangle {
        id: list
        visible: page.ready
        x: page.width - page.listW - page.gap; y: bar.height + page.gap; width: page.listW; height: page.height - y - page.gap
        radius: Math.round(14 * page.u); antialiasing: true
        color: Theme.paper; border.width: Theme.line * 2; border.color: Theme.ink
        readonly property int pad: Math.round(24 * page.u)
        readonly property int headH: Math.round(Theme.body * 1.8 * page.u)
        readonly property int rowH: Math.floor((height - headH - 2 * pad) / 5)
        // The faces fill the row for the most dice in the list: two dice draw larger than six.
        readonly property int most: page.ready ? page.v.last.reduce((m, t) => Math.max(m, t.dice.length), 1) : 1
        readonly property int face: Math.floor(Math.min((width - 2 * pad - Math.round(130 * page.u)) / (most * 1.1), rowH * 0.8, 120 * page.u))
        Label {
            x: list.pad; y: list.pad; font.bold: true; font.pixelSize: Math.round(Theme.body * page.u)
            text: "Last throws"
        }
        Label {
            visible: page.ready && page.v.last.length === 0
            x: list.pad; y: list.pad + list.headH; width: list.width - 2 * list.pad; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.small * page.u); text: "None yet. Each throw comes here, the newest at the top."
        }
        Repeater {
            id: repLast; readonly property var items: page.ready ? page.v.last : []
            model: items.length
            Item {
                id: lastRow
                readonly property var entry: repLast.items[index]
                x: list.pad; y: list.pad + list.headH + index * list.rowH
                width: list.width - 2 * list.pad; height: list.rowH
                Rectangle {
                    visible: index > 0
                    width: parent.width; height: Theme.line; color: Theme.grey2
                }
                Row {
                    anchors.verticalCenter: parent.verticalCenter
                    spacing: Math.round(list.face * 0.1)
                    Repeater {
                        model: lastRow.entry.dice.length
                        DieFace { size: list.face; value: lastRow.entry.dice[index] }
                    }
                }
                Label {
                    anchors.right: parent.right; anchors.verticalCenter: parent.verticalCenter
                    font.bold: index === 0; font.pixelSize: Math.round(Theme.big * page.u); text: "= " + lastRow.entry.sum
                }
            }
        }
    }
}
