import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."

// Hidden word, its end card and the rules opened over it from the bar, as shell/main.qml does it: while the rules
// show, the game page is hidden; on close the focus goes back to where it was (showRules, closeRules). After the
// rules and Again the keys of a keyboard cover type on the new game; so they do when the card went while the rules
// were open (a new game came meanwhile).
// Run: tools/qml-test.sh games/words/testdata/tst_rulescard.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "words" }
    // As shell/main.qml: the page loader first, hidden while the rules show; the rules reader over it.
    Item {
        id: loader; anchors.fill: parent; visible: fake.rulesId === ""
        Page { id: page; app: fake; anchors.fill: parent }
    }
    QtObject {
        id: shellApp
        property real u: 1
        property string gameId: "words"
        property var games: [{ id: "words", title: "Hidden word" }]
        function closeRules() { root.closeRules() }
        function redraw() { }
    }
    RulesPage { id: reader; anchors.fill: parent; z: 60; app: shellApp; gameId: fake.rulesId; visible: fake.rulesId !== "" }

    // showRules and closeRules of shell/main.qml, without the messages to the helper.
    property var focusBeforeRules: null
    function showRules() {
        if (fake.rulesId !== "") return
        focusBeforeRules = root.Window.activeFocusItem
        fake.rulesId = "words"
    }
    function closeRules() {
        if (fake.rulesId === "") return
        fake.rulesId = ""
        if (focusBeforeRules) focusBeforeRules.forceActiveFocus()
        focusBeforeRules = null
    }

    readonly property var playing: ({ mode: "tablet", level: 1, lang: "en", len: 5, tries: 6, rows: [], keys: {},
        over: false, won: false, answer: "", alpha: "abcdefghijklmnopqrstuvwxyz", status: "6 tries left.", day: "", onDay: false })
    readonly property var lost: ({ mode: "tablet", level: 1, lang: "en", len: 5, tries: 1,
        rows: [{ letters: ["s", "t", "o", "n", "e"], marks: [0, 0, 1, 0, 0] }], keys: { s: 0, t: 0, o: 1, n: 0, e: 0 },
        over: true, won: false, answer: "radio", alpha: "abcdefghijklmnopqrstuvwxyz", status: "Not found.", day: "", onDay: false })
    readonly property var quiet: ({ name: "", state: "on", asked: null, want: "", asks: [], people: [], late: null })

    TestCase {
        name: "WordsRulesOverTheCard"
        when: windowShown

        function init() {
            fake.hall = root.quiet; fake.rulesId = ""; root.focusBeforeRules = null
            fake.view = null
            fake.view = root.playing
            fake.acts = []; page.typed = ""
            tryCompare(Keyboard, "holder", null)
            waitForRendering(root)
            for (const c of page.children) if (c.focus) c.forceActiveFocus()
            keyClick(Qt.Key_A); keyClick(Qt.Key_B)
            compare(page.typed, "ab", "the keys type on the page")
        }
        function rulesOpenAndClose() {
            root.showRules()
            tryCompare(reader, "visible", true)
            compare(Keyboard.holder, reader, "the rules hold the keys")
            keyClick(Qt.Key_Escape)
            tryCompare(reader, "visible", false)
        }
        function typesOnTheNewGame(what) {
            tryCompare(Keyboard, "holder", null)
            keyClick(Qt.Key_D)
            compare(page.typed, "d", what + ": the keys type on the new game")
        }

        function test_aEndCardAgain() {
            fake.view = root.lost
            tryVerify(() => Keyboard.holder !== null, 3000, "the end card holds the keys")
            fake.view = root.playing // Again: a new game, the card goes
            typesOnTheNewGame("the end card, then Again")
        }
        function test_bRulesDuringPlay() {
            rulesOpenAndClose()
            keyClick(Qt.Key_C)
            compare(page.typed, "abc", "after the rules the keys type on")
        }
        function test_cRulesOverTheEndCardThenAgain() {
            fake.view = root.lost
            tryVerify(() => Keyboard.holder !== null, 3000, "the end card holds the keys")
            rulesOpenAndClose()
            verify(Keyboard.holder !== null && Keyboard.holder !== reader, "after the rules the end card holds the keys again")
            keyClick(Qt.Key_C); keyClick(Qt.Key_Return)
            compare(fake.acts.length, 0, "after the rules a key reached the game behind the end card: " + JSON.stringify(fake.acts))
            fake.view = root.playing // Again
            typesOnTheNewGame("the rules over the end card, then Again")
        }
        function test_dTheCardGoesBehindTheRules() {
            fake.view = root.lost
            tryVerify(() => Keyboard.holder !== null, 3000, "the end card holds the keys")
            root.showRules()
            tryCompare(reader, "visible", true)
            fake.view = root.playing // a new game comes while the rules show (the other tablet's Again)
            keyClick(Qt.Key_Escape)
            tryCompare(reader, "visible", false)
            typesOnTheNewGame("the card went behind the rules")
        }
    }
}
