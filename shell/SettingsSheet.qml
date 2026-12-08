import QtQuick

// The app's settings, from the list: colour, letter edges, marks for wrong entries, card backs (kept in Prefs); this
// tablet's name and the game room's address (kept by the helper in room.json); the tools.
Sheet {
    id: s
    title: "Settings"
    okText: "Done"
    onOk: { Prefs.colour = colour.value; Prefs.smooth = smooth.value; Prefs.markWrong = wrong.value; Prefs.cardBack = backs.value; s.app.redraw() }
    onVisibleChanged: if (visible) { colour.value = Prefs.colour; smooth.value = Prefs.smooth; wrong.value = Prefs.markWrong; backs.value = Theme.backKind(Prefs.cardBack) }
    Choice {
        id: colour; width: parent.width; u: s.app.u
        title: "Colour"
        options: [[true, "On"], [false, "Off: black and white"]]
    }
    Choice {
        id: smooth; width: parent.width; u: s.app.u
        title: "Letters"
        options: [[true, "Smooth"], [false, "Hard edges"]]
    }
    Choice {
        id: wrong; width: parent.width; u: s.app.u
        title: "Show wrong entries in Sudoku, Nonogram and Bridges"
        options: [[true, "On"], [false, "Off"]]
    }
    Choice {
        id: backs; width: parent.width; u: s.app.u
        title: "Card backs"
        options: Theme.backs
    }
    // One row per kept value: its title, the value, [Change].
    component Kept: Item {
        id: kept
        property real u: 1
        property string title: ""
        property string value: ""
        signal change
        height: Math.round(Theme.touch * u)
        Column {
            anchors.left: parent.left; anchors.right: changeBtn.left; anchors.rightMargin: Math.round(20 * kept.u)
            anchors.verticalCenter: parent.verticalCenter
            Label { width: parent.width; elide: Text.ElideRight; font.bold: true; font.pixelSize: Math.round(Theme.body * kept.u); text: kept.title }
            Label { width: parent.width; elide: Text.ElideRight; font.pixelSize: Math.round(Theme.small * kept.u); text: kept.value }
        }
        Btn { id: changeBtn; u: kept.u; quiet: true; text: "Change"; anchors.right: parent.right; anchors.verticalCenter: parent.verticalCenter; onClicked: kept.change() }
    }
    Kept {
        width: parent.width; u: s.app.u; title: "This tablet's name"
        value: s.app.hall.name !== "" ? s.app.hall.name : "not set"
        onChange: { s.visible = false; s.app.askName(null) }
    }
    Kept {
        width: parent.width; u: s.app.u; title: "Game room"
        value: s.app.room.address !== "" ? s.app.room.address : "not set"
        onChange: { s.visible = false; addr.text = s.app.room.address; addrSheet.open() }
    }
    Row {
        spacing: Math.round(20 * s.app.u)
        Label { anchors.verticalCenter: parent.verticalCenter; font.bold: true; font.pixelSize: Math.round(Theme.body * s.app.u); text: "Tools" }
        Btn { u: s.app.u; quiet: true; text: "Pen test"; onClicked: { s.visible = false; s.app.open("pentest") } }
        Btn { u: s.app.u; quiet: true; text: "Colour test"; onClicked: { s.visible = false; s.app.openShell("colours") } }
    }

    // The room address: digits, dot and colon, e.g. 192.0.2.10:8116. The helper checks it.
    Sheet {
        id: addrSheet
        parent: s.parent
        app: s.app; title: "Game room"; okText: "Keep"
        onOk: s.app.setRoom(addr.text)
        Label {
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * s.app.u)
            text: "The address and port of the game room in your home network, as on its start page. Both tablets use the same room."
        }
        Rectangle {
            width: parent.width; height: Math.round(Theme.touch * s.app.u)
            radius: Math.round(10 * s.app.u); antialiasing: true
            color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
            Label { id: addr; anchors.centerIn: parent; font.bold: true; font.pixelSize: Math.round(Theme.big * s.app.u); text: "" }
        }
        KeyRow {
            width: parent.width; u: s.app.u; keys: "1234567890.:"
            onKey: (k) => { if (k === "del") addr.text = addr.text.slice(0, -1); else if (addr.text.length < 60) addr.text += k }
        }
    }
}
