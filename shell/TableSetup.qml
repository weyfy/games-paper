import QtQuick

// The set-up sheet of a table game: how many players, and for each one the colour with its sign, the side of
// the tablet, and who plays: a person or the tablet (with a level). Then the dice: real dice or the tablet
// rolls. A game puts its own Choice rows inside; they show below. `seats` holds the result for newGame.
Sheet {
    id: s
    title: "New game"
    pic: app ? app.gameId : ""
    property int minPlayers: 2
    property int maxPlayers: 4
    property int perSide: 1      // players at one side at most
    property bool levels: true   // a tablet seat has a level
    property bool dice: true     // show the dice setting
    property var current: null   // the players of the running game
    property string currentDice: "real"
    property var seats: []
    property string diceValue: "real"
    readonly property var sideNames: ({ near: "Bottom", left: "Left", far: "Top", right: "Right" })
    readonly property var sideOrder: ["near", "left", "far", "right"]

    function openWith(players, diceMode) {
        current = players; currentDice = diceMode || "real"
        reset(); open()
    }
    function reset() {
        const ps = (current || []).map(p => ({ side: p.side, colour: p.colour, tablet: !!p.tablet, level: p.level || 0 }))
        seats = ps.length >= minPlayers ? ps : []
        if (seats.length === 0) setCount(minPlayers)
        diceValue = currentDice
        diceChoice.value = currentDice
        countChoice.value = seats.length
    }
    function freeSide(list, skip) {
        const order = ["near", "far", "left", "right"]
        for (let pass = 1; pass <= perSide; pass++)
            for (const side of order)
                if (list.filter((p, i) => i !== skip && p.side === side).length < pass) return side
        return "near"
    }
    function freeColour(list, skip, from) {
        for (let k = 1; k <= 6; k++) {
            const c = (from + k) % 6
            if (!list.some((p, i) => i !== skip && p.colour === c)) return c
        }
        return from
    }
    function setCount(n) {
        let ps = seats.slice(0, n)
        while (ps.length < n) {
            const side = freeSide(ps, -1)
            ps.push({ side: side, colour: freeColour(ps, -1, 5), tablet: ps.length > 0, level: ps.length > 0 ? (levels ? 2 : 1) : 0 })
        }
        seats = ps
    }
    function change(i, what) {
        const ps = seats.map(p => Object.assign({}, p))
        const p = ps[i]
        if (what === "colour") p.colour = freeColour(ps, i, p.colour)
        else if (what === "side") {
            let k = sideOrder.indexOf(p.side)
            for (let n = 0; n < 4; n++) {
                k = (k + 1) % 4
                if (ps.filter((q, j) => j !== i && q.side === sideOrder[k]).length < perSide) break
            }
            p.side = sideOrder[k]
        } else {
            // Person, tablet level 1, 2, 3 (Gentle, Fair, Strong), person …
            if (!p.tablet) { p.tablet = true; p.level = 1 }
            else if (levels && p.level < 3) p.level++
            else { p.tablet = false; p.level = 0 }
        }
        seats = ps
    }
    function whoText(p) { return !p.tablet ? "A person" : levels ? "The tablet, " + Levels.seat(p.level, 3) : "The tablet" }
    // The tablet's seats have three levels: the end card offers the next one below the top (shell/Levels.qml).
    Component.onCompleted: if (levels) Levels.top = Math.max(Levels.top, 3)

    Choice {
        id: countChoice
        width: parent.width; u: s.app.u; title: "Players"
        options: { const o = []; for (let n = s.minPlayers; n <= s.maxPlayers; n++) o.push([n, String(n)]); return o }
        onValueChanged: if (value !== s.seats.length && value >= s.minPlayers) s.setCount(value)
    }
    // With five or six players the hint goes, so that the sheet fits on its side too.
    Label {
        visible: s.seats.length <= 4
        width: parent.width; wrapMode: Text.Wrap
        font.pixelSize: Math.round(Theme.small * s.app.u)
        text: "Tap a button to change it: colour and sign, the side of the tablet, who plays."
    }
    Column {
        width: parent.width
        spacing: Math.round((s.seats.length > 4 ? 8 : 14) * s.app.u)
        Repeater {
            id: rep1; readonly property var items: s.seats
            model: items.length
            Row {
                readonly property var modelData: rep1.items[index]
                spacing: Math.round(14 * s.app.u)
                // Colour and sign.
                Rectangle {
                    width: Math.round(400 * s.app.u); height: Math.round(Theme.touch * s.app.u)
                    radius: Math.round(10 * s.app.u); antialiasing: true
                    border.width: Theme.line * 2 - 1; border.color: Theme.ink
                    color: colTap.pressed ? Theme.pressed : Theme.paper
                    Piece {
                        x: Math.round(10 * s.app.u); anchors.verticalCenter: parent.verticalCenter
                        size: Math.round(80 * s.app.u); seat: modelData.colour; pressed: colTap.pressed
                    }
                    Label {
                        x: Math.round(104 * s.app.u); anchors.verticalCenter: parent.verticalCenter
                        width: parent.width - x - Math.round(10 * s.app.u); elide: Text.ElideRight
                        font.pixelSize: Math.round(Theme.body * s.app.u); font.bold: true
                        color: colTap.pressed ? Theme.paper : Theme.ink
                        text: Theme.seatColourNames[modelData.colour] + " " + Theme.seatSignNames[modelData.colour].toLowerCase()
                    }
                    MouseArea { id: colTap; anchors.fill: parent; onClicked: s.change(index, "colour") }
                }
                Btn {
                    u: s.app.u; quiet: true; width: Math.round(210 * s.app.u)
                    text: s.sideNames[modelData.side]; onClicked: s.change(index, "side")
                }
                Btn {
                    u: s.app.u; quiet: true; width: Math.round(420 * s.app.u)
                    text: s.whoText(modelData); onClicked: s.change(index, "who")
                }
            }
        }
    }
    Choice {
        id: diceChoice
        visible: s.dice
        width: parent.width; u: s.app.u; title: "Dice"
        onValueChanged: s.diceValue = value
        options: [["real", "Real dice: tap the number"], ["tablet", "The tablet rolls"]]
    }
}
