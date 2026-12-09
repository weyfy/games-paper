import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."

// Night raid fits the page upright and on its side, in the set-up, in play (the longest lines), at the end and on
// two tablets: every cell of the board lies on the page and is at least a finger wide and high (Theme.touch), the
// panel ends on the page, no text is cut, and no band of plain paper is wider than 15 % of the page height. Then the
// taps: two own boats swap in the set-up; in play a boat, then a marked cell, sends the move, and a boat that can
// not move sends nothing.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/raid/testdata/tst_fill.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp {
        id: fake; gameId: "raid"
        property var together: view && view.link && view.link.together ? view.link : null
    }
    Page { id: page; app: fake; anchors.fill: parent }

    readonly property var plan: [5, 3, 0, 4, 3, 6, 1, 4, 2, 7, 4, 3, 1, 5, 6, 2]
    readonly property var fogCells: [17, 22, 26, 27, 36, 37, 41, 46]

    function empty(x) { const a = []; for (let i = 0; i < 64; i++) a.push(x); return a }
    function setup() {
        const mine = empty(-1)
        for (let i = 0; i < 16; i++) mine[48 + i] = plan[i]
        const theirs = empty(-1)
        for (let i = 0; i < 16; i++) theirs[i] = 8
        return { mine: mine, theirs: theirs }
    }
    function base(phase) {
        const s = setup()
        return {
            phase: phase, mode: "tablet", level: 2, seat: 0, myTurn: phase === "play", mine: s.mine, known: empty(false),
            theirs: s.theirs, fog: fogCells, targets: [], last: [], lastMine: false, lines: [], lost: [], theirLost: [],
            left: 16, theirLeft: 16, moves: 0, cap: 400, ready: phase === "wait", theyReady: true, result: "", end: [],
            start: [], again: false, theyAgain: false, score: [1, 2],
            status: phase === "play" ? "Your turn." : "Set up your boats: tap two to swap them, then Ready."
        }
    }
    // In play after 37 moves: boats on both sides moved up, ranks shown, a fog meeting, the longest lines.
    function play() {
        const v = base("play")
        const m = v.mine, t = v.theirs
        m[48] = -1; m[40] = 5         // my sloop went up one
        m[52] = -1; m[36] = 3         // my skiff stands in the fog
        m[55] = -1; m[31] = 4         // my cutter went far up
        m[57] = -1                    // my galleon sank
        m[61] = -1; m[25] = 7         // ... it is here now
        m[59] = -1                    // a skiff sank
        v.known[40] = true; v.known[25] = true
        t[1] = -1; t[9] = 6           // their schooner showed
        t[3] = -1; t[19] = 8
        t[12] = -1; t[33] = 8         // a back next to my galleon
        t[14] = -1                    // one sank in the fog
        t[6] = -1; t[30] = 1          // their fireship showed, next to my cutter
        v.targets = [{ f: 40, t: 32, k: 0 }, { f: 40, t: 41, k: 0 }, { f: 25, t: 24, k: 0 }, { f: 25, t: 17, k: 0 },
                     { f: 25, t: 33, k: 1 }, { f: 25, t: 26, k: 0 }, { f: 36, t: 28, k: 0 }, { f: 36, t: 35, k: 0 },
                     { f: 36, t: 37, k: 0 }, { f: 31, t: 23, k: 0 }, { f: 31, t: 30, k: 1 }, { f: 31, t: 39, k: 0 }]
        v.last = [38, 30]; v.lastMine = false
        v.lines = ["A boat of the other player met your schooner (6) in the fog. The other player's boat sank. In the fog no rank shows.",
                   "The other player's fireship (1) met your galleon (7). Both sank. A fireship sinks with the boat it meets."]
        v.lost = [3, 7]; v.theirLost = [1, 8]
        v.left = 14; v.theirLeft = 14; v.moves = 37
        v.status = "Your turn."
        return v
    }
    // The first move of the game: no line yet, nothing lost.
    function start() {
        const v = base("play")
        v.targets = [{ f: 48, t: 40, k: 0 }, { f: 49, t: 41, k: 0 }, { f: 51, t: 43, k: 0 }, { f: 52, t: 44, k: 0 },
                     { f: 53, t: 45, k: 0 }, { f: 54, t: 46, k: 0 }, { f: 55, t: 47, k: 0 }, { f: 49, t: 41, k: 0 }]
        return v
    }
    function over() {
        const v = play()
        v.phase = "over"; v.myTurn = false; v.result = "win"; v.targets = []
        v.end = ["Your cutter (4) reached the lighthouse on move 141.", "Boats lost: you 9 (1 2 3 3 4 5 5 6 7), the tablet 11 (1 1 2 2 3 3 4 4 5 6 7)."]
        v.status = "You win."
        const st = empty(-1)
        for (let i = 0; i < 16; i++) { st[48 + i] = plan[i]; st[i] = 10 + plan[15 - i] }
        v.start = st
        return v
    }
    function linked(phase) {
        const v = phase === "over" ? over() : phase === "play" ? play() : phase === "start" ? start() : base(phase)
        v.mode = "linked"
        v.link = { state: "play", text: "", note: "", pending: false, trying: false, together: true, over: false,
            with: "Ben", code: "", address: "", hint: "", seat: 0, names: ["Anna", "Ben"], signs: [0, 1], wins: [0, 0] }
        return v
    }
    function cells(item, out) {
        if (!item) return out
        if (item.me !== undefined && item.th !== undefined && item.lastFrom !== undefined) out.push(item)
        for (let i = 0; i < item.children.length; i++) cells(item.children[i], out)
        return out
    }
    function texts(item, out) {
        if (!item || !item.visible) return out
        if (item.truncated !== undefined && item.text !== undefined && item.text !== "") out.push(item)
        for (let i = 0; i < item.children.length; i++) texts(item.children[i], out)
        return out
    }
    function find(item, pred) {
        if (!item) return null
        if (pred(item)) return item
        for (let i = 0; i < item.children.length; i++) {
            const f = find(item.children[i], pred)
            if (f) return f
        }
        return null
    }

    TestCase {
        name: "RaidFillsThePage"
        when: windowShown

        function widestBand() {
            const im = grabImage(root), w = root.width, h = root.height
            const white = (x, y) => { const c = im.pixel(x, y); return c.r >= 250 / 255 && c.g >= 250 / 255 && c.b >= 250 / 255 }
            let top = 0
            for (let y = 0; y < Math.min(400, h); y++) {
                let dark = 0
                for (let x = 0; x < w; x += 4) { const c = im.pixel(x, y); if ((c.r + c.g + c.b) / 3 < 80 / 255) dark++ }
                if (dark > 0.9 * (w / 4)) { top = y + 1; break }
            }
            let best = 0, run = 0
            for (let y = top; y < h; y++) {
                let all = true
                for (let x = 0; x < w && all; x += 2) all = white(x, y)
                run = all ? run + 1 : 0
                best = Math.max(best, run)
            }
            return best / h
        }
        function shoot(name) {
            wait(600)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function check(side, kind) {
            fake.view = kind === "place" ? root.base("place") : kind === "play" ? root.play() : kind === "over" ? root.over()
                : kind === "start" ? root.start()
                : root.linked(kind.slice(7))
            wait(100)
            const cs = root.cells(page, [])
            compare(cs.length, 64, side + " " + kind + ": 64 cells")
            for (const c of cs) {
                verify(c.width >= Theme.touch && c.height >= Theme.touch, side + " " + kind + ": a cell is " + c.width + "x"
                    + c.height + ", at least " + Theme.touch)
                const q = c.mapToItem(root, 0, 0)
                verify(q.x >= 0 && q.y >= 0 && q.x + c.width <= root.width + 0.5 && q.y + c.height <= root.height + 0.5,
                    side + " " + kind + ": a cell lies on the page")
            }
            const panel = root.find(page, o => o.objectName === "panel")
            verify(panel, "the panel")
            const p = panel.mapToItem(root, 0, 0)
            verify(p.y + panel.height <= root.height + 0.5, side + " " + kind + ": the panel ends at " + (p.y + panel.height)
                + ", on the page of " + root.height)
            verify(p.x + panel.width <= root.width + 0.5, side + " " + kind + ": the panel lies on the page")
            for (const t of root.texts(page, [])) verify(!t.truncated, side + " " + kind + ": the text is whole: " + t.text)
            console.log(side + " " + kind + ": cell " + cs[0].width + "x" + cs[0].height + " (touch " + Theme.touch + "), panel ends at "
                + Math.round(p.y + panel.height) + " of " + root.height)
            shoot("raid-" + side + "-" + kind)
            const b = widestBand()
            console.log(side + " " + kind + ": widest band of plain paper " + (100 * b).toFixed(1) + " %")
            verify(b < 0.15, side + " " + kind + ": the widest band of plain paper is " + (100 * b).toFixed(1) + " %")
        }
        function test_aUpright() {
            fake.landscape = false; root.width = 1620; root.height = 2160
            for (const k of ["place", "start", "play", "over", "linked-place", "linked-start", "linked-play", "linked-over"]) check("upright", k)
        }
        function test_bSide() {
            fake.landscape = true; root.width = 2160; root.height = 1620
            for (const k of ["place", "start", "play", "over", "linked-place", "linked-start", "linked-play", "linked-over"]) check("side", k)
            fake.landscape = false; root.width = 1620; root.height = 2160
        }
        function cellItem(n) { return root.cells(page, [])[n] }
        function test_cSwap() {
            fake.acts = []
            fake.view = root.base("place")
            wait(100)
            mouseClick(cellItem(50)); mouseClick(cellItem(60))
            compare(fake.acts[fake.acts.length - 1], JSON.stringify({ swap: [50, 60] }), "two own boats swap")
        }
        function test_dMove() {
            fake.acts = []
            fake.view = root.play()
            wait(100)
            mouseClick(cellItem(50))
            compare(fake.acts.length, 0, "the lighthouse sends nothing")
            compare(fake.noticeText, "The lighthouse never moves.")
            mouseClick(cellItem(31))
            compare(page.sel, 31, "the cutter is chosen")
            shoot("raid-upright-chosen")
            mouseClick(cellItem(30))
            compare(fake.acts[fake.acts.length - 1], JSON.stringify({ move: { f: 31, t: 30 } }), "the cutter meets the fireship")
            mouseClick(cellItem(25)); mouseClick(cellItem(9))
            compare(fake.acts.length, 1, "a cell that is no target sends nothing")
        }
        // The set-up tip keeps the rules: a lantern that reaches the lighthouse only lights it (review M-9).
        function test_fSetupTip() {
            fake.view = root.base("place")
            wait(100)
            const tip = root.find(page, o => o.visible && o.text !== undefined && String(o.text).startsWith("Your lighthouse (0)"))
            verify(tip, "the set-up tip")
            verify(String(tip.text).indexOf("any boat but a lantern reaches it") >= 0, "the tip names the lantern: " + tip.text)
        }
        // After the end the line under the count says what the board shows, and follows the button.
        function test_eEndBoard() {
            fake.view = root.over()
            wait(100)
            const panel = root.find(page, o => o.objectName === "panel")
            const line = () => root.find(panel, o => o.visible && o.text !== undefined && String(o.text).startsWith("The board shows"))
            compare(line().text, "The board shows both set-ups as they began.")
            verify(page.atStart, "the board shows the set-ups")
            const btn = root.find(panel, o => o.visible && o.text === "Last position" && o.clicked !== undefined)
            verify(btn, "the Last position button")
            btn.clicked()
            wait(50)
            compare(line().text, "The board shows the last position.")
            verify(!page.atStart, "the board shows the last position")
            const back = root.find(panel, o => o.visible && o.text === "Both set-ups" && o.clicked !== undefined)
            verify(back, "the Both set-ups button")
            back.clicked()
            wait(50)
            compare(line().text, "The board shows both set-ups as they began.")
        }
    }
}
