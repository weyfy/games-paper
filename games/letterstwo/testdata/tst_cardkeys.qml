import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."

// Letters for two with a card over it: the end card, the link card of a game on two devices (LinkCard), a question
// from another tablet (InviteCard) and the asker's waiting card (WaitCard) hold the keys of a keyboard cover, as a
// sheet does. A typed letter neither tries a letter nor types the word to set behind the card.
// Run: tools/qml-test.sh games/letterstwo/testdata/tst_cardkeys.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "letterstwo" }
    Page { id: page; app: fake; anchors.fill: parent }
    WaitCard { id: wc; app: fake; z: 45 }
    InviteCard { id: ic; app: fake }

    readonly property string abc: "abcdefghijklmnopqrstuvwxyz"
    function view(phase, extra) {
        const v = { mode: "tablet", lang: "en", level: 1, phase: phase, word: "", slots: ["", "", "", "", ""],
            hidden: [true, true, true, true, true], picked: ["e"], hits: [], misses: 1, max: 8, found: false,
            mySet: phase === "set", round: 1, rounds: 2, me: 0, they: 0, result: "", again: false, theyAgain: false,
            alpha: abc, status: "Find the word." }
        if (phase === "set") { v.slots = []; v.hidden = []; v.picked = [] }
        return Object.assign(v, extra || {})
    }
    readonly property var quiet: ({ name: "", state: "on", asked: null, want: "", asks: [], people: [], late: null })
    readonly property var offline: ({ state: "offline", text: "The room does not answer.", note: "", pending: false,
        trying: false, together: false, code: "", address: "", hint: "" })

    TestCase {
        name: "LettersTwoCardKeys"
        when: windowShown

        function init() {
            fake.hall = root.quiet
            fake.view = root.view("guess")
            fake.acts = []; fake.noticeText = ""
            tryCompare(Keyboard, "holder", null)
            for (const c of page.children) if (c.focus) c.forceActiveFocus()
        }
        function typeUnder(what) {
            keyClick(Qt.Key_C); keyClick(Qt.Key_E); keyClick(Qt.Key_Backspace); keyClick(Qt.Key_Return)
            compare(fake.acts.length, 0, what + ": a key sent a move behind the card: " + fake.acts)
            compare(fake.noticeText, "", what + ": a key gave a line behind the card")
            compare(page.typed, "", what + ": a key typed the word to set behind the card")
        }
        function typesAgain(what) {
            keyClick(Qt.Key_C)
            compare(fake.acts, ['{"pick":"c"}'], "after " + what + " the keys try letters again")
        }

        function test_aEndCard() {
            fake.view = root.view("over", { result: "loss", word: "radio", me: 0, they: 2 })
            tryVerify(() => Keyboard.holder !== null, 3000, "the end card holds the keys")
            typeUnder("the end card")
            fake.view = root.view("guess")
            tryCompare(Keyboard, "holder", null)
            typesAgain("the end card")
        }
        function test_bLinkCard() {
            fake.view = root.view("guess", { mode: "linked", link: root.offline })
            tryVerify(() => Keyboard.holder !== null, 3000, "the link card holds the keys")
            typeUnder("the link card (the room does not answer)")
            fake.view = root.view("guess")
            tryCompare(Keyboard, "holder", null)
            typesAgain("the link card")
        }
        function test_cLinkCardSet() {
            fake.view = root.view("set", { mode: "linked", link: root.offline })
            tryVerify(() => Keyboard.holder !== null, 3000, "the link card holds the keys")
            typeUnder("the link card, own word to set")
        }
        function test_dInviteCard() {
            fake.hall = { name: "", state: "on", asked: null, want: "", people: [], late: null,
                asks: [{ id: 7, name: "Anna", game: "words", text: "Anna starts." }] }
            tryCompare(ic, "visible", true)
            typeUnder("a question from another tablet")
            fake.hall = root.quiet
            tryCompare(ic, "visible", false)
            typesAgain("the question")
        }
        function test_eWaitCard() {
            fake.hall = { name: "", state: "on", want: "", asks: [], late: null,
                asked: { game: "letterstwo", with: 2, text: "Ben starts." }, people: [{ id: 2, name: "Ben", state: "on" }] }
            tryCompare(wc, "visible", true)
            typeUnder("the waiting card")
            fake.hall = root.quiet
            tryCompare(wc, "visible", false)
            typesAgain("the waiting card")
        }
    }
}
