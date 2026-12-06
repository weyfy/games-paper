import QtQuick

// One setting as a row of buttons: `options` is a list of [value, text]; the chosen one is filled.
Column {
    id: c
    property real u: 1
    property string title: ""
    property var options: []
    property var value
    spacing: Math.round(14 * u)
    Label { text: c.title; font.pixelSize: Math.round(Theme.body * c.u); font.bold: true }
    Flow {
        width: c.width
        spacing: Math.round(14 * c.u)
        Repeater {
            model: c.options
            Btn { u: c.u; quiet: true; text: modelData[1]; on: c.value === modelData[0]; onClicked: c.value = modelData[0] }
        }
    }
}
