import QtQuick

// A game's picture (docs/pictures.md) in a square of `size` px: the largest PNG drawn at most that size (96 or
// 144), shown at its own pixel size on whole pixels, so QML never scales it. Grey PNG when colour is off.
// Without a picture: the first letter of `title` in a round frame. Static: no animation, no late loading.
Item {
    id: pic
    property string gameId: ""   // a folder of games/, or "colours" for the colour test page
    property string title: ""
    property int size: 144
    readonly property int drawn: size >= 144 ? 144 : size >= 96 ? 96 : 0
    width: size; height: size
    Image {
        id: img
        x: Math.floor((pic.size - width) / 2); y: Math.floor((pic.size - height) / 2)
        width: pic.drawn; height: pic.drawn
        visible: status === Image.Ready
        smooth: false; mipmap: false; asynchronous: false
        source: pic.drawn === 0 || pic.gameId === "" ? ""
            : (pic.gameId === "colours" ? "pics/colours" : "../games/" + pic.gameId + "/tile")
              + "-" + pic.drawn + (Theme.on ? "" : "-grey") + ".png"
    }
    Rectangle {
        visible: img.status !== Image.Ready
        anchors.fill: parent; radius: width / 2; antialiasing: true
        color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
        Label {
            anchors.centerIn: parent
            font.bold: true; font.pixelSize: Math.round(pic.size / 2)
            text: pic.title.charAt(0).toUpperCase()
        }
    }
}
