import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."
import "view.js" as V

// Isles' status line (the bar's second line: the last line of play) holds the longest line of each kind whole, in
// at most two lines, upright and on its side, with colour on and off; the map does not move when the line takes
// a second line; a hit in the battle box is a black die. The view is the rules' own (testdata/view.js, made by TestPageView); only its last log line and
// the seats' colours change here.
// Run: GAMESPAPER_QMLTEST_SHOTS=dir tools/qml-test.sh games/conquest/testdata/tst_status.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "conquest" }
    Page { id: page; app: fake; anchors.fill: parent }

    // The longest line of each kind the rules write (conquest.go, ai.go), with the longest region names.
    readonly property var lines: [
        "{0} attacked Strand from Marsh, 3 dice against 2. {0} lost 2, {1} lost 2.",
        "{0} took Strand from {1}, 3 dice against 2. {1} lost 2.",
        "Round 12. {0} gets 14 armies.",
        "{0} placed 12 armies on 6 regions.",
        "{0} placed 9 armies: 5 on Strand, 4 on Marsh.",
        "{0} threw 12 times, lost 9 and took 14 armies, and took 4 regions.",
        "{0} threw 12 times, lost 9 and took 14 armies, and took Strand and Marsh.",
        "{0} moved 14 armies from Strand to Marsh.",
        "The last tide. {0} holds the most regions and wins.",
        "{0} holds 3 whole isles and wins.",
        "{0} has no region left and is out.",
        "{0} placed 12 armies on Strand. 14 armies left.",
        "{0} holds every region left and wins.",
        "The last tide. The top seats hold as many regions and armies: a tie.",
        "{0} ends the turn."
    ]

    function find(item, pred) {
        if (!item) return null
        if (pred(item)) return item
        for (let i = 0; i < item.children.length; i++) {
            const f = find(item.children[i], pred)
            if (f) return f
        }
        return null
    }
    function viewWith(line) {
        const v = JSON.parse(JSON.stringify(V.battle))
        v.log = v.log.slice(0, -1).concat([line])
        v.players[0].colour = 2 // the longest seat names: Green, and Diamond with colour off
        v.players[1].colour = 3 // Violet
        return v
    }

    TestCase {
        name: "IslesStatus"
        when: windowShown

        function status(text) { return root.find(page, o => o.maximumLineCount === 2 && o.lineCount !== undefined && o.text === text) }
        function check(side, colour) {
            Prefs.colour = colour
            fake.view = root.viewWith("{0} moved 1 army from Oak to Elm.")
            wait(50)
            const mapY = page.mapBox.y, regionY = page.cy(0)
            const one = status(page.say(fake.view.log[fake.view.log.length - 1]))
            verify(one && one.lineCount === 1, side + ": a short line takes one line")
            const top = one.mapToItem(root, 0, 0).y
            for (const line of root.lines) {
                fake.view = root.viewWith(line)
                wait(20)
                const said = page.say(line)
                const s = status(said)
                verify(s && s.visible, side + ": the status shows " + said)
                const p = s.mapToItem(root, 0, 0)
                console.log(side + (colour ? " colour" : " no colour") + ": " + s.lineCount + " lines, " + s.width + " px: " + said)
                verify(s.lineCount <= 2 && !s.truncated, side + ": the line is cut: " + said)
                verify(p.y >= 0 && p.y + s.height <= page.mapBox.y, side + ": the status runs into the map: " + said)
                compare(page.mapBox.y, mapY, side + ": the map moved with " + said)
                compare(page.cy(0), regionY, side + ": the regions moved with " + said)
            }
        }
        function shoot(name, line) {
            fake.view = root.viewWith(line)
            wait(600) // a changed place is black for 300 ms first (shell/Clean.qml)
            try { grabImage(root).save("/shots/" + name + ".png") } catch (e) { }
        }
        // The battle box: a hit (4, 5 or 6) is a black die, a colour no seat has, with colour on and off.
        function dice(item, out) {
            if (item.pips !== undefined && item.value !== undefined) out.push(item)
            for (let i = 0; i < item.children.length; i++) dice(item.children[i], out)
            return out
        }
        function test_hit() {
            for (const colour of [true, false]) {
                Prefs.colour = colour
                fake.view = root.viewWith(root.lines[0])
                wait(50)
                const ds = dice(page, []).filter(d => d.visible && d.value > 0)
                compare(ds.length, 5, "the battle shows its five dice")
                for (const d of ds) {
                    const hit = d.value >= 4
                    verify(Qt.colorEqual(d.color, hit ? Theme.ink : Theme.paper), (colour ? "colour" : "no colour") + ": die " + d.value
                        + (hit ? " is a hit: black" : " is no hit: paper"))
                    for (let s = 0; s < 6; s++) if (hit) verify(!Qt.colorEqual(d.color, Theme.seatColour(s)), "a hit has the colour of seat " + s)
                }
            }
            Prefs.colour = true
        }
        function test_upright() {
            fake.landscape = false; root.width = 1620; root.height = 2160
            check("upright", true)
            check("upright", false)
            Prefs.colour = true
            shoot("isles-status-upright-1-short", "{0} moved 1 army from Oak to Elm.")
            shoot("isles-status-upright-2-long", root.lines[0])
            Prefs.colour = false
            shoot("isles-status-upright-3-no-colour", root.lines[0])
            Prefs.colour = true
        }
        function test_side() {
            fake.landscape = true; root.width = 2160; root.height = 1620
            check("side", true)
            check("side", false)
            Prefs.colour = true
            shoot("isles-status-side-1-short", "{0} moved 1 army from Oak to Elm.")
            shoot("isles-status-side-2-long", root.lines[0])
            Prefs.colour = false
            shoot("isles-status-side-3-no-colour", root.lines[0])
            Prefs.colour = true
            fake.landscape = false; root.width = 1620; root.height = 2160
        }
    }
}
