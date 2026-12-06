import QtQuick

// A plain e-ink button: black frame, no animation; `strong` fills it black.
Rectangle {
    id: b
    property alias text: label.text
    property bool strong: false
    property bool quiet: false // thin frame, regular type
    property bool on: false    // a chosen option: drawn filled like `strong`
    property real u: 1
    property string keys: ""
    property real textSize: quiet ? Theme.small : Theme.body
    readonly property bool filled: (strong || on || area.pressed) && enabled
    signal clicked

    implicitWidth: Math.round(Math.max(label.implicitWidth + 48 * u, Theme.touch * u))
    implicitHeight: Math.round(Theme.touch * u)
    radius: Math.round(10 * u); antialiasing: false
    border.width: quiet ? Theme.line * 2 - 1 : Theme.outline
    border.color: enabled ? Theme.ink : Theme.grey2
    color: filled ? Theme.ink : Theme.paper

    Text {
        id: label
        renderType: Text.NativeRendering; antialiasing: false; font.hintingPreference: Font.PreferFullHinting
        anchors.centerIn: parent
        width: Math.round(Math.min(implicitWidth, b.width - 20 * b.u))
        horizontalAlignment: Text.AlignHCenter
        elide: Text.ElideRight
        font.family: Theme.sans
        font.pixelSize: Math.round(b.textSize * b.u)
        font.bold: !b.quiet
        color: !b.enabled ? Theme.grey3 : (b.filled ? Theme.paper : Theme.ink)
    }
    MouseArea {
        id: area
        anchors.fill: parent
        anchors.margins: -6 * b.u
        enabled: b.enabled
        onClicked: b.clicked()
    }
    // xochitl takes some keys first (Ctrl+N/O/Q/W/F, Esc, PgUp, PgDn, Del, Home, End, Ctrl+Tab, F1): avoid them.
    Shortcut {
        sequence: b.keys
        enabled: b.keys !== "" && b.visible && b.enabled
        onActivated: b.clicked()
        onActivatedAmbiguously: b.clicked()
    }
}
