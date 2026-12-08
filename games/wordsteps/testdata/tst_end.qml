import QtQuick
import QtTest
import "../../../shell"
import ".."

// The end of Word steps when a ladder beat the way the tablet shows. The tablet's way leaves out the words of
// games/wordlists/rude.txt, so a player who typed one can finish in fewer steps. No text on the page may then
// call the tablet's way the shortest. The words here are ordinary words; only the counts matter.
// It lies in testdata/ so the app does not take it in; run it with tools/qml-test.sh games/wordsteps/testdata/tst_end.qml.
Item {
    id: root
    width: 1620; height: 2160

    QtObject {
        id: fake
        property real u: 1
        property bool landscape: false
        property string gameId: "wordsteps"
        property bool busy: false
        property string noticeText: ""
        property var hall: ({ name: "", asked: null, want: "" })
        property var records: ({ evenings: [], pair: ["", ""] })
        property var room: ({ address: "", start: false })
        property string startWay: ""
        property bool togetherLive: false
        property var endInfo: null
        property int nextLevel: 0
        property var view: null
        function waysOf(g) { return ["tablet", "tablets"] }
        function partnersFor(g) { return [] }
        property var others: []
        function act(m) { }
        function notice(t, ok) { }
        function newGame(m) { }
        function play(a, b, c) { }
        function ended(m) { }
        function lobby(m) { }
        function back() { }
        function tonight(m) { }
        function askPair() { }
    }

    Page { id: page; app: fake; anchors.fill: parent }

    TestCase {
        name: "WordStepsEnd"
        when: windowShown

        function texts(item, out) {
            if (!item.visible) return out
            if (item.text !== undefined && typeof item.text === "string" && item.text !== "") out.push(item.text)
            if (item.title !== undefined && typeof item.title === "string" && item.title !== "") out.push(item.title)
            for (let i = 0; i < item.children.length; i++) texts(item.children[i], out)
            return out
        }

        function view(steps, theirs) {
            return { lang: "en", len: 4, mode: theirs ? "linked" : "alone", date: "", start: "cold", goal: "warm",
                steps: steps, done: true, ended: true, over: true, short: 4,
                way: ["cold", "cord", "card", "ward", "warm"], other: theirs ? "done" : "", theirs: theirs || [],
                result: theirs ? "loss" : "win", again: false, theyAgain: false, link: null, maxSteps: 6 }
        }

        function check(v, what) {
            fake.view = v
            waitForRendering(root)
            const all = texts(page, []).join(" | ")
            verify(all.indexOf("hortest") < 0, what + ": no text calls the tablet's way the shortest: " + all)
            return all
        }

        function test_alone_shorter() {
            const all = check(view(["wold", "word", "warm"]), "alone, three steps against four")
            verify(all.indexOf("shorter") >= 0, "the page says the player's way is shorter: " + all)
        }

        function test_two_theirs_shorter() {
            check(view(["cord", "card", "ward", "warm"], ["wold", "word", "warm"]), "two tablets, theirs shorter")
        }

        function test_alone_same() {
            const all = check(view(["cord", "card", "ward", "warm"]), "alone, as long as the tablet's way")
            verify(all.indexOf("4 steps") >= 0, "the tablet's count shows: " + all)
        }
    }
}
