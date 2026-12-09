import QtQuick

// The app as a game page and the cards over it see it (shell/main.qml), for page tests: it counts what the page
// sends and sends nothing. Each game's testdata/tst_cardkeys.qml uses it (import "../../../tools/qmltest").
QtObject {
    property real u: 1
    property bool landscape: false
    property string gameId: ""
    property string rulesId: ""
    property bool busy: false
    property bool touching: false
    property string noticeText: ""
    property var hall: ({ name: "", state: "on", asked: null, want: "", asks: [], people: [], late: null })
    property var records: ({ evenings: [], pair: ["", ""] })
    property var room: ({ address: "", start: false })
    property string startWay: ""
    property bool togetherLive: false
    property var endInfo: null
    property int nextLevel: 0
    property var view: null
    property var others: []
    property var games: [{ id: gameId, title: gameId }]
    property var acts: []       // each act the page sent
    property int news: 0        // new games asked for
    property var lastNew: null  // the options of the last new game asked for
    function titleOf(id) { return id }
    function waysOf(g) { return ["tablet", "tablets"] }
    function partnersFor(g) { return [] }
    function act(m) { acts = acts.concat([JSON.stringify(m)]) }
    function notice(t, ok) { noticeText = t }
    function newGame(m) { news++; lastNew = m }
    function play(a, b, c) { }
    function ended(m) { }
    function lobby(m) { }
    function back() { }
    function tonight(m) { }
    function askPair() { }
    function redraw() { }
    function redrawLater() { }
    function rotate() { }
    function showRules(id) { }
    function closeRules() { }
}
