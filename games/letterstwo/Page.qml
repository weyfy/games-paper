import QtQuick
import "../../shell"
import "../letters"

// Letters for two. One player sets a word, the other finds it letter by letter; then the roles swap.
// Against the tablet, the tablet sets every word. Linked (v.link), each tablet shows only its own view:
// the finder's view holds the found letters only. The keys and boxes are drawn as in Letters.
// The misses: two flowers side by side, one per player, with a plain label each (games/letters/Flower.qml).
// The finder's flower drops a petal per miss; the setter's stays whole. Every used key is struck through.
// Colour on: a hit key turns green with a heavy frame, a missed key light red; letters not found are red.
// Colour off: black keys, strokes and grey letters.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property var lk: v && v.link ? v.link : null
    readonly property string phase: v && v.phase ? v.phase : ""
    readonly property bool de: !!v && v.lang === "de"
    // At a table of two tablets the other person has a name (lk.with); else "They", or the tablet.
    readonly property bool together: !!lk && !!lk.together
    readonly property string they: v && v.mode === "tablet" ? "The tablet" : together ? lk.with : "They"
    readonly property string theyIn: they === "They" ? "they" : they === "The tablet" ? "the tablet" : they
    readonly property string otherOne: together ? lk.with : "The other player"
    readonly property string looks: they === "They" ? " look" : " looks"
    property string typed: ""   // the word being set: it stays on this tablet until Done
    onPhaseChanged: typed = ""

    function up(c) { return c === "ß" ? "ß" : c.toUpperCase() }
    function key(c) {
        if (!v || app.busy) return
        if (!card.free) { app.notice("Wait: the game room is busy.", false); return }
        if (phase === "set") {
            if ([...typed].length >= 12) app.notice("A word has at most 12 letters.", false)
            else typed += c
        } else if (phase === "guess") {
            if (v.picked.indexOf(c) >= 0) app.notice("That letter is tried already.", false)
            else app.act({ pick: c })
        } else if (phase === "wait") app.notice(page.otherOne + " types a word.", false)
        else if (phase === "watch") app.notice(page.they + page.looks + " for your word now.", false)
    }
    function done() {
        if ([...typed].length < 3) { app.notice("A word has at least 3 letters.", false); return }
        app.act({ set: typed })
    }

    readonly property var kbRows: de ? ["qwertzuiopü", "asdfghjklöä", "yxcvbnmß"] : ["qwertyuiop", "asdfghjkl", "zxcvbnm"]
    readonly property int gap: Math.round(14 * u)
    readonly property int kbW: width - Math.round(60 * u)
    // The keys take the full width: the longest row fills it.
    readonly property int perRow: de ? 11 : 10
    readonly property int keyW: Math.floor((kbW - (perRow - 1) * gap) / perRow)
    readonly property int keyH: Math.round((app.landscape ? 104 : 124) * u)
    readonly property int kbH: 3 * keyH + 2 * gap
    readonly property var letters: phase === "set" ? [...typed] : v ? v.slots : []
    readonly property int n: Math.max(letters.length, 6)
    readonly property int slot: Math.min(Math.round(130 * u), Math.floor((width - 60 * u) / n) - gap)
    // Who finds the word in the round on screen: me, unless I set it.
    readonly property bool iFind: !!v && !v.mySet
    // The flowers fill the space between the controls and the keys, side by side.
    readonly property int flTop: area.y + area.height + Math.round(30 * u)
    readonly property int flBottom: kb.y - Math.round(30 * u)
    readonly property int labelH: Math.round(2 * Theme.body * 1.4 * u)
    readonly property int flS: Math.max(100, Math.min(Math.round(560 * u), Math.floor((width - 180 * u) / 2),
        Math.floor((flBottom - flTop - labelH) / 1.15)))

    Bar {
        id: bar
        app: page.app; title: "Letters for two"; width: parent.width
        status: card.note !== "" ? card.note : page.v ? Theme.namedLine(page.v.status, page.together ? page.lk.with : "") : ""
        Btn { u: page.u; quiet: true; text: "Code"; visible: card.hidden && card.st === "waiting"; onClicked: card.show() }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    Item {
        focus: true
        Component.onCompleted: forceActiveFocus()
        Keys.onPressed: (e) => {
            if (page.phase === "set" && e.key === Qt.Key_Backspace) { page.typed = page.typed.slice(0, -1); e.accepted = true }
            else if (page.phase === "set" && (e.key === Qt.Key_Return || e.key === Qt.Key_Enter)) { page.done(); e.accepted = true }
            else if (e.text.length === 1 && page.v && page.v.alpha.indexOf(e.text.toLowerCase()) >= 0) { page.key(e.text.toLowerCase()); e.accepted = true }
        }
    }

    Column {
        id: area
        width: page.width
        spacing: Math.round((page.app.landscape ? 24 : 50) * page.u)
        y: bar.height + Math.round((page.app.landscape ? 24 : 40) * page.u)

        // The match: round and score. My score has a green frame with colour, theirs a blue one.
        Row {
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: Math.round(30 * page.u)
            Label {
                anchors.verticalCenter: parent.verticalCenter
                font.pixelSize: Math.round(Theme.big * page.u)
                text: page.v ? "Round " + page.v.round + " of " + page.v.rounds : ""
            }
            Repeater {
                id: rep1; readonly property var items: page.v ? [["You", page.v.me, Theme.good], [page.they, page.v.they, Theme.player2]] : []
                model: items.length
                Rectangle {
                    readonly property var modelData: rep1.items[index]
                    width: Math.round(score.implicitWidth + 50 * page.u); height: Math.round(90 * page.u)
                    radius: height / 2; antialiasing: true
                    color: Theme.paper; border.width: Theme.outline; border.color: Theme.on ? modelData[2] : Theme.ink
                    Label { id: score; anchors.centerIn: parent; font.pixelSize: Math.round(Theme.body * page.u); font.bold: true; text: modelData[0] + " " + modelData[1] }
                }
            }
        }

        // Who does what in this round.
        Label {
            anchors.horizontalCenter: parent.horizontalCenter
            font.pixelSize: Math.round(Theme.big * page.u); font.bold: true
            text: page.phase === "set" ? "Your word" : page.phase === "wait" ? (page.together ? page.they + "'s word comes" : "Their word comes") : page.phase === "guess" ? "Find the word"
                : page.phase === "watch" ? page.they + page.looks + " for your word" : page.v && page.v.found ? "The word was found" : "The word was not found"
        }

        // The word: one box per letter. A letter not found (yet) is red with colour, grey without.
        Row {
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: page.gap
            height: Math.round(page.slot * 1.3)
            Repeater {
                model: page.letters.length
                Item {
                    width: page.slot; height: Math.round(page.slot * 1.3)
                    readonly property string c: page.letters[index] || ""
                    readonly property bool shown: page.phase === "set" || (c !== "" && !page.v.hidden[index])
                    Label {
                        anchors.horizontalCenter: parent.horizontalCenter
                        anchors.bottom: line.top; anchors.bottomMargin: Math.round(8 * page.u)
                        text: page.up(parent.c)
                        font.pixelSize: Math.round(page.slot * 0.8); font.bold: true
                        color: parent.shown ? Theme.ink : Theme.on ? Theme.bad : Theme.grey2
                    }
                    Rectangle {
                        id: line; anchors.bottom: parent.bottom; width: parent.width; height: Math.round(8 * page.u)
                        color: page.phase === "set" ? Theme.ink : parent.shown ? Theme.good : parent.c !== "" ? Theme.bad : Theme.ink
                    }
                }
            }
        }

        // Setting a word: Delete and Done; after a round: Next round. One slot of fixed height, so the flowers
        // below keep their size in every phase.
        Item {
            width: parent.width; height: Math.round(Theme.touch * page.u)
            Row {
                visible: page.phase === "set"
                anchors.centerIn: parent
                spacing: Math.round(30 * page.u)
                Btn { u: page.u; text: "Delete"; enabled: page.typed !== ""; onClicked: page.typed = page.typed.slice(0, -1) }
                Btn { u: page.u; text: "Done"; strong: true; enabled: [...page.typed].length >= 3; onClicked: page.done() }
            }
            // A round ended: the next one starts on a tap of either player.
            Btn {
                visible: page.phase === "shown"
                anchors.centerIn: parent
                u: page.u; strong: true; text: "Next round"
                onClicked: if (card.free) page.app.act({ next: true })
            }
        }
    }

    // The misses: one flower per player. The finder's drops a petal per miss; the setter's stays whole.
    Row {
        id: flowers
        visible: !!page.v
        x: Math.round((page.width - width) / 2)
        y: page.flTop + Math.max(0, Math.floor((page.flBottom - page.flTop - height) / 2))
        spacing: Math.round(120 * page.u)
        Repeater {
            model: 2
            Column {
                readonly property bool me: index === 0
                readonly property bool finds: me === page.iFind
                spacing: Math.round(6 * page.u)
                Flower {
                    s: page.flS
                    petals: page.v ? page.v.max : 8
                    lost: parent.finds && page.v ? page.v.misses : 0
                    won: parent.finds && !!page.v && page.v.found
                }
                Label {
                    width: page.flS; horizontalAlignment: Text.AlignHCenter
                    font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
                    text: parent.me ? "You" : page.they
                }
                Label {
                    width: page.flS; horizontalAlignment: Text.AlignHCenter
                    font.pixelSize: Math.round(Theme.body * page.u)
                    text: !page.v ? "" : parent.finds ? "Misses: " + page.v.misses + " of " + page.v.max : "Set the word"
                }
            }
        }
    }

    // The keys, as in Letters. Grey keys take no tap now.
    Column {
        id: kb
        spacing: page.gap
        x: Math.round((page.width - width) / 2)
        y: page.height - height - Math.round((page.app.landscape ? 40 : 60) * page.u)
        readonly property bool live: page.phase === "set" || page.phase === "guess"
        Repeater {
            model: page.kbRows
            Row {
                anchors.horizontalCenter: parent.horizontalCenter
                spacing: page.gap
                Repeater {
                    model: modelData.split("")
                    Rectangle {
                        readonly property bool marks: page.phase !== "set"
                        readonly property bool tried: marks && !!page.v && page.v.picked.indexOf(modelData) >= 0
                        readonly property bool hit: marks && !!page.v && page.v.hits.indexOf(modelData) >= 0
                        readonly property bool miss: tried && !hit
                        readonly property bool down: keyTouch.pressed && !tried && kb.live
                        width: page.keyW; height: page.keyH; antialiasing: true; radius: Math.round(8 * page.u)
                        color: down ? Theme.pressed : hit ? (Theme.on ? Theme.goodFill : Theme.ink) : miss && Theme.on ? Theme.badFill : Theme.paper
                        border.width: miss ? Theme.line : hit && Theme.on ? Theme.outline * 2 : Theme.outline
                        border.color: kb.live || tried ? Theme.ink : Theme.grey2
                        Label {
                            anchors.centerIn: parent
                            text: page.up(modelData)
                            font.pixelSize: Math.round(Theme.big * page.u); font.bold: !parent.miss
                            color: parent.down || (parent.hit && !Theme.on) ? Theme.paper : kb.live || parent.tried ? Theme.ink : Theme.grey2
                        }
                        // A used key is struck through: red on a miss with colour, ink on a hit (paper on black).
                        Rectangle {
                            visible: parent.tried && !parent.down
                            anchors.centerIn: parent; width: Math.round(Math.min(parent.width, parent.height) * 0.9); height: Math.max(3, Math.round(6 * page.u))
                            rotation: -35; antialiasing: true
                            color: parent.miss ? Theme.bad : Theme.on ? Theme.ink : Theme.paper
                        }
                        MouseArea { id: keyTouch; anchors.fill: parent; anchors.margins: -page.gap / 2; onClicked: page.key(modelData) }
                    }
                }
            }
        }
    }

    EndCard {
        app: page.app
        result: !page.v || page.phase !== "over" || (page.lk && page.lk.state === "ended") ? "" : page.v.result
        together: page.together
        winWord: "You win"; lossWord: page.v && page.v.mode === "tablet" ? "The tablet wins" : page.together ? page.they + " wins" : "They win"
        againWaits: !page.together && !!page.v && !!page.v.again && !page.v.theyAgain
        text: !page.v ? "" : "Rounds: you " + page.v.me + ", " + page.theyIn + " " + page.v.they + ". The last word: "
            + page.v.word.split("").map(page.up).join("") + "."
            + (page.together ? "" : page.v.theyAgain && !page.v.again ? " The other player wants another match."
                : page.v.again && !page.v.theyAgain ? " Waiting for the other player." : "")
        onAgain: {
            // "Try level N?" (shell/EndCard.qml): a new match at that level; app.newGame puts the level in.
            if (page.app.nextLevel > 0) page.app.newGame({ mode: "tablet", lang: page.v.lang, rounds: page.v.rounds })
            else page.app.act({ again: true })
        }
    }

    LinkCard { id: card; app: page.app; lk: page.lk; game: "Letters for two"; readyText: "Type my word"; onNewGame: newSheet.open() }


    // New: "Who plays?" and the game's own rows (shell/WhoSheet.qml); two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "letterstwo"; lk: page.lk; title: "New match"
        current: page.v && page.v.mode === "tablet" ? "tablet" : ""
        linkOpts: ({ mode: "linked", lang: lang.value, rounds: rounds.value })
        onStart: (way) => page.app.newGame({ mode: "tablet", level: lv.value, lang: lang.value, rounds: rounds.value })
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level: misses allowed"; value: page.v && page.v.mode === "tablet" ? page.v.level : 2; options: [[1, "Ten"], [2, "Eight"], [3, "Six"]]
            names: ["Ten misses", "Eight misses", "Six misses"] }
        Choice { id: lang; width: parent.width; u: page.u; title: "Language"; value: page.v ? page.v.lang : "de"; options: [["de", "German"], ["en", "English"]] }
        Choice { id: rounds; width: parent.width; u: page.u; title: "Rounds"; value: page.v ? page.v.rounds : 4; options: [[2, "2"], [4, "4"], [6, "6"]] }
    }
}
