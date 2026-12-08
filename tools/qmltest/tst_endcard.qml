import QtQuick
import QtTest
import "../../shell"

// The end card with its slot (EndCard.extra) at its fullest: the rosette, "New best", the game's line, a slot of
// six rows and "Try level N?" all at once. No game fills the slot that much, so the emulator never shows this
// card; this test proves the fullest card still fits under the bar, upright and on its side.
// With GAMESPAPER_QMLTEST_SHOTS set (tools/qml-test.sh), the two cards are saved as pictures.
Item {
    id: root
    width: 1620; height: 2160

    QtObject {
        id: fake
        property real u: 1
        property string gameId: "words"
        property bool busy: false
        property string noticeText: ""
        property var hall: ({ name: "", asked: null, want: "" })
        property var records: ({ evenings: [], pair: ["", ""] })
        property var endInfo: null
        property int nextLevel: 0
        property var view: ({ counts: [1, 0, 2, 4, 3, 1, 0], won: true, rows: [0, 1, 2] })
        function ended(m) { }
        function lobby(m) { }
        function back() { }
        function tonight(m) { }
        function askPair() { }
    }

    EndCard {
        id: card
        app: fake
        winWord: "Found"
        text: "Found in three tries."
        extra: Component {
            Column { // six rows of 40, as tall as the fullest slot a game gave
                spacing: Math.round(10 * fake.u)
                Repeater { model: 6; Rectangle { width: Math.round(200 * fake.u); height: Math.round(40 * fake.u); border.width: Theme.line } }
            }
        }
    }
    EndCard { id: plain; app: fake; text: "Found in three tries." }

    TestCase {
        name: "EndCard"
        when: windowShown

        function find(item, pred) {
            if (pred(item)) return item
            for (let i = 0; i < item.children.length; i++) {
                const f = find(item.children[i], pred)
                if (f) return f
            }
            return null
        }
        // The card's box: its framed rectangle (not a child by number: the card holds a KeyHold and a MouseArea too).
        function box(c) {
            for (let i = 0; i < c.children.length; i++) if (c.children[i] instanceof Rectangle) return c.children[i]
            return null
        }

        function show(w, h) {
            root.width = w; root.height = h
            fake.endInfo = null
            card.result = ""; plain.result = ""
            card.result = "win"
            fake.endInfo = { game: "words", result: "win", vs: true, stars: 2, level: 2, next: 3, newBest: true,
                best: 3, unit: "guesses", shared: false, noted: "" }
            tryCompare(card, "visible", true)
            waitForRendering(root)
        }

        function checkFits(w, h, name) {
            show(w, h)
            const cb = box(card)
            const top = Math.round((Theme.touch + 40) * fake.u)
            const rosette = find(cb, k => k.stars !== undefined && k.ring !== undefined)
            verify(rosette && rosette.visible, "the rosette shows")
            const loader = find(cb, k => k instanceof Loader)
            verify(loader && loader.item, "the slot holds its rows")
            verify(loader.item.height >= 6 * 40, "all six rows: " + loader.item.height)
            compare(loader.item.width, loader.width)
            const tryBtn = find(cb, k => k.text !== undefined && String(k.text).indexOf("Try level 3") === 0)
            verify(tryBtn && tryBtn.visible, "Try level 3 shows")
            verify(find(cb, k => k.text !== undefined && String(k.text).indexOf("New best") === 0), "New best shows")
            const p = cb.mapToItem(root, 0, 0)
            verify(p.y >= top, name + ": the card starts below the bar (" + p.y + " >= " + top + ")")
            verify(p.y + cb.height <= h, name + ": the card ends on the page (" + (p.y + cb.height) + " <= " + h + ")")
            const tp = tryBtn.mapToItem(root, 0, 0)
            verify(tp.y + tryBtn.height <= p.y + cb.height, name + ": Try level is inside the card")
            const lp = loader.mapToItem(root, 0, 0)
            verify(lp.y > cb.mapToItem(root, 0, 0).y + rosette.height, name + ": the rows stand under the text")
            // A picture only where tools/qml-test.sh gives the folder /shots (GAMESPAPER_QMLTEST_SHOTS).
            wait(400) // the rosette is a Canvas: it paints after the frame
            try { grabImage(root).save("/shots/endcard-full-" + name + ".png") } catch (e) { }
        }

        function test_aUpright() { checkFits(1620, 2160, "upright") }
        function test_bSide() { checkFits(2160, 1620, "side") }

        // One of a unit is singular: "New best: 1 mistake", "New best: 1 miss".
        function test_bbSingular() {
            compare(card.amount(1, "mistakes"), "1 mistake")
            compare(card.amount(1, "misses"), "1 miss")
            compare(card.amount(0, "mistakes"), "0 mistakes")
            compare(card.amount(3, "guesses"), "3 guesses")
            compare(card.amount(1, "laps"), "1 laps") // a unit the card does not know stays as it is
            show(1620, 2160)
            fake.endInfo = { game: "words", result: "win", vs: false, stars: 0, level: 0, next: 0, newBest: true,
                best: 1, unit: "mistakes", shared: false, noted: "" }
            tryVerify(function () { return !!find(box(card), k => k.text !== undefined && String(k.text) === "New best: 1 mistake") })
            card.result = ""
        }

        // Without the slot the card has no Loader item and no bars: it looks as before.
        function test_cNoSlot() {
            show(1620, 2160)
            plain.result = "win"
            tryCompare(plain, "visible", true)
            const loader = find(box(plain), k => k instanceof Loader)
            verify(loader && !loader.visible && !loader.item, "no slot, nothing drawn")
            card.result = ""; plain.result = ""
        }
    }
}
