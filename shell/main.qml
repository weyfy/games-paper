import QtQuick
import net.asivery.AppLoad 1.0

// Games: an AppLoad app with many small games for the pen and the e-ink screen. The Go helper (helper/) holds
// every rule, the chess engine and the saves; this file shows its views and passes taps back.
// Message numbers: helper/main.go. Each game's page: games/<id>/Page.qml, loaded below.
Rectangle {
    id: root
    anchors.fill: parent
    color: Theme.paper

    // AppLoad calls these.
    signal close
    function unloading() { endpoint.terminate() } // the helper saves every game and exits

    // The stage: everything the app draws, turned by the app's own rotation (Prefs.turn). AppLoad turns only
    // framebuffer apps with the tablet; a QML app chooses its own way up. Taps follow the turn.
    Item {
        id: app
        readonly property int turn: Prefs.turn
        readonly property bool sideways: turn % 180 !== 0
        width: sideways ? root.height : root.width
        height: sideways ? root.width : root.height
        anchors.centerIn: parent
        rotation: turn
        // Design pixels: 1 at the tablet's 1620 px short side.
        readonly property real u: Math.min(width, height) / 1620
        readonly property bool landscape: width > height

        property var games: []
        property string gameId: ""
        property var msg: null // the helper's last view message for the open game
        readonly property var view: msg ? msg.view : null
        readonly property bool busy: !msg || msg.busy
        readonly property bool thinking: !!msg && msg.thinking
        property string inkMethod: "" // a page asks for a refresh mode here (Ink.qml)
        readonly property string inkBackend: ink.backend
        property string noticeText: ""
        property bool noticeError: false

        function send(type, obj) { endpoint.sendMessage(type, JSON.stringify(obj || {})) }
        // Rule errors come from Go in lower case without a stop; they show as a sentence.
        function notice(text, isError) {
            let t = String(text || "")
            if (t !== "") t = t.charAt(0).toUpperCase() + t.slice(1)
            if (t !== "" && !/[.!?:]$/.test(t)) t += "."
            noticeText = t; noticeError = !!isError; noticeTimer.restart()
        }
        function open(id) {
            msg = null; inkMethod = ""; gameId = id
            pageLoader.setSource("qrc:/games/" + id + "/Page.qml", { app: app })
            send(2, { game: id })
            redrawSoon.restart()
        }
        function act(a) { send(4, { game: gameId, act: a }) }
        function newGame(opts) { send(3, { game: gameId, opts: opts || {} }) }
        function back() {
            if (gameId !== "") send(5, { game: gameId })
            pageLoader.source = ""; gameId = ""; msg = null; inkMethod = ""; noticeText = ""
            send(1, {})
            redrawSoon.restart()
        }
        function closeApp() { root.close() }
        function rotate() { Prefs.turn = (Prefs.turn + 90) % 360; redrawSoon.restart() }
        // A full refresh that clears ghost images: AppLoad's ghost buster on the tablet, else black then white.
        function redraw() {
            if (typeof ghostBuster !== "undefined" && ghostBuster.forceClearNow) {
                ghostBuster.forceClearNow("Games Redraw")
                return
            }
            flashStep = 1; flashTimer.restart()
        }
        property int flashStep: 0 // 1 black, 2 white, 0 off
        Timer { id: flashTimer; interval: 350; repeat: true; onTriggered: { app.flashStep = (app.flashStep + 1) % 3; if (app.flashStep === 0) stop() } }
        Timer { id: redrawSoon; interval: 250; onTriggered: app.redraw() }
        Timer { id: noticeTimer; interval: 6000; onTriggered: app.noticeText = "" }

        ListPage { anchors.fill: parent; app: app; visible: app.gameId === "" }
        Loader { id: pageLoader; anchors.fill: parent; visible: app.gameId !== "" }

        // "Making a new game": generators can take a second on the tablet.
        Rectangle {
            visible: app.gameId !== "" && app.busy
            anchors.centerIn: parent; z: 30
            width: Math.round(busyLabel.implicitWidth + 100 * app.u); height: Math.round(160 * app.u)
            color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
            Label { id: busyLabel; anchors.centerIn: parent; font.pixelSize: Math.round(Theme.big * app.u); text: "Making the game …" }
        }

        // A short message at the bottom; a tap hides it. Errors are white on black.
        Rectangle {
            z: 50
            visible: app.noticeText !== ""
            anchors.horizontalCenter: parent.horizontalCenter
            anchors.bottom: parent.bottom
            anchors.bottomMargin: Math.round(40 * app.u)
            width: Math.round(Math.min(parent.width - 80 * app.u, noticeLabel.implicitWidth + 80 * app.u))
            height: Math.round(noticeLabel.implicitHeight + 50 * app.u)
            radius: Math.round(12 * app.u); antialiasing: false
            color: app.noticeError ? Theme.ink : Theme.paper
            border.width: Theme.outline
            border.color: Theme.ink
            Label {
                id: noticeLabel
                anchors.centerIn: parent
                width: Math.round(Math.min(implicitWidth, app.width - 160 * app.u))
                wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.body * app.u)
                color: app.noticeError ? Theme.paper : Theme.ink
                text: app.noticeText
            }
            MouseArea { anchors.fill: parent; onClicked: app.noticeText = "" }
        }

        Rectangle {
            anchors.fill: parent; z: 100
            visible: app.flashStep > 0
            color: app.flashStep === 1 ? Theme.ink : Theme.paper
            MouseArea { anchors.fill: parent }
        }
    }

    // The refresh mode covers the whole screen, outside the turned stage.
    Ink { id: ink; anchors.fill: parent; method: app.inkMethod }

    AppLoad {
        id: endpoint
        applicationID: "gamespaper"
        onMessageReceived: (type, contents) => {
            let m = {}
            try { m = JSON.parse(contents) } catch (e) { return }
            switch (type) {
            case 101: app.games = m.games || []; break
            case 102: if (m.game === app.gameId) app.msg = m; break
            case 105: app.notice(m.text, m.error); break
            }
        }
    }
    Component.onCompleted: app.send(1, {})
}
