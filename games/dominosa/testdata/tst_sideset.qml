import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."

// Dominosa's list of the set, upright and on its side, for double three, four and six: every entry lies whole on
// the page, apart from the others, the board, the buttons and the line under them, and is as high as the page
// allows: on its side double six too has entries of at least 80 px (they were 50 px in one narrow triangle), and
// the list reads 0-0 first, down the columns.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/dominosa/testdata/tst_sideset.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "dominosa" }
    Page { id: page; app: fake; anchors.fill: parent }

    readonly property var shapes: ({ 3: [4, 5], 4: [5, 6], 6: [7, 8] })

    // A board in play: numbers, no domino laid; the list shows some found, one twice.
    function view(k) {
        const rows = shapes[k][0], cols = shapes[k][1], kinds = []
        let i = 0
        for (let a = 0; a <= k; a++) for (let b = a; b <= k; b++) kinds.push({ a: a, b: b, count: i++ % 3 === 0 ? 1 : i === 5 ? 2 : 0 })
        const places = rows * (cols - 1) + (rows - 1) * cols, nums = []
        for (let c = 0; c < rows * cols; c++) nums.push((c * 5 + Math.floor(c / cols)) % (k + 1))
        return { set: k, level: "easy", day: "", rows: rows, cols: cols, nums: nums, marks: Array(places).fill(0),
            twice: Array(places).fill(false), kinds: kinds, found: 9, solved: false, canUndo: true, mistakes: 1, hints: 0,
            hint: -1, why: "", status: "Lay every domino of the set once." }
    }
    function all(item, pred, out) {
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function box(item) {
        const p = item.mapToItem(root, 0, 0)
        return { x: p.x, y: p.y, r: p.x + item.width, b: p.y + item.height }
    }
    function apart(a, b) { return a.r <= b.x || b.r <= a.x || a.b <= b.y || b.b <= a.y }

    TestCase {
        name: "DominosaSideSet"
        when: windowShown

        function check(side, k, least) {
            fake.view = root.view(k)
            wait(100)
            const name = side + " double " + k
            const entries = root.all(page, o => o.kd !== undefined && o.visible, []).map(o => root.box(o))
            compare(entries.length, (k + 1) * (k + 2) / 2, name + ": the list shows the whole set")
            const board = root.box(root.all(page, o => o.radius !== undefined && o.border !== undefined && o.width > 600, [])[0])
            const btns = root.all(page, o => (o.text === "Undo" || o.text === "Hint") && o.strong !== undefined && o.visible, []).map(o => root.box(o))
            compare(btns.length, 2, name + ": Undo and Hint show")
            const say = root.all(page, o => o.text === page.say && o.lineCount !== undefined && o.visible, [])[0]
            const sayBox = root.box(say), sayEnd = sayBox.y + say.contentHeight
            verify(sayEnd <= root.height, name + ": the line under the buttons ends at " + sayEnd + ", below the page")
            let h = 1e9
            for (let i = 0; i < entries.length; i++) {
                const e = entries[i]
                h = Math.min(h, e.b - e.y)
                verify(e.x >= 0 && e.y >= 0 && e.r <= root.width && e.b <= root.height, name + ": entry " + i + " lies whole on the page")
                verify(root.apart(e, board), name + ": entry " + i + " lies apart from the board")
                for (const b of btns) verify(root.apart(e, b), name + ": entry " + i + " lies apart from the buttons")
                verify(root.apart(e, { x: sayBox.x, y: sayBox.y, r: sayBox.x + say.width, b: sayEnd }), name + ": entry " + i + " lies apart from the line")
                for (let j = 0; j < i; j++) verify(root.apart(e, entries[j]), name + ": entries " + j + " and " + i + " lie apart")
            }
            if (side === "side") for (let i = 1; i < entries.length; i++) {
                const p = entries[i - 1], e = entries[i]
                verify(e.x === p.x && e.y > p.y || e.x > p.x && e.y < p.y, name + ": entry " + i + " follows entry " + (i - 1) + " down the columns")
            }
            console.log(name + ": entries " + h + " px high, " + (entries[0].r - entries[0].x) + " px wide")
            wait(600) // a changed place is black for 300 ms first (shell/Clean.qml)
            try { grabImage(root).save("/shots/dominosa-" + side + "-" + k + ".png") } catch (e) { }
            verify(h >= least, name + ": the entries are " + h + " px high, under " + least)
        }
        function test_upright() {
            fake.landscape = false; root.width = 1620; root.height = 2160
            check("upright", 3, 80)
            check("upright", 4, 80)
            check("upright", 6, 80)
        }
        function test_side() {
            fake.landscape = true; root.width = 2160; root.height = 1620
            check("side", 3, 80)
            check("side", 4, 80)
            check("side", 6, 80)
            fake.landscape = false; root.width = 1620; root.height = 2160
        }
    }
}
