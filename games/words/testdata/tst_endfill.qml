import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."

// Hidden word's end, upright and on its side, for four, five and six letters at each level, found and not found:
// the end card shows whole with its rosette, "Try level N?" after a win below Strong, and its buttons; the page
// behind it keeps its rows and keys. While playing and at the end no stretch of the height wider than 15 % is
// left without a part of the page (on its side the grid stands at the top, the keys at the foot). The pictures
// (GAMESPAPER_QMLTEST_SHOTS) measure the widest paper band.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/words/testdata/tst_endfill.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "words" }
    Page { id: page; app: fake; anchors.fill: parent }

    readonly property var answers: ({ 4: "word", 5: "plant", 6: "garden" })
    readonly property var guesses: ({ 4: ["rain", "sand", "card", "cold", "door", "wore", "lord", "worm", "ward", "wood"],
        5: ["stone", "radio", "bread", "plane", "place", "slant", "giant", "paint", "plank"],
        6: ["silver", "window", "garlic", "warden", "harden", "barley", "pardon", "garnet"] })
    readonly property var triesFor: ({ 4: [10, 8, 7], 5: [9, 7, 6], 6: [8, 6, 5] })

    // The marks of a guess: 2 right place, 1 elsewhere, 0 not in the word (each letter of the answer counts once).
    function marks(g, a) {
        const m = [], left = {}
        for (let i = 0; i < a.length; i++) if (g[i] !== a[i]) left[a[i]] = (left[a[i]] || 0) + 1
        for (let i = 0; i < g.length; i++) {
            if (g[i] === a[i]) m.push(2)
            else if (left[g[i]] > 0) { m.push(1); left[g[i]]-- }
            else m.push(0)
        }
        return m
    }
    // won: true found, false not found, null still playing after two tries.
    function view(n, level, won) {
        const a = answers[n], tries = triesFor[n][level - 1]
        const words = won === null ? guesses[n].slice(0, 2) : won ? guesses[n].slice(0, Math.min(3, tries - 1)).concat([a]) : guesses[n].slice(0, tries)
        const rows = [], keys = {}
        for (const w of words) {
            const m = marks(w, a)
            rows.push({ letters: w.split(""), marks: m })
            for (let i = 0; i < w.length; i++) keys[w[i]] = Math.max(keys[w[i]] === undefined ? -1 : keys[w[i]], m[i])
        }
        return { mode: "tablet", level: level, lang: "en", len: n, tries: tries, rows: rows, keys: keys, over: won !== null,
            won: won === true, answer: a, alpha: "abcdefghijklmnopqrstuvwxyz", day: "", onDay: false,
            status: won === null ? (tries - 2) + " tries left." : won ? "Found in " + words.length + " tries." : "Not found." }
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
    // The widest stretch of the height that no part of the page covers (the bar, the grid, its line, the keys):
    // a band of paper across the whole width there. The end card over it is not counted.
    function widestGap() {
        const spans = []
        for (const c of page.children) {
            if (!c.visible || c.width <= 0 || c.height <= 0 || c.height >= root.height - 1) continue
            const p = c.mapToItem(root, 0, 0)
            spans.push([p.y, p.y + c.height])
        }
        spans.sort((a, b) => a[0] - b[0])
        let reach = 0, widest = 0
        for (const s of spans) { widest = Math.max(widest, s[0] - reach); reach = Math.max(reach, s[1]) }
        return Math.max(widest, root.height - reach)
    }
    function inside(item) {
        const p = item.mapToItem(root, 0, 0)
        return p.x >= 0 && p.y >= 0 && p.x + item.width <= root.width + 0.5 && p.y + item.height <= root.height + 0.5
    }

    TestCase {
        name: "WordsEndFill"
        when: windowShown

        function show(side, n, level, won) {
            fake.view = null; fake.endInfo = null
            wait(50)
            const v = root.view(n, level, won)
            fake.view = v
            fake.endInfo = { game: "words", result: won ? "win" : "loss", vs: true, stars: won ? 4 - level : 0, level: level,
                next: won && level < 3 ? level + 1 : 0, newBest: false, best: 0, unit: "guesses", shared: false, noted: "" }
            const end = root.find(page, o => o.againWaits !== undefined && o.looked !== undefined)
            tryVerify(() => end.visible, 3000, side + " " + n + " level " + level + ": the end card shows")
            const name = side + " " + n + " letters, level " + level + (won ? ", found" : ", not found")
            const box = root.find(end, o => o.radius !== undefined && o.border !== undefined && o !== end && o.width > 400) // the card
            verify(root.inside(box), name + ": the end card lies whole on the page")
            const rosette = root.find(box, o => o.stars !== undefined && o.ring !== undefined)
            verify(rosette && rosette.visible === won, name + ": the rosette shows on a win only")
            const tryNext = root.find(box, o => o.text !== undefined && o.strong !== undefined && o.text.indexOf("Try level") === 0)
            compare(tryNext.visible, won && level < 3, name + ": Try level N? shows after a win below Strong")
            if (tryNext.visible) verify(root.inside(tryNext), name + ": Try level N? lies whole on the page")
            const again = root.find(box, o => o.text === "Again" && o.strong !== undefined)
            verify(again.visible && root.inside(again), name + ": Again shows")
            const look = root.find(box, o => o.text === "Look at the board" && o.strong !== undefined)
            verify(look.visible && root.inside(look), name + ": Look at the board shows")
            const gap = root.widestGap()
            verify(gap < 0.15 * root.height, name + ": a band of " + gap + " px of " + root.height + " has no part of the page")
            wait(600) // a changed place is black for 300 ms first (shell/Clean.qml)
            try { grabImage(root).save("/shots/words-end-" + side + "-" + n + "-l" + level + (won ? "-found" : "-lost") + ".png") } catch (e) { }
        }
        // While playing: the page alone; its widest band of paper stays under 15 % of the height.
        function play(side, n, level) {
            fake.view = null; fake.endInfo = null
            wait(50)
            fake.view = root.view(n, level, null)
            wait(100)
            const legend = root.find(page, o => o.text !== undefined && String(o.text).indexOf("Heavy frame") === 0)
            verify(legend && legend.visible, "the line of the signs shows")
            const lp = legend.mapToItem(root, 0, 0)
            verify(lp.y + legend.contentHeight <= root.height, side + " " + n + " letters, level " + level
                + ": the line of the signs ends at " + (lp.y + legend.contentHeight) + ", below the page")
            const gap = root.widestGap()
            verify(gap < 0.15 * root.height, side + " " + n + " letters, level " + level + ", playing: a band of " + gap
                + " px of " + root.height + " has no part of the page")
            wait(600)
            try { grabImage(root).save("/shots/words-play-" + side + "-" + n + "-l" + level + ".png") } catch (e) { }
        }
        function sweep(side) {
            for (const n of [4, 5, 6]) for (const level of [1, 2, 3]) {
                play(side, n, level)
                for (const won of [true, false]) show(side, n, level, won)
            }
        }
        function test_upright() {
            fake.landscape = false; root.width = 1620; root.height = 2160
            sweep("upright")
        }
        function test_side() {
            fake.landscape = true; root.width = 2160; root.height = 1620
            sweep("side")
            fake.landscape = false; root.width = 1620; root.height = 2160
        }
    }
}
