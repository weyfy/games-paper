import QtQuick

// The list of games: one tile per game, in the order of games.list.
Item {
    id: page
    property var app
    readonly property real u: app.u
    Rectangle {
        id: head
        width: parent.width; height: Math.round((Theme.touch + 60) * page.u)
        Label {
            anchors.left: parent.left; anchors.leftMargin: Math.round(48 * page.u); anchors.verticalCenter: parent.verticalCenter
            font.family: Theme.serif; font.bold: true; font.pixelSize: Math.round(72 * page.u); text: "Games"
        }
        Row {
            anchors.right: parent.right; anchors.rightMargin: Math.round(32 * page.u); anchors.verticalCenter: parent.verticalCenter
            spacing: Math.round(16 * page.u)
            Btn { u: page.u; quiet: true; text: "Turn"; onClicked: page.app.rotate() }
            Btn { u: page.u; quiet: true; text: "Redraw"; keys: "Ctrl+L"; onClicked: page.app.redraw() }
            Btn { u: page.u; quiet: true; text: "Close"; onClicked: page.app.closeApp() }
        }
        Rectangle { anchors.bottom: parent.bottom; width: parent.width; height: Theme.line; color: Theme.ink }
    }
    Flickable {
        id: flick
        anchors.top: head.bottom; anchors.bottom: parent.bottom; anchors.left: parent.left; anchors.right: parent.right
        anchors.margins: Math.round(40 * page.u)
        contentHeight: grid.height
        clip: true
        boundsBehavior: Flickable.StopAtBounds
        flickDeceleration: 100000 // e-ink: no gliding
        Grid {
            id: grid
            readonly property int cols: page.app.landscape ? 3 : 2
            columns: cols
            spacing: Math.round(32 * page.u)
            readonly property real tileW: Math.floor((flick.width - (cols - 1) * spacing) / cols)
            Repeater {
                model: page.app.games
                Rectangle {
                    width: grid.tileW; height: Math.round(230 * page.u)
                    radius: Math.round(14 * page.u); antialiasing: false
                    border.width: Theme.outline; border.color: Theme.ink
                    color: tap.pressed ? Theme.ink : Theme.paper
                    Column {
                        anchors.left: parent.left; anchors.right: parent.right; anchors.top: parent.top
                        anchors.margins: Math.round(32 * page.u)
                        spacing: Math.round(12 * page.u)
                        Label {
                            width: parent.width; elide: Text.ElideRight; font.bold: true
                            font.pixelSize: Math.round(Theme.big * page.u); text: modelData.title
                            color: tap.pressed ? Theme.paper : Theme.ink
                        }
                        Label {
                            width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                            font.pixelSize: Math.round(Theme.small * page.u); text: modelData.blurb
                            color: tap.pressed ? Theme.paper : Theme.ink
                        }
                    }
                    Label {
                        visible: modelData.saved
                        anchors.right: parent.right; anchors.bottom: parent.bottom; anchors.margins: Math.round(24 * page.u)
                        font.pixelSize: Math.round(Theme.small * page.u); font.italic: true; text: "saved game"
                        color: tap.pressed ? Theme.paper : Theme.ink
                    }
                    MouseArea { id: tap; anchors.fill: parent; onClicked: page.app.open(modelData.id) }
                }
            }
        }
    }
}
