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
        // The touch answer. While a finger or the pen is down, the screen draws in the fast black and white mode:
        // the pressed button or the frame round the touched cell shows at once. On release the normal mode
        // comes back, and `calm` turns true a moment later: colour marks bind to it, so they draw in colour.
        // With colour off the pages keep their 0.1.0 modes.
        readonly property bool touching: touchWatch.active
        property bool calm: true
        onTouchingChanged: { if (touching) { calm = false; calmTimer.stop(); wakeIfQuiet() } else calmTimer.restart() }
        Timer { id: calmTimer; interval: 80; onTriggered: app.calm = true }
        readonly property string inkNow: inkMethod !== "" ? inkMethod : (Theme.on && touching ? "Fast" : "")
        PointHandler { id: touchWatch; acceptedDevices: PointerDevice.AllDevices }
        property string pointer: "" // the last device that touched: "pen", "finger" or "mouse"
        PointHandler {
            acceptedDevices: PointerDevice.AllDevices
            onActiveChanged: if (active) {
                const t = point.device ? point.device.type : -1
                app.pointer = t === PointerDevice.Stylus ? "pen" : t === PointerDevice.TouchScreen ? "finger" : t === PointerDevice.Mouse ? "mouse" : "other"
            }
        }
        property string shellPage: "" // a page of the app itself, not a game: "colours", "rules"
        // The rules reader (RulesPage.qml) shows this game's rules over everything; "" closes it.
        // Over a game, the game pauses as if left: the chess clock stops, the tablet stops thinking.
        property string rulesId: ""
        property var focusBeforeRules: null
        readonly property string inkBackend: ink.backend
        property string noticeText: ""
        property bool noticeError: false
        property var room: ({ address: "", start: false }) // the game room for linked games (message 160)

        // Playing together (docs/play-together.md): the lobby as the helper sees it (message 161).
        property var hall: ({ state: "noroom", text: "", label: "the game room", name: "", people: [], asked: null,
            want: "", asks: [], late: null, note: "", last: 0, games: [], trying: false })
        property double hallSeen: 0 // the time of the last lobby message or together view: a touch after 70 s wakes
        readonly property var others: (hall.people || []).filter(p => !p.me)
        readonly property int togetherCount: hall.state === "on" ? (hall.people || []).length : 0
        // The people a question about this game can go to: same version, and the game on both tablets.
        function partnersFor(game) { return others.filter(p => p.old === "" && (p.games || []).indexOf(game) >= 0) }
        function titleOf(id) { for (const g of games) if (g.id === id) return g.title; return id }
        function waysOf(id) { for (const g of games) if (g.id === id) return g.ways || []; return [] }
        function lobby(o) { send(61, o) }

        // Records and tonight's sheet (helper/records.go, message 106): the list's record lines, the Records and
        // Tonight pages, and the end card's reading of the game that just ended (endInfo).
        property var records: ({ games: [], lines: ({}), stamps: [], days: [], evenings: [], pair: ["", ""], end: null })
        property var endInfo: null
        // The end card's "Try level N?": the next newGame of this game starts at this level (the tablet's seats
        // too), then it is 0 again.
        property int nextLevel: 0
        function ended(o) { endInfo = null; send(6, o) }
        function tonight(o) { send(7, o) }
        function recordsDo(o) { send(8, o) }
        function askPair() { pairSheet.open() }
        // The way a list tap chose (M8): the page opens its sheet on this card, then clears it.
        property string startWay: ""
        function openWay(id, way) { startWay = way; open(id) }
        // The way the person chose on the "Who plays?" row. One tablet: a new game here. Two tablets: a question
        // through the lobby (to 0: whoever comes first); the lobby connects first if needed.
        function play(way, opts, more) {
            if (way !== "tablets") { newGame(opts); return }
            more = more || {}
            if (hall.state === "noroom") { notice("Set the game room's address in Settings first."); return }
            const ask = () => { // the helper reads the messages in order: name, connect, ask
                if (hall.state === "off" || hall.state === "offline" || hall.state === "noroom") lobby({ do: "connect" })
                lobby({ do: "ask", to: hall.state === "on" ? (more.to || 0) : 0, game: gameId, opts: opts || {}, first: more.first || "chance" })
            }
            if (hall.name === "") askName(ask); else ask()
        }
        // The name sheet; `then` runs after a name is kept.
        function askName(then) { nameSheet.then = then || null; nameSheet.open() }
        function connect() {
            if (hall.state === "noroom") { notice("Set the game room's address in Settings first."); return }
            if (hall.name === "") askName(() => lobby({ do: "connect" })); else lobby({ do: "connect" })
        }
        // The together game on screen: its link view, live or not.
        readonly property var together: view && view.link && view.link.together ? view.link : null
        readonly property bool togetherLive: !!together && together.state !== "ended" && !together.over && !(view && view.result)
        function wakeIfQuiet() {
            if ((hall.state === "on" || togetherLive) && Date.now() - hallSeen >= 70000) {
                hallSeen = Date.now()
                lobby({ do: "wake" })
            }
        }

        function send(type, obj) { endpoint.sendMessage(type, JSON.stringify(obj || {})) }
        // Rule errors come from Go in lower case without a stop; they show as a sentence.
        function notice(text, isError) {
            let t = String(text || "")
            if (t !== "") t = t.charAt(0).toUpperCase() + t.slice(1)
            if (t !== "" && !/[.!?:]$/.test(t)) t += "."
            noticeText = t; noticeError = !!isError; noticeTimer.restart()
        }
        function open(id) {
            Levels.top = 0; Levels.own = []; endInfo = null; nextLevel = 0 // the page's Level row tells the scale again
            msg = null; inkMethod = ""; shellPage = ""; shellLoader.source = ""; gameId = id
            // Relative to this file: AppLoad puts the app under its own qrc prefix. An absolute qrc:/games
            // path would give the page its own Theme and Prefs, and a setting changed here would not reach it.
            pageLoader.setSource(Qt.resolvedUrl("../games/" + id + "/Page.qml"), { app: app })
            send(2, { game: id })
            redrawSoon.restart()
        }
        // A page of the app itself; it gets the app as a start value, like a game page.
        function openShell(name) {
            shellPage = name
            shellLoader.setSource(Qt.resolvedUrl({ colours: "ColourTest.qml", rules: "RuleBook.qml", together: "TogetherHelp.qml",
                records: "RecordsPage.qml", tonight: "TonightPage.qml" }[name]), { app: app })
            redrawSoon.restart()
        }
        function showRules(id) {
            if (id === "" || rulesId !== "") return
            focusBeforeRules = root.Window.activeFocusItem
            if (gameId !== "") send(5, { game: gameId }) // a question about this game stays (no `back`)
            rulesId = id
            redrawSoon.restart()
        }
        // Back to the page as it was; a game resumes: its clock runs on, the tablet thinks again.
        function closeRules() {
            if (rulesId === "") return
            rulesId = ""
            if (gameId !== "") send(2, { game: gameId })
            if (focusBeforeRules) focusBeforeRules.forceActiveFocus()
            focusBeforeRules = null
            redrawSoon.restart()
        }
        // At a table of two tablets a round with its result is over for the table (the room takes no more moves
        // there): a game's own New match, Next race or Again asks the other tablet through the lobby, as the end
        // card's Again does. Only the end of the table (link) still goes to the table.
        function act(a) {
            if (together && together.over && together.state !== "ended" && !(a && a.link)) { lobby({ do: "again", game: gameId }); return }
            send(4, { game: gameId, act: a })
        }
        function newGame(opts) {
            opts = opts || {}
            if (nextLevel > 0) {
                opts = Object.assign({}, opts)
                if (Array.isArray(opts.players)) opts.players = opts.players.map(p => p.tablet ? Object.assign({}, p, { level: nextLevel }) : p)
                else opts.level = nextLevel
                nextLevel = 0
            }
            send(3, { game: gameId, opts: opts })
        }
        // Back to the list. A together game that runs asks first (it ends for both); after a round it ends at
        // once ("Another game"). Leaving a page takes back a question about its game (`back`).
        function back(ended) {
            if (together && rulesId === "" && !ended) {
                if (togetherLive && together.state !== "offline") { leaveQuestion.visible = true; return }
                if (together.state !== "ended") act({ link: "end" })
            }
            leaveQuestion.visible = false
            if (gameId !== "" && rulesId === "") send(5, { game: gameId, back: true })
            rulesId = ""; focusBeforeRules = null
            pageLoader.source = ""; shellLoader.source = ""; gameId = ""; shellPage = ""; msg = null; inkMethod = ""; noticeText = ""
            endInfo = null; nextLevel = 0
            send(1, {})
            redrawSoon.restart()
        }
        function closeApp() { root.close() }
        function openSettings() { if (gameId !== "" || shellPage !== "") back(); listPage.openSettings() }
        function setRoom(address) { send(60, { address: String(address || "") }) }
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
        function redrawLater() { redrawSoon.restart() }
        Timer { id: noticeTimer; interval: 6000; onTriggered: app.noticeText = "" }

        // The page under the rules reader is hidden: its buttons' keys and its key handlers rest meanwhile.
        ListPage { id: listPage; anchors.fill: parent; app: app; visible: app.gameId === "" && app.shellPage === "" && app.rulesId === "" }
        Loader { id: shellLoader; anchors.fill: parent; visible: app.shellPage !== "" && app.rulesId === "" }
        Loader { id: pageLoader; anchors.fill: parent; visible: app.gameId !== "" && app.rulesId === "" }
        RulesPage { anchors.fill: parent; z: 60; app: app; gameId: app.rulesId; visible: app.rulesId !== "" }

        // The question to the other tablet, on the game page under its bar (S12).
        WaitCard { app: app; z: 45 }
        // "End the game for both?": ‹ Games while a together game runs.
        Item {
            id: leaveQuestion
            visible: false
            anchors.fill: parent; z: 46
            MouseArea { anchors.fill: parent; onClicked: leaveQuestion.visible = false }
            Rectangle {
                anchors.centerIn: parent
                width: Math.round(Math.min(parent.width - 80 * app.u, 1100 * app.u))
                height: Math.round(lq.implicitHeight + 100 * app.u)
                color: Theme.paper; border.width: Theme.outline * 2; border.color: Theme.ink
                radius: Math.round(18 * app.u); antialiasing: true
                MouseArea { anchors.fill: parent }
                Column {
                    id: lq
                    x: Math.round(50 * app.u); y: Math.round(50 * app.u); width: parent.width - 2 * x
                    spacing: Math.round(30 * app.u)
                    Label { width: parent.width; wrapMode: Text.Wrap; font.bold: true; font.pixelSize: Math.round(Theme.title * app.u); text: "End the game for both?" }
                    Label {
                        width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.big * app.u)
                        text: app.together ? app.together.with + " sees: \"" + app.hall.name + " ended the game.\"" : ""
                    }
                    Flow {
                        width: parent.width; spacing: Math.round(20 * app.u)
                        Btn { u: app.u; text: "Keep playing"; strong: true; onClicked: { leaveQuestion.visible = false; app.redrawLater() } }
                        Btn { u: app.u; text: "End it"; onClicked: { app.act({ link: "end" }); app.back(true) } }
                    }
                }
            }
        }
        // A question from the other tablet, over any page (S5); the name sheet of Connect and Play.
        InviteCard { app: app }
        NameSheet { id: nameSheet; app: app; z: 72 }
        PairSheet { id: pairSheet; app: app; z: 72 }

        // "Making a new game": generators can take a second on the tablet.
        Rectangle {
            visible: app.gameId !== "" && app.busy && app.rulesId === ""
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
            radius: Math.round(12 * app.u); antialiasing: true
            color: app.noticeError ? Theme.ink : Theme.paper
            border.width: Theme.outline
            border.color: Theme.ink
            Label {
                id: noticeLabel
                anchors.centerIn: parent
                width: Math.ceil(Math.min(implicitWidth, app.width - 160 * app.u))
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
    Ink { id: ink; anchors.fill: parent; method: app.inkNow }

    AppLoad {
        id: endpoint
        applicationID: "gamespaper"
        onMessageReceived: (type, contents) => {
            let m = {}
            try { m = JSON.parse(contents) } catch (e) { return }
            switch (type) {
            case 101: app.games = m.games || []; break
            case 102:
                if (m.view && m.view.link && m.view.link.together) app.hallSeen = Date.now()
                if (m.game === app.gameId) app.msg = m
                break
            case 105: app.notice(m.text, m.error); break
            case 160: app.room = { address: String(m.address || ""), start: !!m.start }; break
            case 161:
                if (m.note && m.note !== app.hall.note) app.notice(m.note)
                app.hall = m; app.hallSeen = Date.now()
                break
            case 106:
                app.records = m
                if (m.end && m.end.game === app.gameId) {
                    // A result: the end card's reading. No result: only the tonight's-sheet line changed.
                    if (m.end.result !== "") app.endInfo = m.end
                    else if (app.endInfo && app.endInfo.game === m.end.game) app.endInfo = Object.assign({}, app.endInfo, { noted: m.end.noted })
                }
                break
            case 162: // a yes made a table: its page opens (over Rules too)
                if (app.rulesId !== "") { app.rulesId = ""; app.focusBeforeRules = null }
                if (m.game !== app.gameId) app.open(m.game)
                break
            }
        }
    }
    Component.onCompleted: app.send(1, {})
}
