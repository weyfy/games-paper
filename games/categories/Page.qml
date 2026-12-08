import QtQuick
import "../../shell"

// Categories: one letter, five categories, an answer box for each. The player writes with the pen; the
// helper (or the game room, linked) holds every rule (categories.go). While both write, the view holds only
// the player's own boxes; after the writing both answers show side by side and each player marks the other's.
// Against the tablet, the tablet's answers are typed words and the player marks their own handwriting.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property var lk: v && v.link ? v.link : null
    readonly property string phase: v && v.phase ? v.phase : ""
    readonly property bool tablet: !!v && v.mode === "tablet"
    readonly property bool linkedUp: !lk || lk.state === "play" || lk.state === "away"
    readonly property bool free: linkedUp && !(lk && lk.pending) && post.idle
    readonly property bool open: phase === "mark" || phase === "done" || phase === "end"
    readonly property int gap: Math.round(40 * u)
    readonly property int rowGap: Math.round(open ? 24 * u : 20 * u)
    readonly property int labelW: Math.round(330 * u)
    // Writing in landscape: the letter, the line and the buttons stand in a column at the right, and the boxes
    // take the rest of the width and the whole height (O6).
    readonly property bool side: app.landscape && phase === "write"
    readonly property int sideW: side ? Math.round(420 * u) : 0
    property int cur: 0     // the box of the last line: Undo and Clear work there

    PointHandler { onActiveChanged: if (active) linkCard.wake() }
    PenPost {
        id: post; app: page.app
        mark: function () { return page.v && page.v.mine ? page.v.mine.map(d => d.rev + ":" + d.strokes.length).join(",") : "" }
    }
    onPhaseChanged: if (phase !== "write") post.drop()
    readonly property string roundKey: v ? v.round + v.letter : ""
    onRoundKeyChanged: cur = 0
    // At a table of two tablets the other person has a name (lk.with).
    readonly property bool together: !!lk && !!lk.together
    readonly property string other: tablet ? "the tablet" : together ? lk.with : "the other player"
    readonly property string otherCap: tablet ? "The tablet" : together ? lk.with : "The other player"

    function linkText() {
        if (!lk) return ""
        if (lk.state === "away") return together ? lk.text : "The other player is gone for now."
        if (lk.note !== "") return lk.note
        if (lk.pending || !post.idle) return "Sending …"
        if (lk.trying) return "The room does not answer. Trying again."
        return ""
    }
    function status() {
        if (!v || phase === "") return ""
        if (phase === "end") return "The match is over."
        return "Round " + v.round + " of " + v.rounds + ". You " + v.score[0] + ", " + (tablet ? "tablet " : together ? lk.with + " " : "them ") + v.score[1] + "."
    }
    function info() {
        if (!v) return ""
        if (phase === "write") {
            if (v.stopped === "me") return "You stopped. " + otherCap + " writes a few more lines."
            if (v.stopped === "other") return otherCap + " called stop. " + (v.grace > 0 ? "You have " + v.grace + (v.grace === 1 ? " more line." : " more lines.") : "No lines left: tap Done.")
            if (tablet) return "The tablet calls stop after " + v.tabletStops + " of your lines. Lines used: " + v.myLines + "."
            return "Write one word in each box. " + otherCap + " has drawn " + v.theirLines + (v.theirLines === 1 ? " line." : " lines.")
        }
        if (phase === "mark") {
            if (v.done) return "Your marks are in. Waiting for " + other + "."
            return tablet ? "Judge your own answers: tap to change right and wrong. Then tap Done."
                          : "Judge " + (together ? lk.with + "'s" : "their") + " answers: tap to change right and wrong. Then tap Done."
        }
        return "This round: you " + v.points[0] + ", " + other + " " + v.points[1] + "."
    }
    // Who judges which answers: linked, mine judges theirs; against the tablet, I judge my own.
    function judged(b) { return !v ? false : tablet ? v.myRight[b] : v.theirRight[b] }
    function judgedEmpty(b) { return !v ? true : tablet ? v.mine[b].strokes.length === 0 : v.theirs[b].strokes.length === 0 }

    Bar {
        id: bar
        app: page.app; title: "Categories"; width: parent.width
        status: page.linkText() !== "" ? page.linkText() : page.status()
        Btn { u: page.u; quiet: true; text: "Code"; visible: !!page.lk && linkCard.hidden && page.lk.state === "waiting"; onClicked: linkCard.hidden = false }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    // The letter and what happens now.
    Grid {
        id: head
        visible: page.phase !== ""
        x: page.side ? page.width - page.gap - page.sideW : page.gap; y: bar.height + Math.round(page.gap / 2)
        width: page.side ? page.sideW : page.width - 2 * page.gap
        columns: page.side ? 1 : 2
        spacing: page.gap; verticalItemAlignment: Grid.AlignVCenter
        Rectangle {
            width: Math.round(150 * page.u); height: width
            radius: Math.round(14 * page.u); antialiasing: true
            color: Theme.paper; border.width: Theme.outline * 2; border.color: Theme.ink
            Label { anchors.centerIn: parent; font.bold: true; font.pixelSize: Math.round(110 * page.u); text: page.v ? page.v.letter : "" }
        }
        Label {
            width: page.side ? parent.width : parent.width - Math.round(150 * page.u) - page.gap
            wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.big * page.u)
            text: page.info()
        }
    }

    // Sizes: the boxes fill the room between the letter and the buttons.
    readonly property int boxTop: side ? bar.height + Math.round(gap / 2) : head.y + head.height + Math.round(page.gap / 2)
    readonly property int toolsH: Math.round((Theme.touch + 40) * u)
    readonly property int rowRoom: Math.floor((height - boxTop - (side ? 0 : toolsH) - gap) / 5) - rowGap
    readonly property int markBtnH: Math.round((Theme.touch + 70) * u)
    // Writing: one wide box beside the category name.
    readonly property int padW: Math.min(width - 3 * gap - labelW - (side ? sideW + gap : 0), 5 * rowRoom)
    // Marking: two boxes side by side.
    readonly property int halfW: Math.min(Math.floor((width - 4 * gap - labelW) / 2), 5 * rowRoom)
    readonly property int halfH: Math.round(halfW / 5)

    // Column heads of the marking.
    Row {
        visible: page.open
        x: page.gap * 2 + page.labelW; y: page.boxTop - Math.round(10 * page.u)
        spacing: page.gap
        Label { width: page.halfW; font.bold: true; font.pixelSize: Math.round(Theme.body * page.u); text: "You" }
        Label { width: page.halfW; font.bold: true; font.pixelSize: Math.round(Theme.body * page.u); text: page.tablet ? "The tablet" : page.together ? page.otherCap : "Them" }
    }

    Column {
        id: rows
        visible: page.phase !== ""
        x: page.gap; y: page.boxTop + (page.open ? Math.round(50 * page.u) : 0)
        spacing: page.rowGap
        Repeater {
            model: 5
            Row {
                id: row
                required property int index
                readonly property int b: index
                spacing: page.gap
                height: page.open ? Math.max(page.halfH, page.markBtnH) : Math.round(page.padW / 5)
                Column {
                    width: page.labelW
                    spacing: Math.round(10 * page.u)
                    Label {
                        width: parent.width; wrapMode: Text.Wrap
                        font.bold: true; font.pixelSize: Math.round(Theme.big * page.u)
                        text: (page.phase === "write" && page.cur === row.b ? "› " : "") + (page.v && page.v.cats ? page.v.cats[row.b] : "")
                    }
                    Btn {
                        visible: page.open
                        u: page.u; quiet: page.judgedEmpty(row.b)
                        text: page.judgedEmpty(row.b) ? "Empty" : page.judged(row.b) ? "✓ Right" : "✗ Wrong"
                        enabled: page.phase === "mark" && page.free && !!page.v && !page.v.done && !page.judgedEmpty(row.b)
                        onClicked: page.app.act({ mark: row.b, right: !page.judged(row.b) })
                    }
                }
                // My box: the pen while writing, my answer in the marking.
                PenPad {
                    id: pad
                    width: page.open ? page.halfW : page.padW
                    height: Math.round(width / 5)
                    gridW: 1000; gridH: 200
                    drawing: page.v && page.v.mine ? page.v.mine[row.b] : null
                    canDraw: page.phase === "write" && page.linkedUp && !!page.v && page.v.stopped !== "me"
                        && (page.v.stopped !== "other" || page.v.grace > 0 || !post.idle || pad.down)
                    held: !post.idle
                    onStarted: page.cur = row.b
                    onPiece: (s) => post.send({ box: row.b, stroke: s })
                    Tick { u: page.u; visible: page.open; ok: !!page.v && page.v.myRight[row.b]; empty: !!page.v && page.v.mine[row.b].strokes.length === 0 }
                }
                // Their box, from the marking on.
                PenPad {
                    visible: page.open && !page.tablet
                    width: page.halfW; height: page.halfH
                    gridW: 1000; gridH: 200
                    drawing: page.open && page.v && page.v.theirs ? page.v.theirs[row.b] : null
                    Tick { u: page.u; ok: !!page.v && page.v.theirRight[row.b]; empty: !!page.v && page.v.theirs[row.b].strokes.length === 0 }
                }
                Rectangle {
                    visible: page.open && page.tablet
                    width: page.halfW; height: page.halfH
                    color: Theme.paper; border.width: Theme.line; border.color: Theme.ink
                    Label {
                        anchors.verticalCenter: parent.verticalCenter; x: Math.round(24 * page.u)
                        font.pixelSize: Math.round(Theme.title * page.u)
                        text: page.v && page.v.tab[row.b] !== "" ? page.v.tab[row.b] : ""
                    }
                    Tick { u: page.u; ok: !!page.v && page.v.theirRight[row.b]; empty: !page.v || page.v.tab[row.b] === "" }
                }
            }
        }
    }

    // A mark in the corner of an answer: ✓ 10 or ✗ 0, readable with colour off.
    component Tick: Rectangle {
        property real u: 1
        property bool ok: false
        property bool empty: false
        anchors.right: parent.right; anchors.top: parent.top
        anchors.margins: Math.round(6 * u)
        width: Math.round(120 * u); height: Math.round(60 * u)
        radius: Math.round(10 * u); antialiasing: true
        color: empty ? Theme.paper : ok ? Theme.goodFill : Theme.badFill
        border.width: Theme.line; border.color: empty ? Theme.grey2 : ok ? Theme.good : Theme.bad
        Label {
            anchors.centerIn: parent; font.bold: true; font.pixelSize: Math.round(Theme.body * u)
            color: parent.empty ? Theme.grey3 : Theme.ink
            text: parent.empty ? "–" : parent.ok ? "✓ 10" : "✗ 0"
        }
    }

    // The buttons under the boxes.
    Flow {
        visible: page.phase !== ""
        x: page.side ? head.x : page.gap; y: page.side ? head.y + head.height + page.gap : page.height - page.toolsH
        width: page.side ? page.sideW : page.width - 2 * page.gap
        spacing: Math.round(20 * page.u)
        Btn {
            visible: page.phase === "write"; u: page.u; text: "Undo"
            enabled: page.free && !!page.v && page.v.stopped !== "me" && page.v.mine[page.cur].strokes.length > 0 && (page.v.stopped !== "other" || page.v.grace > 0)
            onClicked: page.app.act({ box: page.cur, undo: true })
        }
        Btn {
            visible: page.phase === "write"; u: page.u; quiet: true; text: "Clear box"
            enabled: page.free && !!page.v && page.v.stopped !== "me" && page.v.mine[page.cur].strokes.length > 0 && (page.v.stopped !== "other" || page.v.grace > 0)
            onClicked: page.app.act({ box: page.cur, clear: true })
        }
        Btn {
            visible: page.phase === "write"; u: page.u; strong: true
            text: page.v && page.v.stopped === "other" ? "Done" : "Stop"
            enabled: page.free && !!page.v && page.v.stopped !== "me"
            onClicked: page.app.act({ stop: true })
        }
        Btn {
            visible: page.phase === "mark"; u: page.u; strong: true; text: "Done"
            enabled: page.free && !!page.v && !page.v.done
            onClicked: page.app.act({ done: true })
        }
        Btn {
            visible: page.phase === "done"; u: page.u; strong: true
            text: page.v && page.v.round >= page.v.rounds ? "See the result" : "Next round"
            enabled: page.free; onClicked: page.app.act({ next: true })
        }
        // After "Look at the board" the end card is gone: Again stays here (O7).
        Btn {
            visible: page.phase === "end"; u: page.u; strong: true; text: "Again"
            enabled: page.free
            onClicked: page.together ? page.app.lobby({ do: "again", game: page.app.gameId }) : page.app.act({ again: true })
        }
    }

    EndCard {
        app: page.app
        result: !page.v || page.phase !== "end" || (page.lk && page.lk.state === "ended") ? "" : page.v.result
        together: page.together
        winWord: "You win"; lossWord: page.tablet ? "The tablet wins" : page.together ? page.otherCap + " wins" : "They win"
        text: page.v ? "Points: you " + page.v.score[0] + ", " + page.other + " " + page.v.score[1] + "." : ""
        onAgain: {
            // "Try level N?" (shell/EndCard.qml): a new match at that level; app.newGame puts the level in.
            if (page.app.nextLevel > 0) page.app.newGame({ mode: "tablet", rounds: page.v.rounds })
            else page.app.act({ again: true })
        }
    }

    LinkCard { id: linkCard; app: page.app; game: "Categories"; waitButton: "Wait here"; onNewGame: newSheet.open() }

    // New: "Who plays?" and the game's own rows (shell/WhoSheet.qml); two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "categories"; lk: page.lk
        current: page.v && page.v.mode === "tablet" ? "tablet" : ""
        linkOpts: ({ mode: "linked", rounds: rounds.value })
        onStart: (way) => page.app.newGame({ mode: "tablet", level: lv.value, rounds: rounds.value })
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level"; value: page.v && page.v.level ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"]] }
        Choice { id: rounds; width: parent.width; u: page.u; title: "Rounds"; value: page.v && page.v.rounds ? page.v.rounds : 3; options: [[3, "3"], [5, "5"]] }
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: newSheet.way === "tablet" ? "The tablet writes typed answers and cannot read handwriting: you mark your own answers."
                : "Both answers stay secret until the writing ends, so two players need two tablets."
        }
    }
}
