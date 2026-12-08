import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."

// Word steps with the question "End the game for both?" over it (shell/LeaveCard.qml, as shell/main.qml shows it on
// ‹ Games at a together game): the card holds the keys of a keyboard cover. A typed word and Enter play no move in
// the ladder behind it, alone and at a table of two tablets; after "Keep playing" the keys type again.
// Run: tools/qml-test.sh games/wordsteps/testdata/tst_leavecard.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "wordsteps" }
    Page { id: page; app: fake; anchors.fill: parent }
    LeaveCard { id: leave; app: fake; z: 46 }

    function view(extra) {
        return Object.assign({ lang: "en", len: 4, mode: "alone", date: "", start: "cold", goal: "warm", steps: [],
            done: false, gave: false, ended: false, over: false, short: 4, way: ["cold", "cord", "card", "ward", "warm"],
            other: "", theirs: [], result: "", again: false, theyAgain: false, link: null, maxSteps: 6 }, extra || {})
    }
    readonly property var quiet: ({ name: "", state: "on", asked: null, want: "", asks: [], people: [], late: null })
    readonly property var playing: ({ state: "play", text: "", note: "", pending: false, trying: false,
        together: true, over: false, with: "Ben", code: "", address: "", hint: "" })

    TestCase {
        name: "WordStepsLeaveCard"
        when: windowShown

        function init() {
            leave.visible = false
            fake.hall = root.quiet; fake.togetherLive = false
            fake.view = root.view()
        }
        function startTyping() {
            fake.acts = []; page.typed = ""
            waitForRendering(root)
            tryCompare(Keyboard, "holder", null)
            for (const c of page.children) if (c.focus) c.forceActiveFocus()
            keyClick(Qt.Key_C); keyClick(Qt.Key_O)
            compare(page.typed, "co", "the keys type on the page")
        }
        function underTheCard(what) {
            leave.visible = true
            waitForRendering(root)
            keyClick(Qt.Key_R); keyClick(Qt.Key_D); keyClick(Qt.Key_Return)
            compare(fake.acts.length, 0, what + ": a typed word and Enter played a move behind the card: " + JSON.stringify(fake.acts))
            compare(page.typed, "co", what + ": a key typed behind the card")
            compare(Keyboard.holder, leave, what + ": the card holds the keys")
            const keep = findChild(leave, o => o.text === "Keep playing" && o.strong !== undefined)
            mouseClick(keep)
            tryCompare(leave, "visible", false)
            tryCompare(Keyboard, "holder", null)
            keyClick(Qt.Key_R)
            compare(page.typed, "cor", what + ": after Keep playing the keys type again")
        }
        function findChild(item, pred) {
            if (!item) return null
            if (pred(item)) return item
            for (let i = 0; i < item.children.length; i++) {
                const f = findChild(item.children[i], pred)
                if (f) return f
            }
            return null
        }

        function test_aAlone() {
            startTyping()
            underTheCard("alone")
        }
        function test_bLinked() {
            fake.togetherLive = true
            fake.view = root.view({ mode: "linked", link: root.playing })
            startTyping()
            underTheCard("linked")
        }
    }
}
