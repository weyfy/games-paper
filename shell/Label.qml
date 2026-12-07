import QtQuick
// Text on e-ink. Smooth (Prefs.smooth): soft grey edges, round letters look round. Off: hinted glyphs on
// whole pixels with hard black edges, as in 0.1.0.
Text {
    renderType: Text.NativeRendering; antialiasing: Prefs.smooth
    font.hintingPreference: Prefs.smooth ? Font.PreferVerticalHinting : Font.PreferFullHinting
    font.family: Theme.sans
    color: Theme.ink
    textFormat: Text.PlainText
}
