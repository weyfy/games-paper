import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."

// Mystery cards fills the page with three and four seats, upright and on its side: every sheet cell, every card
// name and every card of the hand lies whole on the page and is at least a finger wide, each hand card's name
// whole under its picture (Theme.touch at the
// tablet's size, 80 px at the least); the sheet holds a row per card and a column per seat. Then the taps: two
// cards, a seat and Ask send the question; Lantern adds the lantern, stands for one of each kind as well, and
// Ask sends what it shows; the buttons of the row lie apart and on the page; one card of each kind, Answer and Yes send
// the final answer, Not yet sends nothing; a tap on a cell sends the next mark; a filled cell and an open card
// send nothing and say why; in the show step a named card I hold is sent; Got it and Fill send their switch.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/mystery/testdata/tst_page.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "mystery" }
    Page { id: page; app: fake; anchors.fill: parent }

    readonly property var names: ["Cook", "Mate", "Stoker", "Deckhand", "Radio operator",
        "Bridge", "Galley", "Engine room", "Cargo hold", "Cabin", "Lifeboat",
        "Kettle", "Bucket", "Boot", "Barrel", "Life ring", "Toolbox", "Net", "Sack"]

    // A game in its fourth round: places seats, my hand, a sheet with every kind of mark.
    function view(places, step) {
        const four = places === 4
        const mine = four ? [1, 7, 12, 16] : [1, 7, 12, 16, 18]
        const sheet = []
        for (let c = 0; c < 19; c++) {
            const row = []
            for (let p = 0; p < places; p++) row.push(p === 0 ? (mine.indexOf(c) >= 0 ? 4 : 5) : (c + p) % 6)
            sheet.push(row)
        }
        const players = []
        for (let p = 0; p < places; p++)
            players.push({ name: p === 0 ? "You" : "Tablet " + (p + 1), short: p === 0 ? "You" : "T" + (p + 1), tablet: p > 0,
                lanterns: 2, brig: p === 2 ? 1 : 0, out: false, wrong: p === 2 ? 1 : 0, turn: p === 0, won: false })
        return {
            phase: "play", mode: "tablet", level: 2, seat: 0, myTurn: true, hand: [], status: "Your turn: ask or name the answer.",
            result: "", again: false, theyAgain: false, score: [0, 0], places: places, step: step || "ask", turn: 0, round: 4, tide: 10,
            players: players, names: root.names, mine: mine, open: four ? [] : [9],
            lines: root.lines,
            last: { by: 3, to: 0, ask: [1, 12], count: 2, lantern: true, shown: 1 },
            canShow: step === "show" ? [7, 16] : [], sheet: sheet, fill: true, teach: false, key: [], ends: [], end: ""
        }
    }
    // the round so far, the longest line the game can say last: a question of the three longest names, a card seen
    readonly property var lines: ["Tablet 3 asked tablet 4 about Cook, Galley, Net: holds 1.",
        "Tablet 4 asked you about Mate, Bucket: you hold 2. You showed the mate.",
        "You asked tablet 2 about Stoker, Cargo hold: holds 0.",
        "Tablet 2 named Radio operator · Engine room · Life ring: wrong.",
        "Tablet 3 asked you about Radio operator, Engine room, Life ring: you hold 2. You showed the radio operator.",
        "You asked tablet 3 about Radio operator, Engine room, Life ring: holds 2. You saw the radio operator."]
    function overView(places) {
        const v = view(places)
        v.phase = "over"; v.myTurn = false; v.result = "loss"; v.key = [3, 10, 14]; v.end = "right"
        v.status = "The answer: Deckhand · Lifeboat · Barrel. Tablet 2 found it."
        v.ends = v.players.map((p, i) => ({ name: p.name, known: 30 - 3 * i, answer: 3 - i % 3, line: p.name + ": " + (15 - 3 * i) + " of 16 cards sure, " + (3 - i % 3) + " of 3 found." }))
        return v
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
    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function named(n) { return all(page, it => it.objectName === n && it.width > 0, []) }
    function cells() { return named("cell") }
    function nameBoxes() { return named("name") }
    function handCards() { return named("card") }
    function nameBox(c) { return nameBoxes().filter(b => b.parent.c === c)[0] }
    function cell(c, rel) { return cells().filter(k => k.parent.parent.c === c)[rel] }
    function seat(rel) { return named("seat")[rel] }
    function button(text) { return find(page, it => it.visible && it.text === text && it.strong !== undefined) }
    function last() { return fake.acts[fake.acts.length - 1] }

    TestCase {
        name: "MysteryCardsPage"
        when: windowShown

        // each case starts from another seat's turn: the page drops a question being put together, as after a turn
        function init() {
            const v = root.view(4); v.myTurn = false; v.turn = 1
            fake.view = v; fake.acts = []; fake.noticeText = ""
            wait(20)
        }
        function shoot(name) {
            wait(400)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function onPage(it, what) {
            const p = it.mapToItem(root, 0, 0)
            verify(p.x >= -0.5 && p.y >= -0.5 && p.x + it.width <= root.width + 0.5 && p.y + it.height <= root.height + 0.5,
                what + " lies on the page: " + p.x + "," + p.y + " " + it.width + "x" + it.height)
            return p
        }
        function check(side, places) {
            fake.view = root.view(places)
            wait(100)
            const cs = root.cells()
            compare(cs.length, 19 * places, side + " " + places + ": a cell per card and seat")
            const finger = Math.max(80, Theme.touch * fake.u * 0.85)
            for (const c of cs) {
                verify(c.width >= finger && c.height >= finger, side + " " + places + ": a cell is " + c.width + "x" + c.height)
                onPage(c, side + " " + places + ": a cell")
            }
            const ns = root.nameBoxes()
            compare(ns.length, 19, side + " " + places + ": a name per card")
            for (const n of ns) {
                onPage(n, side + " " + places + ": the name of " + root.names[n.parent.c])
                verify(n.height >= finger, side + " " + places + ": the name of " + root.names[n.parent.c] + " is " + n.height + " high")
            }
            const hs = root.handCards()
            compare(hs.length, places === 4 ? 4 : 6, side + " " + places + ": my cards and the open card show")
            for (const h of hs) {
                onPage(h, side + " " + places + ": a hand card")
                verify(h.width >= Theme.touch * fake.u * 0.85, side + " " + places + ": a hand card is " + h.width + " wide")
                cardNameWhole(h, side + " " + places)
            }
            // the whole round shows: a line per seat, so my own question's answer stays until my next turn
            for (let i = root.lines.length - places; i < root.lines.length; i++) {
                const l = root.find(page, it => it.visible && it.text === root.lines[i])
                verify(l, side + " " + places + ": the line of the round shows: " + root.lines[i])
                onPage(l, side + " " + places + ": a line of the round")
                verify(!l.truncated, side + " " + places + ": the line is whole: " + l.text)
            }
            verify(!root.find(page, it => it.visible && it.text === root.lines[root.lines.length - places - 1]),
                side + " " + places + ": an older line gives way")
            console.log(side + " " + places + " seats: cell " + cs[0].width + " px, hand card " + hs[0].width + "x" + hs[0].height + " px")
            // no two cells overlap: the sheet's columns and rows stand apart
            const ps = cs.map(c => c.mapToItem(root, 0, 0))
            for (let i = 0; i < ps.length; i++) for (let j = i + 1; j < ps.length; j++)
                verify(Math.abs(ps[i].x - ps[j].x) >= cs[0].width - 0.5 || Math.abs(ps[i].y - ps[j].y) >= cs[0].height - 0.5,
                    side + " " + places + ": cells " + i + " and " + j + " overlap")
        }

        // a hand card's name is whole and stands under its picture, not over it
        function cardNameWhole(h, what) {
            const name = root.find(h, it => it.objectName === "cardName")
            const pic = root.find(h, it => it.objectName === "cardPic")
            verify(name && pic, what + ": a hand card has a name and a picture")
            verify(!name.truncated, what + ": the name " + name.text + " is whole")
            const top = name.y + name.height - name.contentHeight
            verify(top >= pic.y + pic.height - 0.5, what + ": the name " + name.text + " (" + name.lineCount + " lines, top "
                + top + ") lies under the picture (bottom " + (pic.y + pic.height) + ")")
        }
        // the buttons of the bottom line lie whole on the page, apart from each other and from the line beside them
        function buttonsFit(what) {
            wait(50) // the row lays out a button that just turned visible in the next frame
            const bs = ["Lantern", "Ask", "Answer", "Clear"].map(n => root.button(n)).filter(b => b && b.visible)
            const mine = root.find(page, it => it.visible && it.text === page.myText && it.text !== "")
            for (let i = 0; i < bs.length; i++) {
                const p = onPage(bs[i], what + ": the button " + bs[i].text)
                if (mine) {
                    const m = mine.mapToItem(root, 0, 0)
                    verify(p.x >= m.x + mine.width - 0.5 || p.y >= m.y + mine.height || p.y + bs[i].height <= m.y,
                        what + ": " + bs[i].text + " lies clear of the line " + mine.text)
                }
                for (let j = i + 1; j < bs.length; j++) {
                    const q = bs[j].mapToItem(root, 0, 0)
                    verify(p.x + bs[i].width <= q.x + 0.5 || q.x + bs[j].width <= p.x + 0.5, what + ": " + bs[i].text + " and " + bs[j].text + " overlap")
                }
            }
            return bs.length
        }

        function test_aUpright() {
            fake.landscape = false; root.width = 1620; root.height = 2160
            check("upright", 4); shoot("mystery-sheet")
            check("upright", 3); shoot("mystery-sheet-3")
        }
        function test_bSide() {
            fake.landscape = true; root.width = 2160; root.height = 1620
            check("side", 4); shoot("mystery-sheet-side")
            check("side", 3); shoot("mystery-sheet-side-3")
            fake.view = root.view(3, "show"); wait(100)
            for (const h of root.handCards()) cardNameWhole(h, "side 3, show step")
            shoot("mystery-show-side-3")
            fake.landscape = false; root.width = 1620; root.height = 2160
        }

        function test_cAsk() {
            fake.view = root.view(4); fake.acts = []
            wait(50)
            mouseClick(root.nameBox(0)); mouseClick(root.nameBox(13))
            compare(JSON.stringify(page.picked), JSON.stringify([0, 13]), "two cards picked")
            mouseClick(root.seat(2))
            compare(page.target, 2, "the third seat is asked")
            const ask = root.button("Ask")
            verify(ask && ask.visible && ask.strong, "Ask shows")
            shoot("mystery-question")
            mouseClick(ask)
            compare(root.last(), JSON.stringify({ ask: [0, 13], to: 2, lantern: false }))
            // the turn passes and comes back: with a lantern, three cards
            init(); fake.view = root.view(4); wait(20)
            mouseClick(root.nameBox(5)); mouseClick(root.nameBox(2)); mouseClick(root.nameBox(9)); mouseClick(root.seat(1))
            const lantern = root.button("Lantern")
            verify(lantern && lantern.visible, "Lantern shows")
            mouseClick(lantern)
            mouseClick(root.button("Ask"))
            compare(root.last(), JSON.stringify({ ask: [2, 5, 9], to: 1, lantern: true }))
            // a fourth card is refused with a notice; my own seat is no target
            init(); fake.view = root.view(4); wait(20)
            mouseClick(root.nameBox(0)); mouseClick(root.nameBox(1)); mouseClick(root.nameBox(2)); mouseClick(root.nameBox(3))
            compare(page.picked.length, 3, "three cards at most")
            verify(fake.noticeText.length > 0, "a notice says why")
            mouseClick(root.seat(0))
            verify(page.target !== 0, "my own seat is not asked")
            mouseClick(root.button("Clear"))
            compare(page.picked.length, 0, "Clear drops the cards")
            compare(fake.acts.length, 0, "nothing was sent")
        }

        // Lantern stands for every question of two or three cards, one of each kind too, and Ask sends what it shows
        function test_cLantern() {
            for (const side of [false, true]) {
                fake.landscape = side; root.width = side ? 2160 : 1620; root.height = side ? 1620 : 2160
                const what = side ? "side" : "upright"
                // one of each picked: Lantern and Answer stand together, with Ask and Clear
                init(); fake.view = root.view(4); wait(50)
                mouseClick(root.nameBox(0)); mouseClick(root.nameBox(5)); mouseClick(root.nameBox(11))
                verify(page.oneOfEach, what + ": one of each kind")
                const l1 = root.button("Lantern")
                verify(l1 && l1.visible, what + ": Lantern shows for one of each")
                verify(root.button("Answer") && root.button("Answer").visible, what + ": Answer shows beside it")
                compare(buttonsFit(what + ", one of each"), 4, what + ": Lantern, Ask, Answer and Clear stand in the row")
                if (!side) shoot("mystery-lantern")
                // Lantern on with two cards, then a third card that makes one of each: still on, and Ask sends it
                init(); fake.view = root.view(4); wait(50)
                mouseClick(root.nameBox(0)); mouseClick(root.nameBox(11)); mouseClick(root.seat(2))
                mouseClick(root.button("Lantern"))
                verify(root.button("Lantern").on, what + ": Lantern is on")
                mouseClick(root.nameBox(5))
                const l2 = root.button("Lantern")
                verify(l2 && l2.visible && l2.on, what + ": Lantern still shows on after the third card")
                page.askNow() // what Ask runs
                compare(root.last(), JSON.stringify({ ask: [0, 5, 11], to: 2, lantern: true }))
                // Lantern off: Ask sends no lantern
                init(); fake.view = root.view(4); wait(50)
                mouseClick(root.nameBox(0)); mouseClick(root.nameBox(11)); mouseClick(root.seat(2))
                mouseClick(root.button("Lantern")); mouseClick(root.button("Lantern"))
                mouseClick(root.nameBox(5))
                verify(!root.button("Lantern").on, what + ": Lantern shows off")
                page.askNow()
                compare(root.last(), JSON.stringify({ ask: [0, 5, 11], to: 2, lantern: false }))
                // at three seats the row fits too
                init(); fake.view = root.view(3); wait(50)
                mouseClick(root.nameBox(0)); mouseClick(root.nameBox(5)); mouseClick(root.nameBox(11)); mouseClick(root.seat(1))
                compare(buttonsFit(what + ", three seats"), 4, what + ": four buttons at three seats")
            }
            fake.landscape = false; root.width = 1620; root.height = 2160
        }

        function test_dAnswer() {
            fake.view = root.view(4); fake.acts = []
            wait(50)
            mouseClick(root.nameBox(3)); mouseClick(root.nameBox(10)); mouseClick(root.nameBox(14))
            verify(page.oneOfEach, "one of each kind")
            mouseClick(root.button("Answer"))
            const yes = root.button("Yes, name it")
            verify(yes && yes.visible, "the sure step shows")
            verify(root.find(page, it => it.visible && it.text === "Are you sure?"), "it asks if I am sure")
            verify(root.find(page, it => it.visible && it.text === "Your answer: Deckhand · Lifeboat · Barrel."),
                "the answer is said as a list of its three cards")
            shoot("mystery-sure")
            mouseClick(root.button("Not yet"))
            compare(fake.acts.length, 0, "Not yet sends nothing")
            verify(!page.confirming, "the card is gone")
            mouseClick(root.button("Answer")); mouseClick(root.button("Yes, name it"))
            compare(root.last(), JSON.stringify({ answer: [3, 10, 14] }))
        }

        function test_eMarks() {
            fake.view = root.view(3); fake.acts = []; fake.noticeText = ""
            wait(50)
            // card 2 at the second seat: (2 + 1) % 6 = 3, maybe; the next mark wraps to empty
            mouseClick(root.cell(2, 1))
            compare(root.last(), JSON.stringify({ mark: [2, 1, 0] }))
            mouseClick(root.cell(0, 1)) // 1: holds, next not
            compare(root.last(), JSON.stringify({ mark: [0, 1, 2] }))
            const n = fake.acts.length
            mouseClick(root.cell(3, 1)) // 4: filled in by the sheet
            compare(fake.acts.length, n, "a filled cell sends nothing")
            verify(/filled/.test(fake.noticeText), "and says why: " + fake.noticeText)
            fake.noticeText = ""
            mouseClick(root.cell(9, 2)) // the open card
            compare(fake.acts.length, n, "an open card's cell sends nothing")
            verify(/open/.test(fake.noticeText), "and says why: " + fake.noticeText)
            const fill = root.button("Fill: on")
            verify(fill && fill.visible, "the fill switch shows")
            mouseClick(fill)
            compare(root.last(), JSON.stringify({ fill: false }))
        }

        function test_fShow() {
            fake.view = root.view(4, "show"); fake.acts = []; fake.noticeText = ""
            wait(50)
            verify(!root.button("Ask") || !root.button("Ask").visible, "no question in the show step")
            mouseClick(root.nameBox(1))
            compare(fake.acts.length, 0, "a card I may not show sends nothing")
            verify(/Show one/.test(fake.noticeText), "and says which: " + fake.noticeText)
            shoot("mystery-answer")
            mouseClick(root.handCards().filter(h => h.modelData === 16)[0])
            compare(root.last(), JSON.stringify({ show: 16 }))
            mouseClick(root.nameBox(7))
            compare(root.last(), JSON.stringify({ show: 7 }))
        }

        function test_gTeach() {
            const v = root.view(4); v.teach = true
            fake.view = v; fake.acts = []
            wait(50)
            const got = root.button("Got it")
            verify(got && got.visible, "the first game's lines show")
            onPage(got, "Got it")
            shoot("mystery-teach")
            mouseClick(got)
            compare(root.last(), JSON.stringify({ taught: true }))
        }

        function test_hEnd() {
            for (const side of [false, true]) {
                fake.landscape = side; root.width = side ? 2160 : 1620; root.height = side ? 1620 : 2160
                fake.view = root.overView(4); fake.acts = []
                wait(100)
                const hs = root.handCards()
                compare(hs.map(h => h.modelData).join(","), "3,10,14", "the answer lies where the hand was")
                for (let i = 0; i < 4; i++) {
                    const l = root.find(page, it => it.visible && it.text === fake.view.ends[i].line)
                    verify(l, "the end line of seat " + i + " shows")
                    verify(!l.truncated, "the end line of seat " + i + " is whole: " + l.text)
                    onPage(l, "the end line of seat " + i)
                }
                verify(root.find(page, it => it.visible && it.text === "The answer"), "the answer is titled")
                mouseClick(root.cell(5, 1))
                compare(fake.acts.length, 0, "the sheet takes no tap at the end")
                shoot(side ? "mystery-end-side" : "mystery-end")
            }
            fake.landscape = false; root.width = 1620; root.height = 2160
        }
    }
}
