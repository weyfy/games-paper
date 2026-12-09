import QtQuick
import "../../shell"
import "../../shell/cards"

// Mystery cards: the seats at the top (who is on turn, lanterns, the brig), the last turns in words, then the note
// sheet: a row per card, a column per seat, counted from me. Upright the sheet stands in two blocks (crew and
// ship parts, then the things), on its side in three; beside the things lie my cards and the open card.
// A question: tap two or three card names, a seat at the top, then Ask (with Lantern on to see a card). A final
// answer: one card of each kind, then Answer, and Yes on the card that asks once more. A tap on a cell marks it
// holds, not, maybe or empty; a cell the sheet filled itself is drawn grey and keeps its fact.
// The helper holds every rule and every hidden card; this page draws the view and sends taps.
CardTable {
    id: t
    gameId: "mystery"
    title: "Mystery cards"
    levelNote: "Gentle asks loosely and forgets now and then. Fair keeps every fact and asks the most open seat. Strong weighs every possible deal and names the answer as soon as it is sure."
    showHand: false
    showThem: false
    readonly property var vv: v || ({})
    readonly property bool over: vv.phase === "over"
    readonly property int places: vv.places === 3 ? 3 : 4
    readonly property var players: vv.players || []
    readonly property var names: vv.names || []
    readonly property var mine: vv.mine || []
    readonly property var openCards: vv.open || []
    readonly property var sheet: vv.sheet || []
    readonly property var canShow: vv.canShow || []
    readonly property var lastQ: vv.last || null
    readonly property bool canAsk: canAct && vv.step === "ask"
    readonly property bool showing: canAct && vv.step === "show"
    readonly property int myLanterns: players.length > 0 ? players[0].lanterns || 0 : 0
    readonly property var firsts: [0, 5, 11, 19]
    readonly property var kindWords: ["Who", "Where", "In what"]
    function kindOf(c) { return c < 5 ? 0 : c < 11 ? 1 : 2 }
    function kindKey(c) { return ["who", "where", "what"][kindOf(c)] }
    function cardName(c) { return names[c] || "" }
    function seatName(rel) { return players[rel] ? t.say(players[rel].name) : "" }

    // The question being put together: the picked cards, the asked seat (from me), the lantern.
    property var picked: []
    property int target: -1
    property bool lantern: false
    property bool confirming: false
    readonly property bool oneOfEach: picked.length === 3 && kindOf(picked[0]) !== kindOf(picked[1])
        && kindOf(picked[1]) !== kindOf(picked[2]) && kindOf(picked[0]) !== kindOf(picked[2])
    onVChanged: {
        if (!canAsk) { picked = []; target = -1; lantern = false; confirming = false }
        else if (target >= places) target = -1
    }
    function pick(c) {
        if (showing) {
            if (canShow.indexOf(c) >= 0) app.act({ show: c })
            else app.notice("Show one of the named cards you hold: " + canShow.map(cardName).join(", ") + ".")
            return
        }
        if (!canAsk) return
        const i = picked.indexOf(c)
        if (i >= 0) { const p = picked.slice(); p.splice(i, 1); picked = p; return }
        if (picked.length >= 3) { app.notice("Three cards at most. Tap a picked card to drop it."); return }
        picked = picked.concat([c])
    }
    function sorted() { return picked.slice().sort((a, b) => a - b) }
    // Lantern stands whenever a question can be asked with one, also beside Answer; Ask sends what it shows.
    readonly property bool lanternShown: canAsk && myLanterns > 0 && picked.length >= 2
    function askNow() {
        if (picked.length < 2) { app.notice("Tap two or three card names first."); return }
        if (target < 1) { app.notice("Tap the seat to ask, at the top."); return }
        app.act({ ask: sorted(), to: target, lantern: lantern && lanternShown })
    }
    function answerNow() {
        if (!oneOfEach) { app.notice("An answer is one card of each kind: who, where, in what."); return }
        confirming = true
    }
    function answerCards() { return sorted() }
    // an answer as a list of its three cards, who, where, in what: "Cook · Galley · Kettle"
    function answerText(cs) {
        if (cs.length !== 3) return ""
        return cs.map(cardName).join(" · ")
    }
    function tapCell(c, rel) {
        const x = sheet[c] ? sheet[c][rel] : 0
        if (openCards.indexOf(c) >= 0) { app.notice(cardName(c) + " lies open: nobody holds it."); return }
        if (x >= 4) { app.notice("The sheet filled this in: it is sure. Turn Fill off to mark by hand."); return }
        app.act({ mark: [c, rel, (x + 1) % 4] })
    }

    myText: canAsk ? (picked.length === 0 ? "Tap 2 or 3 cards" : picked.map(cardName).join(", ") + (target > 0 ? " to " + seatName(target) : ""))
        : showing ? "Tap the card you show" : ""
    endText: vv.status ? t.say(vv.status) : ""

    actions: [
        Btn { u: t.u; text: "Lantern"; quiet: !t.lantern; on: t.lantern; visible: t.lanternShown; onClicked: t.lantern = !t.lantern },
        Btn { u: t.u; text: "Ask"; strong: t.picked.length >= 2 && t.target > 0; visible: t.canAsk && t.picked.length >= 2; onClicked: t.askNow() },
        Btn { u: t.u; text: "Answer"; strong: t.oneOfEach && t.target < 1; visible: t.canAsk && t.oneOfEach; onClicked: t.answerNow() },
        Btn { u: t.u; quiet: true; text: "Clear"; visible: t.canAsk && t.picked.length > 0; onClicked: { t.picked = []; t.target = -1; t.lantern = false } },
        // the switch "the sheet fills itself", while no question is being put together
        Btn { u: t.u; quiet: !t.vv.fill; on: t.vv.fill === true; text: t.vv.fill ? "Fill: on" : "Fill: off"; visible: !t.over && t.picked.length === 0 && !t.showing; onClicked: t.app.act({ fill: !t.vv.fill }) }
    ]

    sheetExtra: [
        Choice {
            id: placesC; width: parent ? parent.width : 0; u: t.u; title: "Seats at the table"
            value: 4
            options: [[4, "Four"], [3, "Three"]]
        },
        Choice {
            id: fillC; width: parent ? parent.width : 0; u: t.u; title: "The sheet"
            value: "level"
            options: [["level", "As the level says"], ["on", "Fills itself"], ["off", "By hand"]]
        }
    ]
    options: function () {
        const o = { places: placesC.value }
        if (fillC.value !== "level") o.fill = fillC.value === "on"
        return o
    }

    Item {
        id: table
        anchors.fill: parent
        readonly property int gap: Math.round(20 * t.u)
        readonly property int small: Math.round(Theme.small * t.u)
        readonly property int body: Math.round(Theme.body * t.u)
        readonly property int seatH: Math.round((t.land ? 112 : 128) * t.u)
        readonly property int lineH: Math.round(40 * t.u)
        readonly property int nLines: t.places // a whole round: every turn since my own
        readonly property int linesH: nLines * lineH
        readonly property int sheetY: seatH + gap + linesH + gap
        readonly property int sheetH: Math.max(0, height - sheetY)
        // The blocks of the sheet: upright crew and ship parts, then the things; on its side one block per kind.
        readonly property int nBlocks: t.land ? 3 : 2
        readonly property int blockW: Math.floor((width - (nBlocks - 1) * gap) / nBlocks)
        // The tallest block in rows: a head row, half a row for each kind's title, and the cards.
        readonly property real rowsUp: t.land ? 1 + 0.5 + 8 : 1 + 2 * 0.5 + 11
        readonly property int cell: Math.floor(Math.min(Theme.touch * t.u, sheetH / rowsUp, (blockW - 240 * t.u) / t.places))
        readonly property int kindH: Math.round(cell * 0.5)
        readonly property int nameW: blockW - t.places * cell

        // The seats: name, lanterns, the brig or out; a heavy frame on the seat on turn. In my turn a tap asks it.
        Row {
            id: seatRow
            width: parent.width; height: table.seatH
            spacing: table.gap
            Repeater {
                model: t.places
                Rectangle {
                    id: seatBox
                    objectName: "seat"
                    readonly property var p: t.players[index] || ({})
                    readonly property bool chosen: t.target === index && index > 0
                    width: Math.floor((seatRow.width - (t.places - 1) * table.gap) / t.places); height: seatRow.height
                    radius: Math.round(12 * t.u); antialiasing: true
                    color: chosen ? Theme.selectFill : index === 0 ? Theme.player1Fill : Theme.paper
                    border.width: p.turn || chosen ? Theme.outline * 2 : Theme.outline
                    border.color: chosen ? Theme.select : Theme.ink
                    Column {
                        anchors.fill: parent; anchors.margins: Math.round(12 * t.u)
                        spacing: Math.round(4 * t.u)
                        Label {
                            width: parent.width; elide: Text.ElideRight
                            font.bold: true; font.pixelSize: table.body
                            text: (seatBox.p.turn ? "▶ " : "") + t.say(seatBox.p.name || "")
                        }
                        Label {
                            width: parent.width; elide: Text.ElideRight
                            font.pixelSize: table.small
                            text: seatBox.p.out ? "Out" : seatBox.p.won ? "Found it"
                                : (seatBox.p.lanterns || 0) + (seatBox.p.lanterns === 1 ? " lantern" : " lanterns")
                                  + (seatBox.p.brig > 0 ? ", brig " + seatBox.p.brig : "")
                        }
                    }
                    Clean { look: seatBox.border.width + " " + seatBox.color }
                    MouseArea {
                        anchors.fill: parent
                        onClicked: {
                            if (!t.canAsk || index === 0) return
                            t.target = t.target === index ? -1 : index
                        }
                    }
                }
            }
        }

        // The last round in words, the newest last and bold; at the end a line per seat on its sheet.
        Grid {
            id: linesCol
            y: table.seatH + table.gap; width: parent.width; height: table.linesH
            columns: 1
            readonly property var items: t.over ? (t.vv.ends || []).map(e => t.say(e.line)) : (t.vv.lines || []).map(l => t.say(l))
            readonly property int shown: table.nLines
            readonly property int first: t.over ? 0 : Math.max(0, items.length - table.nLines)
            readonly property int itemW: width
            Repeater {
                model: linesCol.shown
                Label {
                    readonly property string modelData: linesCol.items[linesCol.first + index] || ""
                    width: linesCol.itemW; height: table.lineH
                    font.pixelSize: table.small
                    verticalAlignment: Text.AlignVCenter; elide: Text.ElideRight
                    font.bold: !t.over && linesCol.first + index === linesCol.items.length - 1
                    text: modelData
                }
            }
        }

        // The sheet blocks: each a head row with the seats, then per kind its title and its cards.
        Repeater {
            id: blocks
            model: table.nBlocks
            Item {
                id: block
                readonly property var kinds: t.land ? [[0], [1], [2]][index] : [[0, 1], [2]][index]
                readonly property var rows: {
                    const r = []
                    for (const k of kinds) {
                        r.push({ head: k })
                        for (let c = t.firsts[k]; c < t.firsts[k + 1]; c++) r.push({ card: c })
                    }
                    return r
                }
                readonly property int nRows: rows.length
                x: index * (table.blockW + table.gap); y: table.sheetY
                width: table.blockW; height: table.cell + block.used
                readonly property int used: kinds.length * table.kindH + (nRows - kinds.length) * table.cell
                // The head row: the seats' short names, me first.
                Row {
                    x: table.nameW; height: table.cell
                    Repeater {
                        model: t.places
                        Label {
                            width: table.cell; height: table.cell
                            horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
                            font.pixelSize: table.small; font.bold: true
                            text: t.players[index] ? t.players[index].short || "" : ""
                        }
                    }
                }
                Column {
                    y: table.cell
                    Repeater {
                        model: block.nRows
                        Item {
                            id: row
                            readonly property var modelData: block.rows[index]
                            readonly property bool isHead: modelData.head !== undefined
                            readonly property int c: isHead ? -1 : modelData.card
                            readonly property bool openCard: !isHead && t.openCards.indexOf(c) >= 0
                            readonly property bool isPicked: !isHead && t.picked.indexOf(c) >= 0
                            readonly property bool canShowIt: !isHead && t.showing && t.canShow.indexOf(c) >= 0
                            readonly property bool asked: !isHead && !!t.lastQ && t.lastQ.ask.indexOf(c) >= 0
                            width: table.blockW; height: isHead ? table.kindH : table.cell
                            Label {
                                visible: row.isHead
                                anchors.verticalCenter: parent.verticalCenter
                                font.pixelSize: table.small; font.bold: true
                                text: row.isHead ? t.kindWords[row.modelData.head] : ""
                            }
                            // The card's name: a tap picks it for a question, or shows it with a lantern.
                            Rectangle {
                                id: nameBox
                                objectName: "name"
                                visible: !row.isHead
                                width: table.nameW - Math.round(8 * t.u); height: table.cell
                                color: row.isPicked ? Theme.ink : Theme.paper
                                border.width: row.canShowIt ? Theme.outline * 2 : Theme.line
                                border.color: row.canShowIt ? Theme.select : Theme.grey2
                                Rectangle { // the cards of the last question
                                    visible: row.asked
                                    width: Math.round(10 * t.u); height: parent.height; color: row.isPicked ? Theme.paper : Theme.ink
                                }
                                Label {
                                    x: Math.round(22 * t.u); width: parent.width - x - Math.round(8 * t.u); height: parent.height
                                    verticalAlignment: Text.AlignVCenter; elide: Text.ElideRight
                                    font.pixelSize: table.body
                                    font.bold: row.isPicked || t.mine.indexOf(row.c) >= 0
                                    color: row.isPicked ? Theme.paper : row.openCard ? Theme.grey3 : Theme.ink
                                    text: row.isHead ? "" : t.cardName(row.c) + (row.openCard ? " (open)" : "")
                                }
                                Clean { look: row.isPicked + " " + row.canShowIt }
                                MouseArea { anchors.fill: parent; enabled: !row.isHead; onClicked: t.pick(row.c) }
                            }
                            // The cells: one per seat, from me.
                            Row {
                                visible: !row.isHead
                                x: table.nameW
                                Repeater {
                                    model: t.places
                                    Rectangle {
                                        id: cellBox
                                        objectName: "cell"
                                        readonly property int x0: row.isHead || !t.sheet[row.c] ? 0 : t.sheet[row.c][index] || 0
                                        width: table.cell; height: table.cell
                                        color: row.openCard ? Theme.grey1 : Theme.paper
                                        border.width: Theme.line; border.color: Theme.grey3
                                        // holds: a disc; by the sheet itself a grey ring
                                        Rectangle {
                                            visible: cellBox.x0 === 1 || cellBox.x0 === 4
                                            anchors.centerIn: parent
                                            width: Math.round(table.cell * 0.46); height: width; radius: width / 2; antialiasing: true
                                            color: cellBox.x0 === 1 ? Theme.own : Theme.paper
                                            border.width: cellBox.x0 === 4 ? Math.round(7 * t.u) : 0; border.color: Theme.grey3
                                        }
                                        // not: a cross; by the sheet itself thin and grey
                                        Repeater {
                                            model: 2
                                            Rectangle {
                                                visible: cellBox.x0 === 2 || cellBox.x0 === 5
                                                anchors.centerIn: parent
                                                width: Math.round(table.cell * 0.56); height: cellBox.x0 === 2 ? Math.round(8 * t.u) : Math.round(4 * t.u)
                                                rotation: index === 0 ? 45 : -45; antialiasing: true
                                                color: cellBox.x0 === 2 ? Theme.own : Theme.grey3
                                            }
                                        }
                                        Label {
                                            visible: cellBox.x0 === 3
                                            anchors.centerIn: parent
                                            font.pixelSize: table.body; font.bold: true; color: Theme.own
                                            text: "?"
                                        }
                                        Clean { look: String(cellBox.x0) }
                                        MouseArea { anchors.fill: parent; enabled: !row.isHead && !t.over; onClicked: t.tapCell(row.c, index) }
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }

        // My cards and the open card beside the shortest block; at the end the answer in their place.
        Item {
            id: handArea
            readonly property int bi: t.land ? 0 : 1          // under the crew on its side, under the things upright
            readonly property int usedH: table.cell + (t.land ? table.kindH + 5 * table.cell : table.kindH + 8 * table.cell)
            x: bi * (table.blockW + table.gap); y: table.sheetY + usedH + table.gap
            width: table.blockW; height: Math.max(0, table.height - y)
            readonly property var cards: t.over ? (t.vv.key || []) : t.mine.concat(t.openCards)
            readonly property int n: cards.length
            // on its side two rows of three when more than four cards lie there, so each name stands under its picture
            readonly property int cols: Math.max(1, t.land ? (n > 4 ? 3 : n) : 3)
            readonly property int nRows: Math.max(1, Math.ceil(n / cols))
            readonly property int g: Math.round(12 * t.u)
            readonly property int cw: Math.max(0, Math.floor(Math.min((width - (cols - 1) * g) / cols,
                ((height - table.lineH - (nRows - 1) * g) / nRows) / 1.3)))
            Label {
                width: parent.width; height: table.lineH; verticalAlignment: Text.AlignVCenter
                font.pixelSize: table.body; font.bold: true
                text: t.over ? "The answer" : t.openCards.length > 0 ? "Your cards and the open card" : "Your cards"
            }
            Grid {
                y: table.lineH
                columns: handArea.cols; spacing: handArea.g
                Repeater {
                    model: handArea.n
                    Rectangle {
                        id: cardBox
                        objectName: "card"
                        readonly property int modelData: handArea.cards[index]
                        readonly property bool isOpen: !t.over && t.openCards.indexOf(modelData) >= 0
                        readonly property bool canShowIt: t.showing && t.canShow.indexOf(modelData) >= 0
                        width: handArea.cw; height: Math.round(handArea.cw * 1.3)
                        radius: Math.round(10 * t.u); antialiasing: true
                        color: isOpen ? Theme.grey1 : Theme.paper
                        border.width: canShowIt ? Theme.outline * 2 : Theme.outline
                        border.color: canShowIt ? Theme.select : Theme.ink
                        Label {
                            id: kindLabel
                            x: Math.round(8 * t.u); y: Math.round(4 * t.u); width: parent.width - 2 * x
                            font.pixelSize: table.small; elide: Text.ElideRight
                            text: cardBox.isOpen ? "open" : t.kindWords[t.kindOf(cardBox.modelData)].toLowerCase()
                        }
                        // the picture fills the room between the kind and two lines of name, so a name of two
                        // lines stands under it and every card of the hand has a picture of the same size
                        FontMetrics { id: nameMetrics; font: nameLabel.font }
                        Pic {
                            objectName: "cardPic"
                            readonly property int picTop: kindLabel.y + kindLabel.height
                            readonly property int room: cardBox.height - picTop - nameLabel.anchors.bottomMargin
                                - Math.ceil(2 * nameMetrics.height) - Math.round(4 * t.u)
                            kind: t.kindKey(cardBox.modelData)
                            width: Math.max(0, Math.min(Math.round(parent.width * 0.6), room)); height: width
                            x: Math.round((parent.width - width) / 2); y: picTop + Math.round((room - height) / 2)
                        }
                        Label {
                            id: nameLabel
                            objectName: "cardName"
                            anchors.bottom: parent.bottom; anchors.bottomMargin: Math.round(6 * t.u)
                            x: Math.round(6 * t.u); width: parent.width - 2 * x
                            horizontalAlignment: Text.AlignHCenter; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                            font.pixelSize: table.small; font.bold: true
                            text: t.cardName(cardBox.modelData)
                        }
                        Clean { look: String(cardBox.modelData) + " " + cardBox.canShowIt }
                        MouseArea { anchors.fill: parent; onClicked: if (cardBox.canShowIt) t.app.act({ show: cardBox.modelData }) }
                    }
                }
            }
        }

        // The first game: how a question and the sheet work, until Got it.
        Rectangle {
            id: teach
            visible: !!t.vv.teach && !t.over
            x: 0; y: table.sheetY; width: parent.width
            height: teachCol.implicitHeight + 2 * table.gap
            z: 5
            color: Theme.paper; border.width: Theme.outline; border.color: Theme.ink
            radius: Math.round(12 * t.u); antialiasing: true
            MouseArea { anchors.fill: parent } // the sheet under it takes no tap
            Column {
                id: teachCol
                x: table.gap; y: table.gap; width: parent.width - 2 * table.gap
                spacing: Math.round(10 * t.u)
                Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.body; font.bold: true; text: "How to play" }
                Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.body
                    text: "One crew card, one ship part and one thing are hidden. Find all three." }
                Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.body
                    text: "A question: tap two or three card names, tap a seat at the top, then Ask. That seat says how many of them it holds." }
                Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.body
                    text: "With Lantern on, it also shows you one of them. Every seat has two lanterns, counted at the top." }
                Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.body
                    text: "The sheet: a row per card, a column per seat. Tap a cell for holds, not, maybe. Grey marks are sure facts the sheet filled in." }
                Btn { u: t.u; text: "Got it"; strong: true; onClicked: t.app.act({ taught: true }) }
            }
        }

        // Once more before a final answer: a wrong one costs two turns, a second puts the seat out.
        Rectangle {
            id: sure
            visible: t.confirming && t.canAsk
            anchors.centerIn: parent
            width: Math.min(parent.width, Math.round(1100 * t.u)); height: sureCol.implicitHeight + 2 * table.gap * 2
            z: 6
            color: Theme.paper; border.width: Theme.outline * 2; border.color: Theme.ink
            radius: Math.round(16 * t.u); antialiasing: true
            MouseArea { anchors.fill: parent }
            Column {
                id: sureCol
                x: 2 * table.gap; y: 2 * table.gap; width: parent.width - 4 * table.gap
                spacing: Math.round(24 * t.u)
                Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: Math.round(Theme.big * t.u); font.bold: true
                    text: "Are you sure?" }
                Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.body
                    text: "Your answer: " + t.answerText(t.answerCards()) + "." }
                Label { width: parent.width; wrapMode: Text.Wrap; font.pixelSize: table.body
                    text: t.players[0] && t.players[0].wrong > 0 ? "A second wrong answer puts you out."
                        : "A wrong answer is told to all, and you miss your next two turns." }
                Row {
                    spacing: table.gap
                    Btn { u: t.u; text: "Yes, name it"; strong: true; onClicked: { t.confirming = false; t.app.act({ answer: t.answerCards() }) } }
                    Btn { u: t.u; text: "Not yet"; onClicked: t.confirming = false }
                }
            }
        }
    }
}
