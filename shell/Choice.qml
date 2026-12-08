import QtQuick

// One row of a sheet: a title and buttons, one of them chosen. options: [[value, label], ...].
// A Level row of bare numbers (each label is its value, 1 to n) shows the levels' names beside the numbers,
// "3 · Fair" (shell/Levels.qml), and tells Levels the scale of the open game. A Level row whose values are 1 to n
// but whose labels are the game's own ("Ten", "Eight", "Six") keeps its labels and tells Levels the scale and
// its own names (`names`, else the labels), so the end card says "Try level 3 · Six misses?".
Column {
    id: c
    property real u: 1
    property string title: ""
    property var options: []
    property var value
    property var names: [] // the names of the game's own levels for the end card; [] uses the labels
    readonly property bool levels: /^Level/.test(title) && options.length >= 2 && options.every((o, i) => o[0] === i + 1)
    readonly property bool bare: levels && options.every((o, i) => String(o[1]) === String(i + 1))
    function tell() {
        if (!levels) return
        Levels.top = Math.max(Levels.top, options.length)
        if (!bare) Levels.own = names.length === options.length ? names : options.map(o => String(o[1]))
    }
    onLevelsChanged: tell()
    Component.onCompleted: tell()
    spacing: Math.round(14 * u)
    Label { text: c.title; font.pixelSize: Math.round(Theme.body * c.u); font.bold: true }
    Flow {
        width: c.width
        spacing: Math.round(14 * c.u)
        Repeater {
            model: c.options
            Btn {
                u: c.u; quiet: true
                text: c.bare ? Levels.label(modelData[0], c.options.length) : modelData[1]
                on: c.value === modelData[0]
                onClicked: c.value = modelData[0]
            }
        }
    }
}
