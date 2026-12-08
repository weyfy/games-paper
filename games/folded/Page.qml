import QtQuick
import "../../shell"

// Folded drawing: two tablets through the game room. Both draw a part at the same time with the pen (PenPad and
// PenPost, as in Draw and guess); Fold hands the sheet on. Above the pad a thin strip shows the join marks of
// the part before, never more: the room sends nothing else (folded.go, view.go). At the end each figure fills
// its own page, three parts stacked. On one tablet alone the page only explains that a second tablet is needed.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property var lk: v && v.link ? v.link : null
    readonly property bool linkedUp: !!lk && (lk.state === "play" || lk.state === "away")
    readonly property bool free: linkedUp && !lk.pending && post.idle
    readonly property int part: v ? v.part : 0
    readonly property bool end: !!lk && part === 3
    readonly property bool drawing: !!lk && part < 3
    readonly property bool folded: !!v && !!v.done
    readonly property int gap: Math.round(40 * u)
    property int colour: 0
    property int thick: 0
    property int fig: 0 // the figure shown at the end: 0 mine, 1 the other's

    PointHandler { onActiveChanged: if (active) linkCard.wake() }
    PenPost { id: post; app: page.app; mark: function () { return page.v && page.v.mine ? page.v.mine.rev + ":" + page.v.mine.strokes.length : "" } }
    onPartChanged: { post.drop(); fig = 0 }
    onFoldedChanged: if (folded) post.drop()

    readonly property bool together: !!lk && !!lk.together
    readonly property string otherOne: together ? lk.with : "The other player"
    readonly property string partName: v && v.name ? v.name : "head"
    function linkText() {
        if (!lk) return ""
        if (lk.state === "away") return together ? lk.text : "The other player is gone for now."
        if (lk.note !== "") return lk.note
        if (lk.pending || !post.idle) return "Sending …"
        if (lk.trying) return "The room does not answer. Trying again."
        return ""
    }
    function status() {
        if (!v || !lk) return "Two tablets: both draw a figure in three parts."
        if (end) return "Both figures are done."
        return "Part " + (part + 1) + " of 3: the " + partName + "."
    }
    function whose(p) {
        // Figure 0 is mine: I drew its head and legs, the other its body. Figure 1 the other way round.
        const mine = (fig === 0) === (p !== 1)
        return mine ? "you" : (together ? lk.with : "the other player")
    }

    Bar {
        id: bar
        app: page.app; title: "Folded drawing"; width: parent.width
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
            text: "Both players draw a figure in three parts: head, body and legs. Each part is folded away before the next player draws on. The tablet cannot draw, so there is no game against it."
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

    // Drawing: the strip of the part before, the fold, and the pad. 1000 wide, 60 + 600 high.
    readonly property int padW: land ? Math.min(Math.round((height - bar.height - 2 * gap) * 1000 / 660), width - Math.round(700 * u))
                                     : Math.min(width - 2 * gap, Math.round((height - bar.height - 2 * gap - Math.round(700 * u)) * 1000 / 660))
    Item {
        id: sheet
        visible: page.drawing
        // Centred in the free height (with the column under it when upright), so no wide empty band stays.
        x: page.land ? page.gap : Math.round((page.width - width) / 2)
        y: bar.height + page.gap + Math.max(0, Math.round((page.height - bar.height - 2 * page.gap - height
                                                          - (page.land ? 0 : page.gap + side.height)) / 2))
        width: page.padW; height: Math.round(page.padW * 660 / 1000)
        PenPad {
            id: strip
            x: 0; y: 0; width: parent.width; height: Math.round(parent.width * 60 / 1000)
            drawing: page.v ? page.v.strip : null
            gridW: 1000; gridH: 60
            canDraw: false
            frame: Theme.grey3
            Label {
                anchors.centerIn: parent
                visible: page.part === 0
                font.pixelSize: Math.round(Theme.body * page.u); color: Theme.grey3
                text: "The top of the sheet"
            }
        }
        // The fold: a dashed line between the strip and the pad.
        Row {
            y: strip.height - Math.round(3 * page.u); width: parent.width; clip: true; spacing: Math.round(18 * page.u)
            Repeater {
                model: Math.ceil(sheet.width / (36 * page.u))
                Rectangle { width: Math.round(18 * page.u); height: Math.round(6 * page.u); color: Theme.ink }
            }
        }
        PenPad {
            id: pad
            x: 0; y: strip.height; width: parent.width; height: parent.height - strip.height
            drawing: page.v ? page.v.mine : null
            gridW: 1000; gridH: 600
            canDraw: page.drawing && !page.folded && page.linkedUp && (page.v.lines < page.v.maxLines || !post.idle)
            held: !post.idle
            colour: page.colour; thick: page.thick
            onPiece: (s) => post.send({ stroke: s })
            Label {
                anchors.centerIn: parent; width: parent.width - 80 * page.u; wrapMode: Text.Wrap
                horizontalAlignment: Text.AlignHCenter
                visible: page.drawing && !!page.v && page.v.mine.strokes.length === 0 && !pad.down && post.idle
                font.pixelSize: Math.round(Theme.big * page.u); color: Theme.grey3
                text: "Draw the " + page.partName + " here with the pen."
            }
        }
    }

    // Beside or under the sheet while drawing.
    Column {
        id: side
        visible: page.drawing
        x: page.land ? sheet.x + sheet.width + page.gap : sheet.x
        y: page.land ? bar.height + page.gap : sheet.y + sheet.height + page.gap
        width: page.land ? page.width - x - page.gap : sheet.width
        spacing: Math.round(24 * page.u)

        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.bold: true; font.pixelSize: Math.round(Theme.title * page.u)
            text: page.folded ? "Folded. " + page.otherOne + " still draws." : "Draw the " + page.partName + "."
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: !page.v ? "" : (page.part === 0 ? "Start your figure at the top. " : "Connect your lines to the marks above the fold. ")
                + (page.part < 2 ? "Let a few lines run to the bottom edge. " : "")
                + "Lines " + page.v.lines + " of " + page.v.maxLines + "."
        }
        Flow {
            // Stays while folded (the buttons rest), so the page keeps its place.
            width: parent.width; spacing: Math.round(16 * page.u)
            Repeater {
                model: Theme.on ? [[0, "Black", Theme.ink], [1, "Red", Theme.red], [2, "Blue", Theme.blue], [3, "Green", Theme.green]] : []
                Btn {
                    u: page.u; quiet: true; text: modelData[1]; on: page.colour === modelData[0]; enabled: !page.folded
                    onClicked: page.colour = modelData[0]
                    Rectangle {
                        anchors.left: parent.left; anchors.right: parent.right; anchors.bottom: parent.bottom
                        anchors.margins: Math.round(10 * page.u); height: Math.round(10 * page.u); color: modelData[2]
                    }
                }
            }
            Btn { u: page.u; quiet: true; text: "Thin"; on: page.thick === 0; enabled: !page.folded; onClicked: page.thick = 0 }
            Btn { u: page.u; quiet: true; text: "Thick"; on: page.thick === 1; enabled: !page.folded; onClicked: page.thick = 1 }
        }
        Flow {
            width: parent.width; spacing: Math.round(16 * page.u)
            Btn { visible: !page.folded; u: page.u; text: "Undo"; enabled: page.free && !!page.v && page.v.lines > 0; onClicked: page.app.act({ undo: true }) }
            Btn {
                visible: !page.folded; u: page.u; strong: true; text: "Fold"
                enabled: page.free && !!page.v && page.v.lines > 0; onClicked: page.app.act({ fold: true })
            }
            Btn { visible: page.folded; u: page.u; text: "Back"; enabled: page.free; onClicked: page.app.act({ back: true }) }
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: page.folded ? "The sheets change hands when both parts are folded. Back opens yours again."
                : page.v && page.v.otherDone ? "✓ " + page.otherOne + " has folded and waits for you." : page.otherOne + " draws at the same time."
        }
    }

    // The end: one figure on the page, three parts stacked (1000 wide, 1800 high).
    readonly property int figH: land ? height - bar.height - 2 * gap : height - bar.height - 2 * gap - Math.round(330 * u)
    readonly property int figW: Math.min(Math.round(figH * 1000 / 1800), land ? width - Math.round(900 * u) : width - 2 * gap)
    Item {
        id: figure
        visible: page.end && !!page.v && page.v.figures.length === 2
        x: page.land ? page.gap + Math.round((page.width - Math.round(900 * page.u) - page.figW) / 2) : Math.round((page.width - width) / 2)
        y: bar.height + page.gap
        width: page.figW; height: Math.round(page.figW * 1800 / 1000)
        Rectangle { anchors.fill: parent; color: "transparent"; border.width: Theme.outline; border.color: Theme.ink }
        Repeater {
            model: 3
            PenPad {
                x: 0; y: Math.round(index * figure.height / 3); width: figure.width; height: Math.round(figure.height / 3)
                drawing: page.v && page.v.figures.length === 2 ? page.v.figures[page.fig][index] : null
                gridW: 1000; gridH: 600
                canDraw: false
            }
        }
    }
    Column {
        visible: figure.visible
        x: page.land ? figure.x + figure.width + page.gap : figure.x
        y: page.land ? bar.height + page.gap : figure.y + figure.height + page.gap
        width: page.land ? page.width - x - page.gap : figure.width
        spacing: Math.round(24 * page.u)
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.bold: true; font.pixelSize: Math.round(Theme.title * page.u)
            text: "Figure " + (page.fig + 1) + " of 2"
        }
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: "Head: " + page.whose(0) + ". Body: " + page.whose(1) + ". Legs: " + page.whose(2) + "."
        }
        Flow {
            width: parent.width; spacing: Math.round(16 * page.u)
            Btn { u: page.u; text: page.fig === 0 ? "Figure 2 ›" : "‹ Figure 1"; onClicked: page.fig = 1 - page.fig }
            Btn {
                visible: !page.together; u: page.u; strong: true; text: "Again"
                enabled: page.free && !!page.v && !page.v.again; onClicked: page.app.act({ again: true })
            }
        }
        Label {
            visible: !page.together && !!page.v && (page.v.again || page.v.theyAgain); width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u)
            text: !page.v ? "" : page.v.again ? "Waiting for " + page.otherOne + "." : page.otherOne + " wants two new figures."
        }
    }

    EndCard {
        app: page.app
        result: !page.v || !page.end || (page.lk && page.lk.state === "ended") ? "" : "draw"
        together: page.together
        drawWord: "Both figures are done"
        againWaits: !page.together && !!page.v && !!page.v.again && !page.v.theyAgain
        text: "Look at the board to see both figures, one page each."
        onAgain: page.app.act({ again: true })
    }

    LinkCard { id: linkCard; app: page.app; game: "Folded drawing"; waitButton: "Wait here"; onNewGame: newSheet.open() }

    // New: two tablets through the lobby, or with a code (shell/WhoSheet.qml); there is no game on one tablet.
    WhoSheet {
        id: newSheet
        app: page.app; game: "folded"; lk: page.lk
        linkOpts: ({ mode: "linked" })
        codeLine: "The game room shows a code. The second tablet types it to play."
        Label {
            width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u)
            text: "Folded drawing needs two tablets. The tablet cannot draw a figure, so there is no game against it."
        }
    }
}
