pragma Singleton
import QtQuick
// Sizes are design pixels of the 1620 px wide screen; pages multiply them with app.u.
// Every colour value of the app lives in this file. Pages use the roles below, never a value.
// Why these colours, and their contrast numbers: docs/colour.md.
QtObject {
    // Colour on (Prefs.colour): the roles take their colour; off: the 0.1.0 black, white and grey.
    readonly property bool on: Prefs.colour

    readonly property color ink: "#000000"
    readonly property color paper: "#ffffff"
    // The greys that the screen's 16 levels show cleanly; fast modes draw only black and white.
    readonly property color grey1: "#d8d8d8"
    readonly property color grey2: "#a0a0a0"
    readonly property color grey3: "#606060"

    // The palette: near the reMarkable pen colours, which the panel is made to show.
    // Strong colours: lines, rings, marks and large type. Contrast to white 5:1 or more.
    readonly property color red: "#b33e39"   // the pen's red
    readonly property color blue: "#4e69c9"  // the pen's blue
    readonly property color green: "#278034" // darker than the pen's green, so lines read on white
    readonly property color violet: "#7d4fa8" // darker than the pen's magenta, for a fourth player
    // Light colours: areas only, with black text on top. Never a line or text on white.
    readonly property color yellow: "#f7e851"  // the pen's second yellow (highlighter)
    readonly property color mint: "#a1d87d"    // the pen's second green (highlighter)
    readonly property color sky: "#8bd0e5"     // the pen's cyan
    readonly property color rose: "#ffc0cb"    // the pen's pink
    readonly property color lilac: "#b782cd"   // the pen's magenta
    readonly property color wood: "#e9c98b"    // the go board
    readonly property color chessDark: "#7d945d"
    readonly property color chessLight: "#e8ecd0"
    readonly property color chessGrey: "#a8a8a8"
    // The swatches of the colour test page, in this order.
    readonly property var swatches: [
        ["Ink", ink], ["Grey 3", grey3], ["Grey 2", grey2], ["Grey 1", grey1],
        ["Red", red], ["Blue", blue], ["Green", green], ["Violet", violet],
        ["Yellow", yellow], ["Mint", mint], ["Sky", sky], ["Rose", rose], ["Lilac", lilac], ["Wood", wood]]

    // Roles. Each has a second sign in the page (shape, frame, weight or letter): colour never stands alone.
    readonly property color select: on ? blue : ink          // the chosen cell or piece, my choice
    readonly property color selectFill: on ? sky : grey1      // the area round a choice
    readonly property color target: on ? blue : ink           // where the chosen piece may go
    readonly property color good: on ? green : ink            // right, finished, solved
    readonly property color goodFill: on ? mint : grey1
    readonly property color bad: on ? red : ink               // wrong, clash, check, too many
    readonly property color badFill: on ? rose : grey1
    readonly property color lastFill: on ? yellow : grey1     // the last move, a letter in the wrong place
    readonly property color lastMark: on ? red : ink          // the last stone or disc
    readonly property color player1: on ? red : ink
    readonly property color player2: on ? blue : paper
    readonly property color player1Fill: on ? rose : grey1
    readonly property color player2Fill: on ? sky : grey2
    readonly property color own: on ? blue : ink              // a number the player wrote
    readonly property color suitRed: on ? red : ink
    readonly property color cardBack: on ? blue : grey2
    // The card backs (Settings, Prefs.cardBack): lattice on blue, stripes on red, checks on green; each is white on
    // one solid ground, so it reads in grey. A value that is none of the three draws the lattice.
    readonly property var backs: [["lattice", "Lattice"], ["stripes", "Stripes"], ["checks", "Checks"]]
    function backKind(b) { return b === "stripes" || b === "checks" ? b : "lattice" }
    function backGround(b) { return b === "stripes" ? (on ? red : grey3) : b === "checks" ? (on ? green : grey2) : cardBack }
    readonly property color board: on ? wood : paper          // the go board, the four in a row frame
    readonly property color pressed: ink                      // the touch answer: black, drawn fast
    // Table games: up to six players, each with a colour and a sign of its own. The sign alone tells the
    // players apart (Colour: off). Pieces are areas: strong colours carry a white sign, light ones a black sign.
    readonly property var seatSigns: ["dot", "square", "diamond", "plus", "ring", "cross"]
    readonly property var seatColourNames: ["Red", "Blue", "Green", "Violet", "Yellow", "Grey"]
    readonly property var seatSignNames: ["Dot", "Square", "Diamond", "Plus", "Ring", "Cross"]
    function seatColour(i) { return on ? [red, blue, green, violet, yellow, grey2][i] || grey1 : paper }
    // The light area of a player: the band at the player's side, the player's fields on a board.
    function seatFill(i) { return on ? [rose, sky, mint, lilac, yellow, grey1][i] || grey1 : paper }
    function seatSignInk(i) { return on && i < 4 ? paper : ink }
    // The player's name: the colour with colour on, the sign with colour off.
    function seatName(i) { return (on ? seatColourNames[i] : seatSignNames[i]) || "?" }
    // A game's line names nobody ("They win.", "Their turn."). At a table of two tablets the screen names the
    // other person instead (no pronouns): namedLine(line, name) puts the name in and gives the verb its -s.
    // With no name the line stays as it is.
    readonly property var oneVerb: ({ are: "is", have: "has", win: "wins", take: "takes", look: "looks", lose: "loses", score: "scores" })
    function namedLine(s, name) {
        if (!s || !name) return s || ""
        return s.replace(/\bThey (are|have|win|take|look|lose|score)\b/g, function(m, w) { return name + " " + oneVerb[w] })
            .replace(/\bThey\b/g, name).replace(/\bTheir turn\b/g, name + "'s turn").replace(/\b[Tt]he other player\b/g, name)
            .replace(/\b(is|has) ([^.:]*) and score\b/g, "$1 $2 and scores") // "… has the smaller hand and scores 12."
    }
    // The board of a table game.
    readonly property color tableBoard: on ? wood : paper

    // The list: one colour per kind of game. The kind's name is the second sign.
    function kindFill(kind) {
        if (!on) return paper
        return ({ table: wood, dice: wood, puzzle: mint, board: sky, words: yellow, cards: rose, tool: lilac })[kind] || grey1
    }

    // Fifteen: each tile is tinted by the row it belongs in, so a tile's home row shows at a glance.
    function rowFill(r) {
        if (!on) return paper
        return [sky, mint, yellow, rose, lilac][r % 5]
    }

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
