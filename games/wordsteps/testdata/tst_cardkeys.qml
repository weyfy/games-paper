import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."

// Word steps with a card over it: the end card, the link card of a game on two devices (LinkCard), a question
// from another tablet (InviteCard) and the asker's waiting card (WaitCard) hold the keys of a keyboard cover, as a
// sheet does. A typed letter, Backspace or Enter changes nothing in the ladder behind the card.
// Run: tools/qml-test.sh games/wordsteps/testdata/tst_cardkeys.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "wordsteps" }
    Page { id: page; app: fake; anchors.fill: parent }
    WaitCard { id: wc; app: fake; z: 45 }
    InviteCard { id: ic; app: fake }

    function view(extra) {
        return Object.assign({ lang: "en", len: 4, mode: "alone", date: "", start: "cold", goal: "warm", steps: [],
            done: false, gave: false, ended: false, over: false, short: 4, way: ["cold", "cord", "card", "ward", "warm"],
            other: "", theirs: [], result: "", again: false, theyAgain: false, link: null, maxSteps: 6 }, extra || {})
    }
    readonly property var quiet: ({ name: "", state: "on", asked: null, want: "", asks: [], people: [], late: null })
    readonly property var offline: ({ state: "offline", text: "The room does not answer.", note: "", pending: false,
        trying: false, together: false, code: "", address: "", hint: "" })

    TestCase {
        name: "WordStepsCardKeys"
        when: windowShown

        function init() {
            fake.hall = root.quiet
            fake.view = root.view()
            fake.acts = []; fake.noticeText = ""; page.typed = ""
            tryCompare(Keyboard, "holder", null)
            for (const c of page.children) if (c.focus) c.forceActiveFocus()
            keyClick(Qt.Key_C); keyClick(Qt.Key_O)
            compare(page.typed, "co", "the keys type on the page")
        }
        function typeUnder(what) {
            keyClick(Qt.Key_R); keyClick(Qt.Key_Backspace); keyClick(Qt.Key_Backspace); keyClick(Qt.Key_Return)
            compare(page.typed, "co", what + ": a key changed the typed word behind the card")
            compare(fake.acts.length, 0, what + ": a key sent a move behind the card: " + fake.acts)
            compare(fake.noticeText, "", what + ": a key gave a line behind the card")
        }
        function typesAgain(what) {
            keyClick(Qt.Key_R)
            compare(page.typed, "cor", "after " + what + " the keys type again")
        }

        function test_aEndCard() {
            fake.view = root.view({ steps: ["cord", "card", "ward", "warm"], done: true, ended: true, over: true, result: "win" })
            tryVerify(() => Keyboard.holder !== null, 3000, "the end card holds the keys")
            keyClick(Qt.Key_R); keyClick(Qt.Key_Backspace); keyClick(Qt.Key_Return)
            compare(page.typed, "", "the end card: a key typed behind it")
            compare(fake.acts.length, 0, "the end card: a key sent a move behind it: " + fake.acts)
            fake.view = root.view()
            tryCompare(Keyboard, "holder", null)
            keyClick(Qt.Key_R)
            compare(page.typed, "r", "after the end card the keys type again")
        }
        function test_bLinkCard() {
            fake.view = root.view({ mode: "linked", link: root.offline })
            tryVerify(() => Keyboard.holder !== null, 3000, "the link card holds the keys")
            page.typed = "co" // a new view (its steps) empties the typed word; the keys must not change it again
            typeUnder("the link card (the room does not answer)")
            fake.view = root.view()
            tryCompare(Keyboard, "holder", null)
            page.typed = "co"
            typesAgain("the link card")
        }
        function test_cInviteCard() {
            fake.hall = { name: "", state: "on", asked: null, want: "", people: [], late: null,
                asks: [{ id: 7, name: "Anna", game: "letterstwo", text: "Anna starts." }] }
            tryCompare(ic, "visible", true)
            typeUnder("a question from another tablet")
            fake.hall = root.quiet
            tryCompare(ic, "visible", false)
            typesAgain("the question")
        }
        function test_dWaitCard() {
            fake.hall = { name: "", state: "on", want: "", asks: [], late: null,
                asked: { game: "wordsteps", with: 2, text: "Ben starts." }, people: [{ id: 2, name: "Ben", state: "on" }] }
            tryCompare(wc, "visible", true)
            typeUnder("the waiting card")
            fake.hall = root.quiet
            tryCompare(wc, "visible", false)
            typesAgain("the waiting card")
        }
    }
}
