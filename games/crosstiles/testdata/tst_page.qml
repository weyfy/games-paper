import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "views.js" as Views

// Crossword tiles lies whole on the page in every scene (testdata/views.js, written by TestQmlViews), upright and
// on its side: each of the 169 squares and each rack tile lies on the page and is at least a finger wide
// (Theme.touch); the Check line, Lay and Shuffle lie on the page; the cell size is logged in px and in mm at
// 229 dpi. Then the taps: a tile and a square send a put, a put tile taken back sends back, a blank asks for its
// letter, Lay, Swap, Pass, Shuffle and the cover page's button send their acts.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/crosstiles/testdata/tst_page.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp {
        id: fake; gameId: "crosstiles"
        property bool thinking: false
        property var together: view && view.link && view.link.together ? view.link : null
        records: ({ evenings: [], pair: ["Anna", "Ben"] })
    }
    Page { id: page; app: fake; anchors.fill: parent }

    readonly property var scenes: ["start", "check", "refused", "blank", "cover", "linked", "over", "idle"]
    function viewOf(lang, name) {
        const v = JSON.parse(JSON.stringify(Views.views[lang + "-" + name]))
        if (name === "linked")
            v.link = { state: "play", text: "", note: "", pending: false, trying: false, together: true, over: false,
                with: "Ben", code: "", address: "", hint: "", seat: 0, names: ["Anna", "Ben"], signs: [0, 1], wins: [0, 0] }
        return v
    }
    function all(item, pred, out) {
        if (!item || !item.visible) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) all(item.children[i], pred, out)
        return out
    }
    function find(item, pred) { const r = all(item, pred, []); return r.length ? r[0] : null }
    function squares() { return all(page, o => o.x0 !== undefined && o.kind !== undefined && o.pi !== undefined, []) }
    function tiles() { return all(page, o => o.t !== undefined && o.put !== undefined && o.chosen !== undefined, []) }
    function button(text) { return find(page, o => o.text === text && o.strong !== undefined) }
    function onPage(o) {
        const p = o.mapToItem(root, 0, 0)
        return p.x >= -0.5 && p.y >= -0.5 && p.x + o.width <= root.width + 0.5 && p.y + o.height <= root.height + 0.5
    }
    function lastAct() { return fake.acts.length ? JSON.parse(fake.acts[fake.acts.length - 1]) : null }

    TestCase {
        name: "CrosswordTilesPage"
        when: windowShown

        function shoot(name) {
            wait(300)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        function turn(land) {
            fake.landscape = land; root.width = land ? 2160 : 1620; root.height = land ? 1620 : 2160
        }
        function layout(side, lang, name) {
            const tag = side + " " + lang + " " + name
            fake.view = root.viewOf(lang, name)
            wait(80)
            const v = fake.view
            if (v.cover) {
                const show = root.button("Show " + fake.records.pair[v.turn] + "'s tiles")
                verify(show && root.onPage(show), tag + ": the cover's button lies on the page")
                compare(root.tiles().length, 0, tag + ": no rack tile shows on the cover page")
                shoot("crosstiles-" + side + "-" + lang + "-" + name)
                return
            }
            const sq = root.squares()
            compare(sq.length, 169, tag + ": 169 squares")
            for (const s of sq) {
                verify(s.width >= Theme.touch && s.height >= Theme.touch, tag + ": a square is " + s.width + " wide, at least " + Theme.touch)
                verify(root.onPage(s), tag + ": every square lies on the page")
            }
            const ts = root.tiles()
            compare(ts.length, v.rack.length, tag + ": the rack shows every tile")
            for (const t of ts) {
                verify(t.width >= Theme.touch && t.height >= Theme.touch, tag + ": a rack tile is " + t.width + " wide")
                verify(root.onPage(t), tag + ": every rack tile lies on the page")
                for (const s of sq) {
                    const a = t.mapToItem(root, 0, 0), b = s.mapToItem(root, 0, 0)
                    verify(a.x >= b.x + s.width || b.x >= a.x + t.width || a.y >= b.y + s.height || b.y >= a.y + t.height,
                        tag + ": a rack tile lies clear of the board")
                }
            }
            const lastSq = sq[168].mapToItem(root, 0, 0)
            if (!v.over) {
                for (const name of ["Lay", "Shuffle", "Swap or pass"]) {
                    const b = root.button(name)
                    verify(b && root.onPage(b), tag + ": " + name + " lies on the page")
                    const p = b.mapToItem(root, 0, 0)
                    verify(side === "side" ? p.x >= lastSq.x + sq[168].width : p.y >= lastSq.y + sq[168].height, tag + ": " + name + " lies clear of the board")
                }
                const line = root.find(page, o => o.text === page.checkText && o.wrapMode === Text.Wrap && o.text !== "")
                if (page.checkText !== "") {
                    verify(line, tag + ": the Check line shows")
                    verify(!line.truncated, tag + ": the Check line is whole: " + line.text)
                    verify(root.onPage(line), tag + ": the Check line lies on the page")
                }
            }
            const mm = sq[0].width / 229 * 25.4
            console.log(tag + ": cell " + sq[0].width + " px = " + mm.toFixed(1) + " mm, rack tile " + ts[0].width + " px")
            shoot("crosstiles-" + side + "-" + lang + "-" + name)
        }
        function test_aUpright() {
            turn(false)
            for (const lang of ["de", "en"]) for (const n of root.scenes) layout("upright", lang, n)
        }
        function test_bSide() {
            turn(true)
            for (const lang of ["de", "en"]) for (const n of root.scenes) layout("side", lang, n)
            turn(false)
        }
        // A tile, then the middle square: a put. The put tile tapped again: back. Shuffle: shuffle.
        function test_cPut() {
            turn(false)
            fake.acts = []
            fake.view = root.viewOf("en", "start")
            wait(80)
            const ts = root.tiles(), sq = root.squares()
            const i = fake.view.rack.findIndex(x => x >= 0)
            mouseClick(ts[i])
            compare(page.sel, i, "the tile is chosen")
            verify(ts[i].chosen, "the tile shows it is chosen")
            mouseClick(sq[84])
            compare(JSON.stringify(root.lastAct()), JSON.stringify({ put: { tile: i, sq: 84 } }), "a tile on the middle")
            compare(page.sel, -1, "nothing chosen after the put")
            const n = fake.acts.length
            mouseClick(sq[0])
            compare(fake.acts.length, n, "a square without a chosen tile sends nothing")
            mouseClick(root.button("Shuffle"))
            compare(JSON.stringify(root.lastAct()), JSON.stringify({ shuffle: true }))
            verify(!root.button("Lay").enabled, "Lay is off with nothing put")
        }
        // The check scene: Lay sends lay; a put square tapped sends back; Clear sends clear.
        function test_dCheck() {
            turn(false)
            fake.acts = []
            fake.view = root.viewOf("en", "check")
            wait(80)
            verify(page.checkText.indexOf("Check: ") === 0, "the Check line: " + page.checkText)
            const lay = root.button("Lay")
            verify(lay.enabled, "Lay is on for a move that counts")
            wait(100)
            mouseClick(lay)
            compare(JSON.stringify(root.lastAct()), JSON.stringify({ lay: true }))
            // The game refuses the Lay: the helper's notice shows on the Check line, marked bad, and not at the
            // bottom as well; the next tap on a square clears it. A notice with no Lay asked stays a notice.
            const why = "Lay all tiles in one row or one column."
            fake.notice(why, false)
            compare(page.checkText, why, "the refusal shows on the Check line")
            verify(page.checkBad, "the refusal is marked bad")
            compare(fake.noticeText, "", "the refusal does not show twice")
            const line = root.find(page, o => o.text === why && o.wrapMode === Text.Wrap)
            verify(line && root.onPage(line), "the refusal's line lies on the page")
            const sq = root.squares(), p = fake.view.pend[0].sq
            mouseClick(sq[0])
            verify(page.checkText !== why && !page.checkBad, "a tap on a square clears the refusal: " + page.checkText)
            fake.notice("Tap a tile of your rack first.", false)
            compare(page.refusal, "", "a notice without a Lay is no refusal")
            mouseClick(lay)
            fake.notice(why, false)
            compare(page.refusal, why)
            mouseClick(root.tiles()[fake.view.rack.findIndex((x, i) => !fake.view.pend.some(q => q.tile === i))])
            compare(page.refusal, "", "a tap on a tile clears the refusal")
            mouseClick(sq[p])
            compare(JSON.stringify(root.lastAct()), JSON.stringify({ back: p }), "a put tile taken back")
            mouseClick(root.button("Clear"))
            compare(JSON.stringify(root.lastAct()), JSON.stringify({ clear: true }))
            fake.view = root.viewOf("en", "refused")
            wait(80)
            verify(page.checkText.indexOf("is not in the word list") > 0, "the refused word: " + page.checkText)
            verify(page.checkBad, "the refused line is marked bad")
        }
        // A blank and a free square: the letter panel; a letter sends the put with it.
        function test_eBlank() {
            for (const land of [false, true]) {
                turn(land)
                fake.acts = []
                fake.view = root.viewOf(land ? "de" : "en", "blank")
                wait(80)
                const ts = root.tiles(), sq = root.squares()
                const b = fake.view.rack.indexOf(-1)
                verify(b >= 0, "a blank on the rack")
                const free = fake.view.board.findIndex((x, i) => x === 0 && i !== 84 && fake.view.pend.every(q => q.sq !== i))
                mouseClick(ts[b])
                mouseClick(sq[free])
                compare(fake.acts.length, 0, "the blank waits for its letter")
                compare(page.blankSq, free, "the letter panel waits for the square")
                compare(page.checkText, "Choose the blank's letter.", "the line under the board names the choice")
                wait(100)
                const letters = root.all(page, o => o.strong !== undefined && o.text.length === 1 && o.text !== o.text.toLowerCase(), [])
                compare(letters.length, fake.view.letters.length, "a button for each letter")
                for (const l of letters) {
                    verify(l.width >= Theme.touch && l.height >= Theme.touch, "a letter button is a finger wide")
                    verify(root.onPage(l), "a letter button lies on the page")
                }
                shoot("crosstiles-" + (land ? "side" : "upright") + "-" + (land ? "de" : "en") + "-blankpick")
                const e = letters.filter(l => l.text === (land ? "Ä" : "E"))[0]
                mouseClick(e)
                compare(JSON.stringify(root.lastAct()), JSON.stringify({ put: { tile: b, sq: free, letter: land ? "ä" : "e" } }))
            }
            turn(false)
        }
        // Swap or pass: tap two tiles, then Swap; or Pass.
        function test_fSwap() {
            turn(false)
            fake.acts = []
            fake.view = root.viewOf("en", "start")
            wait(150)
            mouseClick(root.button("Swap or pass"))
            verify(page.swapping, "Swap or pass starts the swap")
            const ts = root.tiles()
            mouseClick(ts[1]); mouseClick(ts[5])
            verify(ts[1].chosen && ts[5].chosen, "both tiles marked")
            wait(100)
            mouseClick(root.button("Swap"))
            compare(JSON.stringify(root.lastAct()), JSON.stringify({ swap: [1, 5] }))
            mouseClick(root.button("Swap or pass"))
            wait(100)
            mouseClick(root.button("Pass"))
            compare(JSON.stringify(root.lastAct()), JSON.stringify({ pass: true }))
            // The swap's question keeps a margin from its buttons: on its side above them, upright beside them.
            for (const land of [false, true]) {
                turn(land)
                for (const lang of ["de", "en"]) {
                    fake.view = root.viewOf(lang, "start")
                    wait(100)
                    mouseClick(root.button("Swap or pass"))
                    const rack = root.tiles()
                    mouseClick(rack[0]); mouseClick(rack[3])
                    wait(100)
                    const side = land ? "side" : "upright", tag = side + " " + lang + " swap"
                    const q = root.find(page, o => o.text === "Swap 2 tiles?" && o.wrapMode === Text.Wrap)
                    verify(q, tag + ": the question shows")
                    const a = q.mapToItem(root, 0, 0)
                    for (const name of ["Swap", "Pass", "Cancel"]) {
                        const b = root.button(name), p = b.mapToItem(root, 0, 0)
                        verify(root.onPage(b), tag + ": " + name + " lies on the page")
                        if (land) verify(p.y >= a.y + q.height + 12, tag + ": " + name + " stands 12 px or more under the question (" + p.y + " >= " + (a.y + q.height) + " + 12)")
                        else verify(p.x >= a.x + q.contentWidth + 12 || p.y >= a.y + q.height + 12, tag + ": " + name + " stands clear of the question")
                    }
                    shoot("crosstiles-" + side + "-" + lang + "-swap")
                    mouseClick(root.button("Cancel"))
                }
            }
            turn(false)
        }
        // One tablet for two: the cover page hides the rack; its button sends show.
        function test_gCover() {
            turn(false)
            fake.acts = []
            fake.view = root.viewOf("en", "cover")
            wait(80)
            compare(root.tiles().length, 0, "the rack is hidden")
            const show = root.find(page, o => o.strong !== undefined && /^Show .+'s tiles$/.test(o.text))
            verify(show, "the cover's button")
            mouseClick(show)
            compare(JSON.stringify(root.lastAct()), JSON.stringify({ show: true }))
        }
        // The end: the card names why the game ended; Again starts a game the other seat begins.
        function test_iEnd() {
            turn(false)
            for (const lang of ["de", "en"]) {
                for (const name of ["over", "idle"]) {
                    fake.view = root.viewOf(lang, "start") // a running game: the card forgets the last end
                    wait(80)
                    const v = root.viewOf(lang, name)
                    fake.view = v
                    wait(900) // the card waits a moment for the helper's reading of the end
                    const want = { out: "The bag and a rack are empty.", last: "The last turns are played.",
                                   idle: v.rules.passes + " turns in a row went by without a tile." }[v.ended]
                    verify(want, lang + " " + name + ": ended is " + v.ended)
                    verify(name !== "idle" || v.ended === "idle", lang + " idle: ended is " + v.ended)
                    const t = root.find(page, o => typeof o.text === "string" && o.text.indexOf(want) === 0)
                    verify(t, lang + " " + name + ": the end card begins with \"" + want + "\"")
                    const again = root.button("Again")
                    verify(again, lang + " " + name + ": Again")
                    fake.lastNew = null
                    mouseClick(again)
                    verify(fake.lastNew, lang + " " + name + ": Again asks for a new game")
                    compare(fake.lastNew.first, 1 - v.first, lang + " " + name + ": the other seat begins the next game")
                    compare(fake.lastNew.lang, lang)
                }
            }
        }
        // The look: no square or tile is filled with sky, rose, red or wood, except the select fill of a tile put
        // this turn or chosen; every tile that is not a blank shows its points in its upper left quarter; a blank on
        // the board shows a slanted letter and no points. With colour off no fill but paper and grey.
        function test_jLook() {
            const banned = [Theme.sky, Theme.rose, Theme.red, Theme.wood].map(c => String(c))
            for (const colour of [true, false]) {
                Prefs.colour = colour
                for (const side of ["upright", "side"]) {
                    turn(side === "side")
                    for (const lang of ["de", "en"]) {
                        for (const name of root.scenes) {
                            const tag = (colour ? "colour " : "no colour ") + side + " " + lang + " " + name
                            fake.view = root.viewOf(lang, name)
                            wait(60)
                            if (fake.view.cover) continue
                            for (const s of root.squares()) {
                                if (s.mine) continue
                                const c = String(s.color)
                                verify(banned.indexOf(c) < 0, tag + ": square " + s.pi + " is filled " + c)
                                if (!colour)
                                    verify([Theme.paper, Theme.grey1].map(String).indexOf(c) >= 0, tag + ": no colour, yet a square is " + c)
                            }
                            for (const t of root.tiles()) {
                                if (t.chosen) continue
                                verify(banned.indexOf(String(t.color)) < 0, tag + ": a rack tile is filled " + t.color)
                            }
                            const sq = root.squares()
                            const holders = sq.filter(s => s.filled).concat(root.tiles().filter(t => !t.put && t.t >= 0))
                            verify(holders.length > 0, tag + ": tiles to look at")
                            for (const h of holders) {
                                const tab = root.find(h, o => o.objectName === "value")
                                if (h.blank) {
                                    verify(!tab, tag + ": a blank shows no points")
                                    continue
                                }
                                verify(tab, tag + ": a tile shows its points")
                                const a = tab.mapToItem(h, 0, 0)
                                verify(a.x >= 0 && a.y >= 0 && a.x + tab.width <= h.width / 2 + 0.5 && a.y + tab.height <= h.height / 2 + 0.5,
                                    tag + ": the points lie in the upper left quarter")
                                verify(tab.children[0].text !== "", tag + ": the tab holds a number")
                            }
                            const blanks = sq.filter(s => s.filled && s.blank)
                            for (const b of blanks) {
                                const l = root.find(b, o => o.text === b.letter && o.font !== undefined)
                                verify(l && l.font.italic, tag + ": a blank's letter is slanted")
                            }
                        }
                    }
                }
            }
            Prefs.colour = true
        }
        // Not my turn: a tap on a tile or square sends nothing.
        function test_hNotMyTurn() {
            turn(false)
            fake.acts = []
            const v = root.viewOf("en", "start")
            v.myTurn = false; v.turn = 1
            fake.view = v
            wait(80)
            mouseClick(root.tiles()[0]); mouseClick(root.squares()[84])
            compare(fake.acts.length, 0, "nothing sent out of turn")
        }
    }
}
