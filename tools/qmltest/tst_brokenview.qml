import QtQuick
import QtTest
import "../../shell"

// The link card after the room sent a view this tablet can not draw (link/remote.go, brokenView): the whole
// sentence shows, on the card and on the page, upright and on its side. The text here is the constant's; when the
// constant changes, change it here too: link/brokentext_test.go fails until this copy matches it.
// With GAMESPAPER_QMLTEST_SHOTS set (tools/qml-test.sh), each card is saved as a picture.
Item {
    id: root
    width: 1620; height: 2160

    readonly property string broken: "This tablet can not show what the game room sent. The game ended: update Games on both tablets and the game room."

    FakeApp { id: fake; gameId: "fourrow" }
    Rectangle { anchors.fill: parent; color: Theme.paper }
    LinkCard { id: link; app: fake; game: "Four in a row" }

    TestCase {
        name: "LinkCardBrokenView"
        when: windowShown

        function find(item, pred) {
            if (pred(item)) return item
            for (let i = 0; i < item.children.length; i++) {
                const r = find(item.children[i], pred)
                if (r) return r
            }
            return null
        }
        function shown(item) {
            for (let k = item; k; k = k.parent) if (!k.visible) return false
            return true
        }

        function check(w, h, name) {
            root.width = w; root.height = h
            fake.view = { link: { state: "ended", text: root.broken, note: "", pending: false, trying: false,
                together: false, code: "", address: "", hint: "" } }
            const line = find(link, k => k.text !== undefined && String(k.text) === root.broken)
            verify(line, name + ": the sentence is on the card")
            tryVerify(() => shown(line), 3000, name + ": the sentence shows")
            waitForRendering(root) // the card's column lays out on the next frame
            verify(!line.truncated, name + ": the sentence is whole")
            verify(line.contentHeight <= line.height + 1, name + ": every line of it shows (" + line.contentHeight + " <= " + line.height + ")")
            verify(line.lineCount <= 4, name + ": at most four lines (" + line.lineCount + ")")
            const title = find(link, k => k.text !== undefined && String(k.text) === "The game ended")
            verify(title && shown(title), name + ": the title shows")
            const p = line.mapToItem(root, 0, 0), q = title.mapToItem(root, 0, 0)
            verify(p.y >= q.y + title.height, name + ": the sentence stands under the title (" + p.y + " >= " + (q.y + title.height) + ")")
            verify(p.x >= 0 && p.x + line.width <= w && p.y + line.height <= h, name + ": the sentence lies on the page")
            const btn = find(link, k => k.text !== undefined && String(k.text) === "New game")
            verify(btn && shown(btn), name + ": New game shows")
            const b = btn.mapToItem(root, 0, 0)
            verify(b.y >= p.y + line.height, name + ": New game stands under the sentence")
            verify(b.y + btn.height <= h, name + ": New game lies on the page")
            try { grabImage(root).save("/shots/linkcard-broken-" + name + ".png") } catch (e) { }
            fake.view = null
        }

        function test_aUpright() { check(1620, 2160, "upright") }
        function test_bSide() { check(2160, 1620, "side") }
    }
}
