import QtQuick

// The lobby on the Together tab (docs/play-together.md, S1, S10, S11). Not connected: "Play together" and
// [Connect]. Connected: "Together as Ben" and [Leave], the others' chips (two, then "+N"), and one sentence per
// line under them: alone, away, playing, an older version, this tablet's open question with [Take back].
Rectangle {
    id: lc
    property var app
    readonly property real u: app.u
    readonly property var hall: app.hall
    readonly property string st: hall.state
    readonly property var others: app.others
    readonly property var lines: {
        const out = []
        if (st !== "on") return out
        if (others.length === 0) out.push("Nobody else is here yet. On the other tablet: open Games, tap Together, then Connect.")
        for (const p of others) {
            if (p.old !== "") out.push(p.old)
            else if (p.state === "away") out.push(p.name + " is away. Ask " + p.name + " to wake the tablet.")
            else if (p.state === "playing") out.push(p.name + " is playing a game.")
        }
        if (hall.trying) out.push(hall.label.charAt(0).toUpperCase() + hall.label.slice(1) + " does not answer. Trying again.")
        return out
    }
    readonly property string waiting: hall.asked ? "Waiting for " + hall.asked.name + ": " + app.titleOf(hall.asked.game) + "."
        : hall.want !== "" ? "Waiting for someone to connect: " + app.titleOf(hall.want) + "." : ""
    height: Math.round(col.implicitHeight + 2 * 36 * u)
    radius: Math.round(20 * u); antialiasing: true
    color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink

    Column {
        id: col
        x: Math.round(40 * lc.u); y: Math.round(36 * lc.u); width: parent.width - 2 * x
        spacing: Math.round(24 * lc.u)
        // The head: the sign, the state, the buttons.
        Item {
            width: parent.width; height: Math.max(headText.implicitHeight, buttons.height)
            WaySign {
                id: sign
                anchors.verticalCenter: parent.verticalCenter
                width: Math.round(88 * lc.u); height: width; kind: "tablets"
                fill: Theme.on && lc.st === "on" ? Theme.goodFill : Theme.paper
            }
            Column {
                id: headText
                anchors.left: sign.right; anchors.leftMargin: Math.round(24 * lc.u)
                anchors.right: buttons.left; anchors.rightMargin: Math.round(20 * lc.u)
                anchors.verticalCenter: parent.verticalCenter
                Label {
                    width: parent.width; elide: Text.ElideRight
                    font.bold: true; font.pixelSize: Math.round(Theme.big * lc.u)
                    text: lc.st === "on" ? "Together as " + lc.hall.name : "Play together"
                }
                Label {
                    width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 3; elide: Text.ElideRight
                    visible: text !== ""
                    font.pixelSize: Math.round(Theme.small * lc.u)
                    text: lc.st === "noroom" ? "Set the game room's address in Settings first."
                        : lc.st === "off" ? "Connect to " + lc.hall.label + ". The other tablet connects too."
                        : lc.st === "on" ? "" : lc.hall.text
                }
            }
            Row {
                id: buttons
                anchors.right: parent.right; anchors.verticalCenter: parent.verticalCenter
                spacing: Math.round(16 * lc.u)
                Btn { u: lc.u; strong: true; text: "Settings"; visible: lc.st === "noroom"; onClicked: lc.app.openSettings() }
                Btn { u: lc.u; strong: true; text: "Connect"; visible: lc.st === "off"; onClicked: lc.app.connect() }
                Btn { u: lc.u; strong: true; text: "Try again"; visible: lc.st === "offline"; onClicked: lc.app.lobby({ do: "retry" }) }
                Btn {
                    u: lc.u; text: lc.st === "connecting" || lc.st === "starting" ? "Cancel" : "Leave"
                    visible: lc.st !== "noroom" && lc.st !== "off"
                    onClicked: lc.app.lobby({ do: "leave" })
                }
            }
        }
        // The others: at most two chips, then "+N".
        Flow {
            visible: lc.st === "on" && lc.others.length > 0
            width: parent.width; spacing: Math.round(16 * lc.u)
            Repeater {
                id: rep1; readonly property var items: lc.others.slice(0, 2)
                model: items.length
                Chip { readonly property var modelData: rep1.items[index]; u: lc.u; name: modelData.name; sign: modelData.sign; away: modelData.state === "away" || modelData.old !== "" }
            }
            Chip { u: lc.u; visible: lc.others.length > 2; more: lc.others.length - 2 }
        }
        Repeater {
            id: rep2; readonly property var items: lc.lines
            model: items.length
            Label { readonly property var modelData: rep2.items[index]; width: col.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * lc.u); text: modelData }
        }
        Row {
            visible: lc.waiting !== ""
            spacing: Math.round(20 * lc.u)
            Label {
                anchors.verticalCenter: parent.verticalCenter
                width: Math.min(implicitWidth, col.width - takeBack.width - parent.spacing); wrapMode: Text.Wrap
                font.bold: true; font.pixelSize: Math.round(Theme.body * lc.u); text: lc.waiting
            }
            Btn { id: takeBack; u: lc.u; text: "Take back"; onClicked: lc.app.lobby({ do: "takeback" }) }
        }
    }
}
