import QtQuick
import "../../shell"

// Letters. Tap a letter (or type it on a keyboard cover). A found letter fills its places in the word;
// a wrong one fills one of eight boxes. Keys turn black when the word holds them, grey when it does not.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    // The word sits above the keys in both orientations: a word of twelve letters needs the full width.
    readonly property bool land: false
    readonly property bool de: !!v && v.lang === "de"

    function up(c) { return c === "ß" ? "ß" : c.toUpperCase() }
    function pick(c) {
        if (!v || v.over || app.busy) return
        if (v.picked.indexOf(c) >= 0) { app.notice("That letter is tried already.", false); return }
        app.act({ pick: c })
    }

    readonly property var kbRows: de ? ["qwertzuiopü", "asdfghjklöä", "yxcvbnmß"] : ["qwertyuiop", "asdfghjkl", "zxcvbnm"]
    readonly property int gap: Math.round(14 * u)
    readonly property int kbW: land ? Math.round(width * 0.48) : width - Math.round(60 * u)
    readonly property int key: Math.min(Math.round(140 * u), Math.floor((kbW - 10 * gap) / 11))
    readonly property int keyH: Math.round(124 * u)
    readonly property int kbH: 3 * keyH + 2 * gap
    readonly property int areaW: land ? width - kbW - Math.round(60 * u) : width
    readonly property int n: v ? v.slots.length : 8
    readonly property int slot: Math.min(Math.round(150 * u), Math.floor((areaW - 60 * u) / Math.max(n, 6)) - gap)

    Bar {
        id: bar
        app: page.app; title: "Letters"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Item {
        focus: true
        Component.onCompleted: forceActiveFocus()
        Keys.onPressed: (e) => { if (e.text.length === 1) { page.pick(e.text.toLowerCase()); e.accepted = true } }
    }

    Column {
        id: area
        width: page.areaW
        spacing: Math.round(90 * page.u)
        y: page.land ? bar.height + Math.round((page.height - bar.height - height) / 2)
                     : bar.height + Math.round((page.height - bar.height - page.kbH - 80 * page.u - height) / 2)

        // The word: one box per letter. A letter shown only because the game is lost is grey.
        Row {
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: page.gap
            Repeater {
                model: page.v ? page.v.slots.length : 0
                Item {
                    width: page.slot; height: Math.round(page.slot * 1.3)
                    readonly property string c: page.v.slots[index]
                    readonly property bool shown: c !== "" && !page.v.hidden[index]
                    Label {
                        anchors.horizontalCenter: parent.horizontalCenter
                        anchors.bottom: line.top; anchors.bottomMargin: Math.round(8 * page.u)
                        text: page.up(parent.c)
                        font.pixelSize: Math.round(page.slot * 0.8); font.bold: true
                        color: parent.shown ? Theme.ink : Theme.grey2
                    }
                    Rectangle { id: line; anchors.bottom: parent.bottom; width: parent.width; height: Math.round(8 * page.u); color: Theme.ink }
                }
            }
        }

        // Eight boxes: one fills black for every wrong letter.
        Column {
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: Math.round(20 * page.u)
            Row {
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: Math.round(18 * page.u)
                Repeater {
                    model: page.v ? page.v.max : 8
                    Rectangle {
                        width: Math.round(84 * page.u); height: width
                        color: page.v && index < page.v.misses ? Theme.ink : Theme.paper
                        border.width: Theme.outline; border.color: Theme.ink
                    }
                }
            }
            Label {
                anchors.horizontalCenter: parent.horizontalCenter
                font.pixelSize: Math.round(Theme.body * page.u)
                text: page.v ? "Misses: " + page.v.misses + " of " + page.v.max : ""
            }
        }
    }

    Column {
        id: kb
        spacing: page.gap
        x: page.land ? page.width - page.kbW - Math.round(30 * page.u) : Math.round((page.width - width) / 2)
        y: page.land ? bar.height + Math.round((page.height - bar.height - height) / 2) : page.height - height - Math.round(60 * page.u)
        Repeater {
            model: page.kbRows
            Row {
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: page.gap
                Repeater {
                    model: modelData.split("")
                    Rectangle {
                        readonly property bool tried: !!page.v && page.v.picked.indexOf(modelData) >= 0
                        readonly property bool hit: !!page.v && page.v.hits.indexOf(modelData) >= 0
                        width: page.key; height: page.keyH; radius: Math.round(8 * page.u)
                        color: hit ? Theme.ink : Theme.paper
                        border.width: tried && !hit ? Theme.line : Theme.outline
                        border.color: tried && !hit ? Theme.grey2 : Theme.ink
                        Label {
                            anchors.centerIn: parent
                            text: page.up(modelData)
                            font.pixelSize: Math.round(Theme.big * page.u); font.bold: !(parent.tried && !parent.hit)
                            color: parent.hit ? Theme.paper : parent.tried ? Theme.grey2 : Theme.ink
                        }
                        MouseArea { anchors.fill: parent; anchors.margins: -page.gap / 2; onClicked: page.pick(modelData) }
                    }
                }
            }
        }
    }

    Sheet {
        id: newSheet
        app: page.app; title: "New word"
        onOk: page.app.newGame({ lang: lang.value })
        Choice { id: lang; width: parent.width; u: page.u; title: "Language"; value: page.v ? page.v.lang : "de"; options: [["de", "German"], ["en", "English"]] }
    }
}
