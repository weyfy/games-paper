import QtQuick
import "../../shell"

// Chess. Portrait: the bar, the far player's line, the board (1600 px at u = 1), the near player's line, the buttons.
// Landscape: the board on the left at full height; the side panel holds the bar's buttons, the clocks, the moves.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int gap: Math.round(10 * u)

    // Whose turn the screen may take.
    readonly property bool myTurn: !!v && v.result === "" && !app.thinking && !app.busy
        && (v.mode === "two" || (v.human === "w") === v.white)
    property bool flipped: false
    property bool flipSet: false // the player turned the board by hand
    onVChanged: {
        if (v && !flipSet) flipped = v.mode === "tablet" && v.human === "b"
        if (!v) return
        // A full refresh every few moves clears what fast refreshes leave behind.
        const n = v.moves.length
        if (Prefs.refreshEvery > 0 && n > 0 && n !== lastCount && n % Prefs.refreshEvery === 0) app.redraw()
        lastCount = n
        clockBase = Date.now()
    }
    property int lastCount: -1
    readonly property bool faceToFace: !!v && v.mode === "two" && Prefs.faceToFace

    // The clocks run here between views; the helper keeps the true time and charges it at each move.
    property double clockBase: Date.now()
    property double now: Date.now()
    Timer { interval: 1000; repeat: true; running: !!page.v && page.v.clock > 0 && page.v.running !== ""; onTriggered: page.tick() }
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
                model: page.taken(pl.side).split("").filter(c => c !== "")
                Image {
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
            radius: Math.round(8 * page.u); antialiasing: false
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
        status: page.v ? page.v.status : ""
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
        Btn { u: page.u; text: "New game"; strong: true; onClicked: newSheet.open() }
        Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.busy; onClicked: page.app.act({ undo: true }) }
        Btn {
            u: page.u; text: page.v && page.v.mode === "two" ? "Draw" : "Resign"
            enabled: !!page.v && page.v.result === ""
            onClicked: confirmSheet.ask(page.v.mode === "two" ? "draw" : "resign")
        }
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
                Btn { u: page.u; quiet: true; text: "Turn"; onClicked: page.app.rotate() }
                Btn { u: page.u; quiet: true; text: "Redraw"; onClicked: page.app.redraw() }
            }
            Label { font.bold: true; font.pixelSize: Math.round(Theme.title * page.u); text: "Chess" }
            PlayerLine { width: parent.width; side: page.farSide }
            PlayerLine { width: parent.width; side: page.nearSide }
            Label {
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * page.u); font.bold: true
                text: page.v ? page.v.status : ""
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
            Btn { width: sideButtons.bw; u: page.u; text: "New game"; strong: true; onClicked: newSheet.open() }
            Btn { width: sideButtons.bw; u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo && !page.app.busy; onClicked: page.app.act({ undo: true }) }
            Btn {
                width: sideButtons.bw; u: page.u; text: page.v && page.v.mode === "two" ? "Draw" : "Resign"
                enabled: !!page.v && page.v.result === ""
                onClicked: confirmSheet.ask(page.v.mode === "two" ? "draw" : "resign")
            }
            Btn { width: sideButtons.bw; u: page.u; text: "Flip"; onClicked: { page.flipSet = true; page.flipped = !page.flipped } }
            Btn { width: sideButtons.bw; u: page.u; text: "Board"; onClicked: lookSheet.open() }
        }
    }

    // The moves in pairs: "12. Nf3 Nc6". The newest pair stays in sight.
    component MoveList: ListView {
        id: ml
        clip: true
        boundsBehavior: Flickable.StopAtBounds
        flickDeceleration: 100000
        model: page.v ? Math.ceil(page.v.moves.length / 2) : 0
        onCountChanged: positionViewAtEnd()
        delegate: Item {
            width: ml.width; height: Math.round(54 * page.u)
            Label { x: 0; width: Math.round(90 * page.u); font.pixelSize: Math.round(Theme.body * page.u); color: Theme.grey3; text: (index + 1) + "." }
            Label { x: Math.round(90 * page.u); font.pixelSize: Math.round(Theme.body * page.u); font.bold: true; text: page.v.moves[2 * index] }
            Label { x: Math.round(300 * page.u); font.pixelSize: Math.round(Theme.body * page.u); font.bold: true; text: page.v.moves[2 * index + 1] || "" }
        }
    }

    // ---- sheets ----
    Sheet {
        id: newSheet
        app: page.app; title: "New game"
        onOk: {
            const o = { mode: mode.value, clock: clock.value }
            if (mode.value === "tablet") { o.side = sideChoice.value; o.level = level.value }
            page.flipSet = false
            page.app.newGame(o)
        }
        Choice { id: mode; width: parent.width; u: page.u; title: "Play"; value: "tablet"; options: [["tablet", "Against the tablet"], ["two", "Two players"]] }
        Choice {
            id: sideChoice; width: parent.width; u: page.u; title: "Your pieces"; value: "w"; visible: mode.value === "tablet"
            options: [["w", "White"], ["b", "Black"], ["random", "Random"]]
        }
        Choice {
            id: level; width: parent.width; u: page.u; title: "Level of the tablet (1 easy, 8 strong)"; value: 3
            visible: mode.value === "tablet"
            options: [[1, "1"], [2, "2"], [3, "3"], [4, "4"], [5, "5"], [6, "6"], [7, "7"], [8, "8"]]
        }
        Choice {
            id: clock; width: parent.width; u: page.u; title: "Clock, minutes per player"; value: 0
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
        Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u); text: "Undo can take it back." }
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
            radius: Math.round(16 * page.u); antialiasing: false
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
                        radius: Math.round(12 * page.u); antialiasing: false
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
