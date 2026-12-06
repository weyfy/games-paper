pragma Singleton
import QtQuick
// Sizes are design pixels of the 1620 px wide screen; pages multiply them with app.u.
QtObject {
    readonly property color ink: "#000000"
    readonly property color paper: "#ffffff"
    // The greys that the screen's 16 levels show cleanly; fast modes draw only black and white.
    readonly property color grey1: "#d8d8d8"
    readonly property color grey2: "#a0a0a0"
    readonly property color grey3: "#606060"
    readonly property string sans: inter.name
    readonly property string serif: source.name
    readonly property int small: 30
    readonly property int body: 36
    readonly property int big: 44
    readonly property int title: 56
    readonly property int line: 2
    readonly property int outline: 4
    // A finger needs about 9 mm: 80 px at 229 ppi. Buttons are 96 px high.
    readonly property int touch: 96
    property FontLoader inter: FontLoader { source: "fonts/Inter-Regular.ttf" }
    property FontLoader interBold: FontLoader { source: "fonts/Inter-Bold.ttf" }
    property FontLoader source: FontLoader { source: "fonts/SourceSerif4-Regular.ttf" }
    property FontLoader sourceBold: FontLoader { source: "fonts/SourceSerif4-Bold.ttf" }
}
