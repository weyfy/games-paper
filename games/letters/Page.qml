import QtQuick
import "../../shell"

// Letters. Tap a letter (or type it on a keyboard cover). A found letter fills its places in the word;
// a wrong one drops a petal of the flower (Flower.qml), eight petals in all. The keys fill the width; a used key
// is struck through. A found key is black (green with a heavy frame with colour); a missed key has a thin frame
// (light red with colour). Letters shown only because the game is lost are grey (red with colour).
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property bool de: !!v && v.lang === "de"

    function up(c) { return c === "ß" ? "ß" : c.toUpperCase() }
    function pick(c) {
        if (!v || v.over || app.busy) return
        if (v.picked.indexOf(c) >= 0) { app.notice("That letter is tried already.", false); return }
        app.act({ pick: c })
    }

    readonly property var kbRows: de ? ["qwertzuiopü", "asdfghjklöä", "yxcvbnmß"] : ["qwertyuiop", "asdfghjkl", "zxcvbnm"]
    readonly property int gap: Math.round(14 * u)
    // The keys take the full width: the longest row fills it.
    readonly property int kbW: width - Math.round(60 * u)
    readonly property int perRow: de ? 11 : 10
    readonly property int key: Math.floor((kbW - (perRow - 1) * gap) / perRow)
    readonly property int keyH: Math.round((land ? 112 : 132) * u)
    readonly property int kbH: 3 * keyH + 2 * gap
    readonly property int n: v ? v.slots.length : 8
    readonly property int slot: Math.min(Math.round(150 * u), Math.floor((width - 60 * u) / Math.max(n, 6)) - gap)
    // The flower fills the space between the word and the keys.
    readonly property int flTop: word.y + word.height + Math.round(30 * u)
    readonly property int flBottom: kb.y - Math.round(30 * u) - countLine.height
    readonly property int flS: Math.max(100, Math.min(Math.round(900 * u), width - Math.round(120 * u), Math.floor((flBottom - flTop) / 1.15)))

    Bar {
        id: bar
        app: page.app; title: "Letters"; width: parent.width
        status: page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Item {
        focus: true
        Component.onCompleted: forceActiveFocus()
        // Only a letter of the game's alphabet: Backspace and Enter try nothing (they are no letters).
        Keys.onPressed: (e) => {
            if (e.text.length === 1 && page.v && page.v.alpha.indexOf(e.text.toLowerCase()) >= 0) { page.pick(e.text.toLowerCase()); e.accepted = true }
        }
    }

    // The word: one box per letter. A letter shown only because the game is lost is grey (red with colour).
    Row {
        id: word
        x: Math.round((page.width - width) / 2)
        y: bar.height + Math.round(40 * page.u)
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
                    color: parent.shown ? Theme.ink : Theme.on ? Theme.bad : Theme.grey2
                }
                Rectangle {
                    id: line; anchors.bottom: parent.bottom; width: parent.width; height: Math.round(8 * page.u)
                    color: parent.shown ? Theme.good : parent.c !== "" ? Theme.bad : Theme.ink
                }
            }
        }
    }

    // The misses: a flower that drops one petal per wrong letter.
    Flower {
        id: flower
        visible: !!page.v
        s: page.flS
        x: Math.round((page.width - width) / 2)
        y: page.flTop + Math.max(0, Math.floor((page.flBottom - page.flTop - height) / 2))
        petals: page.v ? page.v.max : 8
        lost: page.v ? page.v.misses : 0
        won: !!page.v && page.v.won
    }
    Label {
        id: countLine
        anchors.horizontalCenter: parent.horizontalCenter
        y: flower.y + flower.height + Math.round(10 * page.u)
        font.pixelSize: Math.round(Theme.body * page.u)
        text: page.v ? "Misses: " + page.v.misses + " of " + page.v.max : ""
    }

    Column {
        id: kb
        spacing: page.gap
        x: Math.round((page.width - width) / 2)
        y: page.height - height - Math.round((page.land ? 40 : 60) * page.u)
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
                        readonly property bool miss: tried && !hit
                        readonly property bool down: keyTouch.pressed && !tried
                        width: page.key; height: page.keyH; antialiasing: true; radius: Math.round(8 * page.u)
                        color: down ? Theme.pressed : hit ? (Theme.on ? Theme.goodFill : Theme.ink) : miss && Theme.on ? Theme.badFill : Theme.paper
                        border.width: miss ? Theme.line : hit && Theme.on ? Theme.outline * 2 : Theme.outline
                        border.color: Theme.ink
                        Label {
                            anchors.centerIn: parent
                            text: page.up(modelData)
                            font.pixelSize: Math.round(Theme.big * page.u); font.bold: !parent.miss
                            color: parent.down || (parent.hit && !Theme.on) ? Theme.paper : Theme.ink
                        }
                        // A used key is struck through: red on a miss with colour, ink on a hit (paper on black).
                        Rectangle {
                            visible: parent.tried && !parent.down
                            anchors.centerIn: parent; width: Math.round(Math.min(parent.width, parent.height) * 0.9); height: Math.max(3, Math.round(6 * page.u))
                            rotation: -35; antialiasing: true
                            color: parent.miss ? Theme.bad : Theme.on ? Theme.ink : Theme.paper
                        }
                        MouseArea { id: keyTouch; anchors.fill: parent; anchors.margins: -page.gap / 2; onClicked: page.pick(modelData) }
                    }
                }
            }
        }
    }

    EndCard {
        app: page.app
        result: !page.v || !page.v.over ? "" : page.v.won ? "win" : "loss"
        winWord: "Found"; lossWord: "Not found"
        text: !page.v ? "" : page.v.won ? "With " + page.v.misses + (page.v.misses === 1 ? " miss." : " misses.") : "The word: " + page.v.slots.map(page.up).join("")
        onAgain: page.app.newGame({ lang: page.v.lang })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New word"
        onOk: page.app.newGame({ lang: lang.value })
        Choice { id: lang; width: parent.width; u: page.u; title: "Language"; value: page.v ? page.v.lang : "de"; options: [["de", "German"], ["en", "English"]] }
    }
}
