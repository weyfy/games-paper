import QtQuick

// One die with its pips. `value` 0 is an empty place. `pressed` draws it black at once; `held` frames a die that
// stays (a kept die), `chosen` fills it as a choice. A new value draws from black once (Clean).
Rectangle {
    id: d
    property int value: 0
    property real size: 120
    property bool pressed: false
    property bool held: false
    property bool chosen: false
    width: size; height: size
    radius: Math.round(size * 0.16); antialiasing: true
    color: pressed ? Theme.pressed : chosen || held ? Theme.selectFill : Theme.paper
    border.width: held || chosen ? Math.max(7, Math.round(size * 0.07)) : Math.max(3, Math.round(size * 0.04))
    border.color: value === 0 ? Theme.grey2 : held || chosen ? Theme.select : Theme.ink
    // Pip places on a 3 x 3 grid, per value.
    readonly property var pips: [[], [4], [0, 8], [0, 4, 8], [0, 2, 6, 8], [0, 2, 4, 6, 8], [0, 2, 3, 5, 6, 8]]
    Repeater {
        model: d.pips[d.value] || []
        Rectangle {
            readonly property real cellW: d.size * 0.26
            width: Math.round(d.size * 0.18); height: width; radius: width / 2; antialiasing: true
            x: Math.round(d.size * 0.24 + (modelData % 3) * cellW - width / 2)
            y: Math.round(d.size * 0.24 + Math.floor(modelData / 3) * cellW - height / 2)
            color: d.pressed ? Theme.paper : Theme.ink
        }
    }
    // A new face (a roll) draws from black, so no ghost of the old pips stays (docs/refresh.md).
    Clean { look: String(d.value) }
}
