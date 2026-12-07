import QtQuick

// A sign drawn from rectangles: dot, square, diamond, plus, ring, cross, bar, frame, check, equal. Players and cards carry one,
// so a shape tells them apart where a colour cannot (Colour: off, a grey screen).
Item {
    id: s
    property string kind: "dot"
    property color colour: Theme.ink
    readonly property real w: Math.min(width, height)
    readonly property int stroke: Math.max(3, Math.round(w * 0.22))
    implicitWidth: 40; implicitHeight: 40
    Rectangle {
        visible: s.kind === "dot"
        anchors.centerIn: parent; width: Math.round(s.w * 0.8); height: width; radius: width / 2; color: s.colour; antialiasing: true
    }
    Rectangle {
        visible: s.kind === "square"
        anchors.centerIn: parent; width: Math.round(s.w * 0.7); height: width; color: s.colour
    }
    Rectangle {
        visible: s.kind === "diamond"
        anchors.centerIn: parent; width: Math.round(s.w * 0.62); height: width; rotation: 45; color: s.colour
    }
    Item {
        visible: s.kind === "plus" || s.kind === "cross"
        anchors.fill: parent; rotation: s.kind === "cross" ? 45 : 0
        Rectangle { anchors.centerIn: parent; width: Math.round(s.w * (s.kind === "cross" ? 1 : 0.9)); height: s.stroke; color: s.colour }
        Rectangle { anchors.centerIn: parent; width: s.stroke; height: Math.round(s.w * (s.kind === "cross" ? 1 : 0.9)); color: s.colour }
    }
    Rectangle {
        visible: s.kind === "ring"
        anchors.centerIn: parent; width: Math.round(s.w * 0.84); height: width; radius: width / 2; antialiasing: true
        color: "transparent"; border.width: Math.max(3, Math.round(s.stroke * 0.8)); border.color: s.colour
    }
    Rectangle {
        visible: s.kind === "bar"
        anchors.centerIn: parent; width: Math.round(s.w * 0.9); height: Math.round(s.w * 0.34); color: s.colour
    }
    // check: a mirrored L (short foot, long stem) turned 45 degrees clockwise.
    Item {
        visible: s.kind === "check"
        anchors.centerIn: parent; anchors.verticalCenterOffset: -Math.round(s.w * 0.08)
        width: Math.round(s.w * 0.5); height: Math.round(s.w * 0.8); rotation: 45
        Rectangle { anchors.right: parent.right; anchors.top: parent.top; anchors.bottom: parent.bottom; width: s.stroke; color: s.colour; antialiasing: true }
        Rectangle { anchors.right: parent.right; anchors.bottom: parent.bottom; width: Math.round(parent.width * 0.75); height: s.stroke; color: s.colour; antialiasing: true }
    }
    Item {
        visible: s.kind === "equal"
        anchors.fill: parent
        Rectangle { anchors.horizontalCenter: parent.horizontalCenter; y: Math.round(s.height / 2 - s.stroke * 1.4); width: Math.round(s.w * 0.8); height: s.stroke; color: s.colour }
        Rectangle { anchors.horizontalCenter: parent.horizontalCenter; y: Math.round(s.height / 2 + s.stroke * 0.4); width: Math.round(s.w * 0.8); height: s.stroke; color: s.colour }
    }
    Rectangle {
        visible: s.kind === "frame"
        anchors.centerIn: parent; width: Math.round(s.w * 0.76); height: width
        color: "transparent"; border.width: Math.max(3, Math.round(s.stroke * 0.8)); border.color: s.colour
    }
}
