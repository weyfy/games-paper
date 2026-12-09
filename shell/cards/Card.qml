import QtQuick
import ".."

// One playing card of the card games, own drawing. `face` is two letters, rank then suit ("QH", "TS" for the
// ten of spades); "JK" is the joker (Joker.qml), "" draws the back. The left strip holds the rank and the suit large, so a card that lies
// under the next one in a hand still reads. The middle shows a large suit sign, a court card its figure (Court.qml).
// Selected: a heavy frame (blue with colour) and a tab with a tick. Dim: a card that can not be played now.
Rectangle {
    id: card
    property string face: ""
    property bool selected: false
    property bool dim: false
    property bool pressed: false // the touch answer: a heavy black frame at once
    property bool last: false    // the card just played: a yellow tab with colour, a dot without
    property real u: 1
    property string back: Prefs.cardBack // the back's drawing (Settings): lattice (blue), stripes (red), checks (green); Back.qml
    readonly property string backKind: Theme.backKind(back) // any other value draws the lattice
    readonly property bool up: face.length === 2
    readonly property bool joker: face === "JK" // K is no suit letter: never a playing card
    readonly property int s: up ? Math.max(0, "SHDC".indexOf(face.charAt(1))) : 0
    readonly property string rank: !up ? "" : face.charAt(0) === "T" ? "10" : face.charAt(0)
    readonly property bool court: !joker && (rank === "J" || rank === "Q" || rank === "K")
    property bool twoTone: false // red suits in red, black suits in ink (colour.md); the default deck has four colours
    readonly property color tone: !Theme.on ? Theme.ink
        : twoTone ? (s === 1 || s === 2 ? Theme.red : Theme.ink)
        : [Theme.ink, Theme.red, Theme.blue, Theme.green][s] || Theme.ink

    width: Math.round(180 * u); height: Math.round(width * 1.42)
    antialiasing: true; radius: Math.round(width * 0.09)
    color: up ? Theme.paper : Theme.backGround(backKind)
    border.width: pressed || selected ? Math.max(6, Math.round(width * 0.055)) : Math.max(2, Math.round(width * 0.02))
    border.color: pressed ? Theme.pressed : selected ? Theme.select : Theme.ink

    // The back: an inner frame and a diamond lattice of two lines (the default), or one of the drawn backs.
    Rectangle {
        visible: !card.up && card.backKind === "lattice"
        anchors.fill: parent; anchors.margins: Math.round(card.width * 0.1)
        antialiasing: true; radius: Math.round(card.radius * 0.6)
        color: "transparent"; border.width: Math.max(2, Math.round(card.width * 0.025)); border.color: Theme.paper
        Rectangle {
            anchors.centerIn: parent; width: Math.round(parent.width * 0.45); height: width; rotation: 45
            antialiasing: true; color: "transparent"; border.width: Math.max(2, Math.round(card.width * 0.025)); border.color: Theme.paper
        }
    }

    Loader {
        active: !card.up && card.backKind !== "lattice"
        anchors.fill: parent; anchors.margins: Math.round(card.width * 0.1)
        sourceComponent: Back { kind: card.backKind; corner: Math.round(card.radius * 0.6); line: Math.max(2, Math.round(card.width * 0.025)) }
    }

    // The index: rank over suit, in the left strip; the joker spells its name down the strip.
    Column {
        visible: card.up && !card.joker
        x: Math.round(card.width * 0.05); y: Math.round(card.height * 0.03)
        width: Math.round(card.width * 0.3)
        spacing: 0
        Label {
            width: parent.width; horizontalAlignment: Text.AlignHCenter
            text: card.rank; color: card.tone
            font.bold: true; font.pixelSize: Math.round(card.width * (card.rank.length > 1 ? 0.25 : 0.3))
        }
        Suit { anchors.horizontalCenter: parent.horizontalCenter; width: Math.round(card.width * 0.24); height: width; s: card.s; twoTone: card.twoTone }
    }
    Column {
        visible: card.joker
        x: Math.round(card.width * 0.05); y: Math.round(card.height * 0.04)
        width: Math.round(card.width * 0.3)
        spacing: -Math.round(card.width * 0.03)
        Repeater {
            model: ["J", "O", "K", "E", "R"]
            Label {
                width: parent.width; horizontalAlignment: Text.AlignHCenter
                text: modelData; color: card.tone
                font.bold: true; font.pixelSize: Math.round(card.width * 0.17)
            }
        }
    }
    // The middle: a large sign; a court card shows its figure, the joker its own.
    Suit {
        visible: card.up && !card.court && !card.joker
        x: Math.round(card.width * 0.36); y: Math.round(card.height * 0.38)
        width: Math.round(card.width * 0.52); height: width; s: card.s; twoTone: card.twoTone
    }
    Loader {
        active: card.up && card.court
        x: Math.round(card.width * 0.36); y: Math.round(card.height * 0.05)
        width: Math.round(card.width * 0.58); height: Math.round(card.height * 0.9)
        sourceComponent: Court { rank: card.rank; s: card.s; twoTone: card.twoTone }
    }
    Loader {
        active: card.joker
        x: Math.round(card.width * 0.36); y: Math.round(card.height * 0.05)
        width: Math.round(card.width * 0.58); height: Math.round(card.height * 0.9)
        sourceComponent: Joker {}
    }
    // The card just played or taken: a round tab, yellow with colour, grey without, with a dot. It sits in the
    // left strip under the index, so it shows under the next card of a hand too.
    Rectangle {
        visible: card.up && card.last
        x: Math.round(card.width * 0.1); y: Math.round(card.height * 0.52)
        width: Math.round(card.width * 0.2); height: width; radius: width / 2; antialiasing: true
        color: Theme.lastFill; border.width: Math.max(2, Math.round(card.width * 0.02)); border.color: Theme.ink
        Rectangle { anchors.centerIn: parent; width: Math.round(parent.width * 0.3); height: width; radius: width / 2; antialiasing: true; color: Theme.ink }
    }
    // A card that can not be played now: washed out.
    Rectangle {
        visible: card.dim && card.up && !card.selected
        anchors.fill: parent; anchors.margins: card.border.width
        radius: Math.max(0, card.radius - card.border.width); antialiasing: true
        color: Theme.paper; opacity: 0.55
    }
    // Selected: a tab with a tick in the left strip, so it shows under the next card too.
    Rectangle {
        visible: card.selected && card.up
        anchors.left: parent.left; anchors.leftMargin: Math.round(card.width * 0.06)
        anchors.bottom: parent.bottom; anchors.bottomMargin: Math.round(card.height * 0.04)
        width: Math.round(card.width * 0.26); height: Math.round(card.width * 0.22)
        radius: Math.round(height * 0.3); antialiasing: true
        color: Theme.select
        Label { anchors.centerIn: parent; text: "✓"; color: Theme.paper; font.bold: true; font.pixelSize: Math.round(parent.height * 0.8) }
    }
    // A new face in the same place (a pile, a hand that closes up) draws from black once (docs/refresh.md).
    Clean { look: card.face }
}
