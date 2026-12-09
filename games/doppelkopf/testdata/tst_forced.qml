import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."

// A deal that forces a compulsory solo starts at the naming, with no healthy or reservation before it. The line of
// the home rules shows in its corner there too, for the one who must name the solo and for the one who waits, as
// it does while each says healthy or reservation, upright and on its side; it lies on the page and overlaps no text, button or card. The view is the one the seed
// "forced" of shots_test.go gives (the list of 24 ends and my solo is missing), with all four home rules on.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/doppelkopf/testdata/tst_forced.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "doppelkopf" }
    Page { id: page; app: fake; anchors.fill: parent }

    readonly property string rules: "Rules on: Compulsory solos · Without nines · Poverty · Second ten of hearts"

    // mine: my solo is forced (I name it); else the tablet on my left must name its own and I wait.
    function forced(mine) {
        const player = (p, total, solo) => ({ tablet: p > 0, level: p > 0 ? 2 : 0, dealer: p === 3, total: total, cards: 10,
            turn: mine ? p === 0 : p === 1, said: "", party: "", says: "", role: "", solo: solo, place: 0 })
        return {
            phase: "play", mode: "tablet", level: 2, seat: 0, myTurn: mine, hand: ["QH", "QD", "JS", "JS", "TD", "KD", "KD", "TC", "KH", "AS"],
            theirCount: 0, stockCount: 0, shown: [], status: mine ? "The list ends: name your compulsory solo." : "The list ends: Left names a compulsory solo.",
            result: "", again: false, theyAgain: false, score: [0, 0],
            players: [player(0, -3, !mine), player(1, 29, false), player(2, -29, true), player(3, 3, true)],
            step: "name", deal: 22, deals: 24, set: { deals: 24, noNines: true, poverty: true, second: true, duty: true },
            rules: root.rules, kind: "normal", gameName: "", ask: mine ? "forced" : "", canPass: false, canWed: false, canPoor: false,
            duty: mine, give: false, offer: false, gave: 0, back: [], sayLevel: 0, sayName: "", ann: [0, 0],
            trick: ["", "", "", ""], lead: 0, last: ["", "", "", ""], lastWin: -1, trickNo: 0, tricks: 10, playable: [], count: null,
            ready: false
        }
    }

    // Every visible item under it that shows a text or a card, with its box on the page.
    function shown(it, out) {
        if (!it || !it.visible || it.opacity === 0) return out
        const txt = typeof it.text === "string" ? it.text : "", face = typeof it.face === "string" ? it.face : ""
        if ((txt !== "" || face !== "") && it.width > 0 && it.height > 0) {
            const q = it.mapToItem(root, 0, 0)
            out.push({ it: it, what: txt || face, x: q.x, y: q.y, w: it.width, h: it.height })
        }
        for (let i = 0; i < it.children.length; i++) shown(it.children[i], out)
        return out
    }
    function inside(a, b) {
        for (let p = a.parent; p; p = p.parent) if (p === b) return true
        return false
    }

    TestCase {
        name: "DoppelkopfForcedSoloRules"
        when: windowShown

        function shoot(name) {
            wait(600)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        // kind: "mine" (I name my forced solo), "waiting" (Left names its own), "health" (a deal that is not forced).
        function check(side, kind) {
            const where = side + " " + kind, v = root.forced(kind === "mine")
            if (kind === "health") { v.step = "health"; v.ask = "health"; v.duty = false; v.status = "Healthy, or a reservation?" }
            fake.view = v
            wait(300)
            const all = root.shown(page, [])
            const line = all.filter(b => b.what === root.rules)
            compare(line.length, 1, where + ": the line of the home rules shows once")
            const r = line[0]
            verify(r.x >= 0 && r.y >= 0 && r.x + r.w <= root.width + 0.5 && r.y + r.h <= root.height + 0.5,
                   where + ": the line lies on the page")
            verify(!r.it.truncated, where + ": the line is whole")
            verify(r.it.contentHeight <= r.h + 0.5, where + ": the line's text fits its box")
            for (const b of all) {
                if (b === r || root.inside(b.it, r.it) || root.inside(r.it, b.it)) continue
                const over = b.x < r.x + r.w - 0.5 && b.x + b.w > r.x + 0.5 && b.y < r.y + r.h - 0.5 && b.y + b.h > r.y + 0.5
                verify(!over, where + ": the line overlaps \"" + b.what + "\" at " + Math.round(b.x) + "," + Math.round(b.y))
            }
            shoot("doppelkopf-" + side + "-" + kind)
        }

        function test_aUpright() {
            fake.landscape = false; root.width = 1620; root.height = 2160
            for (const k of ["mine", "waiting", "health"]) check("upright", k)
        }
        function test_bSide() {
            fake.landscape = true; root.width = 2160; root.height = 1620
            for (const k of ["mine", "waiting", "health"]) check("side", k)
            fake.landscape = false; root.width = 1620; root.height = 2160
        }
    }
}
