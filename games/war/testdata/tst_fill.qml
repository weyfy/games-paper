import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."

// War fills the page: the hand of three, the last battle and their hand take the height, upright and on its
// side, so that no band of plain paper is wider than 15 % of the page height (widestBand below measures it on
// the grabbed page, under the bar). Each card stays whole on the page and the hand's cards keep their order.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/war/testdata/tst_fill.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "war" }
    Page { id: page; app: fake; anchors.fill: parent }

    readonly property var start: ({ phase: "play", mode: "tablet", level: 2, seat: 0, myTurn: true, hand: ["KH", "7S", "2D"],
        theirCount: 3, status: "Choose a card.", result: "", score: [0, 0], myPile: 23, theirPile: 23, myWon: 0, theirWon: 0,
        iChose: -1, theyChose: false, myUp: [], theirUp: [], myDown: 0, theirDown: 0, took: 0, war: false, battles: 0,
        said: "", bothOnScreen: false, handSide: 0 })
    readonly property var battle: ({ phase: "play", mode: "tablet", level: 2, seat: 0, myTurn: true, hand: ["QS", "4C", "9H"],
        theirCount: 3, status: "Choose a card.", result: "", score: [0, 0], myPile: 18, theirPile: 16, myWon: 8, theirWon: 6,
        iChose: -1, theyChose: true, myUp: ["KH"], theirUp: ["7D"], myDown: 0, theirDown: 0, took: 1, war: false, battles: 7,
        said: "Your king beats their 7.", bothOnScreen: false, handSide: 0 })
    readonly property var warOn: ({ phase: "play", mode: "tablet", level: 2, seat: 0, myTurn: true, hand: ["AS", "5C", "JD"],
        theirCount: 3, status: "War: choose another card.", result: "", score: [0, 0], myPile: 12, theirPile: 14, myWon: 10, theirWon: 9,
        iChose: -1, theyChose: false, myUp: ["8C", "TH"], theirUp: ["8S", "TD"], myDown: 1, theirDown: 1, took: 0, war: true,
        battles: 12, said: "", bothOnScreen: false, handSide: 0 })
    readonly property var over: ({ phase: "over", mode: "tablet", level: 2, seat: 0, myTurn: false, hand: [],
        theirCount: 0, status: "You win.", result: "win", score: [1, 0], myPile: 0, theirPile: 0, myWon: 30, theirWon: 22,
        iChose: -1, theyChose: false, myUp: ["QC"], theirUp: ["5H"], myDown: 0, theirDown: 0, took: 1, war: false,
        battles: 26, said: "Your queen beats their 5.", bothOnScreen: false, handSide: -1 })

    function find(item, pred) {
        if (!item) return null
        if (pred(item)) return item
        for (let i = 0; i < item.children.length; i++) {
            const f = find(item.children[i], pred)
            if (f) return f
        }
        return null
    }
    // Every visible card (shell/cards/Card.qml has `face`) lies whole on the page.
    function cardsOnPage(item, out) {
        if (!item || !item.visible) return out
        if (item.face !== undefined && item.width > 0) {
            const p = item.mapToItem(root, 0, 0)
            out.push({ x: p.x, y: p.y, w: item.width, h: item.height, face: item.face })
        }
        for (let i = 0; i < item.children.length; i++) cardsOnPage(item.children[i], out)
        return out
    }

    TestCase {
        name: "WarFillsThePage"
        when: windowShown

        // The highest run of rows that are white all across, under the bar's rule, as a share of the page height.
        function widestBand() {
            const im = grabImage(root), w = root.width, h = root.height
            const white = (x, y) => { const c = im.pixel(x, y); return c.r >= 250 / 255 && c.g >= 250 / 255 && c.b >= 250 / 255 }
            let top = 0
            for (let y = 0; y < Math.min(400, h); y++) { // the bar's rule: a row that is dark nearly all across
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
            wait(600) // a changed card is black for 300 ms first (shell/Clean.qml)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function check(side, name, v) {
            fake.view = v
            wait(100)
            const cs = root.cardsOnPage(page, [])
            verify(cs.length >= 3, side + " " + name + ": the cards show")
            for (const c of cs) {
                verify(c.x >= 0 && c.y >= 0 && c.x + c.w <= root.width + 0.5 && c.y + c.h <= root.height + 0.5,
                    side + " " + name + ": card " + c.face + " lies whole on the page: " + JSON.stringify(c))
            }
            const hand = cs.filter(c => v.hand.indexOf(c.face) >= 0 && c.y > root.height / 2)
            compare(hand.length, 3, side + " " + name + ": the hand of three shows")
            hand.sort((a, b) => a.x - b.x)
            compare(hand.map(c => c.face), v.hand, side + " " + name + ": the hand keeps its order")
            shoot("war-" + side + "-" + name)
            const band = widestBand()
            verify(band < 0.15, side + " " + name + ": the widest band of plain paper is " + (100 * band).toFixed(1)
                + " % of the page height (at most 15 %)")
            return hand[0]
        }
        // The end: the card first, then "Look at the board" shows the last battle over the whole page.
        function checkOver(side) {
            fake.view = root.over
            const end = root.find(page, o => o.againWaits !== undefined && o.looked !== undefined) // the EndCard, not the page
            tryVerify(() => end.visible, 3000, side + ": the end card shows")
            shoot("war-" + side + "-over-card")
            const look = root.find(end, o => o.text === "Look at the board" && o.strong !== undefined)
            mouseClick(look)
            tryCompare(end, "visible", false)
            const cs = root.cardsOnPage(page, [])
            for (const c of cs) verify(c.x >= 0 && c.y >= 0 && c.x + c.w <= root.width + 0.5 && c.y + c.h <= root.height + 0.5,
                side + " over: card " + c.face + " lies whole on the page")
            shoot("war-" + side + "-over-board")
            fake.view = root.start
            wait(50)
        }
        function test_upright() {
            fake.landscape = false; root.width = 1620; root.height = 2160
            const h = check("upright", "start", root.start)
            console.log("upright hand card " + h.w + "x" + h.h)
            check("upright", "battle", root.battle)
            check("upright", "war", root.warOn)
            checkOver("upright")
        }
        function test_side() {
            fake.landscape = true; root.width = 2160; root.height = 1620
            const h = check("side", "start", root.start)
            console.log("side hand card " + h.w + "x" + h.h)
            check("side", "battle", root.battle)
            check("side", "war", root.warOn)
            checkOver("side")
            fake.landscape = false; root.width = 1620; root.height = 2160
        }
    }
}
