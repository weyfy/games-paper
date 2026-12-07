import QtQuick

// A player's piece: a disc in the player's colour with the player's sign (Theme.seatSigns).
// `marked`: the piece may move now, a ring round it. `pressed`: the finger is on it, drawn black at once.
Item {
    id: p
    property int seat: 0
    property real size: 80
    property bool marked: false
    property bool pressed: false
    property bool calm: true
    width: size; height: size
    Rectangle {
        visible: p.marked || p.pressed
        anchors.centerIn: parent
        width: Math.round(p.size); height: width; radius: width / 2; antialiasing: true
        color: "transparent"
        border.width: Math.max(7, Math.round(p.size * 0.09))
        border.color: p.pressed || !p.calm ? Theme.pressed : Theme.target
    }
    Rectangle {
        id: disc
        anchors.centerIn: parent
        width: Math.round(p.size * (p.marked || p.pressed ? 0.7 : 0.84)); height: width; radius: width / 2; antialiasing: true
        color: p.pressed ? Theme.pressed : Theme.seatColour(p.seat)
        border.width: Math.max(3, Math.round(p.size * 0.05)); border.color: Theme.ink
        Sign {
            anchors.centerIn: parent; width: Math.round(parent.width * 0.58); height: width
            kind: Theme.seatSigns[p.seat] || "dot"
            colour: p.pressed ? Theme.paper : Theme.seatSignInk(p.seat)
        }
    }
}
