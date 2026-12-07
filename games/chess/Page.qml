import QtQuick
import "../../shell"

// Chess. Portrait: the bar, the far player's line, the board (1600 px at u = 1), the near player's line, the buttons.
// Landscape: the board on the left at full height; the side panel holds the bar's buttons, the clocks, the moves.
// On two devices (v.duo, kit/duo) the game room checks each move; this tablet plays one colour, its own pieces near.
// There is no clock and no agreed draw on two devices; Resign ends the game.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var lk: app.view && app.view.link ? app.view.link : null
    readonly property var v: app.view && (!lk || app.view.duo) ? app.view : null
    readonly property var duo: v && v.duo ? v.duo : null
    // At a table of two tablets the band names the other person; with a code it says "They".
    readonly property string duoThey: lk && lk.together && lk.with ? lk.with : "They"
    readonly property bool offerDraw: !!v && v.mode === "two" && !duo
    readonly property string statusText: duo ? (card.note !== "" ? card.note : duoEnd.line + (duo.mine ? " " + v.status : ""))
        : lk ? card.note : v ? v.status : ""
    readonly property bool land: app.landscape
    readonly property int gap: Math.round(10 * u)

    // Whose turn the screen may take.
    readonly property bool myTurn: !!v && v.result === "" && !(app.thinking && !lk) && !app.busy
        && (duo ? duo.mine && card.free : v.mode === "two" || (v.human === "w") === v.white)
    property bool flipped: false
    property bool flipSet: false // the player turned the board by hand
    onVChanged: {
        if (v && !flipSet) flipped = duo ? duo.side === 1 : v.mode === "tablet" && v.human === "b"
        if (!v) return
        // A full refresh every few moves clears what fast refreshes leave behind.
        const n = v.moves.length
        if (Prefs.refreshEvery > 0 && n > 0 && n !== lastCount && n % Prefs.refreshEvery === 0) app.redraw()
        lastCount = n
        clockBase = Date.now()
    }
    property int lastCount: -1
    readonly property bool faceToFace: offerDraw && Prefs.faceToFace

    // The clocks run here between views; the helper keeps the true time and charges it at each move.
    property double clockBase: Date.now()
    property double now: Date.now()
    Timer { interval: 1000; repeat: true; running: !!page.v && page.v.clock > 0 && page.v.running !== "" && page.app.rulesId === ""; onTriggered: page.tick() }
    property bool flagSent: false
    function msLeft(side) {
        if (!v || v.clock === 0) return 0
        let ms = side === "w" ? v.whiteMs : v.blackMs
        if (v.running === side) ms -= now - clockBase
        return Math.max(0, ms)
    }
    function tick() {
        now = Date.now()
        if (v && v.running !== "" && msLeft(v.running) <= 0 && !flagSent) { flagSent = true; app.act({ flag: true }) }
    }
    onClockBaseChanged: { now = clockBase; flagSent = false }
    function clockText(side) {
        const s = Math.ceil(msLeft(side) / 1000)
        const m = Math.floor(s / 60), r = s % 60
        return m + ":" + (r < 10 ? "0" : "") + r
    }
    function sideName(side) {
        if (!v) return ""
        if (duo) return ((side === "w") === (duo.side === 0) ? "You, " : duoThey + ", ") + (side === "w" ? "white" : "black")
        if (v.mode === "two") return side === "w" ? "White" : "Black"
        if (v.human === side) return "You"
        return "Tablet, level " + v.level
    }
    function taken(side) { return !v ? "" : (side === "w" ? v.takenB : v.takenW) } // what this side has taken
    function materialText(side) {
        if (!v || v.material === 0) return ""
        const m = side === "w" ? v.material : -v.material
        return m > 0 ? "+" + m : ""
    }

    property string pending: "" // a promotion move that waits for its piece
    function tryMove(uci) {
        if (v.promo && v.promo.indexOf(uci) >= 0) { pending = uci; return }
        app.inkMethod = ""
        app.act({ move: uci })
    }

    // One player's line: name, captured pieces, clock. `side` is w or b.
    component PlayerLine: Rectangle {
        id: pl
        property string side: "w"
        property bool upside: false
        readonly property bool toMove: !!page.v && page.v.result === "" && (page.v.white === (side === "w"))
        height: Math.round(96 * page.u)
        color: Theme.paper
        rotation: upside ? 180 : 0
        Rectangle { // a black bar marks the side to move
            visible: pl.toMove
            width: Math.round(16 * page.u); height: parent.height; color: Theme.ink
        }
        Image {
            id: kingIcon
            x: Math.round(28 * page.u); anchors.verticalCenter: parent.verticalCenter
            width: Math.round(72 * page.u); height: width; smooth: true
            source: pl.side === "w" ? "pieces/wK.png" : "pieces/bK.png"
        }
        Label {
            id: nameL
            anchors.left: kingIcon.right; anchors.leftMargin: Math.round(14 * page.u); anchors.verticalCenter: parent.verticalCenter
            font.pixelSize: Math.round(Theme.big * page.u); font.bold: pl.toMove
            text: page.sideName(pl.side)
        }
        Row {
            anchors.left: nameL.right; anchors.leftMargin: Math.round(20 * page.u); anchors.verticalCenter: parent.verticalCenter
            anchors.right: clockBox.left; anchors.rightMargin: Math.round(12 * page.u)
            clip: true
            spacing: -Math.round(14 * page.u)
            Repeater {
                id: rep1; readonly property var items: page.taken(pl.side).split("").filter(c => c !== "")
                model: items.length
                Image {
                    readonly property var modelData: rep1.items[index]
                    width: Math.round(52 * page.u); height: width; smooth: true
                    source: "pieces/" + (modelData === modelData.toUpperCase() ? "w" : "b") + modelData.toUpperCase() + ".png"
                }
            }
            Label {
                leftPadding: Math.round(22 * page.u)
                anchors.verticalCenter: parent.verticalCenter
                font.pixelSize: Math.round(Theme.body * page.u); text: page.materialText(pl.side)
            }
        }
        Rectangle {
            id: clockBox
            visible: !!page.v && page.v.clock > 0
            anchors.right: parent.right; anchors.verticalCenter: parent.verticalCenter
            width: Math.round(200 * page.u); height: Math.round(80 * page.u)
            radius: Math.round(8 * page.u); antialiasing: true
            color: page.v && page.v.running === pl.side ? Theme.ink : Theme.paper
            border.width: Theme.outline; border.color: Theme.ink
            Label {
                anchors.centerIn: parent
                font.pixelSize: Math.round(Theme.big * page.u); font.bold: true; font.family: Theme.sans
                color: page.v && page.v.running === pl.side ? Theme.paper : Theme.ink
                text: page.clockText(pl.side)
            }
        }
    }

    // The far side of the board is black unless the board is turned.
    readonly property string farSide: flipped ? "w" : "b"
    readonly property string nearSide: flipped ? "b" : "w"

    // Sizes: the board takes what is left after the lines and buttons, at most 8 x 202 px at u = 1.
    readonly property int barH: Math.round((Theme.touch + 40) * u)
    readonly property int lineH: Math.round(96 * u)
    readonly property int btnH: Math.round((Theme.touch + 24) * u)
    readonly property int sideW: Math.round(540 * u)
    readonly property int sq: land
        ? Math.floor(Math.min(height - 2 * gap, width - sideW - 3 * gap) / 8)
        : Math.floor(Math.min(width - 2 * gap, height - barH - 2 * lineH - btnH - 4 * gap) / 8)

    // ---- portrait ----
    Bar {
        id: bar
        visible: !page.land
        app: page.app; title: "Chess"
        width: parent.width
        status: page.statusText
    }

    PlayerLine {
        id: farLine
        side: page.farSide
        upside: page.faceToFace && page.farSide === "b" && !page.land
        x: board.x; width: board.width
        y: page.land ? -1000 : bar.height + page.gap
        visible: !page.land
    }

    Board {
        id: board
        app: page.app; view: page.v; sq: page.sq
        flipped: page.flipped
        turnBlack: page.faceToFace
        style: Prefs.boardStyle
        active: page.myTurn && page.pending === ""
        x: page.land ? page.gap : Math.round((page.width - width) / 2)
        y: page.land ? Math.round((page.height - height) / 2) : farLine.y + farLine.height + page.gap
        onMove: (uci) => page.tryMove(uci)
    }

    PlayerLine {
        id: nearLine
        side: page.nearSide
        x: board.x; width: board.width
        y: board.y + board.height + page.gap
        visible: !page.land
    }

    Row {
        id: buttons
        visible: !page.land
        anchors.horizontalCenter: parent.horizontalCenter
        y: nearLine.y + nearLine.height + page.gap + Math.round(12 * page.u)
        spacing: Math.round(18 * page.u)
        Btn { u: page.u; text: "New game"; strong: true; visible: !page.app.togetherLive; onClicked: newSheet.open() }
        Btn { u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.busy; onClicked: page.app.act({ undo: true }) }
        Btn {
            u: page.u; text: page.offerDraw ? "Draw" : "Resign"
            visible: !page.duo || !page.duo.over
            enabled: !!page.v && page.v.result === "" && (!page.duo || page.myTurn)
            onClicked: confirmSheet.ask(page.offerDraw ? "draw" : "resign")
        }
        Btn { u: page.u; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
        Btn { u: page.u; text: "Moves"; enabled: !!page.v && page.v.moves.length > 0; onClicked: movesSheet.open() }
        Btn { u: page.u; text: "Flip"; onClicked: { page.flipSet = true; page.flipped = !page.flipped } }
        Btn { u: page.u; text: "Board"; onClicked: lookSheet.open() }
    }

    // ---- landscape: the side panel ----
    Item {
        id: sidePanel
        visible: page.land
        x: board.x + board.width + 2 * page.gap
        width: page.width - x - page.gap
        height: page.height
        Rectangle { x: -page.gap; width: Theme.line; height: parent.height; color: Theme.ink }
        Column {
            id: sideTop
            width: parent.width
            y: Math.round(20 * page.u)
            spacing: Math.round(16 * page.u)
            Flow {
                width: parent.width; spacing: Math.round(14 * page.u)
                Btn { u: page.u; quiet: true; text: "‹ Games"; keys: "Backspace"; onClicked: page.app.back() }
                Btn { u: page.u; quiet: true; text: "Rules"; onClicked: page.app.showRules("chess") }
                Btn { u: page.u; quiet: true; text: "Turn"; onClicked: page.app.rotate() }
                Btn { u: page.u; quiet: true; text: "Redraw"; onClicked: page.app.redraw() }
            }
            Label { font.bold: true; font.pixelSize: Math.round(Theme.title * page.u); text: "Chess" }
            PlayerLine { width: parent.width; side: page.farSide }
            PlayerLine { width: parent.width; side: page.nearSide }
            Label {
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
                text: page.statusText
            }
            Rectangle { width: parent.width; height: Theme.line; color: Theme.ink }
        }
        MoveList {
            anchors.top: sideTop.bottom; anchors.topMargin: Math.round(12 * page.u)
            anchors.bottom: sideButtons.top; anchors.bottomMargin: Math.round(16 * page.u)
            width: parent.width
        }
        Grid {
            id: sideButtons
            anchors.bottom: parent.bottom; anchors.bottomMargin: Math.round(24 * page.u)
            width: parent.width
            columns: 2; spacing: Math.round(14 * page.u)
            readonly property int bw: Math.floor((width - spacing) / 2)
            Btn { width: sideButtons.bw; u: page.u; text: "New game"; strong: true; visible: !page.app.togetherLive; onClicked: newSheet.open() }
            Btn { width: sideButtons.bw; u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.busy; onClicked: page.app.act({ undo: true }) }
            Btn {
                width: sideButtons.bw; u: page.u; text: page.offerDraw ? "Draw" : "Resign"
                visible: !page.duo || !page.duo.over
                enabled: !!page.v && page.v.result === "" && (!page.duo || page.myTurn)
                onClicked: confirmSheet.ask(page.offerDraw ? "draw" : "resign")
            }
            Btn { width: sideButtons.bw; u: page.u; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
            Btn { width: sideButtons.bw; u: page.u; text: "Flip"; onClicked: { page.flipSet = true; page.flipped = !page.flipped } }
            Btn { width: sideButtons.bw; u: page.u; text: "Board"; onClicked: lookSheet.open() }
        }
    }

    // The moves in pairs: "12. Nf3 Nc6", read in pages, never scrolled. A wide list stands in columns, so a
    // whole game fits one page; the newest pairs that fit stay in sight. When more pairs are played than fit,
    // Older and Newer turn one page with one redraw.
    component MoveList: Item {
        id: ml
        readonly property int pairs: page.v ? Math.ceil(page.v.moves.length / 2) : 0
        readonly property int rowH: Math.round(54 * page.u)
        readonly property int turnH: Math.round(Theme.touch * page.u) + Math.round(16 * page.u)
        readonly property int cols: Math.max(1, Math.floor(width / Math.round(480 * page.u)))
        readonly property int colW: Math.floor(width / cols)
        readonly property int fitAll: cols * Math.max(1, Math.floor(height / rowH))
        readonly property bool paged: pairs > fitAll
        readonly property int perCol: Math.max(1, Math.floor((height - (paged ? turnH : 0)) / rowH))
        readonly property int per: cols * perCol
        readonly property int pages: Math.max(1, Math.ceil(pairs / per))
        property int back: 0 // pages back from the newest; a new move shows the newest page again
        onPairsChanged: back = 0
        onVisibleChanged: back = 0
        readonly property int at: Math.min(back, pages - 1)
        readonly property int last: pairs - at * per
        readonly property int first: Math.max(0, last - per)
        clip: true
        Repeater {
            model: ml.last - ml.first
            Item {
                required property int index
                readonly property int pair: ml.first + index
                // Column by column: the oldest pair on top of the first column.
                x: Math.floor(index / ml.perCol) * ml.colW
                y: (index % ml.perCol) * ml.rowH
                width: ml.colW; height: ml.rowH
                Label { x: 0; width: Math.round(90 * page.u); font.pixelSize: Math.round(Theme.body * page.u); color: Theme.grey3; text: (pair + 1) + "." }
                Label { x: Math.round(90 * page.u); font.pixelSize: Math.round(Theme.body * page.u); font.bold: true; text: page.v ? page.v.moves[2 * pair] || "" : "" }
                Label { x: Math.round(290 * page.u); font.pixelSize: Math.round(Theme.body * page.u); font.bold: true; text: page.v ? page.v.moves[2 * pair + 1] || "" : "" }
            }
        }
        Row {
            visible: ml.paged
            anchors.bottom: parent.bottom
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; text: "Older"; enabled: ml.at < ml.pages - 1; onClicked: ml.back = ml.at + 1 }
            Label {
                anchors.verticalCenter: parent.verticalCenter
                font.pixelSize: Math.round(Theme.body * page.u); text: (ml.pages - ml.at) + " / " + ml.pages
            }
            Btn { u: page.u; text: "Newer"; enabled: ml.at > 0; onClicked: ml.back = ml.at - 1 }
        }
    }

    // The end of a game. Against the tablet: win or loss from your side; two players: the winner's colour.
    EndCard {
        app: page.app
        readonly property string res: page.v ? page.v.result : ""
        readonly property bool whiteWon: res === "1-0"
        result: res === "" || page.duo ? "" : res === "1/2-1/2" ? "draw"
            : page.v.mode === "two" ? "win" : (whiteWon === (page.v.human === "w") ? "win" : "loss")
        winWord: page.v && page.v.mode === "two" ? (whiteWon ? "White wins" : "Black wins") : "You win"
        text: page.v ? page.v.status : ""
        onAgain: {
            const o = { mode: page.v.mode, clock: page.v.clock }
            if (page.v.mode === "tablet") { o.side = page.v.human; o.level = page.v.level }
            page.flipSet = false
            page.app.newGame(o)
        }
    }

    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Chess"; onNewGame: newSheet.open() }


    // ---- sheets ----
    // New: "Who plays?" and the game's own rows (shell/WhoSheet.qml); two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "chess"; lk: page.lk
        current: page.v && !page.duo ? page.v.mode : "tablet"
        linkOpts: ({ mode: "linked" })
        onStart: (way) => { const o = { mode: way, clock: clock.value }; if (way === "tablet") { o.side = sideChoice.value; o.level = level.value }; page.flipSet = false; page.app.newGame(o) }
        Choice {
            id: sideChoice; width: parent.width; u: page.u; title: "Your pieces"; value: "w"; visible: newSheet.way === "tablet"
            options: [["w", "White"], ["b", "Black"], ["random", "Random"]]
        }
        Choice {
            id: level; width: parent.width; u: page.u; title: "Level of the tablet (1 easy, 8 strong)"; value: 3
            visible: newSheet.way === "tablet"
            options: [[1, "1"], [2, "2"], [3, "3"], [4, "4"], [5, "5"], [6, "6"], [7, "7"], [8, "8"]]
        }
        Choice {
            id: clock; width: parent.width; u: page.u; title: "Clock, minutes per player"; value: 0
            visible: newSheet.way !== "tablets"
            options: [[0, "None"], [5, "5"], [10, "10"], [15, "15"], [30, "30"], [60, "60"]]
        }
    }
    Sheet {
        id: lookSheet
        app: page.app; title: "Board"; okText: "Done"
        onOk: { Prefs.boardStyle = style.value; Prefs.refreshEvery = every.value; Prefs.faceToFace = ftf.value; page.app.redraw() }
        onVisibleChanged: if (visible) { style.value = Prefs.boardStyle; every.value = Prefs.refreshEvery; ftf.value = Prefs.faceToFace }
        Choice {
            id: style; width: parent.width; u: page.u; title: "Dark squares"
            options: [["hatch", "Lines (black and white)"], ["grey", "Grey"], ["green", "Green (colour screen)"]]
        }
        Choice {
            id: every; width: parent.width; u: page.u; title: "Full refresh after this many moves"
            options: [[0, "Never"], [4, "4"], [8, "8"], [16, "16"]]
        }
        Choice {
            id: ftf; width: parent.width; u: page.u; title: "Two players across the table: black's pieces look to the far side"
            options: [[false, "No"], [true, "Yes"]]
        }
    }
    Sheet {
        id: confirmSheet
        app: page.app
        property string what: ""
        function ask(w) { what = w; open() }
        title: what === "draw" ? "Agree a draw?" : "Resign this game?"
        okText: what === "draw" ? "Draw" : "Resign"
        onOk: page.app.act(what === "draw" ? { draw: true } : { resign: true })
        Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u); text: page.duo ? "The other player wins this game." : "Undo can take it back." }
    }
    Sheet {
        id: movesSheet
        app: page.app; title: "Moves"; okText: "Close"
        MoveList { width: parent.width; height: Math.round(1000 * page.u) }
    }

    // The piece for a promotion. Large targets; tap outside to cancel.
    Rectangle {
        visible: page.pending !== ""
        anchors.fill: parent; z: 45; color: "transparent"
        MouseArea { anchors.fill: parent; onClicked: page.pending = "" }
        Rectangle {
            anchors.centerIn: parent
            width: promoRow.width + Math.round(80 * page.u); height: promoRow.height + Math.round(160 * page.u)
            color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
            radius: Math.round(16 * page.u); antialiasing: true
            MouseArea { anchors.fill: parent }
            Label {
                anchors.horizontalCenter: parent.horizontalCenter; y: Math.round(24 * page.u)
                font.bold: true; font.pixelSize: Math.round(Theme.big * page.u); text: "The pawn becomes"
            }
            Row {
                id: promoRow
                anchors.horizontalCenter: parent.horizontalCenter; y: Math.round(110 * page.u)
                spacing: Math.round(20 * page.u)
                Repeater {
                    model: ["q", "r", "b", "n"]
                    Rectangle {
                        width: Math.round(220 * page.u); height: width
                        border.width: Theme.outline; border.color: Theme.ink; color: Theme.paper
                        radius: Math.round(12 * page.u); antialiasing: true
                        Image {
                            anchors.centerIn: parent; width: Math.round(190 * page.u); height: width; smooth: true
                            source: "pieces/" + (page.v && page.v.white ? "w" : "b") + modelData.toUpperCase() + ".png"
                        }
                        MouseArea { anchors.fill: parent; onClicked: { const m = page.pending + modelData; page.pending = ""; page.tryMove(m) } }
                    }
                }
            }
        }
    }
}
