import QtQuick
// Text drawn sharp on e-ink: hinted glyphs on whole pixels, no grey anti-aliased edges.
Text {
    renderType: Text.NativeRendering; antialiasing: false; font.hintingPreference: Font.PreferFullHinting
    font.family: Theme.sans
    color: Theme.ink
    textFormat: Text.PlainText
}
