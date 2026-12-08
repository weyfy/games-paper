import QtQuick
import QtTest
import "../../../shell"
import "../../../tools/qmltest"
import ".."

// A tap on the list that chose a way (Two tablets from the Together tab) opens Code breaker on a finished match:
// the end card comes first, the New match sheet only after Again. A match still going opens the sheet at once,
// as before. Without a chosen way Again plays again as before.
// Run: tools/qml-test.sh games/codebreaker/testdata/tst_endfirst.qml
Item {
    id: root
    width: 1620; height: 2160

    FakeApp { id: fake; gameId: "codebreaker" }
    Component { id: pageC; Page { anchors.fill: parent } }
    property var page: null

    readonly property var over: ({ mode: "tablet", level: 2, role: "break", phase: "over", code: "ABCD",
        rows: [{ guess: "ABCD", exact: 4, near: 0 }], tries: 10, cracked: true, myCode: false, round: 1, rounds: 1,
        me: 1, they: 0, result: "win", again: false, theyAgain: false, status: "Found in 1 try." })
    readonly property var playing: ({ mode: "tablet", level: 2, role: "break", phase: "break", code: "",
        rows: [], tries: 10, cracked: false, myCode: false, round: 1, rounds: 1, me: 0, they: 0, result: "",
        again: false, theyAgain: false, status: "Find the code." })

    function find(item, pred) {
        if (!item) return null
        if (pred(item)) return item
        for (let i = 0; i < item.children.length; i++) {
            const f = find(item.children[i], pred)
            if (f) return f
        }
        return null
    }
    function sheet() { return find(page, o => o.title === "New match" && o.shown !== undefined) }
    function endCard() { return find(page, o => o.winWord !== undefined && o.lossWord !== undefined) }
    function again() { return find(endCard(), o => o.text === "Again" && o.strong !== undefined) }
    // Opens the page the way the list does: startWay first, then the page, then the saved game's view.
    function openWith(way, v) {
        if (page) { page.destroy(); page = null }
        fake.view = null; fake.acts = []; fake.news = 0; fake.endInfo = null; fake.nextLevel = 0
        fake.startWay = way
        page = pageC.createObject(root, { app: fake })
        fake.view = v
    }

    TestCase {
        name: "CodebreakerEndFirst"
        when: windowShown

        function test_aOverShowsTheEndFirst() {
            openWith("tablets", root.over)
            tryCompare(root.endCard(), "visible", true, 3000, "the end card shows")
            wait(800)
            compare(root.sheet().shown, false, "the New match sheet opened over the end of the match")
            mouseClick(root.again())
            tryCompare(root.sheet(), "shown", true, 3000, "Again opens the New match sheet")
            compare(root.sheet().way, "tablets", "the sheet opens on the way the list chose")
            compare(fake.acts.length, 0, "Again played again instead: " + fake.acts)
        }
        function test_bPlayingOpensTheSheet() {
            openWith("tablets", root.playing)
            tryCompare(root.sheet(), "shown", true, 3000, "a match still going opens the sheet at once")
            compare(root.sheet().way, "tablets")
        }
        function test_cNoWayAgainPlaysAgain() {
            openWith("", root.over)
            tryCompare(root.endCard(), "visible", true, 3000)
            mouseClick(root.again())
            compare(fake.acts, ['{"again":true}'], "Again without a chosen way plays again")
            compare(root.sheet().shown, false)
        }
        function test_dNewMatchForgetsTheWay() {
            openWith("tablets", root.over)
            tryCompare(root.endCard(), "visible", true, 3000)
            fake.view = root.playing // a new match began another way (the bar's New)
            fake.view = root.over
            tryCompare(root.endCard(), "visible", true, 3000)
            mouseClick(root.again())
            compare(fake.acts, ['{"again":true}'], "the old way came back after a new match")
            compare(root.sheet().shown, false)
        }
        // Pictures (tools/qml-test.sh with GAMESPAPER_QMLTEST_SHOTS): the end first, then the sheet; upright and on its side.
        function test_eShots() {
            for (const side of ["upright", "side"]) {
                fake.landscape = side === "side"
                root.width = side === "side" ? 2160 : 1620; root.height = side === "side" ? 1620 : 2160
                openWith("tablets", root.over)
                tryCompare(root.endCard(), "visible", true, 3000)
                wait(300)
                try { grabImage(root).save("/shots/codebreaker-endfirst-" + side + "-1-end.png") } catch (e) { }
                mouseClick(root.again())
                tryCompare(root.sheet(), "shown", true, 3000)
                wait(300)
                try { grabImage(root).save("/shots/codebreaker-endfirst-" + side + "-2-sheet.png") } catch (e) { }
            }
            fake.landscape = false; root.width = 1620; root.height = 2160
        }
    }
}
