import QtQuick

// "End the game for both?": ‹ Games while a together game runs (shell/main.qml shows it from `back`). A tap beside
// the card keeps playing. Like the other cards it holds the keys of a keyboard cover: a typed word and Enter play no
// move in the game behind it, and when the card goes the page types again.
Item {
    id: lc
    property var app
    visible: false
    anchors.fill: parent
    MouseArea { anchors.fill: parent; onClicked: lc.visible = false }
    KeyHold { holder: lc; on: lc.visible } // a typed key changes nothing in the game behind the card
    Rectangle {
        anchors.centerIn: parent
        width: Math.round(Math.min(parent.width - 80 * lc.app.u, 1100 * lc.app.u))
        height: Math.round(lq.implicitHeight + 100 * lc.app.u)
        color: Theme.paper; border.width: Theme.outline * 2; border.color: Theme.ink
        radius: Math.round(18 * lc.app.u); antialiasing: true
        MouseArea { anchors.fill: parent }
        Column {
            id: lq
            x: Math.round(50 * lc.app.u); y: Math.round(50 * lc.app.u); width: parent.width - 2 * x
            spacing: Math.round(30 * lc.app.u)
            Label { width: parent.width; wrapMode: Text.Wrap; font.bold: true; font.pixelSize: Math.round(Theme.title * lc.app.u); text: "End the game for both?" }
            Label {
                width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.big * lc.app.u)
                text: lc.app.together ? lc.app.together.with + " sees: \"" + lc.app.hall.name + " ended the game.\"" : ""
            }
            Flow {
                width: parent.width; spacing: Math.round(20 * lc.app.u)
                Btn { u: lc.app.u; text: "Keep playing"; strong: true; onClicked: { lc.visible = false; lc.app.redrawLater() } }
                Btn { u: lc.app.u; text: "End it"; onClicked: { lc.app.act({ link: "end" }); lc.app.back(true) } }
            }
        }
    }
}
