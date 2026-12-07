import QtQuick
import "../../shell"

// One card. Its top strip shows the rank and the suit, so that a fanned pile still reads.
Rectangle {
    id: card
    property int c: 0
    property bool up: true
    property bool picked: false
    property color frame: Theme.ink // the colour of the heavy frame when picked
    property real u: 1
    readonly property int s: Math.floor(c / 13)
    readonly property int r: c % 13 + 1
    readonly property string name: ["", "A", "2", "3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K"][r]

    antialiasing: true; radius: Math.round(width * 0.07)
    color: up ? Theme.paper : Theme.cardBack
    border.width: picked ? Math.round(width * 0.06) : Math.max(2, Math.round(3 * u))
    border.color: picked ? frame : Theme.ink

    // The back: an inner frame on grey (blue with colour).
    Rectangle {
        visible: !card.up
        anchors.fill: parent; anchors.margins: Math.round(card.width * 0.1)
        antialiasing: true; radius: card.radius / 2
        color: "transparent"; border.width: Math.max(2, Math.round(3 * card.u)); border.color: Theme.paper
    }

    Row {
        visible: card.up
        x: Math.round(card.width * 0.08); y: Math.round(card.height * 0.035)
        spacing: Math.round(card.width * 0.04)
        Label {
            text: card.name
            font.pixelSize: Math.round(card.height * 0.2); font.bold: true
        }
        Suit {
            anchors.verticalCenter: parent.verticalCenter
            width: Math.round(card.width * 0.26); height: width; s: card.s
        }
    }
    // The middle: a large sign; a court card shows its letter in it.
    Suit {
        visible: card.up
        anchors.horizontalCenter: parent.horizontalCenter
        y: Math.round(card.height * 0.36)
        width: Math.round(card.width * 0.56); height: width; s: card.s
    }
    // A new face in the same place (the waste, a pile that closes up) draws from black once (docs/refresh.md).
    Clean { look: card.up ? String(card.c) : "back" }
}
