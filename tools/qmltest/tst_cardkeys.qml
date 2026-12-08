import QtQuick
import QtTest
import "../../shell"

// A card over the page holds the keys of a keyboard cover as a sheet does (shell/KeyHold.qml): the end card, the
// link card, the asker's waiting card and a question from another tablet. Here the page behind has the keys of
// Draw and guess (a KeyRow with `cover`: a letter, Backspace deletes) and of Sudoku (a digit button). Under a card
// no key reaches them; Redraw (Ctrl+L) still works; when the card goes, the keys answer again, also when a sheet
// opened from the card is still open as the card goes.
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "drawguess" }

    // The page behind: the keys of Draw and guess and of Sudoku.
    property string typed: ""
    KeyRow {
        id: row; y: 200; width: parent.width; u: 1; keyWidth: 110
        keys: "ABCDEFGHIJKLMNOPQRSTUVWXYZ"; cover: true
        onKey: (k) => { if (k === "del") root.typed = root.typed.slice(0, -1); else root.typed += k.toLowerCase() }
    }
    Btn { id: digit; y: 600; text: "1"; keys: "1"; property int n: 0; onClicked: n++ }
    Item { id: board; focus: true }

    EndCard { id: end; app: fake; result: "" }
    LinkCard { id: link; app: fake; game: "Draw and guess" }
    WaitCard { id: wc; app: fake; z: 45 }
    InviteCard { id: ic; app: fake }
    Sheet { id: sheet; app: fake; title: "New game" }

    readonly property var quiet: ({ name: "", state: "on", asked: null, want: "", asks: [], people: [], late: null })

    TestCase {
        name: "CardKeys"
        when: windowShown

        function init() {
            end.result = ""; fake.view = null; fake.hall = root.quiet; sheet.visible = false
            tryCompare(Keyboard, "holder", null)
            root.typed = ""; digit.n = 0
            board.forceActiveFocus()
            keyClick(Qt.Key_A); keyClick(Qt.Key_B)
            compare(root.typed, "ab", "the cover types on the page")
        }
        function typeUnder(what) {
            keyClick(Qt.Key_C); keyClick(Qt.Key_Backspace); keyClick(Qt.Key_Backspace); keyClick(Qt.Key_1)
            compare(root.typed, "ab", what + ": a key changed the typed word behind the card")
            compare(digit.n, 0, what + ": a digit key answered behind the card")
        }
        function answersAgain(what) {
            keyClick(Qt.Key_C); keyClick(Qt.Key_1)
            compare(root.typed, "abc", "after " + what + " the cover types again")
            compare(digit.n, 1, "after " + what + " the digit key answers again")
        }

        function test_aEndCard() {
            end.result = "loss"
            tryCompare(end, "visible", true)
            compare(Keyboard.holder, end)
            typeUnder("the end card")
            end.result = ""
            tryCompare(Keyboard, "holder", null)
            answersAgain("the end card")
        }
        function test_bLinkCard() {
            fake.view = { link: { state: "offline", text: "The room does not answer.", note: "", pending: false,
                trying: false, together: false, code: "", address: "", hint: "" } }
            tryVerify(() => Keyboard.holder !== null, 3000, "the link card holds the keys")
            typeUnder("the link card")
            fake.view = null
            tryCompare(Keyboard, "holder", null)
            answersAgain("the link card")
        }
        function test_cWaitCard() {
            fake.hall = { name: "", state: "on", want: "", asks: [], late: null,
                asked: { game: "drawguess", with: 2, text: "Ben starts." }, people: [{ id: 2, name: "Ben", state: "on" }] }
            tryCompare(wc, "visible", true)
            typeUnder("the waiting card")
            fake.hall = root.quiet
            tryCompare(wc, "visible", false)
            answersAgain("the waiting card")
        }
        function test_dInviteCard() {
            fake.hall = { name: "", state: "on", asked: null, want: "", people: [], late: null,
                asks: [{ id: 7, name: "Anna", game: "words", text: "Anna starts." }] }
            tryCompare(ic, "visible", true)
            typeUnder("a question from another tablet")
            fake.hall = root.quiet
            tryCompare(ic, "visible", false)
            answersAgain("the question")
        }
        function test_eSheetFromTheCard() {
            // New on the bar while the end card shows; the card goes while the sheet is open (a new game came).
            end.result = "loss"
            tryCompare(end, "visible", true)
            sheet.open()
            end.result = ""
            tryCompare(end, "visible", false)
            typeUnder("the sheet")
            sheet.visible = false
            tryCompare(Keyboard, "holder", null)
            answersAgain("the sheet and the card")
        }
        function test_fRedrawOverACard() {
            end.result = "win"
            tryCompare(end, "visible", true)
            keyClick(Qt.Key_L, Qt.ControlModifier)
            // Redraw is the Bar's button with `everywhere` (shell/Bar.qml); here no Bar: the key must not reach the page.
            compare(root.typed, "ab", "Ctrl+L typed a letter behind the card")
        }
    }
}
