import QtQuick
import "../../shell"

// Five letters. Type a word on the keys below (or on a keyboard cover), then Enter.
// Black tile: right letter, right place. Grey tile: the word holds the letter elsewhere. White: not in the word.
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
                        color: m === 2 ? Theme.ink : m === 1 ? Theme.grey2 : Theme.paper
                        border.width: m === 2 ? 0 : (c !== "" ? Theme.outline : Theme.line)
                        border.color: m === 0 ? Theme.grey2 : (c !== "" ? Theme.ink : Theme.grey2)
                        Label {
                            anchors.centerIn: parent
                            text: page.up(parent.c)
                            font.pixelSize: Math.round(parent.height * 0.5); font.bold: true
                            color: parent.m === 2 ? Theme.paper : parent.m === 0 ? Theme.grey3 : Theme.ink
                        }
                    }
                }
            }
        }
    }
    Label {
        visible: !!page.v && page.v.over
        anchors.horizontalCenter: grid.horizontalCenter
        y: grid.y + grid.height + Math.round(30 * page.u)
        font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
        text: !page.v ? "" : page.v.won ? "Found." : "The word: " + page.v.answer.split("").map(page.up).join("")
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
                        width: page.key; height: page.keyH; radius: Math.round(8 * page.u)
                        color: m === 2 ? Theme.ink : m === 1 ? Theme.grey2 : Theme.paper
                        border.width: m === 0 ? Theme.line : Theme.outline
                        border.color: m === 0 ? Theme.grey2 : Theme.ink
                        Label {
                            anchors.centerIn: parent
                            text: page.up(modelData)
                            font.pixelSize: Math.round(Theme.big * page.u); font.bold: parent.m !== 0
                            color: parent.m === 2 ? Theme.paper : parent.m === 0 ? Theme.grey2 : Theme.ink
                        }
                        MouseArea { anchors.fill: parent; anchors.margins: -page.gap / 2; onClicked: page.type(modelData) }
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

    Sheet {
        id: newSheet
        app: page.app; title: "New word"
        onOk: page.app.newGame({ lang: lang.value })
        Choice { id: lang; width: parent.width; u: page.u; title: "Language"; value: page.v ? page.v.lang : "de"; options: [["de", "German"], ["en", "English"]] }
    }
}
