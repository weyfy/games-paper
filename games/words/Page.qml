import QtQuick
import "../../shell"

// Hidden word. The tablet hides a word of four, five or six letters; the level gives the tries (games/words/words.go).
// Type a word on the keys below (or on a keyboard cover), then Enter. Only a real word counts: the game says so in
// a line when the word list does not hold it, and the row stays free.
// New: a new word or the word of the day (the same on every tablet with the same date and version, and it can be played again),
// the language, the length and the level. The end card and the records read it as a game against the tablet.
// The marks are the app's own signs, the same in black and white and in colour, on the rows and on the keys:
// right place: a heavy frame (green with colour, the app's "right"); elsewhere: a dot; not in the word: a grey
// letter, and on the keys struck through. No tile is filled: the paper stays white.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property bool de: !!v && v.lang === "de"
    readonly property int n: v ? v.len : 4
    readonly property int tries: v ? v.tries : 6
    property string typed: ""
    readonly property int done: v ? v.rows.length : 0
    onDoneChanged: typed = ""

    function up(c) { return c === "ß" ? "ß" : c.toUpperCase() }
    function type(c) {
        if (!v || v.over || app.busy) return
        if (typed.length < n && v.alpha.indexOf(c) >= 0) typed += c
    }
    function erase() { typed = typed.slice(0, -1) }
    // Marks: 2 right place, 1 elsewhere, 0 not in the word, -1 not tried.
    // A letter typed and not sent yet has a thin black frame; elsewhere a full frame and the dot.
    function markFrame(m) { return m === 2 ? Theme.outline * 3 : m === 1 ? Theme.outline : Theme.line }
    function markLine(m, filled) { return m === 2 ? Theme.good : m === 1 || (m === -1 && filled) ? Theme.ink : Theme.grey2 }
    function markText(m) { return m === 0 ? Theme.grey3 : Theme.ink }
    // The sign of "elsewhere": a black dot in the top right corner.
    component Dot: Rectangle {
        property int size: 20
        width: size; height: size; antialiasing: true; radius: size / 2; color: Theme.ink
        anchors.top: parent.top; anchors.right: parent.right; anchors.margins: Math.round(size * 0.5)
    }
    readonly property var lenWords: ({ 4: "four", 5: "five", 6: "six" })
    function enter() {
        if (!v || v.over) return
        if (typed.length < n) { app.notice("A guess has " + lenWords[n] + " letters.", false); return }
        app.act({ guess: typed })
    }
    // New and Again start a new game; "Try level N?" puts its level in (app.newGame).
    function start(today, lang, len, level) {
        if (app.busy) return
        app.newGame({ lang: lang, len: len, level: level, today: today })
    }

    readonly property var rowsDe: ["qwertzuiopü", "asdfghjklöä", "yxcvbnmß"]
    readonly property var rowsEn: ["qwertyuiop", "asdfghjkl", "zxcvbnm"]
    readonly property var kbRows: de ? rowsDe : rowsEn

    readonly property int gap: Math.round(12 * u)
    // Upright the keys take the full width under the grid; on its side the right half.
    readonly property int kbW: land ? Math.round(width * 0.5) : width - Math.round(60 * u)
    readonly property int perRow: de ? 11 : 10
    readonly property int key: Math.floor((kbW - (perRow - 1) * gap) / perRow)
    readonly property int keyH: Math.round(116 * u)
    readonly property int kbH: 3 * keyH + 2 * gap
    readonly property int areaW: land ? width - kbW - Math.round(60 * u) : width
    readonly property int areaH: land ? height - bar.height : height - bar.height - kbH - Math.round(80 * u)
    readonly property int tile: Math.min(Math.round(260 * u),
        Math.floor((areaW - 60 * u) / n) - gap,
        Math.floor((areaH - (land ? 160 : 110) * u) / tries) - gap) // on its side room for the two lines of the signs

    Bar {
        id: bar
        app: page.app; title: "Hidden word"; width: parent.width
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
        // On its side the grid stands at the top and the keys at the foot of the right half: few tries of a long
        // word leave the grid short, and centred both would leave paper over and under the whole width.
        readonly property int centred: Math.round((page.areaH - height - 80 * page.u) / 2)
        y: bar.height + (page.land ? Math.min(Math.round(40 * page.u), centred) : centred)
        Repeater {
            model: page.tries
            Row {
                id: gr
                readonly property int r: index
                readonly property var done: page.v && index < page.v.rows.length ? page.v.rows[index] : null
                spacing: page.gap
                Repeater {
                    model: page.n
                    Rectangle {
                        readonly property int m: gr.done ? gr.done.marks[index] : -1
                        readonly property string c: gr.done ? gr.done.letters[index]
                            : (gr.r === page.done && index < page.typed.length ? page.typed[index] : "")
                        width: page.tile; height: page.tile
                        color: Theme.paper
                        border.width: page.markFrame(m)
                        border.color: page.markLine(m, c !== "")
                        Label {
                            anchors.centerIn: parent
                            text: page.up(parent.c)
                            font.pixelSize: Math.round(parent.height * 0.5); font.bold: parent.m !== 0
                            color: page.markText(parent.m)
                        }
                        Dot { visible: parent.m === 1; size: Math.round(parent.height * 0.16) }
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
        // The legend of the signs.
        text: !page.v ? "" : page.v.won ? "Found."
            : page.v.over ? "The word: " + page.v.answer.split("").map(page.up).join("")
            : "Heavy frame: right place. Dot: elsewhere. Grey: not in the word."
    }

    // On-screen keys, marked with the best result each letter had so far.
    Column {
        id: kb
        spacing: page.gap
        x: page.land ? page.width - page.kbW - Math.round(30 * page.u) : Math.round((page.width - width) / 2)
        y: page.height - height - Math.round(40 * page.u)
        Repeater {
            model: page.kbRows
            Row {
                id: keyRow
                readonly property bool last: index === 2
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: page.gap
                Repeater {
                    model: modelData.split("")
                    Rectangle {
                        readonly property int m: page.v && page.v.keys[modelData] !== undefined ? page.v.keys[modelData] : -1
                        readonly property bool down: keyTouch.pressed
                        width: page.key; height: page.keyH; antialiasing: true; radius: Math.round(8 * page.u)
                        color: down ? Theme.pressed : Theme.paper
                        border.width: m === 0 ? Theme.line : m === 2 ? Theme.outline * 3 : Theme.outline
                        border.color: m === 2 ? Theme.good : Theme.ink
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
                        Dot { visible: parent.m === 1 && !parent.down; size: Math.round(parent.height * 0.14) }
                        MouseArea { id: keyTouch; anchors.fill: parent; anchors.margins: -page.gap / 2; onClicked: page.type(modelData) }
                    }
                }
                // Delete and Enter close the last row and fill it to the width of the longest.
                readonly property int wide: Math.floor(((page.perRow - modelData.length) * page.key + (page.perRow - modelData.length - 2) * page.gap) / 2)
                Btn { visible: keyRow.last; u: page.u; text: "Delete"; width: keyRow.wide; height: page.keyH; enabled: page.typed.length > 0; onClicked: page.erase() }
                Btn { visible: keyRow.last; u: page.u; text: "Enter"; strong: true; width: keyRow.wide; height: page.keyH; enabled: !!page.v && !page.v.over; onClicked: page.enter() }
            }
        }
    }

    EndCard {
        id: end
        app: page.app
        result: !page.v || !page.v.over ? "" : page.v.won ? "win" : "loss"
        winWord: "Found"; lossWord: "Not found"
        text: page.v ? page.v.status : ""
        // Again: a new word of the same language, length and level ("Try level N?" raises the level).
        onAgain: page.app.newGame({ lang: page.v.lang, len: page.v.len, level: page.v.level, today: false })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New word"
        onOk: page.start(which.value === "today", lang.value, len.value, lv.value)
        Choice { id: which; width: parent.width; u: page.u; title: "Word"; value: page.v && page.v.onDay ? "today" : "free"; options: [["free", "A new word"], ["today", "Word of the day"]] }
        Choice { id: lang; width: parent.width; u: page.u; title: "Language"; value: page.v ? page.v.lang : "de"; options: [["de", "German"], ["en", "English"]] }
        Choice { id: len; width: parent.width; u: page.u; title: "Letters"; value: page.v ? page.v.len : 4; options: [[4, "Four"], [5, "Five"], [6, "Six"]] }
        Choice { id: lv; width: parent.width; u: page.u; title: "Level"; value: page.v ? page.v.level : 1; options: [[1, "1"], [2, "2"], [3, "3"]] }
    }
}
