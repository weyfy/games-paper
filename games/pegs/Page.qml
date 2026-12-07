import QtQuick
import "../../shell"

// Peg solitaire. Tap a peg, then the empty hole two steps away to jump into; the jumped peg comes off. A tap on a
// hole that only one jump can reach makes that jump at once. The board is wood (light grey) and takes the width
// upright, the height on its side. Pegs are red (white) discs with a black edge; an empty hole is a white disc
// with a grey ring, a little smaller than a peg, so it reads at arm's length. The picked peg wears a thick blue
// (black) ring; the holes it can jump into show a blue (black) ring. Hint makes one jump and frames its two holes
// green (thick black).
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property int toolsW: land ? Math.round(400 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(170 * u)
    // The board takes the width (upright) or the free height (on its side).
    readonly property int cell: Math.min(Math.floor((width - toolsW - 40 * u) / 7),
        Math.floor((height - bar.height - toolsH - 40 * u) / 7))
    property int pick: -1
    property int down: -1
    readonly property bool done: !!v && v.over

    // The jumps out of the picked peg, and the jumps into each hole, from the view's list.
    function from(c) { return v ? v.jumps.filter(j => j[0] === c) : [] }
    function into(c) { return v ? v.jumps.filter(j => j[2] === c) : [] }
    function target(c) { return pick >= 0 && from(pick).some(j => j[2] === c) }

    onVChanged: if (!v || v.cells[pick] !== "o" || from(pick).length === 0) pick = -1

    function tapped(c) {
        if (!v || c < 0 || v.cells[c] === " ") return
        if (v.cells[c] === "o") {
            if (pick === c) { pick = -1; return }
            if (from(c).length === 0) { app.notice("This peg has no jump: it needs a peg beside it and an empty hole behind that.", false); return }
            pick = c
            return
        }
        if (pick >= 0 && target(c)) { app.act({ jump: { from: pick, to: c } }); return }
        const js = into(c)
        if (js.length === 1) { app.act({ jump: { from: js[0][0], to: c } }); return }
        app.notice(js.length > 1 ? "More than one peg can jump here: tap the peg first."
            : "No peg can jump into this hole now.", false)
    }

    Bar {
        id: bar
        app: page.app; title: "Peg solitaire"; width: parent.width
        status: !page.v ? "" : page.v.hintFrom >= 0 && !page.v.over
            ? "Pegs left: " + page.v.pegs + ". Hint: the jump between the framed holes." : page.v.status
        Btn { u: page.u; quiet: true; text: "New"; onClicked: newSheet.open() }
    }

    Item {
        id: board
        width: 7 * page.cell; height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        // The wood of the cross: a band across and a band down, three holes wide.
        Repeater {
            model: 2
            Rectangle {
                x: index === 0 ? 0 : 2 * page.cell; y: index === 0 ? 2 * page.cell : 0
                width: index === 0 ? 7 * page.cell : 3 * page.cell; height: index === 0 ? 3 * page.cell : 7 * page.cell
                color: Theme.on ? Theme.wood : Theme.grey1
                antialiasing: true; radius: Math.round(page.cell * 0.2)
            }
        }
        Repeater {
            model: 49
            Item {
                id: h
                readonly property string c: page.v ? page.v.cells[index] : " "
                readonly property bool hinted: !!page.v && (page.v.hintFrom === index || page.v.hintTo === index)
                visible: c !== " "
                x: (index % 7) * page.cell; y: Math.floor(index / 7) * page.cell
                width: page.cell; height: page.cell
                Rectangle {
                    visible: h.hinted
                    anchors.fill: parent; anchors.margins: Math.round(page.cell * 0.04)
                    color: "transparent"; antialiasing: true; radius: Math.round(page.cell * 0.12)
                    border.width: Math.max(7, Math.round(page.cell * 0.07))
                    border.color: Theme.on ? Theme.good : Theme.ink
                }
                // An empty hole.
                Rectangle {
                    visible: h.c === "."
                    anchors.centerIn: parent
                    width: Math.round(page.cell * 0.44); height: width; radius: width / 2; antialiasing: true
                    color: Theme.on ? Theme.paper : Theme.grey2
                    border.width: Theme.line * 2; border.color: Theme.grey3
                }
                // A peg.
                Rectangle {
                    visible: h.c === "o"
                    anchors.centerIn: parent
                    width: Math.round(page.cell * 0.62); height: width; radius: width / 2; antialiasing: true
                    color: page.down === index && !page.app.calm ? Theme.pressed : Theme.on ? Theme.red : Theme.paper
                    border.width: page.pick === index ? Math.max(9, Math.round(page.cell * 0.1)) : Theme.outline
                    border.color: page.pick === index && Theme.on ? Theme.blue : Theme.ink
                }
                Sign {
                    visible: page.target(index)
                    anchors.centerIn: parent; width: Math.round(page.cell * 0.66); height: width
                    kind: "ring"; colour: Theme.on ? Theme.blue : Theme.ink
                }
            }
        }
        MouseArea {
            anchors.fill: parent
            enabled: !!page.v && !page.done
            function at(m) {
                const c = Math.floor(m.x / page.cell), r = Math.floor(m.y / page.cell)
                return c >= 0 && c < 7 && r >= 0 && r < 7 ? r * 7 + c : -1
            }
            onPressed: (m) => page.down = at(m)
            onCanceled: page.down = -1
            onReleased: (m) => {
                const i = at(m), was = page.down
                page.down = -1
                if (i >= 0 && i === was) page.tapped(i)
            }
        }
    }

    Flow {
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : page.height - page.toolsH + Math.round(30 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        spacing: Math.round(24 * page.u)
        Btn { u: page.u; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: { page.pick = -1; page.app.act({ undo: true }) } }
        Btn { u: page.u; text: "Hint"; enabled: !!page.v && !page.done; onClicked: { page.pick = -1; page.app.act({ hint: true }) } }
    }

    EndCard {
        app: page.app
        result: !page.v ? "" : page.v.won ? "win" : page.v.over ? "loss" : ""
        winWord: "One peg left"
        lossWord: "No jump left"
        text: !page.v ? "" : !page.v.won ? "Pegs left: " + page.v.pegs + ". Undo takes jumps back."
            : (page.v.centre ? "It stands where the first hole was. " : "")
              + (page.v.hints > 0 ? "With " + page.v.hints + (page.v.hints === 1 ? " hint" : " hints") : "Without a hint")
              + (page.v.undos > 0 ? " and " + page.v.undos + (page.v.undos === 1 ? " undo." : " undos.") : ".")
        onAgain: page.app.newGame({ board: page.v.board })
    }

    Sheet {
        id: newSheet
        app: page.app; pic: page.app.gameId; title: "New board"
        onOk: page.app.newGame({ board: "cross" })
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "The cross of 33 holes, every hole full but the middle one."
        }
    }
}
