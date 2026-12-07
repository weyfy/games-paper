import QtQuick

// One player's band at the player's side of the table, turned to face that player (TableArea.slot gives the
// place). The band of the player whose turn it is is the turn sign: filled, with a heavy frame and a "▶ Turn"
// mark. It shows the player's piece, name, one line of text, a score and, on the turn, Undo and own buttons.
Rectangle {
    id: b
    property var app
    readonly property real u: app.u
    property var place: null // TableArea.slot(...)
    property int seat: 0
    property string name: ""
    property string line: ""
    property string score: ""
    property bool current: false
    property bool showUndo: false
    property bool canUndo: false
    signal undo
    default property alias extra: extraRow.data
    x: place ? place.x : 0; y: place ? place.y : 0
    width: place ? place.w : 0; height: place ? place.h : 0
    rotation: place ? place.r : 0
    radius: Math.round(14 * u); antialiasing: true
    readonly property bool dark: current && !Theme.on
    color: current ? (Theme.on ? Theme.seatFill(seat) : Theme.ink) : Theme.paper
    border.width: current ? Theme.outline * 2 : Theme.line * 2
    border.color: Theme.ink
    readonly property color text: dark ? Theme.paper : Theme.ink
    readonly property int pad: Math.round(14 * u)
    Piece {
        id: piece
        x: b.pad; anchors.verticalCenter: parent.verticalCenter
        size: Math.round(Math.min(b.height - 2 * b.pad, 96 * b.u)); seat: b.seat
    }
    Column {
        anchors.left: piece.right; anchors.leftMargin: b.pad
        anchors.right: tools.left; anchors.rightMargin: b.pad
        anchors.verticalCenter: parent.verticalCenter
        spacing: Math.round(4 * b.u)
        Row {
            width: parent.width
            spacing: Math.round(14 * b.u)
            Sign {
                id: turnMark
                visible: b.current
                anchors.verticalCenter: parent.verticalCenter
                width: Math.round(40 * b.u); height: width; kind: "diamond"; colour: b.text
            }
            Label {
                width: parent.width - (turnMark.visible ? turnMark.width + parent.spacing : 0) - scoreL.width - parent.spacing
                elide: Text.ElideRight; font.bold: true; color: b.text
                font.pixelSize: Math.round((b.current ? Theme.big : Theme.body) * b.u); text: b.name
            }
            Label {
                id: scoreL
                font.bold: true; color: b.text; font.pixelSize: Math.round(Theme.big * b.u); text: b.score
            }
        }
        Label {
            width: parent.width; visible: text !== ""
            wrapMode: Text.Wrap; maximumLineCount: b.height > 130 * b.u ? 2 : 1; elide: Text.ElideRight
            font.pixelSize: Math.round(Theme.small * b.u); color: b.text; text: b.line
        }
    }
    Row {
        id: tools
        anchors.right: parent.right; anchors.rightMargin: b.pad; anchors.verticalCenter: parent.verticalCenter
        spacing: Math.round(12 * b.u)
        Row { id: extraRow; spacing: Math.round(12 * b.u) }
        Btn {
            visible: b.current && b.showUndo
            u: b.u; text: "Undo"; enabled: b.canUndo
            onClicked: b.undo()
        }
    }
}
