import QtQuick

// The asker's card on the game page while a question about this game is open (S12): "Waiting for Anna …"
// with the game and who starts, or "Waiting for someone to connect …" with the steps for the other tablet.
// [Take back] ends the question; so does ‹ Games (the bar stays above the card). Rules keeps it.
Item {
    id: wc
    property var app
    readonly property real u: app.u
    readonly property var hall: app.hall
    readonly property var asked: hall.asked && hall.asked.game === app.gameId ? hall.asked : null
    readonly property bool wanting: hall.want !== "" && hall.want === app.gameId
    readonly property var person: {
        if (!asked) return null
        for (const p of hall.people || []) if (p.id === asked.with) return p
        return null
    }
    readonly property bool away: !!person && person.state === "away"
    anchors.fill: parent
    anchors.topMargin: Math.round((Theme.touch + 40) * u) // under the game's bar
    visible: app.gameId !== "" && app.rulesId === "" && (asked !== null || wanting)
    onVisibleChanged: if (!visible) app.redrawLater()
    KeyHold { holder: wc; on: wc.visible } // a typed key changes nothing in the game behind the card

    MouseArea { anchors.fill: parent }
    Rectangle {
        // On whole pixels (anchors.centerIn may put it on a half one and blur the picture).
        x: Math.floor((parent.width - width) / 2); y: Math.floor((parent.height - height) / 2)
        width: Math.round(Math.min(parent.width - 80 * wc.u, 1100 * wc.u))
        height: Math.round(col.implicitHeight + 100 * wc.u)
        color: Theme.paper; border.width: Theme.outline * 2; border.color: Theme.ink
        radius: Math.round(18 * wc.u); antialiasing: true
        Column {
            id: col
            x: Math.round(50 * wc.u); y: Math.round(50 * wc.u); width: parent.width - 2 * x
            spacing: Math.round(30 * wc.u)
            Row {
                spacing: Math.round(28 * wc.u)
                WaySign {
                    anchors.verticalCenter: parent.verticalCenter
                    width: Math.round(110 * wc.u); height: width; kind: "tablets"
                    fill: Theme.on ? Theme.selectFill : Theme.paper
                }
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    width: col.width - Math.round(140 * wc.u); wrapMode: Text.Wrap
                    font.bold: true; font.pixelSize: Math.round(Theme.title * wc.u)
                    text: wc.asked ? "Waiting for " + wc.asked.name + " …" : "Waiting for someone to connect …"
                }
            }
            // The game: its picture (96 px, docs/pictures.md), its name and who starts.
            Item {
                width: parent.width; height: Math.max(waitPic.height, Math.ceil(waitTitle.implicitHeight))
                GamePic { id: waitPic; size: Math.round(96 * wc.u); gameId: wc.app.gameId; title: waitTitle.text }
                Label {
                    id: waitTitle
                    x: waitPic.width + Math.round(24 * wc.u); width: parent.width - x
                    y: Math.round((parent.height - implicitHeight) / 2); wrapMode: Text.Wrap; font.bold: true
                    font.pixelSize: Math.round(Theme.big * wc.u)
                    text: wc.app.titleOf(wc.app.gameId) + (wc.asked ? ". " + wc.asked.text : "")
                }
            }
            // Away: the hollow ring of the chip, and the hint.
            Row {
                visible: wc.away
                spacing: Math.round(20 * wc.u)
                Sign { anchors.verticalCenter: parent.verticalCenter; width: Math.round(44 * wc.u); height: width; kind: "ring"; colour: Theme.grey3 }
                Label {
                    anchors.verticalCenter: parent.verticalCenter
                    width: col.width - Math.round(70 * wc.u); wrapMode: Text.Wrap
                    font.pixelSize: Math.round(Theme.big * wc.u)
                    text: wc.asked ? wc.asked.name + " is away. Ask " + wc.asked.name + " to wake the tablet." : ""
                }
            }
            Label {
                visible: !wc.asked
                width: parent.width; wrapMode: Text.Wrap
                font.pixelSize: Math.round(Theme.big * wc.u)
                text: wc.hall.state === "on" ? "On the other tablet: open Games, tap Together, then Connect."
                    : wc.hall.text !== "" ? wc.hall.text : "Connecting …"
            }
            Flow {
                width: parent.width; spacing: Math.round(20 * wc.u)
                Btn { u: wc.u; text: "Try again"; strong: true; visible: wc.hall.state === "offline"; onClicked: wc.app.lobby({ do: "retry" }) }
                Btn { u: wc.u; text: "Take back"; onClicked: wc.app.lobby({ do: "takeback" }) }
            }
        }
    }
}
