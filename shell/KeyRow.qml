import QtQuick

// On-screen keys: one button per character of `keys`, then Delete ("del"). For codes, addresses and words.
Flow {
    id: kr
    property real u: 1
    property string keys: ""
    property real keyWidth: Theme.touch * 1.3 * u
    property bool del: true
    property bool cover: false // the keys of a keyboard cover type here too: a letter, Backspace deletes
    signal key(string k)
    spacing: Math.round(14 * u)
    Repeater {
        model: kr.keys.split("")
        Btn { u: kr.u; width: Math.round(kr.keyWidth); text: modelData; keys: kr.cover ? modelData : ""; onClicked: kr.key(modelData) }
    }
    Btn { u: kr.u; quiet: true; visible: kr.del; text: "Delete"; keys: kr.cover ? "Backspace" : ""; onClicked: kr.key("del") }
}
