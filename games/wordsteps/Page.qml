import QtQuick
import "../../shell"

// Word steps: the word ladder. The start and goal words stand at the top; under them the words of your ladder,
// then the last word and the word being typed, then the keys of Hidden word. A letter that changed from the
// word before is bold and underlined: the mark reads without colour. When the ladder is over the keys give
// way to the tablet's way and, on two tablets, the other's ladder. The tablet's way is the shortest over the
// words it shows by itself; it leaves out rude words (games/wordlists/rude.txt), so a ladder that typed one
// can be shorter, and the page never calls the tablet's way the shortest. The helper and the room hold every rule
// (wordsteps.go); on two tablets a seat sees the other's words only when both ended.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property var lk: v && v.link ? v.link : null
    readonly property bool de: !!v && v.lang === "de"
    readonly property int n: v ? v.len : 5
    readonly property bool together: !!lk && !!lk.together
    readonly property string otherOne: together ? lk.with : "The other player"
    readonly property var steps: v && v.steps ? v.steps : []
    readonly property string last: steps.length > 0 ? steps[steps.length - 1] : v ? v.start : ""
    readonly property bool ended: !!v && v.ended
    readonly property bool over: !!v && v.over
    // Your ladder is shorter than the tablet's way (it went through a word the tablet leaves out).
    readonly property bool beat: over && v.done && steps.length < v.short
    property string typed: ""
    onStepsChanged: typed = ""

    function up(c) { return c === "ß" ? "ß" : c.toUpperCase() }
    function upWord(w) { return [...w].map(up).join("") }
    function type(c) {
        if (!v || ended || app.busy) return
        if ([...typed].length < n) typed += c
    }
    function erase() { typed = [...typed].slice(0, -1).join("") }
    function enter() {
        if (!v || ended) return
        if (!card.free) { app.notice("Wait: the game room is busy.", false); return }
        if ([...typed].length < n) { app.notice("A word has " + n + " letters.", false); return }
        app.act({ word: typed })
    }
    // A word with the letters that differ from the word before bold and underlined.
    function marked(w, before) {
        const a = [...w], b = [...before]
        return a.map((c, i) => ({ c: up(c), on: c !== b[i] }))
    }
    function otherLine() {
        if (!v || v.mode !== "linked") return ""
        return v.other === "done" ? otherOne + " reached the goal." : v.other === "gave" ? otherOne + " gave up."
            : otherOne + " still climbs."
    }
    function status() {
        if (!v) return ""
        if (over) return "Your steps: " + (v.done ? steps.length : "none") + ". The tablet's way: " + v.short + "."
        if (ended) return v.done ? "Goal reached in " + steps.length + " steps. " + otherLine() : "You gave up. " + otherLine()
        return "Steps: " + steps.length + ". " + (v.mode === "linked" ? otherLine() : "Change one letter a step.")
    }

    // A ladder at the end fits its box: the fewest columns (at most `most`) at a row of 64, else smaller rows.
    function fitCols(count, h, most) {
        for (let c = 1; c < most; c++)
            if (Math.ceil(count / c) * Math.round(72 * u) + Math.round(60 * u) <= h) return c
        return most
    }
    function fitRow(count, cols, h) {
        const rows = Math.max(1, Math.ceil(count / cols))
        return Math.max(Math.round(30 * u), Math.min(Math.round(64 * u), Math.floor((h - Math.round(60 * u)) / rows) - Math.round(8 * u)))
    }

    readonly property var kbRows: de ? ["qwertzuiopü", "asdfghjklöä", "yxcvbnmß"] : ["qwertyuiop", "asdfghjkl", "zxcvbnm"]
    readonly property int gap: Math.round(14 * u)
    readonly property int margin: Math.round(40 * u)
    // Upright the keys take the width under the ladder; on its side the right half.
    readonly property int kbW: land ? Math.round(width * 0.5) - margin : width - 2 * margin
    readonly property int perRow: de ? 11 : 10
    readonly property int key: Math.floor((kbW - (perRow - 1) * gap) / perRow)
    readonly property int keyH: Math.round(124 * u)
    readonly property int kbH: 3 * keyH + 2 * gap
    // The ladder's side: upright above the keys, on its side the left half.
    readonly property int areaX: margin
    readonly property int areaY: bar.height + Math.round(24 * u)
    readonly property int areaW: land ? width - kbW - 3 * margin : width - 2 * margin
    readonly property int areaH: (land ? height : height - kbH - Math.round(40 * u)) - areaY - Math.round(30 * u)
    readonly property int tile: Math.min(Math.round(150 * u), Math.floor((areaW - 2 * gap) / (2 * n + 1)) - gap)
    readonly property int bigTile: Math.min(Math.round(170 * u), Math.floor((areaW - (n - 1) * gap) / n))

    Bar {
        id: bar
        app: page.app; title: "Word steps"; width: parent.width
        status: card.note !== "" ? card.note : page.status()
        Btn { u: page.u; quiet: true; text: "Code"; visible: card.hidden && card.st === "waiting"; onClicked: card.show() }
        Btn { u: page.u; quiet: true; text: "Give up"; visible: !!page.v && !page.ended; enabled: card.free; onClicked: page.app.act({ giveUp: true }) }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    // A keyboard cover types too.
    Item {
        focus: true
        Component.onCompleted: forceActiveFocus()
        Keys.onPressed: (e) => {
            if (e.key === Qt.Key_Backspace) { page.erase(); e.accepted = true }
            else if (e.key === Qt.Key_Return || e.key === Qt.Key_Enter) { page.enter(); e.accepted = true }
            else if (e.text.length === 1) { page.type(e.text.toLowerCase()); e.accepted = true }
        }
    }
    PointHandler { onActiveChanged: if (active) card.wake() }

    // One word as a row of letter tiles.
    component Word: Row {
        id: wr
        property string word: ""
        property string before: ""     // letters that differ from it get the mark
        property int size: page.tile
        property bool heavy: false
        property bool hollow: false     // a place still to type
        spacing: Math.round(page.gap / 2)
        Repeater {
            model: page.n
            Rectangle {
                readonly property string c: index < [...wr.word].length ? [...wr.word][index] : ""
                readonly property bool changed: wr.before !== "" && c !== "" && c !== [...wr.before][index]
                width: wr.size; height: wr.size; radius: Math.round(8 * page.u); antialiasing: true
                color: Theme.paper
                border.width: wr.heavy || changed ? Theme.outline * 2 : c === "" ? Theme.line : Theme.outline
                border.color: c === "" ? Theme.grey2 : Theme.ink
                Label {
                    anchors.centerIn: parent; text: page.up(parent.c)
                    font.pixelSize: Math.round(wr.size * 0.5); font.bold: true
                    font.underline: parent.changed
                }
            }
        }
    }

    // A ladder as numbered words, in columns. With slots, the empty places up to that count show as numbered lines.
    component Ladder: Column {
        id: ld
        property string title: ""
        property var words: []
        property string from: ""        // the word before the first
        property int cols: 3
        property int slots: 0
        property int rowH: Math.round(70 * page.u)
        readonly property int colGap: Math.round(24 * page.u)
        readonly property int cellW: Math.floor((width - (cols - 1) * colGap) / cols)
        spacing: Math.round(10 * page.u)
        Label { text: ld.title; font.pixelSize: Math.round(Theme.body * page.u); font.bold: true; width: ld.width; elide: Text.ElideRight }
        Grid {
            columns: ld.cols; columnSpacing: ld.colGap; rowSpacing: Math.round(8 * page.u)
            flow: Grid.TopToBottom
            rows: Math.max(1, Math.ceil(rep.count / ld.cols))
            Repeater {
                id: rep; readonly property var items: ld.words
                model: Math.max(items.length, ld.slots)
                Item {
                    readonly property string word: index < rep.items.length ? rep.items[index] : ""
                    width: ld.cellW; height: ld.rowH
                    Label {
                        id: no
                        width: Math.round(56 * page.u); anchors.verticalCenter: parent.verticalCenter
                        horizontalAlignment: Text.AlignRight; color: Theme.grey3
                        font.pixelSize: Math.round(Theme.body * page.u); text: index + 1
                    }
                    Row {
                        // The letter that changed in this step: bold and underlined.
                        id: lw
                        readonly property var marks: parent.word === "" ? [] : page.marked(parent.word, index === 0 ? ld.from : rep.items[index - 1])
                        x: no.width + Math.round(14 * page.u); anchors.verticalCenter: parent.verticalCenter
                        spacing: Math.round(4 * page.u)
                        Repeater {
                            model: lw.marks.length
                            Label {
                                font.pixelSize: Math.round(Math.min(Theme.title * page.u, ld.rowH * 0.7))
                                font.bold: lw.marks[index].on; font.underline: lw.marks[index].on
                                text: lw.marks[index].c
                            }
                        }
                    }
                    // A free place: a line to write on.
                    Rectangle {
                        visible: parent.word === ""
                        x: no.width + Math.round(14 * page.u); width: parent.width - x; height: Theme.line
                        y: Math.round(parent.height * 0.8); color: Theme.grey2
                    }
                }
            }
        }
    }

    // The ladder side.
    Item {
        id: area
        visible: !!page.v
        x: page.areaX; y: page.areaY; width: page.areaW; height: page.areaH

        // Start and goal.
        Row {
            id: ends
            spacing: page.gap
            anchors.horizontalCenter: parent.horizontalCenter
            Column {
                spacing: Math.round(8 * page.u)
                Label { text: "Start"; font.pixelSize: Math.round(Theme.small * page.u); font.bold: true }
                Word { word: page.v ? page.v.start : ""; heavy: true }
            }
            Label { text: "→"; anchors.bottom: parent.bottom; font.pixelSize: Math.round(page.tile * 0.7); width: Math.round(page.tile * 0.9); horizontalAlignment: Text.AlignHCenter }
            Column {
                spacing: Math.round(8 * page.u)
                Label { text: "Goal"; font.pixelSize: Math.round(Theme.small * page.u); font.bold: true }
                Word { word: page.v ? page.v.goal : ""; heavy: true }
            }
        }

        // The words so far.
        Ladder {
            id: mine
            y: ends.y + ends.height + Math.round(36 * page.u)
            width: parent.width
            cols: page.over ? 2 : page.land ? 2 : 3
            // While the other still climbs, the sheet keeps its places, so the page looks as in play. On its side
            // it keeps them to the end: the ladder fills the height down to the end lines, with no empty band.
            slots: page.over && !page.land ? 0 : page.v ? page.v.maxSteps : 0
            // The places fill the room down to the keys: 20 places in 7 rows (10 on its side).
            rowH: Math.max(Math.round(56 * page.u), Math.min(Math.round((page.over ? 90 : 120) * page.u),
                Math.floor(((page.land && page.ended ? endLines.y : typing.y) - y - 70 * page.u) / Math.ceil(Math.max(page.steps.length, slots, 1) / cols)) - Math.round(8 * page.u)))
            title: page.steps.length === 0 ? "Your ladder: no step yet." : "Your ladder: " + page.steps.length + (page.steps.length === 1 ? " step" : " steps")
                + (page.v && page.v.gave ? ", given up" : "")
            words: page.steps
            from: page.v ? page.v.start : ""
        }

        // The last word and the next one.
        Column {
            id: typing
            visible: !page.ended
            anchors.horizontalCenter: parent.horizontalCenter
            y: parent.height - height
            spacing: Math.round(16 * page.u)
            Label { text: "Change one letter of " + page.upWord(page.last) + ":"; font.pixelSize: Math.round(Theme.body * page.u) }
            Word { word: page.last; size: page.bigTile; heavy: false }
            Word { word: page.typed; before: page.last; size: page.bigTile }
        }
        Column {
            id: endLines
            visible: page.ended
            anchors.horizontalCenter: parent.horizontalCenter
            y: page.land || page.over ? parent.height - height : Math.round((mine.y + mine.height + parent.height - height) / 2)
            spacing: Math.round(16 * page.u)
            Label {
                width: page.areaW; wrapMode: Text.Wrap; horizontalAlignment: Text.AlignHCenter
                font.pixelSize: Math.round(Theme.title * page.u); font.bold: true
                color: page.v && page.v.done ? Theme.good : Theme.ink
                text: !page.v ? "" : page.v.done ? "✓ Goal in " + page.steps.length + " steps" : "Given up"
            }
            Label {
                width: page.areaW; wrapMode: Text.Wrap; horizontalAlignment: Text.AlignHCenter
                font.pixelSize: Math.round(Theme.big * page.u)
                text: !page.v ? "" : page.beat ? "Your way is shorter than the tablet's way of " + page.v.short + " steps."
                    : page.over ? "The tablet's way has " + page.v.short + " steps."
                    : "Waiting: " + page.otherLine()
            }
        }
    }

    // Under or beside it: the keys while climbing; the other ladders at the end.
    Item {
        id: lower
        visible: !!page.v
        width: page.kbW; height: page.land ? page.areaH : page.kbH
        x: page.land ? page.width - width - page.margin : page.margin
        y: page.land ? page.areaY : page.height - height - Math.round(40 * page.u)

        Column {
            id: kb
            visible: !page.ended
            spacing: page.gap
            anchors.horizontalCenter: parent.horizontalCenter
            anchors.verticalCenter: parent.verticalCenter
            Repeater {
                model: page.kbRows
                Row {
                    id: keyRow
                    readonly property bool lastRow: index === 2
                    readonly property string keys: modelData
                    anchors.horizontalCenter: parent.horizontalCenter
                    spacing: page.gap
                    Repeater {
                        model: keyRow.keys.length
                        Rectangle {
                            readonly property string ch: keyRow.keys[index]
                            readonly property bool down: keyTouch.pressed
                            width: page.key; height: page.keyH; antialiasing: true; radius: Math.round(8 * page.u)
                            color: down ? Theme.pressed : Theme.paper
                            border.width: Theme.outline; border.color: Theme.ink
                            Label {
                                anchors.centerIn: parent; text: page.up(parent.ch)
                                font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
                                color: parent.down ? Theme.paper : Theme.ink
                            }
                            MouseArea { id: keyTouch; anchors.fill: parent; anchors.margins: -page.gap / 2; onClicked: page.type(parent.ch) }
                        }
                    }
                    readonly property int wide: Math.floor(((page.perRow - modelData.length) * page.key + (page.perRow - modelData.length - 2) * page.gap) / 2)
                    Btn { visible: keyRow.lastRow; u: page.u; text: page.typed.length > 0 ? "Delete" : "Back"; width: keyRow.wide; height: page.keyH
                          enabled: page.typed.length > 0 || page.steps.length > 0
                          onClicked: page.typed.length > 0 ? page.erase() : page.app.act({ back: true }) }
                    Btn { visible: keyRow.lastRow; u: page.u; text: "Enter"; strong: true; width: keyRow.wide; height: page.keyH; enabled: [...page.typed].length === page.n; onClicked: page.enter() }
                }
            }
        }

        // While the other still climbs: where their ladder will come.
        Rectangle {
            visible: page.ended && !page.over && !!page.v && page.v.mode === "linked"
            anchors.fill: parent
            color: "transparent"; border.width: Theme.line; border.color: Theme.grey2; radius: Math.round(8 * page.u)
            Label {
                anchors.centerIn: parent; width: parent.width - 4 * page.gap
                wrapMode: Text.Wrap; horizontalAlignment: Text.AlignHCenter; color: Theme.grey3
                font.pixelSize: Math.round(Theme.body * page.u)
                text: "The tablet's way and " + (page.together ? page.otherOne + "'s" : "the other's") + " ladder come here when both are done."
            }
        }

        // The end: the tablet's way and the other's ladder, each fitted to its box.
        Row {
            visible: page.over
            anchors.fill: parent
            spacing: Math.round(30 * page.u)
            Ladder {
                width: page.v && page.v.mode === "linked" ? Math.floor((lower.width - 30 * page.u) / 2) : lower.width
                cols: page.fitCols(words.length, lower.height, 3)
                rowH: page.fitRow(words.length, cols, lower.height)
                title: page.v ? "The tablet's way: " + page.v.short + " steps" : ""
                words: page.v && page.v.way ? page.v.way.slice(1) : []
                from: page.v ? page.v.start : ""
            }
            Ladder {
                visible: !!page.v && page.v.mode === "linked"
                width: Math.floor((lower.width - 30 * page.u) / 2)
                cols: page.fitCols(words.length, lower.height, 3)
                rowH: page.fitRow(words.length, cols, lower.height)
                title: page.v ? page.otherOne.replace("The other player", "The other") + ": " + (page.v.other === "done" ? page.v.theirs.length + " steps" : "gave up") : ""
                words: page.v && page.v.theirs ? page.v.theirs : []
                from: page.v ? page.v.start : ""
            }
        }
    }

    EndCard {
        app: page.app
        result: !page.v || !page.over || (page.lk && page.lk.state === "ended") ? "" : page.v.result
        together: page.together
        winWord: page.v && page.v.mode === "linked" ? "You win" : "Solved"
        lossWord: page.v && page.v.mode === "linked" ? (page.together ? page.otherOne + " wins" : "They win") : "Not solved"
        againWaits: !page.together && !!page.v && !!page.v.again && !page.v.theyAgain
        text: !page.v ? "" : "Your steps: " + (page.v.done ? page.steps.length : "none") + ". The tablet's way: " + page.v.short + "."
            + (page.v.mode === "linked" ? " " + (page.together ? page.otherOne : "Theirs") + ": " + (page.v.other === "done" ? page.v.theirs.length : "none") + "." : "")
            + (page.together || page.v.mode !== "linked" ? "" : page.v.theyAgain && !page.v.again ? " The other player wants another ladder."
                : page.v.again && !page.v.theyAgain ? " Waiting for the other player." : "")
        onAgain: page.app.act({ again: true })
    }

    LinkCard { id: card; app: page.app; lk: page.lk; game: "Word steps"; onNewGame: newSheet.open() }

    // New: "Who plays?" and the ladder's rows (shell/WhoSheet.qml). Against the tablet you climb alone: the tablet
    // sets the ladder and shows its own way at the end. Two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "wordsteps"; lk: page.lk; title: "New ladder"
        current: page.v && page.v.mode !== "linked" ? "tablet" : ""
        linkOpts: ({ mode: "linked", lang: lang.value, len: len.value, today: which.value === "today" })
        onStart: (way) => page.app.newGame({ mode: "alone", lang: lang.value, len: len.value, today: which.value === "today" })
        Label {
            visible: newSheet.way === "tablet"; width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: "You climb alone. The tablet sets the ladder and shows its own way at the end."
        }
        Choice { id: which; width: parent.width; u: page.u; title: "Which ladder"; value: page.v && page.v.date !== "" ? "today" : "free"; options: [["today", "Today's ladder"], ["free", "A new ladder"]] }
        Choice { id: lang; width: parent.width; u: page.u; title: "Language"; value: page.v ? page.v.lang : "de"; options: [["de", "German"], ["en", "English"]] }
        Choice { id: len; width: parent.width; u: page.u; title: "Letters"; value: page.v ? page.v.len : 5; options: [[4, "Four"], [5, "Five"]] }
    }
}
