import QtQuick
import QtTest
import "../../shell"

// A Level row tells Levels the scale of the open game. Bare numbers take the ladder's names ("2 · Fair"); a row
// with the game's own labels (Letters for two) keeps them and gives the end card its own names.
Item {
    width: 800; height: 600
    Choice { id: own; width: 600; title: "Level: misses allowed"; value: 2
        options: [[1, "Ten"], [2, "Eight"], [3, "Six"]]; names: ["Ten misses", "Eight misses", "Six misses"] }
    Choice { id: plain; width: 600; title: "Rounds"; value: 2; options: [[1, "1"], [2, "2"]] }

    TestCase {
        name: "Levels"
        when: windowShown

        // As shell/main.qml does when a page opens; the page's rows tell again.
        function init() { Levels.top = 0; Levels.own = [] }

        function test_ownNames() {
            own.tell()
            verify(own.levels && !own.bare)
            verify(!plain.levels)
            compare(Levels.top, 3)
            compare(Levels.name(3), "Six misses")
            compare(Levels.label(2), "2 · Eight misses")
            compare(Levels.name(2, 3), "Fair", "a seat names the ladder's level")
        }

        function test_bareRow() {
            const c = Qt.createQmlObject('import "../../shell"; Choice { title: "Level"; options: [[1, "1"], [2, "2"], [3, "3"]] }', parent)
            verify(c.levels && c.bare)
            compare(Levels.top, 3)
            compare(Levels.name(2), "Fair")
            c.destroy()
        }
    }
}
