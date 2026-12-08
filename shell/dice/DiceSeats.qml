import QtQuick
import ".."

// The seats of a new dice game, inside the page's WhoSheet (cards off, as Harbour market): how many play, then
// for each seat its colour and who plays it. A tap on who goes A person, The tablet at level 1, 2, 3 (Gentle, Fair, Strong), and for the
// second seat The other tablet, then A person again. With the other tablet the game goes through the room
// (kit/duo): two people, one on each tablet, so the seats stay at two and the first is This tablet.
Column {
    id: ds
    property var app
    readonly property real u: app.u
    property int min: 2
    property int max: 4
    property bool twoTablets: true    // the game can go to the other tablet
    property var current: []          // the players of the game on screen
    property var list: []
    property bool filled: false
    property string diceWay: "tablet"  // the dice the sheet has chosen: "real" or "tablet"
    readonly property bool remote: list.length > 1 && !!list[1].remote
    width: parent ? parent.width : 0
    spacing: Math.round(14 * u)
    Component.onCompleted: Levels.top = Math.max(Levels.top, 3) // three levels: the end card's next one

    // fill sets the seats from the game on screen; rem: the second seat is the other tablet.
    function fill(rem) {
        const cur = (current || []).map(s => ({ colour: s.colour, tablet: s.tablet, level: s.level, remote: false }))
        let ps = cur.length >= min ? cur : [{ colour: 0, tablet: false, level: 0, remote: false }, { colour: 1, tablet: true, level: 2, remote: false }]
        if (rem && twoTablets) {
            ps = ps.slice(0, 2)
            while (ps.length < 2) ps.push({ colour: freeColour(ps, -1, 0), tablet: false, level: 0, remote: false })
            ps[0].tablet = false; ps[0].level = 0
            ps[1].tablet = false; ps[1].level = 0; ps[1].remote = true
        }
        list = ps
    }
    // The sheet opens: on the game on screen, or on the way a tap on the list chose.
    function opening(w) { if (!filled) fill(w === "tablets"); filled = false }
    function players() { return list.map(p => ({ colour: p.colour, tablet: p.tablet, level: p.tablet ? p.level : 0 })) }
    function setCount(n) {
        const ps = list.slice(0, n)
        while (ps.length < n) ps.push({ colour: freeColour(ps, -1, ps.length), tablet: true, level: 2, remote: false })
        list = ps
    }
    function freeColour(ps, skip, from) {
        for (let k = 0; k < 6; k++) {
            const c = (from + k) % 6
            if (!ps.some((p, i) => i !== skip && p.colour === c)) return c
        }
        return from
    }
    function change(i, what) {
        const ps = list.map(p => Object.assign({}, p)), p = ps[i]
        if (what === "colour") p.colour = freeColour(ps, i, p.colour + 1)
        else if (p.remote) { p.remote = false; p.tablet = false; p.level = 0 }
        else if (!p.tablet) { p.tablet = true; p.level = 1 }
        else if (p.level < 3) p.level++
        else if (i === 1 && twoTablets && ps.length === 2 && !ps[0].tablet) { p.tablet = false; p.level = 0; p.remote = true }
        else { p.tablet = false; p.level = 0 }
        list = ps
    }
    function whoText(i, p) {
        if (remote && i === 0) return "This tablet"
        if (p.remote) return "The other tablet"
        return p.tablet ? "The tablet, " + Levels.seat(p.level, 3) : "A person"
    }

    Choice {
        width: parent.width; u: ds.u; title: "Players"
        visible: !ds.remote
        value: ds.list.length
        options: [[1, "Alone"], [2, "2"], [3, "3"], [4, "4"]].filter(o => o[0] >= ds.min && o[0] <= ds.max)
        onValueChanged: if (value !== ds.list.length) ds.setCount(value)
    }
    Repeater {
        id: seatRep; readonly property var items: ds.list
        model: items.length
        Row {
            id: seatRow; readonly property var seat: seatRep.items[index] || ({ colour: 0 }) // a row about to go may read past the end
            spacing: Math.round(14 * ds.u)
            Rectangle {
                width: Math.round(400 * ds.u); height: Math.round(Theme.touch * ds.u)
                radius: Math.round(10 * ds.u); antialiasing: true
                border.width: Theme.line * 2 - 1; border.color: Theme.ink
                color: colTap.pressed ? Theme.pressed : Theme.paper
                Piece {
                    x: Math.round(10 * ds.u); anchors.verticalCenter: parent.verticalCenter
                    size: Math.round(80 * ds.u); seat: seatRow.seat.colour; pressed: colTap.pressed
                }
                Label {
                    x: Math.round(104 * ds.u); anchors.verticalCenter: parent.verticalCenter
                    width: parent.width - x - Math.round(10 * ds.u); elide: Text.ElideRight
                    font.pixelSize: Math.round(Theme.body * ds.u); font.bold: true
                    color: colTap.pressed ? Theme.paper : Theme.ink
                    text: Theme.seatColourNames[seatRow.seat.colour] + " " + Theme.seatSignNames[seatRow.seat.colour].toLowerCase()
                }
                MouseArea { id: colTap; anchors.fill: parent; onClicked: ds.change(index, "colour") }
            }
            Btn {
                u: ds.u; quiet: true; width: Math.round(520 * ds.u)
                enabled: !(ds.remote && index === 0)
                text: ds.whoText(index, seatRow.seat); onClicked: ds.change(index, "who")
            }
        }
    }
    Label {
        width: parent.width; wrapMode: Text.Wrap
        font.pixelSize: Math.round(Theme.small * ds.u)
        text: ds.remote ? (ds.diceWay === "real" ? "Each of you plays on an own tablet. With real dice each of you types your own throw, and the room cannot check it."
                : "Each of you plays on an own tablet. The room rolls the dice and checks every move.")
            : "Tap who plays a seat. Level 1 is for children, level 3 plays as well as it can."
    }
}
