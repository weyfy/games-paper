import QtQuick

// A person in the lobby: a pill with the person's sign (in the person's colour; the sign alone tells people
// apart with colour off) and the name, cut at 10 characters with "…". An away person's chip is drawn thin and
// its sign hollow (a ring); the sentence under the chips says why. `more` (> 0) makes the "+N" chip.
Rectangle {
    id: c
    property real u: 1
    property string name: ""
    property int sign: 0
    property bool away: false
    property int more: 0
    readonly property string shown: more > 0 ? "+" + more : (name.length > 10 ? name.slice(0, 10) + "…" : name)
    implicitHeight: Math.round(Theme.touch * u)
    implicitWidth: Math.round(row.implicitWidth + 2 * 30 * u)
    radius: Math.round(height / 2); antialiasing: true
    color: Theme.paper
    border.width: away ? Theme.line : Theme.outline; border.color: Theme.ink
    Row {
        id: row
        anchors.centerIn: parent
        spacing: Math.round(14 * c.u)
        Item {
            visible: c.more === 0
            anchors.verticalCenter: parent.verticalCenter
            width: Math.round(48 * c.u); height: width
            Rectangle {
                anchors.fill: parent; radius: width / 2; antialiasing: true
                visible: !c.away
                color: Theme.on ? Theme.seatColour(c.sign) : Theme.paper
                border.width: Theme.on ? 0 : Theme.line; border.color: Theme.ink
                Sign { anchors.centerIn: parent; width: Math.round(parent.width * 0.62); height: width; kind: Theme.seatSigns[c.sign] || "dot"; colour: Theme.seatSignInk(c.sign) }
            }
            Sign { visible: c.away; anchors.fill: parent; kind: "ring"; colour: Theme.grey3 }
        }
        Label {
            anchors.verticalCenter: parent.verticalCenter
            font.bold: !c.away; font.pixelSize: Math.round(Theme.body * c.u); text: c.shown
        }
    }
}
