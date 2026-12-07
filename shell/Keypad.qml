import QtQuick

// A row of key buttons for a code or an address, with Delete. `key` gives the key, or "del".
Flow {
    id: pad
    property real u: 1
    property string keys: ""
    signal key(string k)
    spacing: Math.round(14 * u)
    Repeater {
        model: pad.keys.split("")
        Btn { u: pad.u; width: Math.round(Theme.touch * 1.3 * pad.u); text: modelData; onClicked: pad.key(modelData) }
    }
    Btn { u: pad.u; quiet: true; text: "Delete"; onClicked: pad.key("del") }
}
