import QtQuick
import "../../shell"

// Go for two players, or against the tablet on 9 x 9 (v.mode "tablet": the helper thinks after the player's move).
// Tap a point to place a stone. After two passes, tap groups to mark them dead,
// then Done. In the count, small squares show who holds each empty point. The stones stay black and white.
// Colour on: the board is wood, the last stone has a red ring, dead stones a red cross.
// While the finger is down, a ring marks the point under it; the stone comes on release.
// On two devices (v.duo, kit/duo) the game room checks each move; this tablet plays one colour only. In the count
// one player marks dead groups and taps Done; the other agrees with Done or marks again.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property var lk: app.view && app.view.link ? app.view.link : null
    readonly property var v: app.view && (!lk || app.view.duo) ? app.view : null
    readonly property var duo: v && v.duo ? v.duo : null
    // At a table of two tablets the band names the other person; with a code it says "They".
    readonly property string duoThey: lk && lk.together && lk.with ? lk.with : "They"
    readonly property bool tab: !!v && v.mode === "tablet"
    // On two devices only the player whose turn it is may tap; on one tablet both may; against the tablet the
    // player on their own turn, and in the count.
    readonly property bool myTurn: !!v && v.phase !== "over" && (!duo || (duo.mine && card.free))
        && (!tab || v.phase === "count" || v.turn === v.human)
    readonly property bool land: app.landscape
    readonly property int n: v ? v.size : 9
    readonly property int toolsW: land ? Math.round(480 * u) : 0
    readonly property int toolsH: land ? 0 : Math.round(300 * u)
    readonly property int cell: Math.min(Math.round(190 * u),
        Math.floor((width - toolsW - 60 * u) / n),
        Math.floor((height - bar.height - toolsH - 60 * u) / n))
    readonly property var stars: n === 9 ? [20, 24, 40, 56, 60] : [42, 48, 84, 120, 126]

    function isDead(p) { return !!v && v.dead.indexOf(p) >= 0 }
    property int pend: -1 // the point under the finger
    function pointAt(x, y) {
        const c = Math.floor(x / cell), r = Math.floor(y / cell)
        return c < 0 || c >= n || r < 0 || r >= n ? -1 : r * n + c
    }

    Bar {
        id: bar
        app: page.app; title: "Go"; width: parent.width
        status: page.duo ? (card.note !== "" ? card.note : duoEnd.line + (page.duo.mine || page.v.phase === "count" ? " " + page.v.status : ""))
            : page.lk ? card.note : page.v ? page.v.status : ""
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    Rectangle {
        id: board
        width: page.n * page.cell; height: width
        x: Math.round((page.width - page.toolsW - width) / 2)
        y: bar.height + Math.round((page.height - bar.height - page.toolsH - height) / 2)
        color: Theme.on ? Theme.board : Theme.grey1
        border.width: Theme.outline; border.color: Theme.ink

        // Lines from the first to the last point.
        Repeater {
            model: page.n
            Rectangle {
                x: page.cell / 2; y: page.cell / 2 + index * page.cell - height / 2
                width: (page.n - 1) * page.cell; height: index === 0 || index === page.n - 1 ? 4 : 2; color: Theme.ink
            }
        }
        Repeater {
            model: page.n
            Rectangle {
                y: page.cell / 2; x: page.cell / 2 + index * page.cell - width / 2
                height: (page.n - 1) * page.cell; width: index === 0 || index === page.n - 1 ? 4 : 2; color: Theme.ink
            }
        }
        Repeater {
            model: page.stars
            Rectangle {
                width: Math.round(page.cell * 0.14); height: width; antialiasing: true; radius: width / 2; color: Theme.ink
                x: (modelData % page.n + 0.5) * page.cell - width / 2
                y: (Math.floor(modelData / page.n) + 0.5) * page.cell - height / 2
            }
        }
        // Stones, dead marks, area marks and the last move.
        Repeater {
            model: page.v ? page.n * page.n : 0
            Item {
                readonly property int p: page.v.cells[index]
                readonly property bool dead: page.isDead(index)
                readonly property int own: page.v.owner.length ? page.v.owner[index] : 0
                x: (index % page.n) * page.cell; y: Math.floor(index / page.n) * page.cell
                width: page.cell; height: page.cell
                Rectangle {
                    visible: parent.p > 0
                    anchors.centerIn: parent
                    width: Math.round(page.cell * (parent.dead ? 0.5 : 0.92)); height: width; antialiasing: true; radius: width / 2
                    color: parent.p === 1 ? Theme.ink : Theme.paper
                    border.width: parent.p === 2 ? Math.max(3, Math.round(6 * page.u)) : 0
                    border.color: Theme.ink
                }
                // Area: a small square in the holder's colour on an empty or dead point.
                Rectangle {
                    visible: parent.own > 0 && (parent.p === 0 || parent.dead)
                    anchors.centerIn: parent
                    width: Math.round(page.cell * 0.3); height: width
                    color: parent.own === 1 ? Theme.ink : Theme.paper
                    border.width: Math.max(2, Math.round(4 * page.u)); border.color: Theme.ink
                }
                // Colour on, on a black stone: a white ring under the red one, wider on both sides.
                Rectangle {
                    readonly property int ring: Math.max(3, Math.round(6 * page.u)) * 2
                    readonly property int edge: Math.max(2, Math.round(4 * page.u))
                    visible: page.v.last === index && parent.p === 1 && Theme.on
                    anchors.centerIn: parent
                    width: Math.round(page.cell * 0.36) + 2 * edge; height: width; antialiasing: true; radius: width / 2
                    color: "transparent"; border.width: ring + 2 * edge; border.color: Theme.paper
                }
                Rectangle {
                    visible: page.v.last === index && parent.p > 0
                    anchors.centerIn: parent
                    width: Math.round(page.cell * 0.36); height: width; antialiasing: true; radius: width / 2
                    color: "transparent"
                    border.width: Math.max(3, Math.round(6 * page.u)) * (Theme.on ? 2 : 1)
                    border.color: Theme.on ? Theme.lastMark : parent.p === 1 ? Theme.paper : Theme.ink
                }
                // A dead stone: a cross over the small stone.
                Repeater {
                    model: parent.dead && Theme.on ? 2 : 0
                    Rectangle {
                        anchors.centerIn: parent
                        width: Math.round(page.cell * 0.7); height: Math.max(4, Math.round(8 * page.u))
                        rotation: index === 0 ? 45 : -45; color: Theme.bad
                    }
                }
                // The point under the finger.
                Rectangle {
                    visible: page.pend === index
                    anchors.centerIn: parent
                    width: Math.round(page.cell * 0.96); height: width; antialiasing: true; radius: width / 2
                    color: "transparent"; border.width: Math.max(5, Math.round(10 * page.u)); border.color: Theme.pressed
                }
            }
        }
        MouseArea {
            anchors.fill: parent
            enabled: page.myTurn
            onPressed: (m) => page.pend = page.pointAt(m.x, m.y)
            onPositionChanged: (m) => { const p = page.pointAt(m.x, m.y); if (p !== page.pend) page.pend = p }
            onCanceled: page.pend = -1
            onReleased: (m) => {
                const p = page.pointAt(m.x, m.y)
                page.pend = -1
                if (p < 0) return
                if (page.v.phase === "count") page.app.act({ mark: p })
                else page.app.act({ play: p })
            }
        }
    }

    Column {
        x: page.land ? page.width - page.toolsW : Math.round(40 * page.u)
        y: page.land ? bar.height + Math.round(40 * page.u) : board.y + board.height + Math.round(40 * page.u)
        width: page.land ? page.toolsW - Math.round(40 * page.u) : page.width - 2 * x
        spacing: Math.round(24 * page.u)
        Flow {
            id: players
            width: parent.width
            spacing: Math.round(40 * page.u)
            Repeater {
                model: [1, 2]
                Row {
                    spacing: Math.round(16 * page.u)
                    Rectangle {
                        anchors.verticalCenter: parent.verticalCenter
                        width: Math.round(56 * page.u); height: width; antialiasing: true; radius: width / 2
                        color: modelData === 1 ? Theme.ink : Theme.paper
                        border.width: Math.max(3, Math.round(6 * page.u)); border.color: Theme.ink
                    }
                    Column {
                        anchors.verticalCenter: parent.verticalCenter
                        readonly property bool toMove: !!page.v && page.v.turn === modelData && page.v.phase === "play"
                        // On its side the column is narrow: a long name wraps instead of running off the screen.
                        Label {
                            width: Math.min(implicitWidth, players.width - Math.round(72 * page.u)); wrapMode: Text.Wrap
                            font.pixelSize: Math.round(Theme.body * page.u); font.bold: parent.toMove
                            text: (page.duo ? (modelData - 1 === page.duo.side ? "You, " : page.duoThey + ", ") + (modelData === 1 ? "black" : "white")
                                : page.tab ? (modelData === page.v.human ? "You, " : "The tablet, ") + (modelData === 1 ? "black" : "white")
                                : modelData === 1 ? "Black" : "White") + ", captured " + (page.v ? page.v.caps[modelData] : 0)
                        }
                        Rectangle { width: parent.width; height: Math.round(5 * page.u); color: Theme.ink; visible: parent.toMove }
                    }
                }
            }
        }
        Flow {
            width: parent.width
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; text: "Pass"; visible: !!page.v && page.v.phase === "play"; enabled: page.myTurn; onClicked: page.app.act({ pass: true }) }
            Btn { u: page.u; text: "Done"; visible: !!page.v && page.v.phase === "count"; enabled: page.myTurn; onClicked: page.app.act({ done: true }) }
            Btn { u: page.u; text: "Play on"; visible: !!page.v && page.v.phase === "count"; enabled: page.myTurn; onClicked: page.app.act({ resume: true }) }
            Btn { u: page.u; visible: !page.duo; text: "Undo"; enabled: !!page.v && page.v.canUndo; onClicked: page.app.act({ undo: true }) }
            Btn { u: page.u; text: "Resign"; visible: !!page.v && page.v.phase === "play"; enabled: page.myTurn; onClicked: resignSheet.open() }
            Btn { u: page.u; visible: !!page.duo && page.duo.over; enabled: !!page.duo && !page.duo.again; text: "Again"; onClicked: page.app.act({ again: true }) }
        }
    }

    EndCard {
        app: page.app
        readonly property int winner: !page.v || page.v.phase !== "over" ? 0
            : page.v.resigned > 0 ? 3 - page.v.resigned : page.v.black > page.v.white ? 1 : page.v.white > page.v.black ? 2 : 0
        result: !page.v || page.v.phase !== "over" || page.duo ? "" : winner === 0 ? "draw" : !page.tab || winner === page.v.human ? "win" : "loss"
        winWord: page.tab ? "You win" : winner === 1 ? "Black wins" : "White wins"
        text: page.v ? page.v.status : ""
        // "Try level N?" (shell/EndCard.qml): app.newGame puts the next level in place of this one.
        onAgain: page.app.newGame(page.tab ? { mode: "tablet", level: page.v.level, human: page.v.human } : { size: page.v.size })
    }

    Sheet {
        id: resignSheet
        app: page.app; title: "Resign?"; okText: "Resign"
        onOk: page.app.act({ resign: true })
        Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u); text: page.duo || page.tab ? "You give up this game." : "The player to move gives up the game." }
    }
    DuoEnd { id: duoEnd; app: page.app; duo: page.duo; lk: page.lk }
    LinkCard { id: card; app: page.app; lk: page.lk; game: "Go"; onNewGame: newSheet.open() }


    // New: "Who plays?" and the game's own rows (shell/WhoSheet.qml); two tablets through the lobby, or with a code.
    WhoSheet {
        id: newSheet
        app: page.app; game: "goban"; lk: page.lk
        current: page.v && !page.duo && !page.tab ? "two" : "tablet"
        linkOpts: ({ mode: "linked", size: sz.value })
        onStart: (way) => page.app.newGame(way === "tablet" ? { mode: "tablet", level: lv.value, human: plays.value } : { size: sz.value })
        Choice { id: sz; visible: newSheet.way !== "tablet"; width: parent.width; u: page.u; title: "Board"; value: page.v ? page.v.size : 9; options: [[9, "9 x 9"], [13, "13 x 13"]] }
        Choice { id: plays; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "You play (black plays first)"; value: page.tab ? page.v.human : 1; options: [[1, "Black"], [2, "White"]] }
        Choice { id: lv; visible: newSheet.way === "tablet"; width: parent.width; u: page.u; title: "Level (1 for children, 3 strong), on 9 x 9"; value: page.tab ? page.v.level : 2; options: [[1, "1"], [2, "2"], [3, "3"]] }
    }
}
