import QtQuick

// The one card of a game through the game room (link/remote.go), for every game that can link: over the board
// while the game is not playing it shows the code, the room's state, Try again, End game; after the end New
// game, or at a together table Another game. The old RoomCard joined it (2026-12-07); the room address
// sheet is shell/RoomSheet.qml (openAddress). It wakes the link when the player touches the page after the
// tablet slept (wake); a page's own PointHandler that calls wake does no harm. `note` is a line for the bar
// while the game plays; `up` and `free` tell whether the board takes a move. A game on two tablets
// (lk.together) uses names: "Anna is away" with the hint; its paired code never shows. A table that stays
// open while seats wait or are away (Poker, `open`) shows the card only while connecting, offline or ended.
Item {
    id: lc
    property var app
    property string game: ""            // the name on the second tablet's list
    property string waitButton: "Wait here"
    property string readyText: waitButton // the button that hides the card while the code waits for the second player
    // The steps for the second device under the code; Sea battle adds its browser address (showAddress).
    property string joinHint: "On the other tablet: " + game + ", New, With a code, Type a code. Then type this code."
    property bool showAddress: false
    property bool open: false           // the table stays open while seats wait or are away (kit.Crowd)
    // The line under the code while the table waits.
    property string roomLine: "The room closes after 20 minutes without players."
    readonly property bool together: !!lk && !!lk.together
    // The game is over: the end card holds the result, and an away seat is a line on it, not a second card.
    property bool over: {
        const v = app.view
        return !!v && ((!!v.duo && !!v.duo.over) || v.over === true || v.phase === "over" || v.phase === "end")
    }
    signal newGame
    property var lk: app.view && app.view.link ? app.view.link : null
    readonly property string st: lk ? lk.state : ""
    property bool hidden: false
    property string lastState: ""
    onStChanged: if (st !== lastState) { hidden = false; lastState = st }
    function show() { hidden = false }
    readonly property bool up: !lk || st === "play" || st === "away"
    readonly property bool free: up && !(lk && lk.pending)
    // busyText: a line for the bar while the link works (away, sending, trying); note adds the room's own note.
    readonly property string busyText: !lk ? "" : st === "away" ? (together ? lk.text : "The other player is gone for now.")
        : lk.pending ? "Sending your move …" : lk.trying ? "The room does not answer. Trying again." : ""
    readonly property string note: !lk ? "" : busyText !== "" ? busyText : lk.note
    anchors.fill: parent
    z: 30

    // The time of the last view; a touch after 70 s asks the room at once.
    property double seen: 0
    Connections { target: lc.app; function onMsgChanged() { lc.seen = Date.now() } }
    function wake() {
        if (together) return // the shell wakes a together game (main.qml, wakeIfQuiet)
        if (lk && !lk.pending && st === "play" && Date.now() - seen > 70000) {
            seen = Date.now()
            app.act({ link: "wake" })
        }
    }
    // Passive: the touch still reaches the board.
    PointHandler { enabled: !!lc.lk; onActiveChanged: if (active) lc.wake() }
    function openAddress() { roomSheet.edit() }

    Item {
        // Under the game's bar: Games, Rules and Turn answer while the card shows (as EndCard, WaitCard).
        anchors.fill: parent; anchors.topMargin: Math.round((Theme.touch + 40) * lc.app.u)
        visible: !!lc.lk && lc.st !== "play" && !lc.hidden && !(lc.open && (lc.st === "waiting" || lc.st === "away"))
            && !(lc.over && lc.st === "away")
        MouseArea { anchors.fill: parent }
        KeyHold { on: parent.visible } // a typed key changes nothing in the game behind the card
        Rectangle {
            anchors.centerIn: parent
            width: Math.round(Math.min(parent.width - 80 * lc.app.u, 1300 * lc.app.u))
            height: Math.round(card.implicitHeight + 100 * lc.app.u)
            color: Theme.paper; border.width: Theme.outline * 2; border.color: Theme.ink
            radius: Math.round(18 * lc.app.u); antialiasing: true
            Column {
                id: card
                x: Math.round(50 * lc.app.u); y: Math.round(50 * lc.app.u)
                width: parent.width - 2 * x
                spacing: Math.round(30 * lc.app.u)
                Label {
                    width: parent.width; wrapMode: Text.Wrap
                    font.bold: true; font.pixelSize: Math.round(Theme.title * lc.app.u)
                    text: lc.st === "waiting" ? "Waiting for the second player"
                        : lc.st === "away" ? (lc.together ? lc.lk.text : "The other player is away")
                        : lc.st === "offline" ? "No game room" : lc.st === "ended" ? "The game ended" : "Game room"
                }
                Label {
                    width: parent.width; wrapMode: Text.Wrap
                    visible: lc.st !== "waiting" && text !== ""
                    font.pixelSize: Math.round(Theme.big * lc.app.u)
                    text: !lc.lk ? "" : lc.together && lc.st === "away" ? lc.lk.hint + "." : lc.lk.text
                }
                Label { visible: lc.st === "waiting"; font.pixelSize: Math.round(Theme.big * lc.app.u); text: "Code" }
                Label {
                    visible: lc.st === "waiting"
                    font.bold: true; font.pixelSize: Math.round(160 * lc.app.u); font.letterSpacing: Math.round(16 * lc.app.u)
                    text: lc.lk ? lc.lk.code : ""
                }
                Label {
                    visible: lc.st === "waiting"
                    width: parent.width; wrapMode: Text.Wrap
                    font.pixelSize: Math.round(Theme.body * lc.app.u)
                    text: lc.joinHint
                }
                Label { visible: lc.showAddress && lc.st === "waiting"; font.pixelSize: Math.round(Theme.big * lc.app.u); text: "Address for a browser" }
                Label {
                    visible: lc.showAddress && lc.st === "waiting"
                    width: parent.width; wrapMode: Text.WrapAnywhere
                    font.bold: true; font.pixelSize: Math.round(80 * lc.app.u)
                    text: lc.lk ? lc.lk.address : ""
                }
                Label {
                    visible: !lc.together && (lc.st === "waiting" || lc.st === "connecting" || lc.st === "starting")
                    width: parent.width; wrapMode: Text.Wrap
                    font.pixelSize: Math.round(Theme.body * lc.app.u)
                    text: lc.roomLine
                }
                Flow {
                    width: parent.width
                    spacing: Math.round(20 * lc.app.u)
                    Btn { u: lc.app.u; text: lc.readyText; strong: true; visible: lc.st === "waiting" && lc.readyText !== ""; onClicked: lc.hidden = true }
                    Btn { u: lc.app.u; text: lc.waitButton; strong: true; visible: lc.st === "away"; onClicked: lc.hidden = true }
                    Btn { u: lc.app.u; text: "Try again"; strong: true; visible: lc.st === "offline"; onClicked: lc.app.act({ link: "retry" }) }
                    Btn { u: lc.app.u; text: "New game"; strong: true; visible: lc.st === "ended" && !lc.together; onClicked: lc.newGame() }
                    Btn { u: lc.app.u; text: "Another game"; strong: true; visible: lc.st === "ended" && lc.together; onClicked: lc.app.back() }
                    Btn { u: lc.app.u; text: "End game"; visible: lc.st !== "ended"; onClicked: lc.app.act({ link: "end" }) }
                    Btn { u: lc.app.u; text: "Back to the list"; quiet: true; visible: !(lc.st === "ended" && lc.together); onClicked: lc.app.back() }
                }
            }
        }
    }

    RoomSheet { id: roomSheet; app: lc.app }
}
