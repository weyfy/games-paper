import QtQuick

// A question from the other tablet (hall.asks), over any page (docs/play-together.md, S5): "Ben invites you",
// the game, who starts, with real dice the rule that each player types their own throw, [Not now] [Play]. It appears only while no finger or pen is down, so a tap meant for the
// board never lands on it; its buttons ignore taps for one second. No countdown, no dimmed board: the room
// ends an unanswered question itself. After Play it reads "Opening …" until the game's page opens (162).
// A yes that came too late (hall.late) turns it into "The question ran out." with [Ask Ben].
// z 70: above the rules reader (60), below the redraw flash (100). One full redraw when it closes.
Item {
    id: ic
    property var app
    readonly property real u: app.u
    anchors.fill: parent
    z: 70
    property var ask: null     // the question on the card, kept while it is open
    property var late: null    // a yes that came too late
    property int lateSeen: 0   // the late card shows once per question
    property bool armed: false
    property bool opening: false
    visible: ask !== null || late !== null

    function has(id) { return (app.hall.asks || []).some(a => a.id === id) }
    function close() {
        if (ask === null && late === null) return
        ask = null; late = null; opening = false; armed = false
        app.redrawLater()
    }
    // Look at the lobby again: on every lobby message and when the finger or pen lifts.
    function look() {
        if (ask !== null) {
            if (!has(ask.id)) { // answered, taken back or run out: the game page or a notice says what came of it
                if (opening && app.hall.late && app.hall.late.id === ask.id) { ask = null; opening = false; showLate(app.hall.late); return }
                close()
            }
            return
        }
        if (app.touching) return
        const asks = app.hall.asks || []
        if (asks.length > 0 && app.hall.state === "on") { late = null; ask = asks[0]; arm(); return }
        if (late === null && app.hall.late && app.hall.late.id !== lateSeen) showLate(app.hall.late)
    }
    function showLate(l) { late = l; lateSeen = l.id; arm() }
    function arm() { armed = false; armTimer.restart() }
    Timer { id: armTimer; interval: 1000; onTriggered: ic.armed = true }
    Connections {
        target: ic.app
        function onHallChanged() { ic.look() }
        function onTouchingChanged() { if (!ic.app.touching) ic.look() }
        function onGameIdChanged() { if (ic.opening && ic.ask && ic.app.gameId === ic.ask.game) ic.close() }
    }

    MouseArea { anchors.fill: parent } // the page under the card rests
    KeyHold { holder: ic; on: ic.visible } // so do its keys
    Rectangle {
        // On whole pixels (anchors.centerIn may put it on a half one and blur the picture).
        x: Math.floor((parent.width - width) / 2); y: Math.floor((parent.height - height) / 2)
        width: Math.round(Math.min(parent.width - 80 * ic.u, 1100 * ic.u))
        height: Math.round(col.implicitHeight + 100 * ic.u)
        color: Theme.paper; border.width: Theme.outline * 2; border.color: Theme.ink
        radius: Math.round(18 * ic.u); antialiasing: true
        Column {
            id: col
            x: Math.round(50 * ic.u); y: Math.round(50 * ic.u); width: parent.width - 2 * x
            spacing: Math.round(30 * ic.u)
            Row {
                spacing: Math.round(28 * ic.u)
                WaySign {
                    anchors.verticalCenter: parent.verticalCenter
                    width: Math.round(110 * ic.u); height: width; kind: "tablets"
                    fill: Theme.on ? Theme.selectFill : Theme.paper
                }
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    width: col.width - Math.round(140 * ic.u); wrapMode: Text.Wrap
                    font.bold: true; font.pixelSize: Math.round(Theme.title * ic.u)
                    text: ic.late ? "The question ran out." : ic.ask ? ic.ask.name + " invites you" : ""
                }
            }
            // The game: its picture (96 px, docs/pictures.md) and its name.
            Item {
                readonly property string game: ic.ask ? ic.ask.game : ic.late ? ic.late.game : ""
                width: parent.width; height: Math.max(askPic.height, Math.ceil(askTitle.implicitHeight))
                GamePic { id: askPic; size: Math.round(96 * ic.u); gameId: parent.game; title: askTitle.text }
                Label {
                    id: askTitle
                    x: askPic.width + Math.round(24 * ic.u); width: parent.width - x
                    y: Math.round((parent.height - implicitHeight) / 2); wrapMode: Text.Wrap
                    font.bold: true; font.pixelSize: Math.round(Theme.big * ic.u)
                    text: parent.game !== "" ? ic.app.titleOf(parent.game) : ""
                }
            }
            Label {
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.big * ic.u)
                text: ic.opening ? "Opening …" : ic.ask ? ic.ask.text
                    : ic.late ? ic.late.name + " can ask again, or this tablet asks " + ic.late.name + "." : ""
            }
            // Real dice on two tablets: the rule before the yes (dicecore.RealTwo, sent by the helper as `notice`).
            Label {
                visible: !ic.opening && !!ic.ask && !!ic.ask.notice
                width: parent.width; wrapMode: Text.Wrap
                font.bold: true; font.pixelSize: Math.round(Theme.body * ic.u)
                text: ic.ask && ic.ask.notice ? ic.ask.notice : ""
            }
            Flow {
                visible: !ic.opening
                width: parent.width; spacing: Math.round(20 * ic.u)
                Btn {
                    u: ic.u; text: "Not now"
                    onClicked: if (ic.armed) {
                        if (ic.ask) ic.app.lobby({ do: "answer", ask: ic.ask.id, yes: false })
                        ic.close()
                    }
                }
                Btn {
                    u: ic.u; strong: true; text: ic.late ? "Ask " + ic.late.name : "Play"
                    onClicked: if (ic.armed) {
                        if (ic.late) { ic.app.lobby({ do: "askback" }); ic.close(); return }
                        ic.opening = true
                        ic.app.lobby({ do: "answer", ask: ic.ask.id, yes: true })
                    }
                }
            }
        }
    }
}
