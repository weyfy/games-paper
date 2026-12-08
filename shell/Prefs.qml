pragma Singleton
import QtQuick
import QtCore

// Screen settings of the app, kept across starts in the app's own file.
Settings {
    location: "file:///home/root/.config/gamespaper/screen.ini"
    property int turn: 0             // the app's own rotation: 0, 90, 180 or 270 degrees, clockwise
    property string boardStyle: "hatch" // chess: hatch (black and white) | grey | green
    property int refreshEvery: 8     // chess: a full refresh after this many moves; 0 = never
    property bool faceToFace: false  // two players: black's pieces and text turn to the far side
    property bool colour: true       // colour marks; off draws black, white and grey as in 0.1.0
    property bool smooth: true       // letters with soft edges, as in the tablet's own menus; off: hard black edges (0.1.0)
    property bool markWrong: true    // sudoku, nonogram, bridges: mark entries that cannot be right
    property string cardBack: "lattice" // the card backs of every card game: lattice | stripes | checks (Theme.backKind)
    property string listTab: "board" // the list's open tab: together, board, cards, dice, puzzle, words (old: table, tool)
}
