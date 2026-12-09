import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."

// Canasta fills the page and stays whole with a hand of 11, 25 and 45 cards, upright and on its side: each card
// lies on the page, every place of the hand is at least a finger wide and high (Theme.touch), and no band of plain
// paper is wider than 15 % of the page height; on two tablets (the seat band) the line under the hand lies below
// every place and stays whole. After a hand the count lies on the page clear of every meld, with no next first meld
// at the end of the game, and the score before the hand shows beside it (in the score box, or as a line of the count
// where the box gives way on its side) so that before + this hand = game score. Then the pick: taps on the places make the groups the page sends.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/canasta/testdata/tst_fill.qml
Item {
    id: root
    width: 1620; height: 2160

    // together: the link of a game on two tablets, as shell/main.qml gives it, so the bar shows the seat band.
    FakeApp {
        id: fake; gameId: "canasta"
        property var together: view && view.link && view.link.together ? view.link : null
    }
    Page { id: page; app: fake; anchors.fill: parent }

    // A hand of n cards, dealt round the kinds so that each place fills up in turn; heavy on a few ranks as hands are.
    function handOf(n) {
        const order = ["K", "7", "Q", "5", "A", "9", "J", "4", "8", "T", "6", "2", "3", "X"]
        const suits = "HSDC"
        const out = []
        for (let i = 0; out.length < n; i++) {
            const k = order[i % order.length], s = suits.charAt(Math.floor(i / order.length) % 4)
            if (k === "X") out.push("JK")
            else if (k === "3") out.push("3" + (i % 2 ? "S" : "C"))
            else out.push(k + s)
        }
        return out
    }
    function view(n, step) {
        return {
            phase: "play", mode: "tablet", level: 2, seat: 0, myTurn: true, status: "Draw a card or take the pile.", result: "",
            again: false, theyAgain: false, score: [0, 0], hand: handOf(n), theirCount: 13, stockCount: 61, step: step,
            melds: [[{ k: "K", face: "KH", nat: 5, wild: 2, kind: "mixed", points: 90 },
                     { k: "7", face: "7S", nat: 7, wild: 0, kind: "natural", points: 35 },
                     { k: "A", face: "AD", nat: 3, wild: 1, kind: "", points: 80 }],
                    [{ k: "Q", face: "QC", nat: 4, wild: 0, kind: "", points: 40 },
                     { k: "9", face: "9H", nat: 6, wild: 1, kind: "mixed", points: 80 }]],
            red: [1, 0], canastas: [2, 1], top: ["8D"], pileCount: 14, frozen: true,
            pileLine: "Frozen by a wild card: take it with two eights from your hand.", mustTake: false,
            need: [90, 90], down: [true, true], points: [1520, 1340], goal: 5000, got: "", took: [], mine: "", theirs: "drew and laid off a queen",
            hands: 3, ready: false, theyReady: false
        }
    }
    // Every rank melded by both sides: eleven melds a side, the most a hand can show before the count.
    function crowded(n) {
        const v = view(n, "draw"), ranks = "456789TJQKA"
        const meld = (k, i, side) => {
            const nat = 3 + (i + side) % 5, wild = (i + side) % 3 === 2 ? 0 : (i + side) % 3
            return { k: k, face: k + "HSDC".charAt((i + side) % 4), nat: nat, wild: wild,
                kind: nat + wild < 7 ? "" : wild ? "mixed" : "natural", points: 60 }
        }
        const ms = side => ranks.split("").map((k, i) => meld(k, i, side))
        v.melds = [ms(0), ms(1)]
        v.canastas = [0, 1].map(i => v.melds[i].filter(m => m.kind !== "").length)
        return v
    }
    // The start of a hand: no melds on either side, the rows keep their places.
    function bare(n) {
        const v = view(n, "draw")
        v.melds = [[], []]; v.canastas = [0, 0]; v.red = [0, 0]; v.down = [false, false]; v.need = [50, 50]; v.points = [0, 0]
        return v
    }
    // Two tablets, after the draw: the seat band with both names over the table.
    function linked(n) {
        const v = view(n, "meld")
        v.mode = "linked"
        v.link = { state: "play", text: "", note: "", pending: false, trying: false, together: true, over: false,
            with: "Ben", code: "", address: "", hint: "", seat: 0, names: ["Anna", "Ben"], signs: [0, 1], wins: [0, 0] }
        return v
    }
    // The count of a hand: kind "" alone, "linked" two tablets, "melds22" every rank melded, "over" the last hand.
    function counted(kind) {
        const v = kind === "linked" ? root.linked(0) : kind === "melds22" ? root.crowded(0) : root.view(0, "count")
        v.step = "count"; v.myTurn = true
        v.count = { t: [{ out: 100, natural: 1, mixed: 1, redPts: 100, melded: 290, left: 0, total: 1290 },
                        { out: 0, natural: 0, mixed: 1, redPts: 300, melded: 120, left: 395, total: 325 }],
                    end: "out", out: 0, after: [3500, 2305], need: [120, 90] }
        if (kind === "over") {
            v.phase = "over"; v.result = "You won 5310 to 2305."; v.status = "You won."
            v.count.after = [5310, 2305]
        }
        v.points = [v.count.after[0] - 1290, v.count.after[1] - 325] // the helper's score before this hand's count
        return v
    }
    // The meld boxes: the items with a meld `m` and a canasta flag `can`.
    function meldBoxes(item, out) {
        if (!item || !item.visible) return out
        if (item.m !== undefined && item.can !== undefined) out.push(item)
        for (let i = 0; i < item.children.length; i++) meldBoxes(item.children[i], out)
        return out
    }
    function cardsOnPage(item, out) {
        if (!item || !item.visible) return out
        if (item.face !== undefined && item.width > 0) {
            const p = item.mapToItem(root, 0, 0)
            out.push({ x: p.x, y: p.y, w: item.width, h: item.height, face: item.face })
        }
        for (let i = 0; i < item.children.length; i++) cardsOnPage(item.children[i], out)
        return out
    }
    // The places of the hand: the items with a kind `k`, a count `n` and a pick `p`.
    function places(item, out) {
        if (!item) return out
        if (item.k !== undefined && item.n !== undefined && item.p !== undefined && item.row !== undefined) out.push(item)
        for (let i = 0; i < item.children.length; i++) places(item.children[i], out)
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
        name: "CanastaFillsThePage"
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
        // kind: "" a mid-game table, "melds22" every rank melded on both sides, "bare" no melds yet, "linked" two
        // tablets after the draw (the seat band takes a row; the words under the hand show).
        function check(side, n, kind) {
            fake.view = kind === "melds22" ? root.crowded(n) : kind === "bare" ? root.bare(n)
                : kind === "linked" ? root.linked(n) : root.view(n, "draw")
            wait(100)
            // The words under the hand lie below every place of the hand, never over a count.
            const note = root.find(page, it => it.visible && it.text !== undefined && it.wrapMode === Text.Wrap
                && /^(Tap ranks|First meld: \d+ points\. Tap)/.test(it.text))
            if (kind === "linked") verify(note, side + " " + n + ": the words under the hand show")
            if (note) {
                verify(!note.truncated, side + " " + n + ": the words under the hand are whole: " + note.text)
                const top = note.mapToItem(root, 0, 0).y
                for (const p of root.places(page, []))
                    verify(p.mapToItem(root, 0, p.height).y <= top + 0.5, side + " " + n + (kind ? " " + kind : "")
                        + ": place " + p.k + " ends at " + p.mapToItem(root, 0, p.height).y + ", over the words at " + top)
            }
            for (const c of root.cardsOnPage(page, []))
                verify(c.x >= 0 && c.y >= 0 && c.x + c.w <= root.width + 0.5 && c.y + c.h <= root.height + 0.5,
                    side + " " + n + ": card " + c.face + " lies whole on the page: " + JSON.stringify(c))
            const ps = root.places(page, [])
            compare(ps.length, 14, side + " " + n + ": fourteen places")
            compare(ps.reduce((s, p) => s + p.n, 0), n, side + " " + n + ": the places hold the hand")
            for (const p of ps) {
                verify(p.width >= Theme.touch && p.height >= Theme.touch, side + " " + n + ": place " + p.k + " is "
                    + p.width + "x" + p.height + ", at least " + Theme.touch)
                const q = p.mapToItem(root, 0, 0)
                verify(q.x >= 0 && q.y >= 0 && q.x + p.width <= root.width + 0.5 && q.y + p.height <= root.height + 0.5,
                    side + " " + n + ": place " + p.k + " lies on the page")
            }
            shoot("canasta-" + side + "-hand" + n + (kind ? "-" + kind : ""))
            const band = widestBand()
            console.log(side + " hand of " + n + (kind ? ", " + kind : "") + ": place " + ps[0].width + "x" + ps[0].height + ", widest band "
                + (100 * band).toFixed(1) + " %")
            verify(band < 0.15, side + " " + n + ": the widest band of plain paper is " + (100 * band).toFixed(1) + " %")
        }
        // The count of a hand: below every meld box and its side's line, whole on the page, each row a little
        // higher than its text, the title whole; the next first meld only while the game goes on.
        function countClear(side, kind) {
            const name = side + (kind ? " " + kind : "") + " count"
            fake.view = root.counted(kind)
            wait(100)
            const tally = root.find(page, o => o.lines !== undefined && o.rowH !== undefined)
            verify(tally && tally.visible, name + ": the count shows")
            const top = tally.mapToItem(root, 0, 0).y
            verify(top + tally.height <= root.height + 0.5, name + ": the count lies on the page")
            const boxes = root.meldBoxes(page, [])
            compare(boxes.length, kind === "melds22" ? 22 : 5, name + ": every meld shows")
            for (const b of boxes) {
                const end = b.mapToItem(root, 0, b.height).y
                verify(end <= top + 0.5, name + ": the meld " + b.m.k + " ends at " + end + ", under the count at " + top)
                verify(b.height >= Theme.touch, name + ": the meld " + b.m.k + " is " + b.height + " high")
            }
            const sideLines = []
            root.find(page, o => { if (o.visible && o.text !== undefined && /melds(: | none)/.test(o.text)) sideLines.push(o); return false })
            compare(sideLines.length, 2, name + ": both sides' lines show")
            for (const l of sideLines) verify(l.mapToItem(root, 0, l.height).y <= top + 0.5, name + ": the line " + l.text + " lies above the count")
            const lab = root.find(tally, o => o.text === "Red threes: 100 each, 800 for four; minus with no meld")
            verify(tally.rowH >= lab.font.pixelSize * 1.3, name + ": a row is " + tally.rowH + " high for text of " + lab.font.pixelSize)
            const title = root.find(tally, o => o.visible && o.text !== undefined && /^You went out\./.test(o.text))
            verify(title && !title.truncated, name + ": the title is whole")
            const next = root.find(tally, o => o.visible && o.text === "Next first meld")
            if (kind === "over") {
                verify(!next, name + ": no next first meld at the end of the game")
                verify(!tally.lines.some(r => r[0] === "Next first meld"), name + ": no next first meld among the lines")
            } else verify(next, name + ": the next first meld shows")
            // The score before this hand: game score minus this hand, for both sides; on its side the score box gives
            // way, and a line of the count shows it.
            const c = fake.view.count, before = [c.after[0] - c.t[0].total, c.after[1] - c.t[1].total]
            const table = root.find(page, o => o.countLow !== undefined && o.countRows !== undefined)
            if (side === "side") verify(table.countLow, name + ": the count lies under the melds")
            if (table.countLow) {
                const row = root.find(tally, o => o.r !== undefined && o.r[0] === "Before this hand")
                verify(row && row.visible && row.y + row.height <= tally.height + 0.5, name + ": the line Before this hand shows")
                const texts = []
                for (let i = 0; i < row.children.length; i++) if (row.children[i].visible && row.children[i].text !== undefined) texts.push(row.children[i].text)
                compare(texts.join(" | "), "Before this hand | " + before[0] + " | " + before[1], name + ": the scores before this hand")
                const sum = root.find(tally, o => o.r !== undefined && o.r[0] === "This hand")
                verify(sum && sum.y > row.y, name + ": the line Before this hand comes above This hand")
            } else {
                const box = root.find(page, o => o.visible && o.text !== undefined && /^Before this hand: /.test(o.text))
                verify(box && box.text.indexOf("you " + before[0] + ", ") >= 0 && box.text.indexOf(" " + before[1] + ". Goal") >= 0,
                       name + ": the score box shows " + before + ": " + (box ? box.text : "none"))
            }
            shoot("canasta-" + side + "-count" + (kind ? "-" + kind : ""))
        }
        function test_aUpright() {
            fake.landscape = false; root.width = 1620; root.height = 2160
            for (const k of ["", "linked", "melds22", "over"]) countClear("upright", k)
            for (const n of [11, 25, 45]) check("upright", n)
            check("upright", 45, "melds22")
            check("upright", 15, "bare")
            for (const n of [11, 17, 25, 45]) check("upright", n, "linked")
        }
        function test_bSide() {
            fake.landscape = true; root.width = 2160; root.height = 1620
            for (const k of ["", "linked", "melds22", "over"]) countClear("side", k)
            for (const n of [11, 25, 45]) check("side", n)
            check("side", 45, "melds22")
            check("side", 15, "bare")
            for (const n of [11, 17, 25, 45]) check("side", n, "linked")
            fake.landscape = false; root.width = 1620; root.height = 2160
        }
        // Taps on the places: two kings and a two make one group; a second rank makes a second group; a tap past
        // the count wraps to none. Meld sends the groups; Discard sends one card.
        function test_cPick() {
            fake.acts = []
            fake.view = root.view(25, "meld")
            wait(50)
            const ps = root.places(page, [])
            const at = k => ps.filter(p => p.k === k)[0]
            mouseClick(at("K")); mouseClick(at("K")); mouseClick(at("2"))
            compare(JSON.stringify(page.groups()), JSON.stringify([{ k: "K", n: 2, two: 1 }]), "kings and a two")
            compare(at("K").p, 2); compare(at("2").p, 1)
            verify(page.meldLooks, "two kings and a two join my kings")
            compare(at("5").n, 2, "two fives held")
            mouseClick(at("5")); mouseClick(at("5")); mouseClick(at("5"))
            compare(at("5").p, 0, "a third tap on two fives wraps to none")
            mouseClick(at("5")); mouseClick(at("5"))
            compare(JSON.stringify(page.groups()), JSON.stringify([{ k: "5", n: 2 }, { k: "K", n: 2, two: 1 }]), "fives and kings, in the order of the hand")
            compare(page.pickCards, 5)
            verify(!page.meldLooks, "two fives alone are no meld")
            compare(page.pickPoints, 2 * 10 + 20 + 2 * 5)
            const meld = root.find(page, o => o.text === "Meld" && o.strong !== undefined)
            verify(meld && meld.visible, "Meld shows")
            wait(100) // the row of buttons lays out after a change
            mouseClick(meld)
            compare(fake.acts[fake.acts.length - 1], JSON.stringify({ meld: [{ k: "5", n: 2 }, { k: "K", n: 2, two: 1 }] }))
            page.clear()
            mouseClick(at("Q"))
            const dis = root.find(page, o => o.text === "Discard" && o.strong !== undefined)
            verify(dis && dis.visible, "Discard shows for one card")
            verify(dis.strong, "one queen without a meld: Discard is the strong button")
            verify(!root.find(page, o => o.text === "Meld" && o.strong !== undefined).strong, "Meld is not")
            wait(100)
            mouseClick(dis)
            compare(fake.acts[fake.acts.length - 1], JSON.stringify({ discard: "Q" }))
            page.clear()
        }
        // The longest line under the hand (a big pick before the first meld, the top card counted, the wild cards'
        // rank) stays whole and under the hand on two tablets: two lines upright, one on its side.
        function test_fLongLine() {
            for (const land of [false, true]) {
                fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
                page.clear()
                const v = root.linked(45)
                v.step = "draw"; v.melds = [[], []]; v.down = [false, false]; v.need = [120, 120]; v.canastas = [0, 0]
                fake.view = v
                wait(100)
                const ps = root.places(page, [])
                for (const k of ["4", "5", "6", "7"]) for (let i = 0; i < 3; i++) mouseClick(ps.filter(p => p.k === k)[0])
                wait(100)
                const want = "Picked 12 cards, 60 points (70 with the top card): the first meld needs 120. Wild cards go to the sevens."
                const note = root.find(page, it => it.visible && it.text === want && it.wrapMode === Text.Wrap)
                verify(note, (land ? "side" : "upright") + ": the long line shows: " + page.pickLine)
                verify(!note.truncated, (land ? "side" : "upright") + ": the long line is whole")
                const top = note.mapToItem(root, 0, 0).y
                for (const p of ps) verify(p.mapToItem(root, 0, p.height).y <= top + 0.5, "the long line lies under place " + p.k)
                page.clear()
            }
            fake.landscape = false; root.width = 1620; root.height = 2160
        }
        // Take pile with nothing picked: the two naturals of the top's rank go with it.
        function test_dTake() {
            fake.acts = []
            page.clear()
            fake.view = root.view(25, "draw")
            wait(50)
            const take = root.find(page, o => o.text === "Take pile" && o.strong !== undefined)
            verify(take && take.visible, "Take pile shows")
            mouseClick(take)
            compare(fake.acts[fake.acts.length - 1], JSON.stringify({ take: [{ k: "8", n: 2 }] }))
        }
        // The count of a hand, upright and on its side: eleven rows, each at least the height of its text and a
        // little more, so no row runs into the next.
        function test_eCount() {
            for (const land of [false, true]) {
                fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
                const v = root.view(0, "count")
                v.myTurn = true
                v.count = { t: [{ out: 100, natural: 1, mixed: 1, redPts: 100, melded: 290, left: 0, total: 1290 },
                                { out: 0, natural: 0, mixed: 1, redPts: 300, melded: 120, left: 395, total: 325 }],
                            end: "out", out: 0, after: [3500, 2305], need: [120, 90] }
                fake.view = v
                wait(100)
                const tally = root.find(page, o => o.lines !== undefined && o.rowH !== undefined)
                verify(tally && tally.visible, "the count shows")
                const lab = root.find(tally, o => o.text === "Red threes: 100 each, 800 for four; minus with no meld")
                verify(lab, "the red threes row")
                verify(tally.rowH >= lab.font.pixelSize * 1.3, (land ? "side" : "upright") + ": a count row is " + tally.rowH
                    + " high for text of " + lab.font.pixelSize)
                const p = tally.mapToItem(root, 0, 0)
                verify(p.y + tally.height <= root.height + 0.5, "the count lies on the page")
                shoot("canasta-" + (land ? "side" : "upright") + "-count")
            }
            fake.landscape = false; root.width = 1620; root.height = 2160
        }
    }
}
