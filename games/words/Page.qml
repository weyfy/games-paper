import QtQuick
import "../../shell"

// Five letters. Type a word on the keys below (or on a keyboard cover), then Enter.
// Colour off: black tile: right letter, right place. Grey tile: the word holds the letter elsewhere. White: not in it.
// Colour on: green with a heavy frame: right place; yellow with a dot: elsewhere; white with grey letter: not in it.
// The frame and the dot are the second sign: the marks read without colour too.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property bool de: !!v && v.lang === "de"
    property string typed: ""
    readonly property int done: v ? v.rows.length : 0
    onDoneChanged: typed = ""

    function up(c) { return c === "ß" ? "ß" : c.toUpperCase() }
    function type(c) {
        if (!v || v.over || app.busy) return
        if (typed.length < 5 && v.alpha.indexOf(c) >= 0) typed += c
    }
    function erase() { typed = typed.slice(0, -1) }
    // Marks: 2 right place, 1 elsewhere, 0 not in the word, -1 not tried.
    function markFill(m) { return m === 2 ? (Theme.on ? Theme.goodFill : Theme.ink) : m === 1 ? (Theme.on ? Theme.lastFill : Theme.grey2) : Theme.paper }
    function markText(m) { return m === 2 && !Theme.on ? Theme.paper : m === 0 ? Theme.grey3 : Theme.ink }
    // The second sign of "elsewhere" with colour on: a black dot in the top right corner.
    component Dot: Rectangle {
        property int size: 20
        width: size; height: size; antialiasing: true; radius: size / 2; color: Theme.ink
        anchors.top: parent.top; anchors.right: parent.right; anchors.margins: Math.round(size * 0.5)
    }
    function enter() {
        if (!v || v.over) return
        if (typed.length < 5) { app.notice("A guess has five letters.", false); return }
        app.act({ guess: typed })
    }

    readonly property var rowsDe: ["qwertzuiopü", "asdfghjklöä", "yxcvbnmß"]
    readonly property var rowsEn: ["qwertyuiop", "asdfghjkl", "zxcvbnm"]
    readonly property var kbRows: de ? rowsDe : rowsEn

    readonly property int gap: Math.round(14 * u)
    readonly property int kbW: land ? Math.round(width * 0.58) : width - Math.round(60 * u)
    readonly property int key: Math.min(Math.round(140 * u), Math.floor((kbW - 10 * gap) / 11))
    readonly property int keyH: Math.round(124 * u)
    readonly property int kbH: 4 * keyH + 3 * gap
    readonly property int areaW: land ? width - kbW - Math.round(60 * u) : width
    readonly property int areaH: land ? height - bar.height : height - bar.height - kbH - Math.round(80 * u)
    readonly property int tile: Math.min(Math.round(190 * u),
        Math.floor((areaW - 60 * u) / 5) - gap,
        Math.floor((areaH - 140 * u) / 6) - gap)

    Bar {
        id: bar
        app: page.app; title: "Five letters"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    // A keyboard cover types too.
    Item {
        id: typer
        focus: true
        Component.onCompleted: forceActiveFocus()
        Keys.onPressed: (e) => {
            if (e.key === Qt.Key_Backspace) { page.erase(); e.accepted = true }
            else if (e.key === Qt.Key_Return || e.key === Qt.Key_Enter) { page.enter(); e.accepted = true }
            else if (e.text.length === 1) { page.type(e.text.toLowerCase()); e.accepted = true }
        }
    }

    Column {
        id: grid
        spacing: page.gap
        x: Math.round((page.areaW - width) / 2)
        y: bar.height + Math.round((page.areaH - height - 100 * page.u) / 2)
        Repeater {
            model: 6
            Row {
                id: gr
                readonly property int r: index
                readonly property var done: page.v && index < page.v.rows.length ? page.v.rows[index] : null
                spacing: page.gap
                Repeater {
                    model: 5
                    Rectangle {
                        readonly property int m: gr.done ? gr.done.marks[index] : -1
                        readonly property string c: gr.done ? gr.done.letters[index]
                            : (gr.r === page.done && index < page.typed.length ? page.typed[index] : "")
                        width: page.tile; height: page.tile
                        color: page.markFill(m)
                        border.width: m === 2 ? (Theme.on ? Theme.outline * 3 : 0) : (c !== "" ? Theme.outline : Theme.line)
                        border.color: c !== "" ? Theme.ink : Theme.grey2
                        Label {
                            anchors.centerIn: parent
                            text: page.up(parent.c)
                            font.pixelSize: Math.round(parent.height * 0.5); font.bold: true
                            color: page.markText(parent.m)
                        }
                        Dot { visible: parent.m === 1 && Theme.on; size: Math.round(parent.height * 0.16) }
                    }
                }
            }
        }
    }
    Label {
        visible: !!page.v
        x: grid.x; width: grid.width
        horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap
        y: grid.y + grid.height + Math.round(30 * page.u)
        font.pixelSize: Math.round((page.v && page.v.over ? Theme.big : Theme.small) * page.u); font.bold: !!page.v && page.v.over
        // The legend: the marks have a second sign (frame, dot) beside the colour.
        text: !page.v ? "" : page.v.won ? "Found."
            : page.v.over ? "The word: " + page.v.answer.split("").map(page.up).join("")
            : Theme.on ? "Green, heavy frame: right place. Yellow, dot: elsewhere." : "Black: right place. Grey: elsewhere."
    }

    // On-screen keys, marked with the best result each letter had so far.
    Column {
        id: kb
        spacing: page.gap
        x: page.land ? page.width - page.kbW - Math.round(30 * page.u) : Math.round((page.width - width) / 2)
        y: page.land ? bar.height + Math.round((page.height - bar.height - height) / 2) : page.height - height - Math.round(50 * page.u)
        Repeater {
            model: page.kbRows
            Row {
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: page.gap
                Repeater {
                    model: modelData.split("")
                    Rectangle {
                        readonly property int m: page.v && page.v.keys[modelData] !== undefined ? page.v.keys[modelData] : -1
                        readonly property bool down: keyTouch.pressed
                        width: page.key; height: page.keyH; antialiasing: true; radius: Math.round(8 * page.u)
                        color: down ? Theme.pressed : page.markFill(m)
                        border.width: m === 0 ? Theme.line : m === 2 && Theme.on ? Theme.outline * 2 : Theme.outline
                        border.color: Theme.ink
                        Label {
                            anchors.centerIn: parent
                            text: page.up(modelData)
                            font.pixelSize: Math.round(Theme.big * page.u); font.bold: parent.m !== 0
                            color: parent.down ? Theme.paper : parent.m === 0 ? Theme.ink : page.markText(parent.m)
                        }
                        // A letter not in the word is struck through: its sign beside the thin frame.
                        Rectangle {
                            visible: parent.m === 0 && !parent.down
                            anchors.centerIn: parent; width: Math.round(parent.width * 0.9); height: Math.max(3, Math.round(5 * page.u))
                            rotation: -35; antialiasing: true; color: Theme.bad
                        }
                        Dot { visible: parent.m === 1 && Theme.on && !parent.down; size: Math.round(parent.height * 0.14) }
                        MouseArea { id: keyTouch; anchors.fill: parent; anchors.margins: -page.gap / 2; onClicked: page.type(modelData) }
                    }
                }
            }
        }
        Row {
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: page.gap * 3
            Btn { u: page.u; text: "Delete"; width: page.key * 3; height: page.keyH; enabled: page.typed.length > 0; onClicked: page.erase() }
            Btn { u: page.u; text: "Enter"; strong: true; width: page.key * 3; height: page.keyH; enabled: !!page.v && !page.v.over; onClicked: page.enter() }
        }
    }

    EndCard {
        app: page.app
        result: !page.v || !page.v.over ? "" : page.v.won ? "win" : "loss"
        winWord: "Found"; lossWord: "Not found"
        text: page.v ? page.v.status : ""
        onAgain: page.app.newGame({ lang: page.v.lang })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New word"
        onOk: page.app.newGame({ lang: lang.value })
        Choice { id: lang; width: parent.width; u: page.u; title: "Language"; value: page.v ? page.v.lang : "de"; options: [["de", "German"], ["en", "English"]] }
    }
}
