import QtQuick

// The dice entry of a table game, turned to the player who rolls. The players roll real dice on the table
// and tap what the dice show. One die: one tap enters it. Two or five dice: tap each number, a tap on an
// entered die takes it out, Enter sends them. `fixed` dice stay (kept dice); the pad asks only for the rest.
// With `roll` true the tablet rolls: the pad shows one Roll button. Two dice in a wide, low slot: all in one row
// (the six numbers, the entered dice, Clear and Enter).
Rectangle {
    id: pad
    property var app
    readonly property real u: app.u
    property var place: null
    property string title: ""
    property int count: 1
    property var fixed: []
    property bool roll: false
    property var picked: []
    readonly property int need: count - fixed.length
    signal entered(var dice)
    signal rolled
    function clear() { picked = [] }
    // The pad fills its slot: the dice grow to the slot's depth.
    x: place ? place.x : 0; y: place ? place.y : 0
    width: place ? place.w : 0
    height: place ? place.h : 0
    rotation: place ? place.r : 0
    radius: Math.round(16 * u); antialiasing: true
    color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
    readonly property int m: Math.round(18 * u)
    readonly property int sp: Math.round(14 * u)
    readonly property int titleH: title === "" ? 0 : Math.round(Theme.body * 1.3 * u) + sp
    readonly property bool wide: count === 2 && !roll && title === "" && width >= 7.5 * height
    readonly property int btnW: Math.round(170 * u)
    readonly property int wideFace: Math.max(1, Math.floor(Math.min(height - 2 * m, (width - 2 * m - 10 * sp - 2 * btnW) / 7.6)))
    // One die: a row of six. More dice: the entered dice, the six, and Clear and Enter.
    readonly property int face: Math.max(1, Math.floor(Math.min((width - 2 * m - 5 * sp) / 6, (count === 1 ? 190 : 150) * u,
        count === 1 || roll ? height - 2 * m - titleH : (height - 2 * m - titleH - 2 * sp - Theme.touch * u) / 1.8)))
    Row {
        visible: pad.wide
        anchors.centerIn: parent
        spacing: pad.sp
        Repeater {
            model: 6
            DieFace {
                anchors.verticalCenter: parent.verticalCenter
                size: pad.wideFace; value: index + 1
                pressed: wideTap.pressed
                opacity: pad.picked.length >= pad.need ? 0.4 : 1
                MouseArea {
                    id: wideTap
                    anchors.fill: parent; anchors.margins: -Math.round(pad.sp / 2)
                    onClicked: if (pad.picked.length < pad.need) pad.picked = pad.picked.concat([index + 1])
                }
            }
        }
        Item { width: pad.sp; height: 1 }
        Repeater {
            model: pad.count
            DieFace {
                readonly property int k: index - pad.fixed.length
                anchors.verticalCenter: parent.verticalCenter
                size: Math.round(pad.wideFace * 0.8)
                held: index < pad.fixed.length
                value: index < pad.fixed.length ? pad.fixed[index] : (pad.picked[k] || 0)
                pressed: wideOut.pressed && k >= 0 && k < pad.picked.length
                MouseArea {
                    id: wideOut
                    anchors.fill: parent; enabled: parent.k >= 0 && parent.k < pad.picked.length
                    onClicked: { const p = pad.picked.slice(); p.splice(parent.k, 1); pad.picked = p }
                }
            }
        }
        Btn {
            anchors.verticalCenter: parent.verticalCenter
            u: pad.u; width: pad.btnW; text: "Clear"; quiet: true; enabled: pad.picked.length > 0; onClicked: pad.picked = []
        }
        Btn {
            anchors.verticalCenter: parent.verticalCenter
            u: pad.u; width: pad.btnW; text: "Enter"; strong: pad.picked.length === pad.need; enabled: pad.picked.length === pad.need
            onClicked: { const d = pad.fixed.concat(pad.picked); pad.picked = []; pad.entered(d) }
        }
    }
    Column {
        id: col
        visible: !pad.wide
        x: pad.m; y: pad.m; width: pad.width - 2 * pad.m
        spacing: pad.sp
        Label {
            visible: pad.title !== ""
            width: parent.width; elide: Text.ElideRight
            font.bold: true; font.pixelSize: Math.round(Theme.body * pad.u); text: pad.title
        }
        // The entered dice: kept ones framed, then the new ones; a tap takes a new one out.
        Row {
            visible: pad.count > 1 && !pad.roll
            spacing: pad.sp
            Repeater {
                model: pad.count
                DieFace {
                    readonly property int k: index - pad.fixed.length
                    size: Math.round(pad.face * 0.8)
                    held: index < pad.fixed.length
                    value: index < pad.fixed.length ? pad.fixed[index] : (pad.picked[k] || 0)
                    pressed: outTap.pressed && k >= 0 && k < pad.picked.length
                    MouseArea {
                        id: outTap
                        anchors.fill: parent; enabled: parent.k >= 0 && parent.k < pad.picked.length
                        onClicked: { const p = pad.picked.slice(); p.splice(parent.k, 1); pad.picked = p }
                    }
                }
            }
        }
        Row {
            visible: !pad.roll
            anchors.horizontalCenter: parent.horizontalCenter
            spacing: pad.sp
            Repeater {
                model: 6
                DieFace {
                    size: pad.face; value: index + 1
                    pressed: pipTap.pressed
                    opacity: pad.count > 1 && pad.picked.length >= pad.need ? 0.4 : 1
                    MouseArea {
                        id: pipTap
                        anchors.fill: parent; anchors.margins: -Math.round(pad.sp / 2)
                        onClicked: {
                            if (pad.count === 1) { pad.entered([index + 1]); return }
                            if (pad.picked.length < pad.need) pad.picked = pad.picked.concat([index + 1])
                        }
                    }
                }
            }
        }
        Row {
            visible: pad.count > 1 && !pad.roll
            spacing: pad.sp
            Btn { u: pad.u; text: "Clear"; quiet: true; enabled: pad.picked.length > 0; onClicked: pad.picked = [] }
            Btn {
                u: pad.u; text: "Enter"; strong: pad.picked.length === pad.need; enabled: pad.picked.length === pad.need
                onClicked: { const d = pad.fixed.concat(pad.picked); pad.picked = []; pad.entered(d) }
            }
        }
        Btn {
            visible: pad.roll
            u: pad.u; text: pad.count === 1 ? "Roll the die" : "Roll the dice"; strong: true
            anchors.horizontalCenter: parent.horizontalCenter
            width: Math.round(Math.min(parent.width, 600 * pad.u)); height: Math.round(Math.min(pad.height - 2 * pad.m - pad.titleH, 140 * pad.u))
            textSize: Theme.big
            onClicked: pad.rolled()
        }
    }
}
