import QtQuick

// This tablet's name in the lobby: the letter pad in a sheet. "Keep" sends it to the helper, which checks it
// (link.CleanName) and keeps it in room.json. `then` runs after Keep (Connect or Play asked for the name).
Sheet {
    id: ns
    title: "This tablet's name"
    okText: "Keep"
    property var then: null
    onVisibleChanged: if (visible) pad.text = ns.app.hall.name
    onOk: {
        const n = pad.text.trim()
        if (n === "") { ns.app.notice("A name needs at least one letter."); return }
        ns.app.lobby({ do: "name", name: n })
        const t = ns.then
        ns.then = null
        if (t) t()
    }
    Label {
        width: parent.width; wrapMode: Text.Wrap
        font.pixelSize: Math.round(Theme.body * ns.app.u)
        text: "The other tablet sees this name. Up to 12 letters, digits, spaces or hyphens."
    }
    KeyPad { id: pad; width: parent.width; u: ns.app.u }
}
