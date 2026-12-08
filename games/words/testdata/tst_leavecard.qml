import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."

// Hidden word with the question "End the game for both?" over it (shell/LeaveCard.qml, as shell/main.qml shows it):
// the card holds the keys of a keyboard cover. Typed letters, Backspace and Enter change nothing in the row behind
// it and send no guess; after "Keep playing" the keys type again.
// Run: tools/qml-test.sh games/words/testdata/tst_leavecard.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "words" }
    Page { id: page; app: fake; anchors.fill: parent }
    LeaveCard { id: leave; app: fake; z: 46 }

    readonly property var playing: ({ mode: "tablet", level: 1, lang: "en", len: 5, tries: 6, rows: [], keys: {},
        over: false, won: false, answer: "", alpha: "abcdefghijklmnopqrstuvwxyz", status: "6 tries left.", day: "", onDay: false })
    readonly property var quiet: ({ name: "", state: "on", asked: null, want: "", asks: [], people: [], late: null })

    function findChild(item, pred) {
        if (!item) return null
        if (pred(item)) return item
        for (let i = 0; i < item.children.length; i++) {
            const f = findChild(item.children[i], pred)
            if (f) return f
        }
        return null
    }

    TestCase {
        name: "WordsLeaveCard"
        when: windowShown

        function test_leaveCard() {
            fake.hall = root.quiet
            fake.view = root.playing
            fake.acts = []; fake.noticeText = ""; page.typed = ""
            waitForRendering(root)
            tryCompare(Keyboard, "holder", null)
            for (const c of page.children) if (c.focus) c.forceActiveFocus()
            keyClick(Qt.Key_S); keyClick(Qt.Key_T); keyClick(Qt.Key_O); keyClick(Qt.Key_N)
            compare(page.typed, "ston", "the keys type on the page")
            leave.visible = true
            waitForRendering(root)
            keyClick(Qt.Key_E); keyClick(Qt.Key_Return); keyClick(Qt.Key_Backspace)
            compare(page.typed, "ston", "a key changed the row behind the card")
            compare(fake.acts.length, 0, "a typed letter and Enter sent a guess behind the card: " + JSON.stringify(fake.acts))
            compare(fake.noticeText, "", "a key gave a line behind the card")
            compare(Keyboard.holder, leave, "the card holds the keys")
            mouseClick(root.findChild(leave, o => o.text === "Keep playing" && o.strong !== undefined))
            tryCompare(leave, "visible", false)
            tryCompare(Keyboard, "holder", null)
            keyClick(Qt.Key_E)
            compare(page.typed, "stone", "after Keep playing the keys type again")
        }
    }
}
