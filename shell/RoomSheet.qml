import QtQuick

// The game room's address: digits, dot and colon, e.g. 192.0.2.10:8116. The helper checks and keeps it.
// edit() opens the sheet with the address the tablet has.
Sheet {
    id: rs
    title: "Room address"; okText: "Keep"
    function edit() { addr.text = rs.app.room.address; open() }
    onOk: rs.app.setRoom(addr.text)
    Label {
        width: parent.width; wrapMode: Text.Wrap
        font.pixelSize: Math.round(Theme.body * rs.app.u)
        text: "The address and port of the game room in your home network, as on its start page."
    }
    Rectangle {
        width: parent.width; height: Math.round(Theme.touch * rs.app.u)
        radius: Math.round(10 * rs.app.u); antialiasing: true
        color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
        Label { id: addr; anchors.centerIn: parent; font.bold: true; font.pixelSize: Math.round(Theme.big * rs.app.u); text: "" }
    }
    Keypad {
        u: rs.app.u; width: parent.width; keys: "1234567890.:"
        onKey: (k) => { if (k === "del") addr.text = addr.text.slice(0, -1); else if (addr.text.length < 60) addr.text += k }
    }
}
