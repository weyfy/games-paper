import QtQuick
import QtTest
import "../../shell"

// The keys on the rules page: Backspace does nothing (it closed the rules before), Escape closes them,
// Right and Left turn the pages. No key reaches the page behind.
Item {
    id: root
    width: 1620; height: 2160

    QtObject {
        id: fake
        property real u: 1
        property string gameId: ""
        property var games: [{ id: "words", title: "Hidden word" }]
        property int closes: 0
        function closeRules() { closes++ }
        function redraw() { }
    }

    // The page behind: a page that takes letters.
    Item {
        id: typer
        property string text: ""
        property int erased: 0
        Keys.onPressed: (e) => {
            if (e.key === Qt.Key_Backspace) { erased++; e.accepted = true }
            else if (e.text.length === 1) { text += e.text; e.accepted = true }
        }
    }

    RulesPage { id: rules; app: fake; anchors.fill: parent; visible: false }

    TestCase {
        name: "RulesKeys"
        when: windowShown

        function init() {
            rules.visible = false
            fake.closes = 0; typer.text = ""; typer.erased = 0
            typer.forceActiveFocus()
            rules.visible = true
            waitForRendering(root)
        }

        function test_aBackspaceDoesNothing() {
            keyClick(Qt.Key_Backspace)
            compare(fake.closes, 0, "Backspace closed the rules")
            compare(typer.erased, 0, "Backspace reached the page behind the rules")
            keyClick(Qt.Key_B)
            compare(typer.text, "", "a letter reached the page behind the rules")
        }

        function test_bEscapeCloses() {
            keyClick(Qt.Key_Escape)
            compare(fake.closes, 1, "Escape does not close the rules")
        }
    }
}
