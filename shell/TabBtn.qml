import QtQuick

// A tab of the list. The open tab is filled. `count` (2 or more) adds a drawn dot and the number:
// "Together ● 2" says that someone else is connected (the only change a lobby makes outside its tab).
Rectangle {
    id: b
    property string text: ""
    property bool on: false
    property int count: 0
    property real u: 1
    signal clicked
    readonly property bool filled: on || area.pressed
    readonly property color ink: filled ? Theme.paper : Theme.ink
    implicitHeight: Math.round(Theme.touch * u)
    radius: Math.round(10 * u); antialiasing: true
    border.width: Theme.outline; border.color: Theme.ink
    color: filled ? Theme.ink : Theme.paper
    Row {
        anchors.centerIn: parent
        spacing: Math.round(10 * b.u)
        Label {
            id: t
            anchors.verticalCenter: parent.verticalCenter
            width: Math.min(implicitWidth, b.width - 20 * b.u - (dot.visible ? dot.width + n.width + 2 * parent.spacing : 0))
            elide: Text.ElideRight; font.bold: true; font.pixelSize: Math.round(Theme.small * b.u)
            color: b.ink; text: b.text
        }
        Sign {
            id: dot
            visible: b.count >= 2
            anchors.verticalCenter: parent.verticalCenter
            width: Math.round(26 * b.u); height: width; kind: "dot"
            colour: b.filled ? Theme.paper : Theme.good
        }
        Label {
            id: n
            visible: dot.visible
            anchors.verticalCenter: parent.verticalCenter
            font.bold: true; font.pixelSize: Math.round(Theme.small * b.u); color: b.ink; text: String(b.count)
        }
    }
    MouseArea { id: area; anchors.fill: parent; anchors.margins: -6 * b.u; onClicked: b.clicked() }
}
