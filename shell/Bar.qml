import QtQuick

// The top line of a game: Back, the title, a status text, then the page's own buttons (children), Turn and Redraw.
Rectangle {
    id: bar
    property var app
    property string title: ""
    property string status: ""
    default property alias extra: extraRow.data
    color: Theme.paper
    height: Math.round((Theme.touch + 40) * app.u)
    Btn {
        id: back
        u: bar.app.u; text: "‹ Games"; quiet: true; keys: "Backspace"
        anchors.left: parent.left; anchors.leftMargin: Math.round(24 * bar.app.u); anchors.verticalCenter: parent.verticalCenter
        onClicked: bar.app.back()
    }
    Column {
        anchors.left: back.right; anchors.leftMargin: Math.round(28 * bar.app.u)
        anchors.right: tools.left; anchors.rightMargin: Math.round(16 * bar.app.u)
        anchors.verticalCenter: parent.verticalCenter
        Label { width: parent.width; elide: Text.ElideRight; font.bold: true; font.pixelSize: Math.round(Theme.big * bar.app.u); text: bar.title }
        Label { width: parent.width; elide: Text.ElideRight; visible: text !== ""; font.pixelSize: Math.round(Theme.small * bar.app.u); text: bar.status }
    }
    Row {
        id: tools
        anchors.right: parent.right; anchors.rightMargin: Math.round(24 * bar.app.u); anchors.verticalCenter: parent.verticalCenter
        spacing: Math.round(16 * bar.app.u)
        Row { id: extraRow; spacing: Math.round(16 * bar.app.u) }
        Btn { u: bar.app.u; quiet: true; text: "Turn"; onClicked: bar.app.rotate() }
        Btn { u: bar.app.u; quiet: true; text: "Redraw"; keys: "Ctrl+L"; onClicked: bar.app.redraw() }
    }
    Rectangle { anchors.bottom: parent.bottom; width: parent.width; height: Theme.line; color: Theme.ink }
}
