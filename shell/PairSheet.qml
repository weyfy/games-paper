import QtQuick

// The two names for tonight's sheet when two people share one tablet: one letter pad, two fields; tap a field
// to type into it. "Keep" sends both names to the helper (records.go), which keeps them in the app's own data
// folder for the next shared round. The names stay on this tablet.
Sheet {
    id: ps
    title: "Names for tonight's sheet"
    okText: "Keep"
    property int which: 0
    property var names: ["", ""]
    function pick(i) {
        const n = names.slice(); n[which] = pad.text; names = n
        which = i
        pad.text = names[i]
    }
    onVisibleChanged: if (visible) {
        const p = ps.app.records.pair || ["", ""]
        names = [p[0] || "", p[1] || ""]
        which = 0
        pad.text = names[0]
    }
    onOk: {
        const n = names.slice(); n[which] = pad.text; names = n
        const a = n[0].trim(), b = n[1].trim()
        if (a === "" || b === "") { ps.app.notice("Each player needs a name."); return }
        if (a === b) { ps.app.notice("The two names need to differ."); return }
        ps.app.tonight({ do: "pair", a: a, b: b })
    }
    Label {
        width: parent.width; wrapMode: Text.Wrap
        font.pixelSize: Math.round(Theme.body * ps.app.u)
        text: "Two people on this one tablet. Tap a name to change it."
    }
    Row {
        spacing: Math.round(20 * ps.app.u)
        Repeater {
            model: 2
            Btn {
                u: ps.app.u
                on: ps.which === index
                text: (index === 0 ? "First: " : "Second: ") + ((ps.which === index ? pad.text : ps.names[index]) || "…")
                onClicked: if (ps.which !== index) ps.pick(index)
            }
        }
    }
    KeyPad { id: pad; width: parent.width; u: ps.app.u }
}
