import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."

// Hidden word with a card over it: the end card, a question from another tablet (InviteCard) and
// the asker's waiting card (WaitCard) hold the keys of a keyboard cover, as a sheet does. A typed letter,
// Backspace or Enter changes nothing in the game; when the card goes, the keys type again.
// Run: tools/qml-test.sh games/words/testdata/tst_cardkeys.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "words" }
    Page { id: page; app: fake; anchors.fill: parent }
    // As in shell/main.qml: over the game page.
    WaitCard { id: wc; app: fake; z: 45 }
    InviteCard { id: ic; app: fake }

    readonly property var playing: ({ mode: "tablet", level: 1, lang: "en", len: 5, tries: 6, rows: [], keys: {},
        over: false, won: false, answer: "", alpha: "abcdefghijklmnopqrstuvwxyz", status: "6 tries left.", day: "", onDay: false })
    readonly property var lost: ({ mode: "tablet", level: 1, lang: "en", len: 5, tries: 1,
        rows: [{ letters: ["s", "t", "o", "n", "e"], marks: [0, 0, 1, 0, 0] }], keys: { s: 0, t: 0, o: 1, n: 0, e: 0 },
        over: true, won: false, answer: "radio", alpha: "abcdefghijklmnopqrstuvwxyz", status: "Not found.", day: "", onDay: false })
    readonly property var quiet: ({ name: "", state: "on", asked: null, want: "", asks: [], people: [], late: null })

    TestCase {
        name: "WordsCardKeys"
        when: windowShown

        function init() {
            fake.hall = root.quiet
            fake.view = null
            fake.view = root.playing
            fake.acts = []; fake.noticeText = ""; page.typed = ""
            tryCompare(Keyboard, "holder", null)
            waitForRendering(root)
            for (const c of page.children) if (c.focus) c.forceActiveFocus() // the page's typer, as on a fresh page
            keyClick(Qt.Key_A); keyClick(Qt.Key_B)
            compare(page.typed, "ab", "the keys type on the page")
        }

        function typeUnder(what) {
            keyClick(Qt.Key_C)
            keyClick(Qt.Key_Backspace); keyClick(Qt.Key_Backspace)
            keyClick(Qt.Key_Return)
            keyClick(Qt.Key_1)
            compare(page.typed, "ab", what + ": a key changed the typed word behind the card")
            compare(fake.acts.length, 0, what + ": a key sent a move behind the card: " + fake.acts)
            compare(fake.noticeText, "", what + ": a key gave a line behind the card")
        }

        function test_aEndCard() {
            fake.view = root.lost
            tryVerify(() => Keyboard.holder !== null, 3000, "the end card holds the keys")
            compare(page.typed, "", "a new row starts empty")
            keyClick(Qt.Key_C); keyClick(Qt.Key_Backspace); keyClick(Qt.Key_Return)
            compare(page.typed, "", "the end card: a key typed behind it")
            compare(fake.acts.length, 0, "the end card: a key sent a move behind it: " + fake.acts)
            fake.view = root.playing
            tryCompare(Keyboard, "holder", null)
            keyClick(Qt.Key_D)
            compare(page.typed, "d", "after the end card the keys type again")
        }

        function test_bInviteCard() {
            fake.hall = { name: "", state: "on", asked: null, want: "", people: [], late: null,
                asks: [{ id: 7, name: "Anna", game: "letterstwo", text: "Anna starts." }] }
            tryCompare(ic, "visible", true)
            typeUnder("a question from another tablet")
            fake.hall = root.quiet
            tryCompare(ic, "visible", false)
            keyClick(Qt.Key_D)
            compare(page.typed, "abd", "after the question the keys type again")
        }

        function test_cWaitCard() {
            fake.hall = { name: "", state: "on", want: "", asks: [], late: null,
                asked: { game: "words", with: 2, text: "Ben starts." }, people: [{ id: 2, name: "Ben", state: "on" }] }
            tryCompare(wc, "visible", true)
            typeUnder("the waiting card")
            fake.hall = root.quiet
            tryCompare(wc, "visible", false)
            keyClick(Qt.Key_D)
            compare(page.typed, "abd", "after the waiting card the keys type again")
        }
    }
}
