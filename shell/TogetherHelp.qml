import QtQuick

// "Playing together", from the rule book (S14): how two tablets meet in the game room and play.
// Plain sentences in steps; the room's own name (room.json `label`) stands where the text names it.
Item {
    id: page
    property var app
    readonly property real u: app.u
    readonly property string room: app.hall.label || "the game room"
    readonly property var parts: [
        ["Connect on both tablets", "Open Games on each tablet and tap Together, then Connect. Each tablet shows the other's name. The first time, each tablet asks for its name."],
        ["Invite", "Tap a game on the Together tab, or choose Two tablets in a game's New sheet, then Invite. The other tablet shows the question over any page. Play opens the game on both tablets."],
        ["Who starts", "The question says who starts. After a round, Again lets the other person start."],
        ["Tonight's sheet", "Each round two people play goes on tonight's sheet. On two tablets it goes there by itself. On one tablet, tap who won on the end card. Records, then Tonight, shows the evening. The sheet stays on this tablet."],
        ["Away", "A tablet that sleeps is away. Its name shows a hollow ring. Wake it with the power button; the game goes on where it stopped."],
        ["Leave", "Leave on the Together tab ends the connection. Closing the app does the same. Nothing runs in the background after that."],
        ["When " + room + " does not answer", "Check that " + room + " is on, then tap Try again. Both tablets need the same home network. A game ends after both tablets slept more than 20 minutes, or after 4 hours."]]

    Bar { id: bar; app: page.app; title: "Playing together"; width: parent.width }
    Column {
        x: Math.round(60 * page.u); y: bar.height + Math.round(40 * page.u)
        width: page.width - 2 * x
        spacing: Math.round(34 * page.u)
        Repeater {
            model: page.parts
            Row {
                spacing: Math.round(28 * page.u)
                Rectangle {
                    width: Math.round(72 * page.u); height: width; radius: width / 2; antialiasing: true
                    color: Theme.on ? Theme.selectFill : Theme.paper; border.width: Theme.outline; border.color: Theme.ink
                    Label { anchors.centerIn: parent; font.bold: true; font.pixelSize: Math.round(Theme.big * page.u); text: String(index + 1) }
                }
                Column {
                    width: page.width - Math.round(220 * page.u)
                    spacing: Math.round(8 * page.u)
                    Label { width: parent.width; wrapMode: Text.Wrap; font.bold: true; font.pixelSize: Math.round(Theme.big * page.u); text: modelData[0] }
                    Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.body * page.u); text: modelData[1] }
                }
            }
        }
    }
}
