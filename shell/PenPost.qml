import QtQuick

// The post for pen pieces (PenPad): one action at a time, in order. A linked game takes one action at a time
// (link/remote.go), so the next piece waits until the last one is in the room: a view in which the link is
// no longer pending and that came after the send. `mark` returns a short sign of the player's own drawings;
// a change of it also shows that the last piece arrived. On one tablet each action answers with a view at once.
// No timer: the post moves only when a view arrives.
QtObject {
    id: post
    property var app
    property var mark: function () { return "" }
    property var queue: []
    property int waiting: 0             // actions in the queue
    property bool inflight: false
    property bool sawPending: false
    property string markAtSend: ""
    readonly property bool idle: waiting === 0 && !inflight

    function link() { return app.view && app.view.link ? app.view.link : null }
    function send(a) { queue.push(a); waiting = queue.length; pump() }
    function drop() { queue = []; waiting = 0; inflight = false }
    function pump() {
        if (inflight || queue.length === 0 || !app.view) return
        const lk = link()
        if (lk && (lk.pending || lk.state !== "play")) return
        const a = queue.shift()
        waiting = queue.length
        inflight = true; sawPending = false; markAtSend = mark()
        app.act(a)
    }
    function tick() {
        const lk = link()
        if (lk && lk.state === "ended") { drop(); return }
        if (inflight) {
            if (!lk) inflight = false
            else if (lk.pending) sawPending = true
            else if (sawPending || mark() !== markAtSend) inflight = false
        }
        pump()
    }
    property Connections watch: Connections { target: post.app; function onMsgChanged() { post.tick() } }
}
