import QtQuick
import ".."

// The frame of a card game page for two players: the bar, the other player's strip at the top (only the
// number of their cards, as backs), the game's own middle, a row of the game's buttons, and the own hand at
// the bottom. It also holds the New sheet (shell/WhoSheet.qml: against the tablet, two people on one tablet
// where the game allows it, two tablets, or a code), the card of a linked game that is not playing
// (shell/LinkCard.qml), and the end card.
// The helper holds every rule; the page only draws the view and sends taps.
Item {
    id: page
    property var app
    property string title: ""
    property bool allowSame: false      // offer "Two on this tablet" (a game with no secret on the screen)
    property int levels: 3              // 0: the tablet has no levels
    property string levelNote: ""
    property var options: function () { return ({}) } // the game's own options from sheetExtra
    default property alias middle: mid.data
    property alias actions: actRow.data
    property alias sheetExtra: extraCol.data
    property var handCards: v && v.hand ? v.hand : []
    property var picked: []
    property var dims: []
    property int handLast: -1           // a hand card to mark as just drawn
    property var handLasts: []          // more hand cards to mark as just taken
    property bool handActive: canAct
    property bool showHand: true
    property bool keptHand: false       // the hand as kept rows (KeptHand.qml): a played card leaves, the others stay
    property bool keptFill: true        // KeptHand.fill
    property string handEmpty: ""       // KeptHand.emptyText
    property real handShare: 0.36       // the hand's share of the height, at most
    property bool showThem: true
    property real handMax: 210 * u      // the widest a hand card gets (Hand and KeptHand); a game with room may raise it
    property string theirText: ""       // a line in their strip, besides the count
    property string myText: ""          // a line over my hand
    property string endText: ""
    property string winWord: "You win"
    property string lossWord: v && v.mode === "tablet" ? "The tablet wins" : named ? lk.with + " wins" : "They win"
    property string drawWord: "Draw"
    property string joinHint: "On the other tablet: " + title + ", New, With a code, Type a code. Then type this code."
    property string gameId: ""          // the game's id (kit.Def.ID): its ways and partners for the New sheet
    // A game of up to six (kit.Crowd): the page shows the code, who sits and who is away. The table stays open
    // while seats wait or are away; the card over it shows only connecting, offline and ended.
    property bool crowd: false
    signal handTapped(int index, string face)

    readonly property real u: app.u
    readonly property var v: app.view
    readonly property bool land: app.landscape
    readonly property var lk: v && v.link ? v.link : null
    readonly property bool linkedUp: !lk || lk.state === "play" || lk.state === "away" || (crowd && lk.state === "waiting")
    readonly property bool tabletMode: !!v && v.mode === "tablet"
    readonly property bool named: !!lk && !!lk.together // a table of two tablets: the other person by name
    readonly property string theirName: !v ? "" : v.mode === "tablet" ? "The tablet" : v.mode === "same" ? "Player 2"
        : named ? lk.with : "The other player"
    readonly property string theirIn: named ? theirName : theirName.toLowerCase() // inside a line
    function say(s) { return Theme.namedLine(s, named ? lk.with : "") }
    // Games won: at a table of two tablets the evening's count from the lobby (each Again is a new table), as in
    // the band; else the game's own.
    readonly property var won: named && lk.wins ? [lk.wins[lk.seat] || 0, lk.wins[1 - lk.seat] || 0] : v && v.score ? v.score : [0, 0]
    // The end card's Again goes through the lobby (a new table) at a table of two tablets. A game whose match runs
    // over several deals on one table (Sixty-six) sets it only at the match end: Again deals the next one here.
    property bool endTogether: named
    // A linked game always holds one request open, so the helper's "thinking" counts only against the tablet.
    readonly property bool canAct: !!v && !!v.myTurn && v.phase !== "over" && !(app.thinking && !lk) && linkedUp && !(lk && lk.pending)

    function linkText() { return crowd && lk && lk.state === "away" ? "" : card.busyText }

    Bar {
        id: bar
        app: page.app; title: page.title; width: parent.width
        status: page.linkText() !== "" ? page.linkText() : page.v && page.v.status ? page.say(page.v.status) : ""
        Btn { u: page.u; quiet: true; text: "Code"; visible: !!page.lk && card.hidden && page.lk.state === "waiting"; onClicked: card.show() }
        Btn { u: page.u; quiet: true; text: "New"; visible: !page.app.togetherLive; onClicked: newSheet.open() }
    }

    readonly property int gap: Math.round(28 * u)
    readonly property int theirH: showThem ? Math.round((land ? 150 : 190) * u) : 0
    readonly property int handH: showHand ? Math.round(land ? Math.min(560 * u, height * handShare) : Math.min(760 * u, height * handShare)) : 0
    readonly property int actH: Math.round(Theme.touch * u)

    // Their strip: a row of backs for their cards and the count in words. Their faces are never in the view.
    Rectangle {
        id: them
        visible: page.showThem && !!page.v
        x: page.gap; y: bar.height + page.gap
        width: page.width - 2 * page.gap; height: page.theirH
        radius: Math.round(16 * page.u); antialiasing: true
        color: Theme.player2Fill; border.width: Theme.outline; border.color: Theme.ink
        readonly property int count: page.v && page.v.theirCount ? page.v.theirCount : 0
        readonly property int backW: Math.round((height - 2 * Math.round(24 * page.u)) / 1.42)
        Row {
            id: backs
            x: Math.round(24 * page.u); anchors.verticalCenter: parent.verticalCenter
            spacing: -Math.round(them.backW * 0.62)
            Repeater {
                model: Math.min(them.count, 12)
                Card { u: page.u; width: them.backW; height: Math.round(them.backW * 1.42); face: "" }
            }
        }
        Column {
            anchors.left: backs.right; anchors.leftMargin: Math.round(40 * page.u)
            anchors.right: parent.right; anchors.rightMargin: Math.round(24 * page.u)
            anchors.verticalCenter: parent.verticalCenter
            spacing: Math.round(6 * page.u)
            Label {
                width: parent.width; elide: Text.ElideRight
                font.bold: true; font.pixelSize: Math.round(Theme.big * page.u)
                text: page.theirName + (page.tabletMode && page.levels > 0 && page.v.level ? ", " + Levels.seat(page.v.level, page.levels) : "") + ": " + them.count + (them.count === 1 ? " card" : " cards")
                    + (page.v && page.v.myTurn === false && page.v.phase !== "over" ? "  ◀ to play" : "")
            }
            Label {
                width: parent.width; wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                visible: text !== ""
                font.pixelSize: Math.round(Theme.body * page.u); text: page.theirText
            }
        }
    }

    // The game's own middle: piles, melds, the trick.
    Item {
        id: mid
        x: page.gap; y: bar.height + page.gap + (page.showThem ? page.theirH + page.gap : 0)
        width: page.width - 2 * page.gap
        height: Math.max(0, actBand.y - y - page.gap)
    }

    // The game's buttons and the line over my hand.
    Item {
        id: actBand
        x: page.gap; width: page.width - 2 * page.gap; height: page.actH
        y: page.height - page.gap - page.handH - (page.showHand ? page.gap : 0) - height
        Label {
            id: mine
            anchors.left: parent.left; anchors.verticalCenter: parent.verticalCenter
            width: Math.min(implicitWidth, parent.width * 0.42); elide: Text.ElideRight
            font.bold: true; font.pixelSize: Math.round(Theme.body * page.u)
            text: page.myText !== "" ? page.myText : page.showHand ? "Your hand: " + page.handCards.length : ""
        }
        Row {
            id: actRow
            anchors.right: parent.right; anchors.verticalCenter: parent.verticalCenter
            spacing: Math.round(16 * page.u)
        }
    }

    Hand {
        id: handItem
        visible: page.showHand && !page.keptHand
        x: page.gap; width: page.width - 2 * page.gap
        y: page.height - page.gap - page.handH; height: page.handH
        u: page.u
        maxCard: page.handMax
        cards: page.keptHand ? [] : page.handCards
        picked: page.picked
        dims: page.dims
        lastIndex: page.handLast
        lastIndexes: page.handLasts
        active: page.handActive
        onTapped: (i, f) => page.handTapped(i, f)
    }

    KeptHand {
        visible: page.showHand && page.keptHand
        x: page.gap; width: page.width - 2 * page.gap
        y: page.height - page.gap - page.handH; height: page.handH
        u: page.u
        maxCard: page.handMax
        fill: page.keptFill
        emptyText: page.handEmpty
        cards: page.keptHand ? page.handCards : []
        picked: page.picked
        dims: page.dims
        lastIndex: page.handLast
        lastIndexes: page.handLasts
        active: page.handActive
        onTapped: (i, f) => page.handTapped(i, f)
    }

    // A linked game that is not playing yet, or no longer: a card over the table. A table of up to six (crowd)
    // stays open while seats wait or are away.
    LinkCard {
        id: card
        app: page.app; lk: page.lk; game: page.title
        open: page.crowd; readyText: ""; waitButton: "Wait"
        joinHint: page.joinHint
        roomLine: "The room deals the cards. Each tablet sees only its own hand. The room closes after 20 minutes without players."
        onNewGame: newSheet.open()
    }

    EndCard {
        app: page.app
        together: page.endTogether
        result: !page.v || page.v.phase !== "over" || (page.lk && page.lk.state === "ended") ? "" : page.v.result || ""
        winWord: page.v && page.v.mode === "same" ? "Player 1 wins" : page.winWord
        lossWord: page.v && page.v.mode === "same" ? "Player 2 wins" : page.lossWord
        drawWord: page.drawWord
        text: page.endText + (!page.v || page.endTogether ? "" : page.v.theyAgain && !page.v.again ? " " + page.theirName + " wants another deal."
            : page.v.again && !page.v.theyAgain ? " Waiting for " + page.theirIn + "." : "")
        againWaits: !page.endTogether && !!page.v && !!page.v.again && !page.v.theyAgain
        onAgain: page.app.act({ again: true })
    }

    // New: "Who plays?" and the level (shell/WhoSheet.qml); the game's own rows (sheetExtra) follow. Two tablets go
    // through the lobby; "With a code" opens a table for a second tablet, a phone or a laptop.
    WhoSheet {
        id: newSheet
        app: page.app; game: page.gameId; lk: page.lk; title: "New game"
        current: !page.v ? "" : page.v.mode === "same" ? "two" : page.v.mode === "tablet" ? "tablet" : ""
        linkOpts: newSheet.withExtra({ mode: "linked", level: 1 })
        codeLine: page.crowd ? "The game room shows a code. Other tablets, phones or laptops type it to sit down; then you deal."
            : "The game room deals and shows a code. A second tablet types it to play."
        // The game's own options from sheetExtra, laid over base.
        function withExtra(base) {
            const o = {}, extra = page.options() || {}
            for (const k in base) o[k] = base[k]
            for (const k in extra) o[k] = extra[k]
            return o
        }
        onStart: (way) => page.app.newGame(newSheet.withExtra(way === "two" ? { mode: "same", level: 1 }
            : { mode: "tablet", level: page.levels > 0 ? lv.value : 1 }))
        Choice {
            id: lv; visible: newSheet.way === "tablet" && page.levels > 0; width: parent.width; u: page.u; title: "Level"
            value: page.v && page.v.level ? page.v.level : 2
            options: [[1, "1"], [2, "2"], [3, "3"]].slice(0, Math.max(1, page.levels))
        }
        Label {
            visible: newSheet.way === "tablet" && page.levelNote !== ""
            width: parent.width; wrapMode: Text.Wrap
            font.pixelSize: Math.round(Theme.body * page.u); text: page.levelNote
        }
        Column { id: extraCol; width: parent.width; spacing: Math.round(30 * page.u) }
    }
}
