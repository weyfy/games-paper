pragma Singleton
import QtQuick

// The names of the tablet's levels: one ladder from gentle to strong, for a scale of 2 to 6 levels. A Level row
// of bare numbers (shell/Choice.qml) shows "3 · Fair"; the seats of a table say "the tablet, Fair". A scale of
// more than 6 levels (chess: 8) keeps bare numbers. `top` is the highest level of the open game's sheet: the
// Level row sets it when the page loads; the end card offers "Try level N?" below it (shell/EndCard.qml). `own`
// holds the open game's own names of its levels (Letters for two: "Ten misses" to "Six misses"); they win over
// the ladder for the open game.
QtObject {
    property int top: 0
    property var own: []
    readonly property var ladders: ({
        2: ["Gentle", "Strong"],
        3: ["Gentle", "Fair", "Strong"],
        4: ["Gentle", "Fair", "Keen", "Strong"],
        5: ["Gentle", "Easy", "Fair", "Keen", "Strong"],
        6: ["Gentle", "Easy", "Fair", "Keen", "Strong", "Master"]
    })
    // The name of level n on a scale of `of` levels (the open game's by default); "" where the scale has none.
    function name(n, of) {
        if (!of && own.length >= n && n >= 1) return own[n - 1]
        const l = ladders[of || top]
        return l && n >= 1 && n <= l.length ? l[n - 1] : ""
    }
    // "3 · Fair", or "3" without a name.
    function label(n, of) {
        const s = name(n, of)
        return s !== "" ? n + " · " + s : String(n)
    }
    // A seat of the tablet: "the tablet, Fair" (or "the tablet, level 7").
    function seat(n, of) {
        const s = name(n, of)
        return s !== "" ? s : "level " + n
    }
}
