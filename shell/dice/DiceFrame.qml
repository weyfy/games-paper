import QtQuick
import ".."

// The table of the five dice games (games/dicecore): the bar, a band per player with the score, the game's own
// board (the page's children), the dice, what to do now and the buttons. Upright the bands stand in a strip
// under the bar, one column per player; on its side they stand in a column on the left and the rest on the
// right. So one to four players, the board, the dice entry and the buttons fit one page without scrolling.
// The players roll real dice and tap the numbers (shell/DicePad.qml), or the tablet rolls (Roll). With real dice
// a person also rolls for a tablet seat. On two tablets (kit/duo) this tablet plays one seat; the other seat's
// throws show as they come. Nothing moves by itself: no timer, no animation.
// The player on turn: a heavy frame, the band in the seat's colour and the words "Throws now", so it reads in grey.
Item {
    id: f
    property var app
    property var host: null           // the page: scoreOf(i) and lineOf(i) give a band's score and second line
    property var card: null           // the page's LinkCard
    property string title: ""
    property string status: ""        // the bar's line; "" shows the last thing that happened
    property string bankText: "Stop"
    property string chooseText: ""    // the button of the choose phase ("Keep", "Shut"); "" none
    property bool chooseOk: false
    property string hint: ""          // a line under what to do now
    property bool pickDice: false     // the dice of the throw are tapped to choose (Ten thousand)
    property var picked: []           // the chosen dice of the throw, by index
    property bool oneDie: false       // Shut the box with real dice: the pad takes one die
    signal choose
    signal newGame
    default property alias board: boardBox.data

    readonly property real u: app.u
    readonly property var lk: app.view && app.view.link ? app.view.link : null
    readonly property var v: app.view && (!lk || app.view.duo) && app.view.players ? app.view : null
    readonly property var duo: v && v.duo ? v.duo : null
    readonly property var players: v ? v.players : []
    readonly property bool land: app.landscape
    // This tablet may act now.
    readonly property bool free: !!v && !v.over && !app.busy && !(app.thinking && !lk) && (!duo || duo.mine) && (!card || card.free)
    readonly property int padCount: !v ? 0 : oneDie && v.canOne ? 1 : v.need
    readonly property int boardW: boardBox.width
    readonly property int boardH: boardBox.height

    function name(i) { return players[i] ? Theme.seatName(players[i].colour) : "?" }
    // The helper writes {0}, {1} … for the seats; the screen puts in the colour (with colour off the sign).
    function say(t) { return String(t || "").replace(/\{(\d)\}/g, (m, i) => f.name(+i)) }
    function who(i) {
        const p = players[i]
        if (!p) return ""
        if (p.tablet) return "tablet, " + Levels.seat(p.level, 3)
        if (duo) return i === duo.side ? "you" : (lk && lk.together && lk.with ? lk.with : "the other tablet")
        return ""
    }
    function toggle(i) {
        const k = picked.indexOf(i)
        picked = k >= 0 ? picked.filter(x => x !== i) : picked.concat([i])
    }
    // A new throw or a new turn clears the choice.
    onVChanged: { if (picked.length && (!v || !v.choose)) picked = []; if (!v || !v.enter) oneDie = false }

    readonly property int m: Math.round(30 * u)
    readonly property int gap: Math.round(24 * u)
    readonly property int bandH: Math.round(222 * u)
    // A low dice box (lowDice): as high as DicePad's wide slot, so two dice are typed in one row and one die in a
    // row of six; the board gets the rest. Pig, Hundred and Shut the box use it.
    property bool lowDice: false
    readonly property int diceH: lowDice ? Math.min(Math.round((land ? 420 : 460) * u), Math.floor((width - 2 * m - (land ? Math.round(540 * u) + 2 * gap : 0) - 24 * u) / 7.5 + 24 * u))
        : Math.round((land ? 420 : 460) * u)
    readonly property int promptH: Math.round(128 * u)
    // A fact about the whole game that both seats see (games/dicecore: real dice on two tablets), else "".
    readonly property string notice: v && v.notice ? v.notice : ""
    readonly property int noticeH: notice !== "" ? Math.round(84 * u) : 0
    readonly property int toolsH: Math.round((Theme.touch + 16) * u)

    Bar {
        id: bar
        app: f.app; title: f.title; width: parent.width
        status: f.status !== "" ? f.status : f.card && f.card.note !== "" ? f.card.note : f.v ? f.say(f.v.text) : ""
        Btn { u: f.u; quiet: true; text: "New"; visible: !f.app.togetherLive; onClicked: f.newGame() }
    }

    // The bands: a strip upright, a column on its side.
    Item {
        id: bands
        x: f.m; y: bar.height + f.gap
        width: f.land ? Math.round(540 * f.u) : f.width - 2 * f.m
        height: f.land ? f.height - y - f.m : f.bandH
        readonly property int n: Math.max(1, f.players.length)
        readonly property int w: f.land ? width : Math.floor((width - (n - 1) * f.gap) / n)
        readonly property int h: f.land ? Math.min(f.bandH, Math.floor((height - 3 * f.gap) / 4)) : height
        Repeater {
            model: f.players.length
            Band {
                i: index
                x: f.land ? 0 : index * (bands.w + f.gap); y: f.land ? index * (bands.h + f.gap) : 0
                width: bands.w; height: bands.h
            }
        }
    }

    component Band: Rectangle {
        id: b
        property int i: 0
        readonly property var p: f.players[i] || null
        readonly property bool on: !!f.v && !f.v.over && f.v.turn === i
        radius: Math.round(18 * f.u); antialiasing: true
        color: on && p ? Theme.seatFill(p.colour) : Theme.paper
        border.width: on ? Math.round(10 * f.u) : Theme.line * 2; border.color: Theme.ink
        Column {
            x: Math.round(18 * f.u); y: Math.round(14 * f.u); width: parent.width - 2 * x
            spacing: Math.round(4 * f.u)
            Row {
                spacing: Math.round(14 * f.u)
                width: parent.width
                Piece { size: Math.round(64 * f.u); seat: b.p ? b.p.colour : 0; anchors.verticalCenter: parent.verticalCenter }
                Column {
                    width: parent.width - Math.round(78 * f.u)
                    anchors.verticalCenter: parent.verticalCenter
                    Label {
                        width: parent.width; elide: Text.ElideRight
                        font.bold: true; font.pixelSize: Math.round(Theme.body * f.u)
                        text: f.name(b.i)
                    }
                    Label {
                        width: parent.width; elide: Text.ElideRight
                        font.pixelSize: Math.round(Theme.small * f.u); font.bold: b.on
                        text: b.on ? (f.who(b.i) !== "" ? "Throws now · " + f.who(b.i) : "Throws now") : f.who(b.i)
                        visible: text !== ""
                    }
                }
            }
            Label {
                width: parent.width; elide: Text.ElideRight
                font.bold: true; font.pixelSize: Math.round(Theme.title * f.u)
                text: f.host && f.v ? f.host.scoreOf(b.i) : ""
            }
            Label {
                width: parent.width; elide: Text.ElideRight
                font.pixelSize: Math.round(Theme.small * f.u)
                text: f.host && f.v ? f.host.lineOf(b.i) : ""
            }
        }
    }

    // The rest: the board, the dice, what to do now, the buttons.
    Item {
        id: main
        x: f.land ? bands.x + bands.width + 2 * f.gap : f.m
        y: f.land ? bar.height + f.gap : bands.y + bands.height + f.gap
        width: f.width - x - f.m
        height: f.height - y - f.m

        Rectangle {
            id: noticeBox
            visible: f.notice !== ""
            width: main.width; height: f.noticeH
            radius: Math.round(14 * f.u); antialiasing: true
            color: Theme.paper; border.width: Theme.line * 2; border.color: Theme.ink
            Label {
                anchors.fill: parent; anchors.leftMargin: f.m; anchors.rightMargin: f.m
                verticalAlignment: Text.AlignVCenter; horizontalAlignment: Text.AlignHCenter
                wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                font.bold: true; font.pixelSize: Math.round(Theme.small * f.u)
                text: f.notice
            }
        }
        Item {
            id: boardBox
            y: f.noticeH > 0 ? f.noticeH + f.gap : 0
            width: main.width
            height: main.height - y - f.diceH - f.promptH - f.toolsH - 3 * f.gap
        }

        // The dice: the throw, or the pad that takes real dice.
        Rectangle {
            id: diceBox
            y: boardBox.y + boardBox.height + f.gap
            width: main.width; height: f.diceH
            radius: Math.round(18 * f.u); antialiasing: true
            color: Theme.tableBoard; border.width: Theme.line * 2; border.color: Theme.ink
            DicePad {
                id: pad
                app: f.app
                visible: !!f.v && f.v.enter && f.free
                onVisibleChanged: clear()
                place: ({ x: Math.round(12 * f.u), y: Math.round(12 * f.u), w: diceBox.width - Math.round(24 * f.u), h: diceBox.height - Math.round(24 * f.u), r: 0 })
                count: Math.max(1, f.padCount)
                onCountChanged: clear()
                fixed: []
                onEntered: (d) => f.app.act({ enter: d })
            }
            Row {
                id: throwRow
                visible: !pad.visible
                anchors.centerIn: parent
                spacing: Math.round(24 * f.u)
                readonly property var dice: f.v && f.v.throw && f.v.throw.length ? f.v.throw : []
                readonly property int n: dice.length ? dice.length : Math.max(1, f.v ? f.v.need : 1)
                readonly property int face: Math.floor(Math.min(190 * f.u, (diceBox.width - 2 * f.m - (n - 1) * spacing) / n, diceBox.height - 2 * f.m))
                Repeater {
                    model: throwRow.n
                    DieFace {
                        size: throwRow.face
                        value: throwRow.dice.length ? throwRow.dice[index] : 0
                        chosen: f.picked.indexOf(index) >= 0
                        pressed: dieTap.pressed && dieTap.enabled
                        MouseArea {
                            id: dieTap
                            anchors.fill: parent; anchors.margins: -Math.round(10 * f.u)
                            enabled: f.pickDice && f.free && !!f.v && f.v.choose
                            onClicked: f.toggle(index)
                        }
                    }
                }
            }
        }

        // What to do now.
        Column {
            y: diceBox.y + diceBox.height + f.gap
            width: main.width; height: f.promptH
            spacing: Math.round(6 * f.u)
            Label {
                width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                horizontalAlignment: Text.AlignHCenter
                font.bold: true; font.pixelSize: Math.round(Theme.body * f.u)
                text: !f.v || f.v.over ? "" : f.duo && !f.duo.mine ? f.say("Wait: {" + f.v.turn + "} is on turn.") : f.say(f.v.prompt)
            }
            Label {
                width: parent.width; elide: Text.ElideRight; visible: text !== ""
                horizontalAlignment: Text.AlignHCenter
                font.pixelSize: Math.round(Theme.small * f.u)
                text: f.hint
            }
        }

        // The buttons.
        Row {
            y: main.height - f.toolsH
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: Math.round(24 * f.u)
            Btn {
                u: f.u; strong: true; textSize: Theme.big
                visible: !!f.v && f.v.canRoll
                enabled: f.free
                text: f.padCount === 1 ? "Roll the die" : "Roll " + ["", "one die", "two dice", "three dice", "four dice", "five dice", "six dice"][f.padCount]
                onClicked: f.app.act({ roll: true })
            }
            Btn {
                u: f.u
                visible: !!f.v && f.v.canOne
                enabled: f.free
                text: f.v && f.v.dice === "real" ? (f.oneDie ? "Two dice" : "One die") : "Roll one die"
                onClicked: { if (f.v.dice === "real") f.oneDie = !f.oneDie; else f.app.act({ one: true }) }
            }
            Btn {
                u: f.u; strong: enabled
                visible: f.chooseText !== "" && !!f.v && f.v.choose
                enabled: f.free && f.chooseOk
                text: f.chooseText
                onClicked: f.choose()
            }
            Btn {
                u: f.u
                visible: !!f.v && f.v.canBank
                enabled: f.free
                text: f.bankText
                onClicked: f.app.act({ bank: true })
            }
            Btn {
                u: f.u; quiet: true
                visible: !f.duo
                enabled: !!f.v && f.v.canUndo && !f.app.busy && !f.app.thinking
                text: "Undo"
                onClicked: f.app.act({ undo: true })
            }
            Btn {
                u: f.u
                visible: !!f.duo && f.duo.over
                enabled: !!f.duo && !f.duo.again
                text: "Again"
                onClicked: f.app.act({ again: true })
            }
        }
    }
    // The end: on one tablet the ranking; on two tablets the match card (shell/DuoEnd.qml).
    EndCard {
        app: f.app
        result: !f.v || !f.v.over || f.duo ? "" : f.v.won < 0 ? "draw" : "win"
        winWord: f.host && f.v && f.v.over && f.v.won >= 0 ? f.host.winWord(f.v.won) : ""
        drawWord: "A tie"
        text: f.host && f.v && f.v.over ? f.v.rank.map(i => f.players[i].place + ". " + f.name(i) + ": " + f.host.scoreOf(i)).join("\n") : ""
        onAgain: f.host.again()
    }
    DuoEnd { app: f.app; duo: f.duo; lk: f.lk }
}
