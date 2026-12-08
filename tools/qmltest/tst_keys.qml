import QtQuick
import QtTest
import "../../shell"

// The keys of a keyboard cover. Backspace never leaves the game: it deletes a letter where a page takes letters
// (Hidden word, Letters for two) and does nothing elsewhere. While a sheet is open it takes the keys: its own
// buttons answer, the page behind it gets nothing; when it closes the keys go to the page again.
Item {
    id: root
    width: 1620; height: 2160

    QtObject {
        id: fake
        property real u: 1
        property string gameId: "words"
        property var hall: ({ name: "", asked: null, want: "" })
        property var together: null
        property var view: null
        property int backs: 0
        property int redraws: 0
        function back() { backs++ }
        function redraw() { redraws++ }
        function rotate() { }
        function showRules(id) { }
    }

    Bar { id: bar; app: fake; title: "Hidden word"; width: parent.width }

    // A page that takes letters, as Hidden word does (games/words/Page.qml).
    Item {
        id: typer
        property string text: ""
        property int erased: 0
        Keys.onPressed: (e) => {
            if (e.key === Qt.Key_Backspace) { erased++; e.accepted = true }
            else if (e.text.length === 1 && /[a-z]/i.test(e.text)) { text += e.text; e.accepted = true }
        }
    }
    // A page without letters (a board game): Backspace has nowhere to go.
    Item { id: board; focus: false }
    Btn { id: digit; y: 400; text: "1"; keys: "1"; property int n: 0; onClicked: n++ }

    Sheet {
        id: sheet
        app: fake; title: "New game"
        Btn { id: inner; text: "Two"; keys: "2"; property int n: 0; onClicked: n++ }
    }

    TestCase {
        name: "Keys"
        when: windowShown

        function init() {
            sheet.visible = false
            fake.backs = 0; fake.redraws = 0; typer.text = ""; typer.erased = 0; digit.n = 0; inner.n = 0
        }

        function test_aBackspaceDeletesALetter() {
            typer.forceActiveFocus()
            keyClick(Qt.Key_A)
            keyClick(Qt.Key_Backspace)
            compare(fake.backs, 0, "Backspace left the game (‹ Games)")
            compare(typer.erased, 1, "Backspace reaches the page that takes letters")
        }

        function test_bBackspaceElsewhereDoesNothing() {
            board.forceActiveFocus()
            keyClick(Qt.Key_Backspace)
            compare(fake.backs, 0, "Backspace left the game (‹ Games)")
            compare(typer.erased, 0)
        }

        function test_cSheetTakesTheKeys() {
            typer.forceActiveFocus()
            sheet.open()
            waitForRendering(root)
            keyClick(Qt.Key_B)
            keyClick(Qt.Key_Backspace)
            keyClick(Qt.Key_1)
            compare(typer.text, "", "a letter reached the page behind the sheet")
            compare(typer.erased, 0, "Backspace reached the page behind the sheet")
            compare(digit.n, 0, "a key of the page behind the sheet answered")
            compare(fake.backs, 0, "Backspace left the game")
            keyClick(Qt.Key_2)
            compare(inner.n, 1, "the sheet's own key answers")
            keyClick(Qt.Key_L, Qt.ControlModifier)
            compare(fake.redraws, 1, "Redraw (Ctrl+L) works over a sheet: it is the screen's, not the page's")
            sheet.visible = false
            keyClick(Qt.Key_C)
            keyClick(Qt.Key_1)
            compare(typer.text, "c", "after Close the letters go to the page again")
            compare(digit.n, 1, "after Close the page's keys answer again")
        }
    }
}
