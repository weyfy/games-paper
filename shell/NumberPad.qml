import QtQuick

// A row of digit keys for a short number (a dungeon number, a seed): 0 to 9 and a key that takes the last digit
// back. `value` is the typed text; `maxDigits` limits it. No keyboard needed, no scrolling.
Column {
    id: pad
    property real u: 1
    property string title: ""
    property string value: ""
    property int maxDigits: 6
    spacing: Math.round(14 * u)
    Label { text: pad.title; font.pixelSize: Math.round(Theme.body * pad.u); font.bold: true; visible: pad.title !== "" }
    Rectangle {
        width: Math.round(Math.max(numberLabel.implicitWidth + 60 * pad.u, 360 * pad.u)); height: Math.round(Theme.touch * pad.u)
        radius: Math.round(10 * pad.u); antialiasing: true
        color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
        Label {
            id: numberLabel
            anchors.centerIn: parent
            font.pixelSize: Math.round(Theme.big * pad.u); font.bold: pad.value !== ""
            text: pad.value !== "" ? pad.value : "–"
        }
    }
    Flow {
        width: pad.width
        spacing: Math.round(14 * pad.u)
        Repeater {
            model: ["1", "2", "3", "4", "5", "6", "7", "8", "9", "0"]
            Btn {
                u: pad.u; width: Math.round(Theme.touch * pad.u); text: modelData
                enabled: pad.value.length < pad.maxDigits && !(modelData === "0" && pad.value === "")
                onClicked: pad.value += modelData
            }
        }
        Btn { u: pad.u; quiet: true; text: "Back one"; enabled: pad.value !== ""; onClicked: pad.value = pad.value.slice(0, -1) }
    }
}
