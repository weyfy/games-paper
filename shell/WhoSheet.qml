import QtQuick

// The one way to choose who plays (docs/play-together.md, section 1): the New sheet of every game that can play
// on two tablets. The same place (New in the bar), the same words and the same look in every game:
//   "Who plays?" cards (shell/WhoPlays.qml): Against the tablet, Two people, one tablet, Two tablets;
//   then the page's own rows (children: Level, You play, the seats of a table game);
//   then "With a code", a quiet button to the code sheet: Show a code or Type a code, and the room address.
// Two tablets goes through the lobby (app.play). One tablet emits start(way); the page starts its game there.
// A game with seats (Harbour market) hides the cards and says the way with its seats (`cards: false`,
// `seatWay`). A test (helper/who_test.go) fails when a game that can link does not use this part.
Item {
    id: ws
    property var app
    readonly property real u: app.u
    property string game: ""                    // the game's id: its ways (kit.Def.Ways) and the partners
    property var lk: null                       // the view's link part, or null
    property string current: ""                 // the way of the game on screen ("tablet", "two"); "": the first card
    property var ways: app.waysOf(game)
    property bool cards: true                   // false: the seats say the way (seatWay)
    property string seatWay: "two"              // with cards false: "tablets" when a seat is the other tablet
    property var linkOpts: ({ mode: "linked" }) // the options of a game through the room: two tablets or a code
    property bool codes: true                   // offer "With a code"
    property string codeLine: "The game room shows a code. A second tablet or a browser types it to play."
    property string title: "New game"
    default property alias rows: extraCol.data
    readonly property string way: cards ? who.value : seatWay
    readonly property bool together: !!lk && !!lk.together
    readonly property bool shown: newSheet.visible || codeSheet.visible || roomSheet.visible
    signal start(string way)                    // a game on this tablet: "tablet" or "two"
    signal opening(string way)                  // the sheet opens on this way: the page may set its rows
    anchors.fill: parent
    z: 40

    // open shows the sheet on way, else on the game on screen: Two tablets at a together table, else its way.
    function open(w) {
        afterEnd = ""
        let v = w || ""
        if (v === "") v = together ? "tablets" : current
        if (ways.indexOf(v) < 0) v = ways.length ? ways[0] : ""
        if (cards) who.value = v
        opening(v)
        newSheet.open()
    }
    function openCode() { code.text = ""; codeSheet.open() }
    // A tap on the list chose a way (app.startWay, M8): the sheet opens on it; Close shows the saved game.
    // endFirst (a page with an end card): the way waits for the saved game's view; an ended game shows its end
    // card first and keeps the way for the card's Again (openAfterEnd).
    property bool endFirst: false
    property bool over: false                   // with endFirst: the page's game has ended
    property string held: ""                    // the list's way until the view is here
    property string afterEnd: ""                // the list's way, kept for the end card's Again
    function settle() {
        if (held === "" || !app.view) return
        const w = held; held = ""
        if (over) afterEnd = w; else open(w)
    }
    onOverChanged: if (!over) afterEnd = ""      // a new game began: Again is the game's own again
    function openAfterEnd() { const w = afterEnd; afterEnd = ""; open(w) }
    Component.onCompleted: if (app.startWay !== "") {
        const w = app.startWay; app.startWay = ""
        if (endFirst) { held = w; settle() } else open(w)
    }
    Connections { target: ws.app; enabled: ws.held !== ""; function onViewChanged() { Qt.callLater(ws.settle) } } // after the page's own bindings

    Sheet {
        id: newSheet
        app: ws.app; title: ws.title; pic: ws.game
        okText: who.okText
        onOk: {
            if (ws.way === "tablets") ws.app.play("tablets", ws.linkOpts, who.more())
            else ws.start(ws.way)
        }
        WhoPlays {
            id: who; app: ws.app; width: parent.width; game: ws.game; ways: ws.ways; cards: ws.cards
            value: ws.ways.length ? ws.ways[0] : ""
        }
        Column { id: extraCol; width: parent.width; spacing: Math.round(30 * ws.u); visible: children.length > 0 }
        Btn { u: ws.u; quiet: true; visible: ws.codes; text: "With a code"; onClicked: { newSheet.visible = false; ws.openCode() } }
    }
    Binding { target: who; property: "value"; value: ws.seatWay; when: !ws.cards }

    // With a code: this tablet shows one, or types the other's. For a browser, or a tablet outside the lobby.
    Sheet {
        id: codeSheet
        app: ws.app; title: "With a code"
        okText: how.value === "show" ? "Show a code" : "Play"
        onOk: {
            if (ws.app.room.address === "") { ws.app.notice("Set the room address first."); roomSheet.edit() }
            else if (how.value === "show") ws.app.newGame({ link: "host", opts: ws.linkOpts })
            else if (code.text.length !== 6) { ws.app.notice("A code has six digits."); codeSheet.open() }
            else ws.app.newGame({ link: "join", code: code.text })
        }
        Choice {
            id: how; width: parent.width; u: ws.u; title: "Code"
            value: ws.lk && ws.lk.role === "join" ? "type" : "show"
            options: [["show", "Show a code"], ["type", "Type a code"]]
        }
        Label {
            visible: how.value === "show"
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * ws.u)
            text: ws.codeLine + (ws.app.room.start ? " This tablet switches the room on." : " Switch the game room on first: the Games card of the switch page.")
        }
        Column {
            visible: how.value === "type"
            width: parent.width
            spacing: Math.round(16 * ws.u)
            Label { font.bold: true; font.pixelSize: Math.round(Theme.body * ws.u); text: "Code from the other tablet" }
            Rectangle {
                width: Math.round(520 * ws.u); height: Math.round(Theme.touch * ws.u)
                radius: Math.round(10 * ws.u); antialiasing: true
                color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
                Label { id: code; anchors.centerIn: parent; font.bold: true; font.pixelSize: Math.round(Theme.big * ws.u); font.letterSpacing: Math.round(10 * ws.u); text: "" }
            }
            KeyRow { u: ws.u; width: parent.width; keys: "1234567890"; onKey: (k) => { if (k === "del") code.text = code.text.slice(0, -1); else if (code.text.length < 6) code.text += k } }
        }
        Row {
            spacing: Math.round(20 * ws.u)
            Label {
                anchors.verticalCenter: parent.verticalCenter
                font.pixelSize: Math.round(Theme.body * ws.u)
                text: "Room: " + (ws.app.room.address !== "" ? ws.app.room.address : "not set")
            }
            Btn { u: ws.u; quiet: true; text: "Room address"; onClicked: roomSheet.edit() }
        }
    }
    RoomSheet { id: roomSheet; app: ws.app }
}
