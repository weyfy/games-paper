import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."

// Letters with a card over it: the end card, a question from another tablet (InviteCard) and the asker's waiting
// card (WaitCard) hold the keys of a keyboard cover, as a sheet does. A typed letter tries no letter behind the card.
// Run: tools/qml-test.sh games/letters/testdata/tst_cardkeys.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "letters" }
    Page { id: page; app: fake; anchors.fill: parent }
    WaitCard { id: wc; app: fake; z: 45 }
    InviteCard { id: ic; app: fake }

    readonly property string abc: "abcdefghijklmnopqrstuvwxyz"
    readonly property var playing: ({ lang: "en", slots: ["", "", "", "", ""], hidden: [true, true, true, true, true],
        picked: ["e"], hits: [], misses: 1, max: 8, over: false, won: false, alpha: abc, status: "7 misses left." })
    readonly property var lost: ({ lang: "en", slots: ["r", "a", "d", "i", "o"], hidden: [true, true, true, true, true],
        picked: ["e", "s", "t", "n", "l", "u", "m", "p"], hits: [], misses: 8, max: 8, over: true, won: false, alpha: abc,
        status: "Not found." })
    readonly property var quiet: ({ name: "", state: "on", asked: null, want: "", asks: [], people: [], late: null })

    TestCase {
        name: "LettersCardKeys"
        when: windowShown

        function init() {
            fake.hall = root.quiet
            fake.view = root.playing
            fake.acts = []; fake.noticeText = ""
            tryCompare(Keyboard, "holder", null)
            for (const c of page.children) if (c.focus) c.forceActiveFocus()
        }
        function typeUnder(what) {
            keyClick(Qt.Key_C); keyClick(Qt.Key_E); keyClick(Qt.Key_Backspace); keyClick(Qt.Key_Return)
            compare(fake.acts.length, 0, what + ": a key tried a letter behind the card: " + fake.acts)
            compare(fake.noticeText, "", what + ": a key gave a line behind the card")
        }
        function typesAgain(what) {
            keyClick(Qt.Key_C)
            compare(fake.acts, ['{"pick":"c"}'], "after " + what + " the keys try letters again")
        }

        function test_0BackspaceAndEnterTryNothing() {
            keyClick(Qt.Key_Backspace); keyClick(Qt.Key_Return); keyClick(Qt.Key_1)
            compare(fake.acts.length, 0, "a key that is no letter tried a letter: " + fake.acts)
        }
        function test_aEndCard() {
            fake.view = root.lost
            tryVerify(() => Keyboard.holder !== null, 3000, "the end card holds the keys")
            typeUnder("the end card")
            fake.view = root.playing
            tryCompare(Keyboard, "holder", null)
            typesAgain("the end card")
        }
        function test_bInviteCard() {
            fake.hall = { name: "", state: "on", asked: null, want: "", people: [], late: null,
                asks: [{ id: 7, name: "Anna", game: "letterstwo", text: "Anna starts." }] }
            tryCompare(ic, "visible", true)
            typeUnder("a question from another tablet")
            fake.hall = root.quiet
            tryCompare(ic, "visible", false)
            typesAgain("the question")
        }
        function test_cWaitCard() {
            fake.hall = { name: "", state: "on", want: "", asks: [], late: null,
                asked: { game: "letters", with: 2, text: "Ben starts." }, people: [{ id: 2, name: "Ben", state: "on" }] }
            tryCompare(wc, "visible", true)
            typeUnder("the waiting card")
            fake.hall = root.quiet
            tryCompare(wc, "visible", false)
            typesAgain("the waiting card")
        }
    }
}
