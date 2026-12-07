import QtQuick

// "Who plays?": the first row of a game's set-up sheet (docs/play-together.md, section 1). One card per way
// the game has (the list item's `ways`): "Against the tablet", "Two people, one tablet", "Two tablets".
// The chosen card is filled with a check sign; that reads with colour off. Under the cards: the rows of the
// chosen way that the shell owns (With, Who starts); the page adds its own rows (Level) after this part.
// The page starts the game with app.play(who.value, opts, who.more()), and sets the sheet's button to okText.
Column {
    id: who
    property var app
    readonly property real u: app.u
    property string game: ""
    property var ways: []              // from the list item; [] hides the row
    property string value: ways.length ? ways[0] : ""
    property int to: 0                 // the person to ask; 0: the first who comes (the last partner first)
    property string first: "chance"
    property bool cards: true          // false: a game with seats chooses the way with them (shell/WhoSheet.qml)
    spacing: Math.round(30 * u)
    // The cards with more than one way; With and Who starts whenever the way is two tablets.
    visible: (cards && ways.length > 1) || value === "tablets"

    readonly property var hall: app.hall
    readonly property var partners: app.partnersFor(game)
    readonly property var old: app.others.filter(p => p.old !== "")
    function nameOf(id) {
        for (const p of partners) if (p.id === id) return p.name
        return ""
    }
    // The person a question goes to: the chosen one, else the last partner, else the only one.
    readonly property int askTo: {
        if (partners.some(p => p.id === to)) return to
        if (partners.some(p => p.id === hall.last)) return hall.last
        return partners.length === 1 ? partners[0].id : 0
    }
    readonly property string askName: nameOf(askTo)
    readonly property bool noRoom: hall.state === "noroom"
    // Two tablets can not ask now (no room set, or the other tablet's version differs): the card is dimmed and
    // a tap says why.
    readonly property string blocked: noRoom ? "Set the game room's address in Settings first."
        : hall.state === "on" && partners.length === 0 && old.length > 0 ? old[0].old : ""
    readonly property string tabletsLine: noRoom ? "set the game room first"
        : hall.state !== "on" ? "connects first"
        : partners.length === 1 ? "with " + partners[0].name
        : partners.length > 1 ? "with " + partners.map(p => p.name).join(" or ")
        : old.length > 0 ? "update needed"
        : "nobody else is here yet"
    readonly property string okText: value !== "tablets" ? "Start"
        : hall.state !== "on" ? "Connect and wait"
        : askName !== "" ? "Invite " + askName : "Wait for someone"
    function more() { return { to: askTo, first: first } }
    function choose(way) {
        if (way === "tablets" && blocked !== "") { app.notice(blocked); return }
        value = way
    }

    Label { visible: cardRow.visible; text: "Who plays?"; font.pixelSize: Math.round(Theme.body * who.u); font.bold: true }
    Row {
        id: cardRow
        visible: who.cards && who.ways.length > 1
        readonly property int gap: Math.round(24 * who.u)
        readonly property int cardW: Math.floor((who.width - 2 * gap) / 3)
        anchors.horizontalCenter: parent.horizontalCenter
        spacing: gap
        Repeater {
            model: who.ways
            Rectangle {
                id: card
                readonly property bool chosen: who.value === modelData
                readonly property bool dim: modelData === "tablets" && who.blocked !== ""
                width: cardRow.cardW; height: Math.round(260 * who.u)
                radius: Math.round(18 * who.u); antialiasing: true
                color: tap.pressed ? Theme.ink : chosen ? Theme.selectFill : Theme.paper
                border.width: chosen ? Theme.outline * 2 : Theme.outline; border.color: dim ? Theme.grey2 : Theme.ink
                WaySign {
                    anchors.horizontalCenter: parent.horizontalCenter; y: Math.round(22 * who.u)
                    width: Math.round(120 * who.u); height: width; kind: modelData
                    colour: tap.pressed ? Theme.paper : card.dim ? Theme.grey2 : Theme.ink
                    fill: tap.pressed ? Theme.ink : card.chosen ? Theme.selectFill : Theme.paper
                }
                // The check of the chosen card, in its top right corner.
                Rectangle {
                    visible: card.chosen && !tap.pressed
                    x: parent.width - width - Math.round(14 * who.u); y: Math.round(14 * who.u)
                    width: Math.round(52 * who.u); height: width; radius: width / 2; antialiasing: true
                    color: Theme.select
                    Sign { anchors.centerIn: parent; width: Math.round(parent.width * 0.7); height: width; kind: "check"; colour: Theme.paper }
                }
                Column {
                    anchors.horizontalCenter: parent.horizontalCenter
                    y: Math.round(152 * who.u)
                    width: parent.width - Math.round(24 * who.u)
                    Label {
                        width: parent.width; horizontalAlignment: Text.AlignHCenter
                        wrapMode: Text.Wrap; maximumLineCount: 2; elide: Text.ElideRight
                        font.bold: true; font.pixelSize: Math.round(Theme.small * who.u)
                        color: tap.pressed ? Theme.paper : card.dim ? Theme.grey3 : Theme.ink
                        text: modelData === "tablet" ? "Against the tablet" : modelData === "two" ? "Two people, one tablet" : "Two tablets"
                    }
                    Label {
                        visible: modelData === "tablets"
                        width: parent.width; horizontalAlignment: Text.AlignHCenter; elide: Text.ElideRight
                        font.pixelSize: Math.round(Theme.small * who.u)
                        color: tap.pressed ? Theme.paper : card.dim ? Theme.grey3 : Theme.ink
                        text: who.tabletsLine
                    }
                }
                MouseArea { id: tap; anchors.fill: parent; onClicked: who.choose(modelData) }
            }
        }
    }
    Choice {
        visible: who.value === "tablets" && who.partners.length > 1
        width: parent.width; u: who.u; title: "With"
        value: who.askTo
        options: who.partners.map(p => [p.id, p.name])
        onValueChanged: if (value !== undefined && value !== who.askTo) who.to = value
    }
    Choice {
        id: starts
        visible: who.value === "tablets"
        width: parent.width; u: who.u; title: "Who starts"
        value: who.first
        options: [["me", who.hall.name !== "" ? who.hall.name : "This tablet"],
                  ["you", who.askName !== "" ? who.askName : "The other tablet"], ["chance", "Chance"]]
        onValueChanged: if (value !== undefined) who.first = value
    }
}
