import QtQuick
import "../../shell"

// Draw and guess: two tablets through the game room. The drawer picks a word and draws it with the pen;
// the guesser sees each line once the pen lifts and types guesses on the on-screen letters. The helper and
// the room hold every rule (drawguess.go); the guesser's view never holds the word before the round ends.
// On one tablet alone the page only explains that a second tablet is needed: the tablet cannot guess.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property var lk: v && v.link ? v.link : null
    readonly property string phase: v && v.phase ? v.phase : ""
    readonly property bool linkedUp: !!lk && (lk.state === "play" || lk.state === "away")
    readonly property bool free: linkedUp && !lk.pending && post.idle
    readonly property bool drawer: !!v && !!v.draw
    readonly property int gap: Math.round(40 * u)
    property string typed: ""
    property int colour: 0
    property int thick: 0

    PointHandler { onActiveChanged: if (active) linkCard.wake() }
    PenPost { id: post; app: page.app; mark: function () { return page.v && page.v.pic ? page.v.pic.rev + ":" + page.v.pic.strokes.length : "" } }
    onPhaseChanged: { typed = ""; if (phase !== "draw") post.drop() }
    readonly property int wrong: v && v.guesses ? v.guesses.length : 0
    onWrongChanged: typed = ""

    // At a table of two tablets the other person has a name (lk.with).
    readonly property bool together: !!lk && !!lk.together
    readonly property string otherOne: together ? lk.with : "The other player"
    function linkText() {
        if (!lk) return ""
        if (lk.state === "away") return together ? lk.text : "The other player is gone for now."
        if (lk.note !== "") return lk.note
        if (lk.pending || !post.idle) return "Sending …"
        if (lk.trying) return "The room does not answer. Trying again."
        return ""
    }
    function status() {
        if (!v || phase === "") return "Two tablets: one draws, one guesses."
        if (phase === "end") return "The match is over."
        return "Round " + v.round + " of " + v.rounds + ". You " + v.score[0] + ", " + (together ? lk.with : "them") + " " + v.score[1] + "."
    }
    function blanks() {
        if (!v) return ""
        let s = ""
        for (let i = 0; i < v.letters; i++) s += (i < typed.length ? typed[i].toUpperCase() : "_") + " "
        return s.trim()
    }

    Bar {
        id: bar
        app: page.app; title: "Draw and guess"; width: parent.width
        status: page.linkText() !== "" ? page.linkText() : page.status()
        Btn { u: page.u; quiet: true; text: "Code"; visible: !!page.lk && linkCard.hidden && page.lk.state === "waiting"; onClicked: linkCard.hidden = false }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    // One tablet alone: what the game needs.
    Column {
        visible: !page.lk
        x: page.gap; y: bar.height + page.gap; width: page.width - 2 * page.gap
        spacing: Math.round(30 * page.u)
        Label { width: parent.width; wrapMode: Text.Wrap; font.bold: true; font.pixelSize: Math.round(Theme.title * page.u); text: "Two tablets needed" }
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.big * page.u)
            text: "One player draws a word with the pen. The other guesses it on a second tablet. The tablet cannot guess a drawing, so there is no game against it."
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "Room: " + (page.app.room.address !== "" ? page.app.room.address : "not set")
        }
        Flow {
            width: parent.width; spacing: Math.round(20 * page.u)
            Btn { u: page.u; strong: true; text: "Play on two tablets"; onClicked: newSheet.open("tablets") }
            Btn { u: page.u; text: "With a code"; onClicked: newSheet.openCode() }
            Btn { u: page.u; quiet: true; text: "Room address"; onClicked: linkCard.openAddress() }
        }
    }

    // The picture: square, left in landscape, on top upright.
    readonly property int padSize: land ? Math.min(height - bar.height - 2 * gap, width - Math.round(760 * u))
                                        : Math.min(width - 2 * gap, height - bar.height - 2 * gap - Math.round(820 * u))
    PenPad {
        id: pad
        visible: !!page.lk && (page.phase === "draw" || page.phase === "done" || page.phase === "end")
        x: page.gap; y: bar.height + page.gap
        width: page.padSize; height: page.padSize
        drawing: page.v ? page.v.pic : null
        canDraw: page.drawer && page.phase === "draw" && page.linkedUp && (page.v.lines < page.v.maxLines || !post.idle)
        held: !post.idle
        colour: page.colour; thick: page.thick
        onPiece: (s) => post.send({ stroke: s })
        Label {
            anchors.centerIn: parent; width: parent.width - 80 * page.u; wrapMode: Text.Wrap
            horizontalAlignment: Text.AlignHCenter
            visible: page.phase === "draw" && !!page.v && page.v.pic.strokes.length === 0 && !pad.down && post.idle
            font.pixelSize: Math.round(Theme.big * page.u); color: Theme.grey3
            text: page.drawer ? "Draw here with the pen." : "The drawing shows here, line by line."
        }
    }

    // Beside or under the picture.
    Column {
        id: side
        visible: !!page.lk && page.phase !== ""
        x: page.land && pad.visible ? pad.x + pad.width + page.gap : page.gap
        y: page.land || !pad.visible ? bar.height + page.gap : pad.y + pad.height + page.gap
        width: page.width - x - page.gap
        spacing: Math.round(24 * page.u)

        // Choosing the word.
        Label {
            visible: page.phase === "pick"; width: parent.width; wrapMode: Text.Wrap
            font.bold: true; font.pixelSize: Math.round(Theme.title * page.u)
            text: !page.drawer ? page.otherOne + " chooses a word." : page.v && page.v.own ? "Type a word to draw." : "Choose a word to draw."
        }
        Label {
            visible: page.phase === "pick" && !page.drawer; width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.big * page.u)
            text: "You guess this round. The lines show here as they are drawn."
        }
        Flow {
            visible: page.phase === "pick" && page.drawer && !!page.v && !page.v.own
            width: parent.width; spacing: Math.round(20 * page.u)
            Repeater {
                id: rep1; readonly property var items: page.v && page.v.offer ? page.v.offer : []
                model: items.length
                Btn { readonly property var modelData: rep1.items[index]; u: page.u; textSize: Theme.big; text: modelData; enabled: page.free; onClicked: page.app.act({ pick: index }) }
            }
            Btn { u: page.u; quiet: true; text: "New words"; enabled: page.free; onClicked: page.app.act({ giveUp: true }) }
        }
        Rectangle {
            visible: page.phase === "pick" && page.drawer && !!page.v && page.v.own
            width: Math.min(parent.width, Math.round(900 * page.u)); height: Math.round(Theme.touch * page.u)
            radius: Math.round(10 * page.u); antialiasing: true
            color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
            Label { anchors.centerIn: parent; font.bold: true; font.pixelSize: Math.round(Theme.big * page.u); text: page.typed.toUpperCase() }
        }

        // Drawing: the word and the pen.
        Label {
            visible: page.phase === "draw" && page.drawer; width: parent.width; wrapMode: Text.Wrap
            font.bold: true; font.pixelSize: Math.round(Theme.title * page.u)
            text: "Draw: " + (page.v && page.v.word ? page.v.word : "")
        }
        Label {
            visible: page.phase === "draw" && page.drawer; width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: page.v ? "Lines " + page.v.lines + " of " + page.v.maxLines + ". No letters or numbers." : ""
        }
        Flow {
            visible: page.phase === "draw" && page.drawer
            width: parent.width; spacing: Math.round(16 * page.u)
            Repeater {
                model: Theme.on ? [[0, "Black", Theme.ink], [1, "Red", Theme.red], [2, "Blue", Theme.blue], [3, "Green", Theme.green]] : []
                Btn {
                    u: page.u; quiet: true; text: modelData[1]; on: page.colour === modelData[0]
                    onClicked: page.colour = modelData[0]
                    Rectangle {
                        anchors.left: parent.left; anchors.right: parent.right; anchors.bottom: parent.bottom
                        anchors.margins: Math.round(10 * page.u); height: Math.round(10 * page.u); color: modelData[2]
                    }
                }
            }
            Btn { u: page.u; quiet: true; text: "Thin"; on: page.thick === 0; onClicked: page.thick = 0 }
            Btn { u: page.u; quiet: true; text: "Thick"; on: page.thick === 1; onClicked: page.thick = 1 }
        }
        Flow {
            visible: page.phase === "draw" && page.drawer
            width: parent.width; spacing: Math.round(16 * page.u)
            Btn { u: page.u; text: "Undo"; enabled: page.free && !!page.v && page.v.lines > 0; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; quiet: true; text: "Give up"; enabled: page.free; onClicked: page.app.act({ giveUp: true }) }
        }

        // Guessing.
        Label {
            visible: page.phase === "draw" && !page.drawer; width: parent.width; wrapMode: Text.Wrap
            font.bold: true; font.pixelSize: Math.round(Theme.title * page.u); font.letterSpacing: Math.round(4 * page.u)
            text: page.blanks()
        }
        Label {
            visible: page.phase === "draw" && !page.drawer; width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: page.v ? page.v.letters + " letters. Guesses left: " + (page.v.maxGuesses - page.wrong) + "." : ""
        }
        KeyRow {
            visible: (page.phase === "draw" && !page.drawer) || (page.phase === "pick" && page.drawer && !!page.v && page.v.own)
            width: parent.width; u: page.u; keyWidth: 110 * page.u
            keys: "ABCDEFGHIJKLMNOPQRSTUVWXYZ"; cover: true
            onKey: (k) => {
                if (k === "del") page.typed = page.typed.slice(0, -1)
                else if (page.typed.length < 16) page.typed += k.toLowerCase()
            }
        }
        Flow {
            visible: page.phase === "draw" && !page.drawer
            width: parent.width; spacing: Math.round(16 * page.u)
            Btn { u: page.u; strong: true; text: "Guess"; enabled: page.free && page.typed.length > 0 && !!page.v && page.v.pic.strokes.length > 0; onClicked: page.app.act({ guess: page.typed }) }
            Btn { u: page.u; quiet: true; text: "Give up"; enabled: page.free; onClicked: page.app.act({ giveUp: true }) }
        }
        Btn {
            visible: page.phase === "pick" && page.drawer && !!page.v && page.v.own
            u: page.u; strong: true; text: "Draw this word"; enabled: page.free && page.typed.length >= 2
            onClicked: page.app.act({ word: page.typed })
        }

        // The round is over.
        Label {
            visible: page.phase === "done" || page.phase === "end"; width: parent.width; wrapMode: Text.Wrap
            font.bold: true; font.pixelSize: Math.round(Theme.title * page.u)
            color: page.v && page.v.hit ? Theme.good : Theme.ink
            text: !page.v ? "" : page.v.hit ? "✓ Guessed: " + page.v.word : "The word was: " + page.v.word
        }
        Label {
            visible: page.phase === "done"; width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.big * page.u)
            text: !page.v ? "" : page.v.gave === "me" ? "You gave up the round." : page.v.gave === "other" ? page.otherOne + " gave up the round."
                : page.v.hit ? "Points this round go to both players." : "Six wrong guesses: no points this round."
        }
        Btn {
            visible: page.phase === "done"
            u: page.u; strong: true; text: page.v && page.v.round >= page.v.rounds ? "See the result" : "Next round"
            enabled: page.free; onClicked: page.app.act({ next: true })
        }

        // Wrong guesses, on both tablets.
        Label {
            visible: page.wrong > 0 && page.phase !== "pick"; width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: "Wrong: " + (page.v && page.v.guesses ? page.v.guesses.join(", ") : "")
        }
    }

    EndCard {
        app: page.app
        result: !page.v || page.phase !== "end" || (page.lk && page.lk.state === "ended") ? "" : page.v.result
        together: page.together
        winWord: "You win"; lossWord: page.together ? page.otherOne + " wins" : "They win"
        text: page.v ? "Points: you " + page.v.score[0] + ", " + (page.together ? page.otherOne : "them") + " " + page.v.score[1] + "." : ""
        onAgain: page.app.act({ again: true })
    }

    LinkCard { id: linkCard; app: page.app; game: "Draw and guess"; waitButton: "Wait here"; onNewGame: newSheet.open() }

    // New: two tablets through the lobby, or with a code (shell/WhoSheet.qml); there is no game on one tablet.
    WhoSheet {
        id: newSheet
        app: page.app; game: "drawguess"; lk: page.lk
        linkOpts: ({ mode: "linked", rounds: rounds.value, own: words.value === "own" })
        codeLine: "The game room shows a code. The second tablet types it to play."
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "Draw and guess needs two tablets. The tablet cannot guess a drawing, so there is no game against it."
        }
        Choice { id: rounds; width: parent.width; u: page.u; title: "Rounds"; value: page.v && page.v.rounds ? page.v.rounds : 6; options: [[4, "4"], [6, "6"], [8, "8"]] }
        Choice {
            id: words; width: parent.width; u: page.u; title: "Words"
            value: page.v && page.v.own ? "own" : "list"
            options: [["list", "From the list"], ["own", "Own word (house rule)"]]
        }
    }
}
