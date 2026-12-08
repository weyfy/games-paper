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
    property bool everywhere: false // its key answers over an open sheet too (Redraw: the screen, not the page)
    property real textSize: quiet ? Theme.small : Theme.body
    readonly property bool filled: (strong || on || area.pressed) && enabled
    signal clicked

    implicitWidth: Math.round(Math.max(label.implicitWidth + 48 * u, Theme.touch * u))
    implicitHeight: Math.round(Theme.touch * u)
    radius: Math.round(10 * u); antialiasing: true
    border.width: quiet ? Theme.line * 2 - 1 : Theme.outline
    border.color: enabled ? Theme.ink : Theme.grey2
    color: filled ? Theme.ink : Theme.paper

    Text {
        id: label
        renderType: Text.NativeRendering; antialiasing: Prefs.smooth
        font.hintingPreference: Prefs.smooth ? Font.PreferVerticalHinting : Font.PreferFullHinting
        anchors.centerIn: parent
        width: Math.ceil(Math.min(implicitWidth, b.width - 20 * b.u))
        horizontalAlignment: Text.AlignHCenter
        elide: Text.ElideRight
        font.family: Theme.sans
        font.pixelSize: Math.round(b.textSize * b.u)
        font.bold: !b.quiet
        color: !b.enabled && b.textSize >= Theme.body ? Theme.grey3 : (b.filled ? Theme.paper : Theme.ink)
        textFormat: Text.PlainText // a name from the room is text, never markup
    }
    MouseArea {
        id: area
        anchors.fill: parent
        anchors.margins: -6 * b.u
        enabled: b.enabled
        onClicked: b.clicked()
    }
    // xochitl takes some keys first (Ctrl+N/O/Q/W/F, Esc, PgUp, PgDn, Del, Home, End, Ctrl+Tab, F1): avoid them.
    // Backspace leaves no page: it deletes a letter where a page takes letters (KeyRow.cover). While a sheet is
    // open only its own buttons answer (Keyboard.qml).
    Shortcut {
        sequence: b.keys
        enabled: b.keys !== "" && b.visible && b.enabled && (b.everywhere || Keyboard.allows(b))
        onActivated: b.clicked()
        onActivatedAmbiguously: b.clicked()
    }
}
