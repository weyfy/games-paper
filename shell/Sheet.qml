import QtQuick

// A panel over the page (new game options and the like). Put Choice rows inside; `ok` and `cancel` close it.
Rectangle {
    id: s
    property var app
    property string title: ""
    property string okText: "Start"
    default property alias body: bodyCol.data
    signal ok
    visible: false
    anchors.fill: parent
    color: "transparent"
    z: 40
    function open() { visible = true }
    MouseArea { anchors.fill: parent; onClicked: s.visible = false }
    Rectangle {
        anchors.centerIn: parent
        width: Math.round(Math.min(parent.width - 80 * s.app.u, 1400 * s.app.u))
        height: Math.round(col.implicitHeight + 100 * s.app.u)
        color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
        radius: Math.round(16 * s.app.u); antialiasing: false
        MouseArea { anchors.fill: parent }
        Column {
            id: col
            x: Math.round(50 * s.app.u); y: Math.round(50 * s.app.u)
            width: parent.width - 2 * x
            spacing: Math.round(36 * s.app.u)
            Label { text: s.title; font.bold: true; font.pixelSize: Math.round(Theme.title * s.app.u) }
            Column { id: bodyCol; width: parent.width; spacing: Math.round(30 * s.app.u) }
            Row {
                anchors.right: parent.right
                spacing: Math.round(20 * s.app.u)
                Btn { u: s.app.u; text: "Cancel"; quiet: true; onClicked: s.visible = false }
                Btn { u: s.app.u; text: s.okText; strong: true; onClicked: { s.visible = false; s.ok() } }
            }
        }
    }
}
