import QtQuick

// The cleaning step of one area whose picture changes in place: a card that turns, a die that shows a new face
// (docs/refresh.md). Put it last in the area, so it lies on top, and bind `look` to what the area shows.
// When `look` changes, the area is black once for `time` ms and then shows its new picture: the e-ink panel
// draws the new picture from black, so no ghost of the old one stays, and the rest of the screen does not flash.
// `black` shows the touch answer (or a wait for the helper's answer) in the same black. An area that was black
// within the last `time` ms is clean already and gets no step. The first look, at creation, shows at once.
// Energy: no timer runs while nothing changes; one change starts one single-shot step.
Rectangle {
    id: c
    property string look
    property bool black: false
    property int time: 300
    property bool ready: false
    property real blackEnd: 0
    anchors.fill: parent
    radius: parent && parent.radius !== undefined ? parent.radius : 0
    antialiasing: radius > 0
    color: Theme.pressed
    visible: black || step.running
    onBlackChanged: if (!black) blackEnd = Date.now()
    onLookChanged: if (ready && !black && Date.now() - blackEnd > time) step.restart()
    Timer { id: step; interval: c.time }
    Component.onCompleted: ready = true
}
