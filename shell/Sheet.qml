import QtQuick

// A panel over the page (new game options and the like). Put Choice rows inside; Start (`ok`) and Close close it.
// A tap outside does nothing: a quick second tap must not lose the choices (T's O10). The panel keeps the
// height it had at its tallest while open, so Start stays in place when a choice hides a row.
// `pic`: a game's id; a New sheet shows the game's picture (96 px, docs/pictures.md) beside its title. The panel
// stands on whole pixels, so the picture is never drawn between two pixels.
// While open the sheet takes the keys of a keyboard cover (Keyboard.qml): its own buttons answer, every other key
// stops here, so nothing reaches the page behind it. On close the page gets its focus back.
Rectangle {
    id: s
    property var app
    property string title: ""
    property string okText: "Start"
    property string pic: ""
    default property alias body: bodyCol.data
    signal ok
    visible: false
    anchors.fill: parent
    color: "transparent"
    z: 40
    property real tallest: 0
    // A sheet is built before the page has its width, so each Flow first stacks every button on its own line and
    // lays out again only when shown. settle() lays the rows out now, inner ones first, so open() measures the real height.
    function settle(it) { for (let i = 0; i < it.children.length; i++) settle(it.children[i]); if (it.forceLayout) it.forceLayout() }
    function open() { tallest = 0; visible = true; settle(col); grow() }
    function grow() { if (visible) tallest = Math.max(tallest, col.implicitHeight) }
    property Item focusBefore: null
    onVisibleChanged: {
        if (visible) {
            focusBefore = Window.activeFocusItem
            Keyboard.take(s)
            keyStop.forceActiveFocus()
        } else {
            Keyboard.give(s)
            if (focusBefore) focusBefore.forceActiveFocus()
            focusBefore = null
        }
    }
    Component.onDestruction: Keyboard.give(s)
    Item { id: keyStop; Keys.onPressed: (e) => e.accepted = true }
    MouseArea { anchors.fill: parent }
    Rectangle {
        x: Math.floor((parent.width - width) / 2); y: Math.floor((parent.height - height) / 2)
        width: Math.round(Math.min(parent.width - 80 * s.app.u, 1400 * s.app.u))
        height: Math.round(Math.max(s.tallest, col.implicitHeight) + 136 * s.app.u + buttons.height)
        color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
        radius: Math.round(16 * s.app.u); antialiasing: true
        MouseArea { anchors.fill: parent }
        Column {
            id: col
            x: Math.round(50 * s.app.u); y: Math.round(50 * s.app.u)
            width: parent.width - 2 * x
            spacing: Math.round(36 * s.app.u)
            onImplicitHeightChanged: s.grow()
            Item {
                width: parent.width; height: Math.max(headPic.visible ? headPic.height : 0, headTitle.implicitHeight)
                GamePic { id: headPic; visible: s.pic !== ""; size: Math.round(96 * s.app.u); gameId: s.pic; title: s.title }
                Label {
                    id: headTitle
                    x: headPic.visible ? headPic.width + Math.round(24 * s.app.u) : 0
                    y: Math.round((parent.height - implicitHeight) / 2)
                    width: parent.width - x; elide: Text.ElideRight
                    text: s.title; font.bold: true; font.pixelSize: Math.round(Theme.title * s.app.u)
                }
            }
            Column { id: bodyCol; width: parent.width; spacing: Math.round(30 * s.app.u) }
        }
        Row {
            id: buttons
            anchors.right: parent.right; anchors.bottom: parent.bottom
            anchors.rightMargin: col.x; anchors.bottomMargin: col.y
            spacing: Math.round(20 * s.app.u)
            Btn { u: s.app.u; text: "Close"; quiet: true; visible: s.okText !== "Close"; onClicked: s.visible = false } // one Close is enough
            Btn { u: s.app.u; text: s.okText; strong: true; onClicked: { s.visible = false; s.ok() } }
        }
    }
}
