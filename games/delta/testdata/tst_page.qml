import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "views.js" as V

// River delta's page with the rules' own views (testdata/views.js, made by TestPageView), upright and on its side,
// colour on and off: every block lies on the screen and on no other; no band of bare paper across the screen is
// as high as 15 % of it; a tile and a channel take a finger; a tap on a tile chooses it, a second tap on its
// button builds; the turn line and the lines are whole; every button of the choices box lies inside it.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/delta/testdata/tst_page.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "delta" }
    Page { id: page; app: fake; anchors.fill: parent }

    readonly property var names: ["start", "summer", "autumn", "winter", "boat", "offerOut", "offerIn", "deliver", "end",
        "same", "sameOffer", "sameEnd", "linked0", "linked1"]
    function viewOf(name) {
        const v = JSON.parse(JSON.stringify(V[name]))
        if (name.startsWith("linked")) // the helper adds the link: a table of two named tablets
            v.link = { state: "play", pending: false, trying: false, note: "", together: true, with: name === "linked0" ? "Ben" : "Anna",
                seat: v.seat, wins: [0, 0], text: "", hint: "", code: "", address: "" }
        return v
    }
    function find(item, pred, out) {
        if (!item) return out
        if (pred(item)) out.push(item)
        for (let i = 0; i < item.children.length; i++) find(item.children[i], pred, out)
        return out
    }
    function show(name) { fake.view = viewOf(name); closeNote() }
    function closeNote() { for (const p of find(page, o => o.title === "One tablet for two", [])) p.close() }

    TestCase {
        name: "DeltaPage"
        when: windowShown

        // The blocks of the page as boxes.
        function blocks() {
            return [
                { n: "line", x: page.gap, y: page.top0, w: page.width - 2 * page.gap, h: page.lineH },
                { n: "delta", x: page.ox, y: page.oy, w: page.span / 2 * page.hw, h: page.boardH },
                { n: "bands", x: page.bandsBox.x, y: page.bandsBox.y, w: page.bandsBox.w, h: page.bandsBox.h },
                { n: "orders", x: page.ordersBox.x, y: page.ordersBox.y, w: page.ordersBox.w, h: page.ordersBox.h },
                { n: "lines", x: page.linesBox.x, y: page.linesBox.y, w: page.linesBox.w, h: page.linesBox.h },
                { n: "market", x: page.marketBox.x, y: page.marketBox.y, w: page.marketBox.w, h: page.marketBox.h },
                { n: "choices", x: page.actBox.x, y: page.actBox.y, w: page.actBox.w, h: page.actBox.h }
            ]
        }
        function layout(side) {
            show("autumn"); wait(50)
            const bs = blocks()
            for (const b of bs) {
                verify(b.x >= 0 && b.y >= 0 && b.x + b.w <= root.width + 0.5 && b.y + b.h <= root.height + 0.5, side + ": " + b.n + " off the screen: " + JSON.stringify(b))
                verify(b.h >= 90 * page.u, side + ": " + b.n + " is too low: " + b.h)
            }
            for (let i = 0; i < bs.length; i++)
                for (let j = i + 1; j < bs.length; j++) {
                    const a = bs[i], b = bs[j]
                    const apart = a.x + a.w <= b.x + 0.5 || b.x + b.w <= a.x + 0.5 || a.y + a.h <= b.y + 0.5 || b.y + b.h <= a.y + 0.5
                    verify(apart, side + ": " + a.n + " and " + b.n + " overlap")
                }
            // The widest band of bare paper across the whole width, below the bar.
            const iv = bs.map(b => [b.y, b.y + b.h]).sort((p, q) => p[0] - q[0])
            let reach = page.top0, widest = 0
            for (const p of iv) { widest = Math.max(widest, p[0] - reach); reach = Math.max(reach, p[1]) }
            widest = Math.max(widest, root.height - reach)
            console.log(side + ": widest bare band " + Math.round(widest) + " px of " + root.height + " (" + (100 * widest / root.height).toFixed(1) + " %)")
            verify(widest < 0.15 * root.height, side + ": a bare band of " + widest + " px")
            // The choices box holds its words and its buttons.
            const ch = page.actBox
            verify(ch.h >= 560 * page.u, side + ": the choices box is low: " + ch.h)
        }
        // The largest circle inside the zone of a hit (a tile or a channel): the finger's room.
        function room(kind, i, cx, cy) {
            const step = 3, r0 = page.rad * 1.2
            const inside = []
            for (let y = cy - r0; y <= cy + r0; y += step)
                for (let x = cx - r0; x <= cx + r0; x += step) {
                    const h = page.hit(x, y)
                    inside.push({ x: x, y: y, in: !!h && h.kind === kind && h.i === i })
                }
            const outs = inside.filter(p => !p.in)
            let best = 0
            for (const p of inside) {
                if (!p.in || Math.hypot(p.x - cx, p.y - cy) > page.rad * 0.6) continue
                let d = 1e9
                for (const q of outs) d = Math.min(d, Math.hypot(p.x - q.x, p.y - q.y))
                best = Math.max(best, d)
            }
            return 2 * best
        }
        function taps(side) {
            show("autumn"); wait(50)
            let tile = 1e9, edge = 1e9
            for (const t of [0, 10, 21]) tile = Math.min(tile, room("tile", t, page.tcx(t), page.tcy(t)))
            for (const e of [0, 15, page.v.edges.length - 1]) {
                const ab = page.v.edges[e]
                edge = Math.min(edge, room("edge", e, (page.tcx(ab[0]) + page.tcx(ab[1])) / 2, (page.tcy(ab[0]) + page.tcy(ab[1])) / 2))
            }
            console.log(side + ": rad " + page.rad.toFixed(1) + " px; finger room of a tile " + Math.round(tile) + " px, of a channel " + Math.round(edge) + " px")
            verify(tile >= 85 && edge >= 80, side + ": a tap zone is small: tile " + tile + ", channel " + edge)
            // each tile centre hits its tile, each channel's middle its channel
            for (let t = 0; t < 24; t++) compare(JSON.stringify(page.hit(page.tcx(t), page.tcy(t))), JSON.stringify({ kind: "tile", i: t }))
            page.v.edges.forEach((ab, e) => compare(JSON.stringify(page.hit((page.tcx(ab[0]) + page.tcx(ab[1])) / 2, (page.tcy(ab[0]) + page.tcy(ab[1])) / 2)),
                JSON.stringify({ kind: "edge", i: e })))
        }
        function texts(side) {
            for (const n of root.names) {
                show(n); wait(30)
                const cut = root.find(page, o => o.visible && o.truncated === true && o.text !== undefined && o.text !== "", [])
                for (const c of cut) console.log(side + " " + n + ": cut: " + c.text)
                verify(cut.length === 0, side + " " + n + ": " + cut.length + " texts are cut")
            }
        }
        function build(side) {
            const v = root.viewOf("autumn")
            const t = v.tiles.findIndex(x => x.open && !x.wet && x.owner < 0)
            verify(t >= 0, "a tile for a hut")
            v.tiles[t].hut = "" // the goods are there
            fake.view = v; wait(30)
            fake.acts = []
            mouseClick(root, page.tcx(t), page.tcy(t))
            compare(page.selTile, t)
            const b = root.find(page, o => o.visible && o.text !== undefined && String(o.text).startsWith("Build a hut") && typeof o.clicked === "function", [])
            compare(b.length, 1, "one hut button")
            mouseClick(b[0])
            compare(fake.acts.length, 1)
            compare(fake.acts[0], JSON.stringify({ hut: t }))
            mouseClick(root, page.tcx(t), page.tcy(t))
            compare(page.selTile, -1, "a second tap on the tile lets it go")
        }
        // Every button of the choices box lies inside its frame, for each view and each tile or channel chosen: a
        // build too wide for the box shows the build alone, its cost on a line below.
        function fit(side) {
            const choices = root.find(page, o => o.pad !== undefined && o.boatOwner !== undefined, [])[0]
            verify(!!choices, "the choices box")
            const shown = o => { for (let k = o; k && k !== page; k = k.parent) if (!k.visible) return false; return true }
            let checked = 0, hut = 0, costBelow = 0
            for (const n of root.names) {
                show(n)
                const sel = [["", -1]]
                for (let t = 0; t < 24; t++) sel.push(["tile", t])
                for (let e = 0; e < page.v.edges.length; e++) sel.push(["edge", e])
                for (const [kind, i] of sel) {
                    page.selKind = kind; page.selI = i
                    wait(1)
                    const btns = root.find(choices, o => typeof o.clicked === "function" && o.strong !== undefined && shown(o), [])
                    for (const b of btns) {
                        const p = b.mapToItem(choices, 0, 0)
                        verify(p.x >= choices.pad - 0.5 && p.x + b.width <= choices.width - choices.pad + 0.5,
                            side + " " + n + " " + kind + " " + i + ": the button \"" + b.text + "\" spans " + Math.round(p.x) + " to "
                            + Math.round(p.x + b.width) + ", the box's inside " + choices.pad + " to " + (choices.width - choices.pad))
                        checked++
                        if (String(b.text).startsWith("Build a hut")) hut++
                    }
                    for (const it of root.find(choices, o => o.fits === false && o.whole !== undefined && shown(o), [])) {
                        const cost = root.find(it, o => o.visible && String(o.text).startsWith("It costs "), [])
                        verify(cost.length === 1, side + " " + n + ": the build " + it.whole + " has its cost on a line below")
                        costBelow++
                    }
                }
                page.selKind = ""; page.selI = -1
            }
            console.log(side + ": " + checked + " buttons inside the choices box, " + hut + " hut buttons, " + costBelow + " builds with the cost below")
            verify(hut > 0, side + ": no hut button was checked")
        }
        // The season wheel's hand stays clear of the season's word it points at: the word's ink (drawn with the word
        // and without it) lies at least 2 px from the hand's stroke.
        function wheelHand(side) {
            const wheel = root.find(page, o => o.look !== undefined && o.d !== undefined && o.season !== undefined, [])[0]
            verify(!!wheel, "the season wheel")
            for (const n of ["start", "summer", "autumn", "winter"]) {
                show(n); wait(300)
                const q = wheel.season, d = wheel.d, word = page.seasonShort[q]
                const lab = root.find(wheel, o => o.text === word, [])[0]
                verify(!!lab, "the word " + word)
                lab.visible = false; wait(100)
                const bare = grabImage(root)
                lab.visible = true; wait(100)
                const im = grabImage(root)
                const o = wheel.mapToItem(root, 0, 0), cx = o.x + d / 2, cy = o.y + d / 2, r = d / 2 - 3
                const am = -Math.PI / 2 + (q + 0.5) * Math.PI / 2, len = r * wheel.hand, lw = Math.max(4, d * 0.04)
                const ux = Math.cos(am), uy = Math.sin(am)
                const dark = (img, x, y) => { const c = img.pixel(x, y); return (c.r + c.g + c.b) / 3 < 0.5 }
                const p = lab.mapToItem(root, 0, 0)
                let gap = 1e9
                for (let y = Math.floor(p.y) - 2; y <= p.y + lab.height + 2; y++)
                    for (let x = Math.floor(p.x) - 2; x <= p.x + lab.width + 2; x++) {
                        if (!dark(im, x, y) || dark(bare, x, y)) continue // not the word's own ink
                        const t = Math.max(0, Math.min(len, (x + 0.5 - cx) * ux + (y + 0.5 - cy) * uy))
                        gap = Math.min(gap, Math.hypot(x + 0.5 - cx - t * ux, y + 0.5 - cy - t * uy) - lw / 2)
                    }
                console.log(side + " " + n + ": the hand is " + gap.toFixed(1) + " px from the word " + word)
                verify(gap >= 2, side + " " + n + ": the hand touches the word " + word + " (" + gap.toFixed(1) + " px)")
            }
        }
        function shoot(side) {
            for (const colour of [true, false]) {
                Prefs.colour = colour
                for (const n of root.names) {
                    if (!colour && n !== "autumn" && n !== "linked0") continue
                    fake.view = root.viewOf(n)
                    if (n === "boat") { const e = page.v.events.find(x => x.kind === "boat"); if (e) page.choose("edge", e.tile) }
                    if (n === "autumn") { const t = page.tiles.findIndex(x => x.warn); if (t >= 0) page.choose("tile", t) }
                    const ends = n === "end" || n === "sameEnd"
                    wait(ends ? 900 : 600) // the end card waits 700 ms for the helper's word
                    const tag = "/shots/delta-" + side + "-" + n + (colour ? "" : "-nocolour")
                    try { grabImage(root).save(tag + ".png") } catch (e) { }
                    if (ends && colour) {
                        const card = root.find(page, o => o.winWord !== undefined && o.looked !== undefined, [])[0]
                        verify(!!card && card.visible, "the end card shows")
                        card.looked = true; wait(100)
                        try { grabImage(root).save(tag + "-looked.png") } catch (e) { }
                        card.looked = false
                    }
                    page.selKind = ""; page.selI = -1
                    root.closeNote()
                }
            }
            Prefs.colour = true
            show("start"); wait(30); page.openTold = false; offerSheetShot(side)
        }
        function offerSheetShot(side) {
            show("summer"); wait(30)
            const sheet = root.find(page, o => o.title !== undefined && String(o.title).startsWith("An offer"), [])[0]
            verify(!!sheet, "the offer sheet")
            sheet.openNew()
            const held = sheet.mine.goods
            const k = [0, 1, 2, 3].find(i => held[i] > 0), w = [0, 1, 2, 3].find(i => held[i] === 0)
            verify(k !== undefined && w !== undefined, "the summer fixture holds one good and lacks another")
            sheet.add("give", w, 1)
            compare(sheet.give[w], 0, "the sheet never gives a good the seat does not hold")
            verify(!sheet.okToSend, "an empty offer can not be sent")
            sheet.add("give", k, 1); sheet.add("want", w, 2)
            verify(sheet.okToSend, "1 held good for 2 of another can be sent")
            wait(600)
            try { grabImage(root).save("/shots/delta-" + side + "-offersheet.png") } catch (e) { }
            sheet.close()
        }
        // Colour off, a tile the next flood takes, chosen and not: its wave mark shows (ink and paper in the mark's
        // pixel row, the ink in runs) and so does its heavy frame (ink at its side).
        function warnMark(side) {
            Prefs.colour = false
            for (const chosen of [false, true]) {
                show("autumn")
                const t = page.tiles.findIndex(x => x.warn)
                verify(t >= 0, "a tile the next flood takes")
                if (chosen) page.choose("tile", t)
                wait(300)
                const im = grabImage(root), R = page.rad, cx = page.tcx(t), cy = page.tcy(t)
                const dark = (x, y) => { const c = im.pixel(Math.round(x), Math.round(y)); return (c.r + c.g + c.b) / 3 < 80 / 255 }
                const white = (x, y) => { const c = im.pixel(Math.round(x), Math.round(y)); return c.r >= 250 / 255 && c.g >= 250 / 255 && c.b >= 250 / 255 }
                const y = cy - page.warnWaveY * R
                let ink = 0, paper = 0, runs = 0, n = 0, was = false
                for (let x = cx - 0.3 * R; x <= cx + 0.3 * R; x += 1) {
                    const d = dark(x, y)
                    n++; if (d) ink++; if (white(x, y)) paper++
                    if (d && !was) runs++
                    was = d
                }
                const what = side + (chosen ? ", chosen" : "") + ": the wave mark's row has " + ink + " ink, " + paper + " paper of " + n + " px in " + runs + " runs"
                console.log(what)
                verify(ink > 0 && paper >= 0.3 * n && runs >= 4, what)
                verify(dark(cx + 0.84 * R * Math.cos(Math.PI / 6), cy), side + ": the heavy frame shows")
                page.selKind = ""; page.selI = -1
            }
            Prefs.colour = true
        }
        function each(side) { layout(side); taps(side); texts(side); build(side); fit(side); wheelHand(side); warnMark(side); shoot(side) }

        function test_upright() {
            fake.landscape = false; root.width = 1620; root.height = 2160; wait(50)
            each("upright")
        }
        function test_side() {
            fake.landscape = true; root.width = 2160; root.height = 1620; wait(50)
            each("side")
            fake.landscape = false; root.width = 1620; root.height = 2160
        }
    }
}
